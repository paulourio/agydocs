"""
Production-grade programmatic client wrapper for the Google Cloud CLI (gcloud).
"""

from __future__ import annotations

import json
import os
import subprocess
from collections.abc import Callable
from dataclasses import dataclass, field
from typing import Any

_LOCAL_SUBCOMMANDS = frozenset(
    {"auth", "components", "config", "help", "info", "projects", "topic", "version"}
)
_RELEASE_TRACKS = frozenset({"alpha", "beta", "preview"})
_FILTER_SPECIAL_CHARS = frozenset(" \t\n\r\"'():=<>~!")


def _resolve_primary_group(subcommand_args: list[str]) -> str:
    for tok in subcommand_args:
        if tok == "--" or tok.startswith("-"):
            break
        if tok in _RELEASE_TRACKS:
            continue
        return tok
    return ""


class GcloudError(Exception):
    """Base exception for all gcloud client errors."""


class GcloudCommandError(GcloudError):
    """Raised when gcloud terminates with a non-zero exit code."""

    def __init__(self, exit_code: int, stderr: str, command: list[str]) -> None:
        super().__init__(f"gcloud command failed (exit {exit_code}): {stderr.strip()}")
        self.exit_code = exit_code
        self.stderr = stderr
        self.command = command


class GcloudTimeoutError(GcloudError):
    """Raised when a gcloud command execution exceeds the configured timeout."""


@dataclass(frozen=True)
class AccessConfig:
    name: str
    nat_ip: str
    type: str = "ONE_TO_ONE_NAT"


@dataclass(frozen=True)
class NetworkInterface:
    network: str
    network_ip: str
    access_configs: list[AccessConfig] = field(default_factory=list)


@dataclass(frozen=True)
class ComputeInstance:
    id: str
    name: str
    zone: str
    status: str
    machine_type: str
    creation_timestamp: str
    network_interfaces: list[NetworkInterface] = field(default_factory=list)
    labels: dict[str, str] = field(default_factory=dict)


@dataclass(frozen=True)
class StorageBucket:
    """Represents the standardized JSON schema emitted by `gcloud storage buckets list --format=json`."""

    name: str
    storage_url: str
    location: str
    default_storage_class: str
    creation_time: str
    uniform_bucket_level_access: bool = False
    public_access_prevention: str = ""


def _has_explicit_project_flag(subcommand_args: list[str]) -> bool:
    for token in subcommand_args:
        if token == "--":
            break
        if token == "--project" or token.startswith("--project="):
            return True
    return False


def _format_filter_literal(val: str) -> str:
    if val == "":
        return '""'
    needs_quote = val.upper() in {"AND", "OR", "NOT"} or any(
        ch in _FILTER_SPECIAL_CHARS for ch in val
    )
    if not needs_quote:
        return val
    escaped = val.replace("\\", "\\\\").replace('"', '\\"')
    return f'"{escaped}"'


def default_runner(
    args: list[str],
    timeout: float,
    env: dict[str, str] | None = None,
) -> subprocess.CompletedProcess[str]:
    """Default process runner using subprocess.run with argument vector isolation."""
    run_env = os.environ.copy()
    run_env["CLOUDSDK_CORE_DISABLE_PROMPTS"] = "1"
    if env:
        run_env.update(env)

    return subprocess.run(
        args,
        capture_output=True,
        text=True,
        timeout=timeout,
        shell=False,
        env=run_env,
        check=False,
    )


class GcloudClient:
    """Provides a typed Python interface to Google Cloud CLI operations."""

    def __init__(
        self,
        project: str | None = None,
        impersonate_service_account: str | None = None,
        configuration: str | None = None,
        binary_path: str = "gcloud",
        default_timeout: float = 30.0,
        runner: Callable[..., subprocess.CompletedProcess[str]] = default_runner,
    ) -> None:
        self.project = project
        self.impersonate_service_account = impersonate_service_account
        self.configuration = configuration
        self.binary_path = binary_path
        self.default_timeout = default_timeout
        self.runner = runner

    def build_args(
        self, subcommand_args: list[str], format_spec: str | None = None
    ) -> list[str]:
        """Compiles gcloud-wide flags before subcommands so `--` pass-through args stay intact."""
        args = [self.binary_path]

        if self.project and not _has_explicit_project_flag(subcommand_args):
            args.append(f"--project={self.project}")
        if self.impersonate_service_account:
            args.append(
                f"--impersonate-service-account={self.impersonate_service_account}"
            )
        if self.configuration:
            args.append(f"--configuration={self.configuration}")

        args.append("--quiet")
        if format_spec:
            args.append(f"--format={format_spec}")

        args.extend(subcommand_args)
        return args

    def run_raw(
        self,
        subcommand_args: list[str],
        format_spec: str | None = None,
        timeout: float | None = None,
    ) -> str:
        """Executes a gcloud command and returns standard output."""
        if not subcommand_args:
            raise ValueError("subcommand_args cannot be empty")

        first_group = _resolve_primary_group(subcommand_args)
        if (
            first_group
            and first_group not in _LOCAL_SUBCOMMANDS
            and not self.project
            and not _has_explicit_project_flag(subcommand_args)
        ):
            raise ValueError(f"--project is mandatory for '{first_group}' API outcalls")

        cmd = self.build_args(subcommand_args, format_spec)
        t = timeout if timeout is not None else self.default_timeout

        try:
            res = self.runner(cmd, timeout=t)
        except subprocess.TimeoutExpired as exc:
            raise GcloudTimeoutError(
                f"Command timed out after {t} seconds: {' '.join(cmd)}"
            ) from exc

        if res.returncode != 0:
            raise GcloudCommandError(res.returncode, res.stderr, cmd)

        return res.stdout

    def run_json(self, subcommand_args: list[str], timeout: float | None = None) -> Any:
        """Executes a gcloud command requesting JSON output and parses the result."""
        raw_stdout = self.run_raw(subcommand_args, format_spec="json", timeout=timeout)
        if not raw_stdout.strip():
            return None
        return json.loads(raw_stdout)

    def list_instances(self, filter_expr: str | None = None) -> list[ComputeInstance]:
        """Lists Compute Engine instances and maps them into typed data structures."""
        sub = ["compute", "instances", "list"]
        if filter_expr:
            sub.append(f"--filter={filter_expr}")

        data = self.run_json(sub)
        if not data:
            return []

        results: list[ComputeInstance] = []
        for item in data:
            interfaces: list[NetworkInterface] = []
            for iface in item.get("networkInterfaces", []):
                configs: list[AccessConfig] = []
                for ac in iface.get("accessConfigs", []):
                    configs.append(
                        AccessConfig(
                            name=ac.get("name", ""),
                            nat_ip=ac.get("natIP", ""),
                            type=ac.get("type", "ONE_TO_ONE_NAT"),
                        )
                    )
                interfaces.append(
                    NetworkInterface(
                        network=iface.get("network", ""),
                        network_ip=iface.get("networkIP", ""),
                        access_configs=configs,
                    )
                )

            results.append(
                ComputeInstance(
                    id=str(item.get("id", "")),
                    name=item.get("name", ""),
                    zone=item.get("zone", ""),
                    status=item.get("status", ""),
                    machine_type=item.get("machineType", ""),
                    creation_timestamp=item.get("creationTimestamp", ""),
                    network_interfaces=interfaces,
                    labels=item.get("labels", {}),
                )
            )
        return results

    def list_buckets(self) -> list[StorageBucket]:
        """Lists Cloud Storage buckets mapped to standardized `gcloud storage` JSON fields."""
        data = self.run_json(["storage", "buckets", "list"])
        if not data:
            return []

        return [
            StorageBucket(
                name=item.get("name", ""),
                storage_url=item.get("storage_url", ""),
                location=item.get("location", ""),
                default_storage_class=item.get("default_storage_class", ""),
                creation_time=item.get("creation_time", ""),
                uniform_bucket_level_access=bool(
                    item.get("uniform_bucket_level_access", False)
                ),
                public_access_prevention=item.get("public_access_prevention", ""),
            )
            for item in data
        ]

    @staticmethod
    def build_filter(terms: dict[str, str]) -> str:
        """Compiles a deterministic, properly quoted boolean filter expression."""
        if not terms:
            return ""
        parts: list[str] = []
        for k, v in sorted(terms.items()):
            formatted_val = _format_filter_literal(v)
            if "*" in v:
                parts.append(f"{k}:{formatted_val}")
            else:
                parts.append(f"{k}={formatted_val}")
        return " AND ".join(parts)
