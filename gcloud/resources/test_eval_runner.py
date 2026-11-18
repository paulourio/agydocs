#!/usr/bin/env python3
"""Unit tests for the automated prompt evaluation runner."""

from __future__ import annotations

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from eval_runner import EvaluationSpec, evaluate_artifact


class TestEvalRunner(unittest.TestCase):
    """Test suite verifying evaluation runner per-command invariant enforcement."""

    def setUp(self) -> None:
        spec_path = Path(__file__).resolve().parent / "eval_spec.json"
        self.spec = EvaluationSpec.from_file(spec_path)

    def test_clean_query_and_mutation_artifacts_pass(self) -> None:
        valid_query = (
            "gcloud compute instances list \\\n"
            "  --project=core-infra-prod \\\n"
            '  --filter="status=RUNNING" \\\n'
            '  --format="json" \\\n'
            "  --quiet\n"
        )
        res_query = evaluate_artifact(valid_query, self.spec)
        self.assertTrue(
            res_query.passed, f"Expected clean pass, got: {res_query.violations}"
        )

        # Pure mutation without --format= and flag-only `sql backups create` must NOT false-positive
        valid_mutation = (
            "gcloud compute instances stop worker-prod-01 \\\n"
            "  --project=core-infra-prod \\\n"
            "  --zone=us-central1-a \\\n"
            "  --quiet\n"
            "gcloud sql backups create \\\n"
            "  --project=core-infra-prod \\\n"
            "  --instance=db-analytics-prod \\\n"
            "  --quiet\n"
        )
        res_mut = evaluate_artifact(valid_mutation, self.spec)
        self.assertTrue(
            res_mut.passed, f"Expected mutation pass, got: {res_mut.violations}"
        )

    def test_missing_project_fails_per_command(self) -> None:
        # Second command omits --project even though first command includes it
        script = (
            "gcloud compute instances list --project=core-infra-prod --format=json --quiet\n"
            "gcloud storage cp -r ./logs/ gs://telemetry-data-prod/logs/ --quiet\n"
        )
        result = evaluate_artifact(script, self.spec)
        self.assertFalse(result.passed)
        self.assertTrue(
            any("Missing mandatory '--project'" in v for v in result.violations)
        )

    def test_missing_quiet_fails_per_command_unless_env_set(self) -> None:
        script = (
            "gcloud compute instances stop vm-01 --project=core-infra-prod --zone=us-central1-a --quiet\n"
            "gcloud compute instances stop vm-02 --project=core-infra-prod --zone=us-central1-a\n"
        )
        result = evaluate_artifact(script, self.spec)
        self.assertFalse(result.passed)
        self.assertTrue(any("Missing '--quiet'" in v for v in result.violations))

        with_env = "export CLOUDSDK_CORE_DISABLE_PROMPTS=1\n" + script
        result_env = evaluate_artifact(with_env, self.spec)
        self.assertTrue(
            result_env.passed, f"Unexpected violations: {result_env.violations}"
        )

    def test_prohibited_gsutil_and_static_keys_fail(self) -> None:
        gsutil_script = "gsutil cp -r ./data gs://my-bucket/\n"
        res_gsutil = evaluate_artifact(gsutil_script, self.spec)
        self.assertFalse(res_gsutil.passed)

        # Positional account email between `activate-service-account` and `--key-file`
        key_activate = (
            "gcloud auth activate-service-account sa@core-infra-prod.iam.gserviceaccount.com \\\n"
            "  --key-file=/tmp/sa-key.json --quiet\n"
        )
        res_activate = evaluate_artifact(key_activate, self.spec)
        self.assertFalse(res_activate.passed)

        # Minting static service account JSON key (AP-004)
        key_create = (
            "gcloud iam service-accounts keys create /tmp/key.json \\\n"
            "  --iam-account=sa@core-infra-prod.iam.gserviceaccount.com \\\n"
            "  --project=core-infra-prod --quiet\n"
        )
        res_create = evaluate_artifact(key_create, self.spec)
        self.assertFalse(res_create.passed)

    def test_client_side_grep_without_space_fails(self) -> None:
        grep_script = "gcloud compute instances list --project=core-infra-prod --format=text --quiet|grep worker-01\n"
        result = evaluate_artifact(grep_script, self.spec)
        self.assertFalse(result.passed)

    def test_naming_convention_across_depths_and_gcs_urls(self) -> None:
        for bad_cmd in [
            "gcloud compute instances create INVALID_UPPER --project=core-infra-prod --quiet\n",
            "gcloud secrets create BAD_SECRET --project=core-infra-prod --quiet\n",
            "gcloud storage buckets create gs://BAD_UPPER_BUCKET --project=core-infra-prod --quiet\n",
        ]:
            with self.subTest(cmd=bad_cmd):
                res = evaluate_artifact(bad_cmd, self.spec)
                self.assertFalse(res.passed)
                self.assertTrue(
                    any("violates cloud naming convention" in v for v in res.violations)
                )

    def test_indentation_and_line_length_violations(self) -> None:
        odd_indent = (
            "gcloud compute instances create worker-01 \\\n"
            "   --project=core-infra-prod \\\n"
            "  --quiet\n"
        )
        res_indent = evaluate_artifact(odd_indent, self.spec)
        self.assertFalse(res_indent.passed)
        self.assertTrue(
            any("Inconsistent indentation" in v for v in res_indent.violations)
        )

        long_line = (
            "gcloud compute instances create "
            + ("a" * 150)
            + " --project=core-infra-prod --quiet\n"
        )
        res_long = evaluate_artifact(long_line, self.spec)
        self.assertFalse(res_long.passed)
        self.assertTrue(any("Line length limit" in v for v in res_long.violations))

    def test_release_tracks_local_components_and_594_prohibitions(self) -> None:
        # Local `components` and `beta auth` should pass without --project
        local_cmds = (
            "gcloud components update --quiet\n"
            'gcloud beta auth list --format="value(account)" --quiet\n'
            'gcloud preview compute instances list --project=core-infra-prod --format="json" --quiet\n'
        )
        res_local = evaluate_artifact(local_cmds, self.spec)
        self.assertTrue(
            res_local.passed, f"Expected clean pass, got: {res_local.violations}"
        )

        # `gcloud preview compute` without --project must fail
        missing_proj_preview = (
            'gcloud preview compute instances list --format="json" --quiet\n'
        )
        res_prev = evaluate_artifact(missing_proj_preview, self.spec)
        self.assertFalse(res_prev.passed)
        self.assertTrue(
            any("Missing mandatory '--project'" in v for v in res_prev.violations)
        )

        # Removed / deprecated constructs through SDK 594.0.0 must fail
        for bad_snippet in [
            "export CLOUDSDK_PYTHON=python3\n",
            "cloud_sql_proxy -instances=proj:us-central1:db=tcp:5432\n",
            "gcloud compute instances move vm-01 --project=core-infra-prod --zone=us-central1-a --destination-zone=us-central1-b --quiet\n",
            "gcloud compute disks create disk-01 --project=core-infra-prod --zone=us-central1-a --csek-key-file=key.json --quiet\n",
            "gcloud storage buckets anywhere-caches pause gs://data-prod/us-central1-a --project=core-infra-prod --quiet\n",
        ]:
            with self.subTest(snippet=bad_snippet):
                res_bad = evaluate_artifact(bad_snippet, self.spec)
                self.assertFalse(res_bad.passed)


if __name__ == "__main__":
    unittest.main()
