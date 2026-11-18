"""
Unit tests for the Python programmatic gcloud client wrapper (client.py).
"""

from __future__ import annotations

import subprocess
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from client import (
    GcloudClient,
    GcloudCommandError,
    GcloudTimeoutError,
)


class TestGcloudPythonClient(unittest.TestCase):
    def test_build_args_pre_subcommand_ordering(self) -> None:
        client = GcloudClient(
            project="test-proj-456",
            impersonate_service_account="runner@test-proj-456.iam.gserviceaccount.com",
            configuration="staging-profile",
            binary_path="/usr/local/bin/gcloud",
        )

        args = client.build_args(
            ["compute", "ssh", "vm-01", "--", "-L", "8080:localhost:80"],
            format_spec="json",
        )
        expected = [
            "/usr/local/bin/gcloud",
            "--project=test-proj-456",
            "--impersonate-service-account=runner@test-proj-456.iam.gserviceaccount.com",
            "--configuration=staging-profile",
            "--quiet",
            "--format=json",
            "compute",
            "ssh",
            "vm-01",
            "--",
            "-L",
            "8080:localhost:80",
        ]
        self.assertEqual(args, expected)

    def test_build_filter_quotes_spaces_and_sorts_keys(self) -> None:
        terms = {
            "zone": "us-central1-*",
            "status": "RUNNING",
            "displayName": 'Analytics "Background" Worker',
        }
        expr = GcloudClient.build_filter(terms)
        self.assertEqual(
            expr,
            r'displayName="Analytics \"Background\" Worker" AND status=RUNNING AND zone:us-central1-*',
        )

    def test_missing_project_raises_value_error(self) -> None:
        def mock_runner(
            args: list[str], timeout: float, env: dict[str, str] | None = None
        ) -> subprocess.CompletedProcess[str]:
            return subprocess.CompletedProcess(args, 0, stdout="[]", stderr="")

        client = GcloudClient(project=None, runner=mock_runner)
        with self.assertRaises(ValueError):
            client.list_instances()

        with self.assertRaises(ValueError):
            client.run_raw(["preview", "compute", "instances", "list"])

        # Local non-project groups (`components`, `beta auth`) succeed without --project
        self.assertEqual(client.run_raw(["components", "list"]), "[]")
        self.assertEqual(client.run_raw(["beta", "auth", "list"]), "[]")

    def test_list_instances_success(self) -> None:
        mock_payload = """[
            {
                "id": "2001",
                "name": "api-worker-01",
                "zone": "us-central1-b",
                "status": "RUNNING",
                "machineType": "e2-standard-4",
                "creationTimestamp": "2026-03-24T12:00:00Z",
                "networkInterfaces": [
                    {
                        "network": "core-vpc",
                        "networkIP": "10.10.4.12",
                        "accessConfigs": [
                            {"name": "nat-access", "natIP": "34.120.50.80", "type": "ONE_TO_ONE_NAT"}
                        ]
                    }
                ],
                "labels": {"env": "prod"}
            }
        ]"""

        def mock_runner(
            args: list[str], timeout: float, env: dict[str, str] | None = None
        ) -> subprocess.CompletedProcess[str]:
            return subprocess.CompletedProcess(args, 0, stdout=mock_payload, stderr="")

        client = GcloudClient(project="core-infra-prod", runner=mock_runner)
        instances = client.list_instances(filter_expr="status=RUNNING")

        self.assertEqual(len(instances), 1)
        inst = instances[0]
        self.assertEqual(inst.id, "2001")
        self.assertEqual(inst.name, "api-worker-01")
        self.assertEqual(inst.status, "RUNNING")
        self.assertEqual(inst.labels.get("env"), "prod")
        self.assertEqual(len(inst.network_interfaces), 1)
        self.assertEqual(inst.network_interfaces[0].network_ip, "10.10.4.12")
        self.assertEqual(
            inst.network_interfaces[0].access_configs[0].nat_ip, "34.120.50.80"
        )

    def test_list_buckets_standardized_schema(self) -> None:
        mock_payload = """[
            {
                "name": "telemetry-data-prod",
                "storage_url": "gs://telemetry-data-prod/",
                "location": "US-CENTRAL1",
                "default_storage_class": "STANDARD",
                "creation_time": "2026-03-24T12:00:00+0000",
                "uniform_bucket_level_access": true,
                "public_access_prevention": "enforced"
            }
        ]"""

        def mock_runner(
            args: list[str], timeout: float, env: dict[str, str] | None = None
        ) -> subprocess.CompletedProcess[str]:
            return subprocess.CompletedProcess(args, 0, stdout=mock_payload, stderr="")

        client = GcloudClient(project="core-infra-prod", runner=mock_runner)
        buckets = client.list_buckets()
        self.assertEqual(len(buckets), 1)
        self.assertEqual(buckets[0].default_storage_class, "STANDARD")
        self.assertEqual(buckets[0].creation_time, "2026-03-24T12:00:00+0000")
        self.assertTrue(buckets[0].uniform_bucket_level_access)

    def test_run_command_error(self) -> None:
        def mock_runner(
            args: list[str], timeout: float, env: dict[str, str] | None = None
        ) -> subprocess.CompletedProcess[str]:
            return subprocess.CompletedProcess(
                args,
                1,
                stdout="",
                stderr="ERROR: (gcloud.compute.instances.create) Zone [us-central1-x] not found.",
            )

        client = GcloudClient(project="core-infra-prod", runner=mock_runner)
        with self.assertRaises(GcloudCommandError) as ctx:
            client.run_raw(["compute", "instances", "create", "test-vm"])

        self.assertEqual(ctx.exception.exit_code, 1)
        self.assertIn("Zone [us-central1-x] not found", ctx.exception.stderr)

    def test_timeout_error(self) -> None:
        def mock_runner(
            args: list[str], timeout: float, env: dict[str, str] | None = None
        ) -> subprocess.CompletedProcess[str]:
            raise subprocess.TimeoutExpired(args, timeout)

        client = GcloudClient(project="core-infra-prod", runner=mock_runner)
        with self.assertRaises(GcloudTimeoutError):
            client.run_raw(["storage", "buckets", "list"])


if __name__ == "__main__":
    unittest.main()
