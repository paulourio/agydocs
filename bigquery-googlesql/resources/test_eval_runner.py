"""Unit tests for the bigquery-googlesql automated evaluation runner."""

from __future__ import annotations

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from eval_runner import EvaluationSpec, evaluate_artifact

SPEC_PATH = Path(__file__).resolve().parent / "eval_spec.json"


class TestBigQueryEvalRunner(unittest.TestCase):
    def setUp(self) -> None:
        self.spec = EvaluationSpec.from_file(SPEC_PATH)

    def test_clean_8col_gutter_sql_passes(self) -> None:
        valid_sql = (
            "SELECT event_id, user_id, event_ts\n"
            "  FROM `corp-prod.telem_traffic_01_lnd.event_fact`\n"
            " WHERE event_ts >= TIMESTAMP('2026-03-01 00:00:00 UTC')\n"
            "   AND event_ts < TIMESTAMP('2026-03-08 00:00:00 UTC')\n"
        )
        res = evaluate_artifact(valid_sql, self.spec)
        self.assertTrue(res.passed, f"Unexpected violations: {res.violations}")

    def test_prohibited_dialect_tokens_fail(self) -> None:
        for bad_token in (
            "AS MATERIALIZED",
            "SELECT AS VALUE",
            "LATERAL",
            "CREATE CONTINUOUS QUERY",
            "DROP PARTITION",
        ):
            sql = (
                f"-- {bad_token}\n"
                "SELECT event_id FROM `telem_traffic_01_lnd.event_fact` WHERE event_dt = CURRENT_DATE()\n"
            )
            res = evaluate_artifact(sql, self.spec)
            self.assertFalse(res.passed, f"Expected {bad_token} to fail")

    def test_non_compliant_dataset_table_identifier_fails(self) -> None:
        bad_sql = (
            "SELECT order_id\n  FROM `sales.orders`\n WHERE order_dt = CURRENT_DATE()\n"
        )
        res = evaluate_artifact(bad_sql, self.spec)
        self.assertFalse(res.passed)
        self.assertTrue(any("sales.orders" in v for v in res.violations))

    def test_schema_ddl_and_connection_identifiers(self) -> None:
        valid_ddl = (
            "CREATE SCHEMA IF NOT EXISTS `enterprise.ecom_sales_04_anl`;\n"
            "CREATE OR REPLACE MODEL `enterprise.ml_ops_06_trn.mdl_embed`\n"
            "REMOTE WITH CONNECTION `us.vertex_ai_conn`\n"
            "OPTIONS (endpoint='gemini-embedding-001');\n"
            "SELECT order_id FROM `enterprise.ecom_sales_04_anl.order_fact` WHERE order_dt = CURRENT_DATE();\n"
            "DROP SCHEMA IF EXISTS `enterprise.ecom_sales_02_str` CASCADE;\n"
        )
        res = evaluate_artifact(valid_ddl, self.spec)
        self.assertTrue(res.passed, f"Unexpected violations: {res.violations}")

        bad_schema = (
            "CREATE SCHEMA IF NOT EXISTS `enterprise.analytics`;\n"
            "SELECT order_id FROM `enterprise.ecom_sales_04_anl.order_fact` WHERE order_dt = CURRENT_DATE();\n"
        )
        res_bad = evaluate_artifact(bad_schema, self.spec)
        self.assertFalse(res_bad.passed)
        self.assertTrue(any("analytics" in v for v in res_bad.violations))


if __name__ == "__main__":
    unittest.main()
