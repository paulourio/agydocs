"""Tests for BigQuery Schema Extraction, Binary TiB Pricing, and Scorecard SQL Metrics."""

from __future__ import annotations

import math
import re
import sqlite3
import sys
import unittest
from decimal import Decimal
from pathlib import Path
from unittest.mock import MagicMock

sys.path.insert(0, str(Path(__file__).resolve().parent))

from schema_extraction import (
    BYTES_PER_TIB,
    DEFAULT_RPC_TIMEOUT_SEC,
    MIN_BILLABLE_BYTES,
    PRICE_PER_TIB_USD,
    calculate_on_demand_cost,
    field_to_dict,
    schema_to_json,
)

SCORECARD_SQL_PATH = Path(__file__).resolve().parent / "scorecard_metrics.sql"


def _load_scorecard_statements() -> tuple[str, str, str]:
    """Parses the 3 canonical SQL statements directly from examples/scorecard_metrics.sql."""
    raw_sql = SCORECARD_SQL_PATH.read_text(encoding="utf-8")
    stmts = [chunk.strip() for chunk in raw_sql.split(";") if chunk.strip()]
    if len(stmts) != 3:
        msg = f"Expected exactly 3 SQL statements in {SCORECARD_SQL_PATH}, got {len(stmts)}"
        raise AssertionError(msg)
    return stmts[0], stmts[1], stmts[2]


def _create_sqlite_bq_harness() -> sqlite3.Connection:
    """Creates an in-memory SQLite engine registered with GoogleSQL math/safe functions."""
    conn = sqlite3.connect(":memory:")
    conn.create_function(
        "SAFE_DIVIDE",
        2,
        lambda num, den: (
            None if num is None or den is None or den == 0 else float(num) / float(den)
        ),
    )
    conn.create_function(
        "LN",
        1,
        lambda x: None if x is None or x <= 0 else math.log(float(x)),
    )
    conn.create_function(
        "GREATEST",
        2,
        lambda a, b: None if a is None or b is None else max(float(a), float(b)),
    )
    return conn


def _desugar_googlesql_expressions(sql: str) -> str:
    """Desugars GoogleSQL chained function calls (.FN()) and inline WITH() for SQLite testing."""
    out = sql
    # 1. Desugar chained calls: <base_expr>.<FN>(<args>) -> <FN>(<base_expr>, <args>)
    chain_re = re.compile(r"\)\.([A-Z_][A-Z0-9_]*)\(")
    while True:
        m = chain_re.search(out)
        if not m:
            break
        close_paren_idx = m.start()
        fn_name = m.group(1)
        args_start_idx = m.end()

        # Walk backward from close_paren_idx to find matching '('
        depth = 0
        open_paren_idx = close_paren_idx
        while open_paren_idx >= 0:
            ch = out[open_paren_idx]
            if ch == ")":
                depth += 1
            elif ch == "(":
                depth -= 1
                if depth == 0:
                    break
            open_paren_idx -= 1

        # Include any leading function identifier before '(' (e.g. SAFE_DIVIDE, SUM)
        base_start_idx = open_paren_idx
        while base_start_idx > 0 and (
            out[base_start_idx - 1].isalnum() or out[base_start_idx - 1] == "_"
        ):
            base_start_idx -= 1

        # Walk forward from args_start_idx to find matching ')' of .FN(...)
        depth = 1
        args_end_idx = args_start_idx
        while args_end_idx < len(out):
            ch = out[args_end_idx]
            if ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
                if depth == 0:
                    break
            args_end_idx += 1

        base_expr = out[base_start_idx : close_paren_idx + 1]
        fn_args = out[args_start_idx:args_end_idx].strip()
        replacement = (
            f"{fn_name}({base_expr}, {fn_args})"
            if fn_args
            else f"{fn_name}({base_expr})"
        )
        out = out[:base_start_idx] + replacement + out[args_end_idx + 1 :]

    # 2. Desugar inline WITH(var AS expr, ..., result_expr)
    with_re = re.compile(r"\bWITH\(\s*")
    while True:
        m = with_re.search(out)
        if not m:
            break
        start_idx = m.start()
        body_start = m.end()
        depth = 1
        idx = body_start
        parts: list[str] = []
        chunk_start = body_start
        while idx < len(out):
            ch = out[idx]
            if ch == "(":
                depth += 1
            elif ch == ")":
                depth -= 1
                if depth == 0:
                    parts.append(out[chunk_start:idx].strip())
                    break
            elif ch == "," and depth == 1:
                parts.append(out[chunk_start:idx].strip())
                chunk_start = idx + 1
            idx += 1

        result_expr = parts[-1]
        bindings: list[tuple[str, str]] = []
        for assign in parts[:-1]:
            var_nm, _, var_expr = assign.partition(" AS ")
            var_nm = var_nm.strip()
            var_expr = var_expr.strip()
            for prev_nm, prev_expr in bindings:
                var_expr = re.sub(
                    rf"\b{re.escape(prev_nm)}\b", f"({prev_expr})", var_expr
                )
            bindings.append((var_nm, var_expr))
        for var_nm, var_expr in bindings:
            result_expr = re.sub(
                rf"\b{re.escape(var_nm)}\b", f"({var_expr})", result_expr
            )
        out = out[:start_idx] + f"({result_expr})" + out[idx + 1 :]

    return out


def _evaluate_psi_sql(
    baseline_bins: list[int],
    monitoring_bins: list[int],
) -> float | None:
    """Executes the PSI tail CTEs extracted directly from scorecard_metrics.sql."""
    _, _, psi_stmt = _load_scorecard_statements()
    tail_idx = psi_stmt.index("bin_spine AS (")
    psi_tail = "WITH RECURSIVE\n  " + psi_stmt[tail_idx:]
    sqlite_psi_query = _desugar_googlesql_expressions(
        re.sub(
            r"SELECT\s+bin_id\s+FROM\s+UNNEST\(GENERATE_ARRAY\(1,\s*10\)\)\s+AS\s+bin_id",
            "SELECT 1 AS bin_id UNION ALL SELECT bin_id + 1 FROM bin_spine WHERE bin_id < 10",
            psi_tail,
        )
    )

    conn = _create_sqlite_bq_harness()
    conn.execute("CREATE TABLE baseline_binned (bin_id INTEGER)")
    conn.execute("CREATE TABLE monitoring_binned (bin_id INTEGER)")
    conn.executemany(
        "INSERT INTO baseline_binned (bin_id) VALUES (?)",
        [(b,) for b in baseline_bins],
    )
    conn.executemany(
        "INSERT INTO monitoring_binned (bin_id) VALUES (?)",
        [(b,) for b in monitoring_bins],
    )
    row = conn.execute(sqlite_psi_query).fetchone()
    conn.close()
    return None if row is None or row[0] is None else float(row[0])


def _evaluate_ks_and_auc_sql(
    score_levels: list[tuple[float, int, int]],
) -> tuple[float | None, float | None, float | None]:
    """Executes the KS and Trapezoidal AUC/Gini CTEs extracted directly from scorecard_metrics.sql."""
    auc_stmt, ks_stmt, _ = _load_scorecard_statements()

    ks_sql = _desugar_googlesql_expressions(
        "WITH\n  " + ks_stmt[ks_stmt.index("totals AS (") :]
    )
    auc_sql = _desugar_googlesql_expressions(
        "WITH\n  "
        + auc_stmt[auc_stmt.index("cumulative_curve AS (") :].replace(
            "AS FLOAT64", "AS REAL"
        )
    )

    conn = _create_sqlite_bq_harness()
    conn.execute(
        "CREATE TABLE score_level_agg (credit_scorecard_val REAL, bad_qty INTEGER, good_qty INTEGER)"
    )
    conn.executemany(
        "INSERT INTO score_level_agg VALUES (?, ?, ?)",
        score_levels,
    )
    ks_row = conn.execute(ks_sql).fetchone()
    auc_row = conn.execute(auc_sql).fetchone()
    conn.close()
    ks_val = None if ks_row is None or ks_row[0] is None else float(ks_row[0])
    # Statement 1 selects: tot_good_qty (0), tot_bad_qty (1), auc_val (2), gini_val (3)
    auc_val = None if auc_row is None or auc_row[2] is None else float(auc_row[2])
    gini_val = None if auc_row is None or auc_row[3] is None else float(auc_row[3])
    return ks_val, auc_val, gini_val


def _evaluate_end_to_end_row_level_auc_ks(
    rows: list[tuple[str, float | None, int | None]],
) -> tuple[float | None, float | None, float | None]:
    """Executes full end-to-end Statements 1 & 2 from scorecard_metrics.sql on raw rows."""
    auc_stmt, ks_stmt, _ = _load_scorecard_statements()

    def _adapt_full_stmt(stmt: str) -> str:
        adapted = _desugar_googlesql_expressions(stmt)
        adapted = adapted.replace(
            "`corp-prod.risk_scoring_07_inf.credit_scorecard_pred`",
            '"corp-prod.risk_scoring_07_inf.credit_scorecard_pred"',
        )
        adapted = adapted.replace(
            "DATE_SUB(CURRENT_DATE(), INTERVAL 90 DAY)",
            "DATE('now', '-90 days')",
        )
        adapted = re.sub(
            r"COUNTIF\(([^)]+)\)",
            r"SUM(CASE WHEN \1 THEN 1 ELSE 0 END)",
            adapted,
        )
        return adapted.replace("AS FLOAT64", "AS REAL")

    conn = _create_sqlite_bq_harness()
    conn.execute(
        'CREATE TABLE "corp-prod.risk_scoring_07_inf.credit_scorecard_pred" '
        "(partition_dt TEXT, credit_scorecard_val REAL, default_ind INTEGER)"
    )
    conn.executemany(
        'INSERT INTO "corp-prod.risk_scoring_07_inf.credit_scorecard_pred" VALUES (?, ?, ?)',
        rows,
    )
    auc_row = conn.execute(_adapt_full_stmt(auc_stmt)).fetchone()
    ks_row = conn.execute(_adapt_full_stmt(ks_stmt)).fetchone()
    conn.close()
    ks_val = None if ks_row is None or ks_row[0] is None else float(ks_row[0])
    auc_val = None if auc_row is None or auc_row[2] is None else float(auc_row[2])
    gini_val = None if auc_row is None or auc_row[3] is None else float(auc_row[3])
    return ks_val, auc_val, gini_val


class TestSchemaExtraction(unittest.TestCase):
    def test_pricing_constants_binary_tib(self) -> None:
        """Verify BigQuery binary TiB (1024^4) pricing constants."""
        self.assertEqual(BYTES_PER_TIB, Decimal(1024**4))
        self.assertEqual(BYTES_PER_TIB, Decimal(1_099_511_627_776))
        self.assertEqual(PRICE_PER_TIB_USD, Decimal("6.25"))
        self.assertEqual(MIN_BILLABLE_BYTES, Decimal(10 * 1024 * 1024))
        self.assertEqual(DEFAULT_RPC_TIMEOUT_SEC, 30.0)

    def test_calculate_on_demand_cost(self) -> None:
        """Directly test production calculate_on_demand_cost() across billing edge cases."""
        # 1. Zero bytes scanned -> $0.00
        billed, cost = calculate_on_demand_cost(0)
        self.assertEqual(billed, Decimal(0))
        self.assertEqual(cost, Decimal(0))

        # 2. 1 MiB scanned (sub-10 MiB) -> billed at 10 MiB minimum
        billed, cost = calculate_on_demand_cost(1024 * 1024)
        self.assertEqual(billed, MIN_BILLABLE_BYTES)
        expected_min_cost = (Decimal(10 * 1024 * 1024) / Decimal(1024**4)) * Decimal(
            "6.25"
        )
        self.assertEqual(cost, expected_min_cost)

        # 3. 2 binary TiB scanned -> exact $12.50
        two_tib = 2 * (1024**4)
        billed, cost = calculate_on_demand_cost(two_tib, bytes_billed=two_tib)
        self.assertEqual(billed, Decimal(two_tib))
        self.assertEqual(cost, Decimal("12.50"))

        # 4. Custom price override
        billed, cost = calculate_on_demand_cost(1024**4, price_per_tib=Decimal("5.00"))
        self.assertEqual(billed, Decimal(1024**4))
        self.assertEqual(cost, Decimal("5.00"))

    def test_field_to_dict_and_schema_to_json(self) -> None:
        """Verify recursive conversion of SchemaField protocol mocks."""
        policy_tags = MagicMock()
        policy_tags.names = ["projects/p/locations/us/taxonomies/1/policyTags/2"]

        sub_field = MagicMock()
        sub_field.name = "price_amt"
        sub_field.field_type = "NUMERIC"
        sub_field.mode = "REQUIRED"
        sub_field.description = None
        sub_field.fields = []
        sub_field.policy_tags = policy_tags
        sub_field.default_value_expression = "0.00"
        sub_field.rounding_mode = "ROUND_HALF_EVEN"

        mock_field = MagicMock()
        mock_field.name = "line_items"
        mock_field.field_type = "RECORD"
        mock_field.mode = "REPEATED"
        mock_field.description = "Order line items"
        mock_field.fields = [sub_field]
        mock_field.policy_tags = None
        mock_field.default_value_expression = None
        mock_field.rounding_mode = None

        d = field_to_dict(mock_field)
        self.assertEqual(
            d,
            {
                "name": "line_items",
                "type": "RECORD",
                "mode": "REPEATED",
                "description": "Order line items",
                "fields": [
                    {
                        "name": "price_amt",
                        "type": "NUMERIC",
                        "mode": "REQUIRED",
                        "policyTags": {
                            "names": [
                                "projects/p/locations/us/taxonomies/1/policyTags/2"
                            ]
                        },
                        "defaultValueExpression": "0.00",
                        "roundingMode": "ROUND_HALF_EVEN",
                    },
                ],
            },
        )
        parsed = schema_to_json([mock_field])
        self.assertIn('"price_amt"', parsed)
        self.assertIn('"ROUND_HALF_EVEN"', parsed)


class TestScorecardMetricsSQL(unittest.TestCase):
    def test_scorecard_sql_structural_guards(self) -> None:
        """Verify scorecard_metrics.sql enforces 10-bin spine, SAFE_DIVIDE, and FLOAT64 cast."""
        sql_text = SCORECARD_SQL_PATH.read_text(encoding="utf-8")
        self.assertIn("GENERATE_ARRAY(1, 10)", sql_text)
        self.assertIn("LEFT JOIN", sql_text)
        self.assertNotIn("INNER JOIN\n           monitoring_dist", sql_text)
        self.assertIn(
            "CAST(tot_good_qty AS FLOAT64) * CAST(tot_bad_qty AS FLOAT64)", sql_text
        )
        self.assertGreaterEqual(sql_text.count("SAFE_DIVIDE("), 6)

    def test_psi_synthetic_drift_regimes(self) -> None:
        """Verify PSI formula on zero drift, 2 empty bins, and 100% single-bin collapse."""
        # Uniform 1,000-row baseline: 100 observations per decile 1..10
        baseline = [b for b in range(1, 11) for _ in range(100)]

        # Regime A: Identical monitoring deciles -> PSI = 0.0
        self.assertEqual(_evaluate_psi_sql(baseline, list(baseline)), 0.0)

        # Regime B: Bins 1..2 empty, bins 3..10 have 125 rows each -> PSI = 1.4248
        monitoring_two_empty = [b for b in range(3, 11) for _ in range(125)]
        self.assertEqual(_evaluate_psi_sql(baseline, monitoring_two_empty), 1.4248)

        # Regime C: Catastrophic 100% single-bin collapse into bin 10 -> PSI = 8.2831
        monitoring_collapsed = [10] * 1000
        self.assertEqual(_evaluate_psi_sql(baseline, monitoring_collapsed), 8.2831)

        # Regime D: Empty monitoring population -> NULL (not a false 0.0)
        self.assertIsNone(_evaluate_psi_sql(baseline, []))

    def test_ks_and_auc_zero_bads_and_billion_row_scale(self) -> None:
        """Verify zero-bad division safety and >3e9 row INT64 overflow immunity."""
        # 1. Zero bads -> NULL instead of division-by-zero crash
        ks_zero, auc_zero, gini_zero = _evaluate_ks_and_auc_sql(
            [(500.0, 0, 250), (700.0, 0, 750)]
        )
        self.assertIsNone(ks_zero)
        self.assertIsNone(auc_zero)
        self.assertIsNone(gini_zero)

        # 2. >3e9 rows per class (4e9 bads + 4e9 goods -> product 1.6e19 > INT64_MAX 9.22e18)
        # Perfect separation: all 4e9 bads at score 400, all 4e9 goods at score 800
        four_billion = 4_000_000_000
        self.assertGreater(four_billion * four_billion, (1 << 63) - 1)
        ks_perf, auc_perf, gini_perf = _evaluate_ks_and_auc_sql(
            [(400.0, four_billion, 0), (800.0, 0, four_billion)]
        )
        self.assertEqual(ks_perf, 100.0)
        self.assertEqual(auc_perf, 1.0)
        self.assertEqual(gini_perf, 1.0)

        # 3. Complete overlap (tied score) -> AUC = 0.5, Gini = 0.0, KS = 0.0
        ks_tie, auc_tie, gini_tie = _evaluate_ks_and_auc_sql(
            [(600.0, four_billion, four_billion)]
        )
        self.assertEqual(ks_tie, 0.0)
        self.assertEqual(auc_tie, 0.5)
        self.assertEqual(gini_tie, 0.0)

    def test_end_to_end_row_level_scorecard_sql(self) -> None:
        """Execute full Statements 1 & 2 from scorecard_metrics.sql on synthetic rows."""
        rows: list[tuple[str, float | None, int | None]] = [
            ("2099-01-01", 420.0, 1),
            ("2099-01-01", 450.0, 1),
            ("2099-01-01", 600.0, 1),
            ("2099-01-01", 600.0, 0),
            ("2099-01-01", 750.0, 0),
            ("2099-01-01", 810.0, 0),
            ("2000-01-01", 900.0, 1),  # Outside 90-day partition filter -> pruned
            ("2099-01-01", None, 1),  # NULL score -> filtered out
        ]
        ks_val, auc_val, gini_val = _evaluate_end_to_end_row_level_auc_ks(rows)
        # 3 bads (420, 450, 600) vs 3 goods (600, 750, 810):
        # auc_numerator = 1*(2 + 0.5*1) + 1*(3) + 1*(3) = 8.5 -> 8.5 / 9 = 0.9444, Gini = 0.8889
        # KS at score 450: cum_bad=2/3, cum_good=0 -> 66.67%
        self.assertEqual(ks_val, 66.67)
        self.assertEqual(auc_val, 0.9444)
        self.assertEqual(gini_val, 0.8889)


if __name__ == "__main__":
    unittest.main()
