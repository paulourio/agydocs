"""Unit tests for the automated prompt evaluation runner."""

from __future__ import annotations

import unittest

from eval_runner import EvaluationSpec, evaluate_artifact


class TestEvalRunner(unittest.TestCase):
    """Test suite verifying evaluation runner invariant enforcement."""

    def setUp(self) -> None:
        self.spec = EvaluationSpec(
            tool_name="test_sql_engine",
            prohibited_tokens=[
                "AS MATERIALIZED",
                "SELECT AS VALUE",
                "TEMPORARY FUNCTION",
            ],
            required_tokens=["WHERE event_ts >=", "event_id"],
            naming_conventions=[r"_(id|bk|nm|dt|ts|amt|qty|val|rt|p|ind|cd)$"],
            max_line_length=100,
            indent_step=0,
        )

    def test_clean_artifact_passes(self) -> None:
        valid_sql = (
            "WITH filtered_events AS (\n"
            "  SELECT event_id, user_id, CAST(raw_val AS INT64) AS parsed_val, event_ts\n"
            "    FROM telemetry_events\n"
            "   WHERE event_ts >= TIMESTAMP('2026-03-01 00:00:00 UTC')\n"
            ")\n"
            "SELECT user_id, COUNT(event_id) AS event_qty\n"
            "  FROM filtered_events\n"
            " GROUP BY user_id\n"
        )
        result = evaluate_artifact(valid_sql, self.spec)
        self.assertTrue(
            result.passed, f"Expected clean pass, got violations: {result.violations}"
        )
        self.assertEqual(len(result.violations), 0)

    def test_prohibited_token_fails(self) -> None:
        invalid_sql = (
            "WITH filtered_events AS MATERIALIZED (\n"
            "  SELECT event_id, user_id, event_ts\n"
            "    FROM telemetry_events\n"
            "   WHERE event_ts >= TIMESTAMP('2026-03-01 00:00:00 UTC')\n"
            ")\n"
            "SELECT user_id, COUNT(event_id) AS event_qty\n"
            "  FROM filtered_events\n"
            " GROUP BY user_id\n"
        )
        result = evaluate_artifact(invalid_sql, self.spec)
        self.assertFalse(result.passed)
        self.assertTrue(any("AS MATERIALIZED" in v for v in result.violations))

    def test_missing_required_token_fails(self) -> None:
        missing_filter_sql = (
            "SELECT user_id, COUNT(event_id) AS event_qty\n"
            "  FROM telemetry_events\n"
            " GROUP BY user_id\n"
        )
        result = evaluate_artifact(missing_filter_sql, self.spec)
        self.assertFalse(result.passed)
        self.assertTrue(any("WHERE event_ts >=" in v for v in result.violations))

    def test_naming_convention_violation_on_alias_and_ddl(self) -> None:
        bad_alias_sql = (
            "SELECT user_id, COUNT(event_id) AS total_events\n"
            "  FROM telemetry_events\n"
            " WHERE event_ts >= TIMESTAMP('2026-03-01 00:00:00 UTC')\n"
            " GROUP BY user_id\n"
        )
        alias_res = evaluate_artifact(bad_alias_sql, self.spec)
        self.assertFalse(alias_res.passed)
        self.assertTrue(any("total_events" in v for v in alias_res.violations))

        ddl_spec = EvaluationSpec(
            tool_name="test_ddl_engine",
            naming_conventions=[r"_(id|bk|nm|dt|ts|amt|qty|val|rt|p|ind|cd)$"],
            indent_step=2,
        )
        bad_ddl = (
            "CREATE TABLE risk_fraud_03_int.customer_dim (\n"
            "  customer_id STRING,\n"
            "  customer_name STRING\n"
            ");\n"
        )
        ddl_res = evaluate_artifact(bad_ddl, ddl_spec)
        self.assertFalse(ddl_res.passed)
        self.assertTrue(any("customer_name" in v for v in ddl_res.violations))

    def test_line_length_violation(self) -> None:
        long_line_sql = (
            "SELECT "
            + ("x" * 120)
            + " AS event_id\n"
            + "  FROM telemetry_events\n"
            + " WHERE event_ts >= TIMESTAMP('2026-03-01 00:00:00 UTC')\n"
        )
        result = evaluate_artifact(long_line_sql, self.spec)
        self.assertFalse(result.passed)
        self.assertTrue(any("Line length limit" in v for v in result.violations))

    def test_indent_step_violation(self) -> None:
        py_spec = EvaluationSpec(
            tool_name="test_py_engine",
            indent_step=2,
        )
        bad_indent = "def foo():\n   x = 1\n"
        result = evaluate_artifact(bad_indent, py_spec)
        self.assertFalse(result.passed)
        self.assertTrue(any("Inconsistent indentation" in v for v in result.violations))


if __name__ == "__main__":
    unittest.main()
