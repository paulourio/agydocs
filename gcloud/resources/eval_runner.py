#!/usr/bin/env python3
"""Automated prompt evaluation runner for the Google Cloud CLI (gcloud) skill.

Asserts dialect purity, per-command `--project` and headless `--quiet` invariants,
structured `--format` projections on query commands, RFC 1035 cloud naming compliance,
and mechanical formatting consistency against agent-generated code artifacts.
"""

from __future__ import annotations

import argparse
import json
import re
import shlex
import sys
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

_LOCAL_GCLOUD_GROUPS = frozenset(
    {"auth", "components", "config", "help", "info", "projects", "topic", "version"}
)
_RELEASE_TRACKS = frozenset({"alpha", "beta", "preview"})
_QUERY_VERBS = frozenset({"list", "describe", "get-iam-policy", "read"})


@dataclass
class EvaluationSpec:
    """Specification defining required invariants and constraints for code artifacts."""

    tool_name: str
    prohibited_tokens: list[str] = field(default_factory=list)
    prohibited_regexes: list[str] = field(default_factory=list)
    required_tokens: list[str] = field(default_factory=list)
    naming_conventions: list[str] = field(default_factory=list)
    require_per_command_project: bool = True
    require_per_command_quiet: bool = True
    require_query_format: bool = True
    max_line_length: int = 120
    indent_step: int = 2

    @classmethod
    def from_dict(cls, data: dict[str, Any]) -> EvaluationSpec:
        return cls(
            tool_name=data.get("tool_name", "generic_tool"),
            prohibited_tokens=data.get("prohibited_tokens", []),
            prohibited_regexes=data.get("prohibited_regexes", []),
            required_tokens=data.get("required_tokens", []),
            naming_conventions=data.get("naming_conventions", []),
            require_per_command_project=data.get("require_per_command_project", True),
            require_per_command_quiet=data.get("require_per_command_quiet", True),
            require_query_format=data.get("require_query_format", True),
            max_line_length=data.get("max_line_length", 120),
            indent_step=data.get("indent_step", 2),
        )

    @classmethod
    def from_file(cls, path: Path) -> EvaluationSpec:
        with open(path, encoding="utf-8") as f:
            data = json.load(f)
        return cls.from_dict(data)


@dataclass
class EvaluationResult:
    """Evaluation result detailing rule compliance and specific violations."""

    passed: bool
    violations: list[str] = field(default_factory=list)
    metrics: dict[str, Any] = field(default_factory=dict)

    def to_dict(self) -> dict[str, Any]:
        return {
            "passed": self.passed,
            "violations": self.violations,
            "metrics": self.metrics,
        }


def _join_logical_lines(lines: list[str]) -> list[tuple[int, str]]:
    """Joins backslash-continued shell lines while preserving starting line numbers."""
    logical: list[tuple[int, str]] = []
    i = 0
    while i < len(lines):
        raw = lines[i]
        stripped = raw.strip()
        if not stripped or stripped.startswith("#"):
            i += 1
            continue
        start_line = i + 1
        acc = stripped
        while acc.endswith("\\") and i + 1 < len(lines):
            i += 1
            next_part = lines[i].strip()
            if next_part.startswith("#"):
                continue
            acc = acc[:-1].rstrip() + " " + next_part
        logical.append((start_line, acc))
        i += 1
    return logical


def _extract_gcloud_invocations(
    logical_lines: list[tuple[int, str]],
) -> list[tuple[int, str, bool]]:
    """
    Extracts `(line_no, gcloud_cmd, stdout_suppressed)` tuples from logical script lines.
    """
    extracted: list[tuple[int, str, bool]] = []
    for line_no, logical in logical_lines:
        if "gcloud " not in logical:
            continue
        stdout_suppressed = bool(re.search(r">/dev/null\b", logical))
        for match in re.finditer(
            r"""\bgcloud\s+(?:"(?:\\.|[^"])*"|'(?:\\.|[^'])*'|[^;|`\)'"])+""",
            logical,
        ):
            cmd_str = match.group(0).strip()
            # Strip trailing redirections if captured
            cmd_str = re.split(r"\s+(?:1?>/dev/null|2>&1|;\s*then)\b", cmd_str)[
                0
            ].strip()
            extracted.append((line_no, cmd_str, stdout_suppressed))
    return extracted


def _tokenize_safely(cmd_str: str) -> list[str]:
    try:
        return shlex.split(cmd_str)
    except ValueError:
        return cmd_str.split()


def _validate_identifier(
    ident: str,
    compiled_patterns: list[re.Pattern[str]],
    violations: list[str],
    spec: EvaluationSpec,
) -> None:
    cleaned = ident.strip("\"'")
    if not cleaned or "$" in cleaned:
        return
    if cleaned.startswith("gs://"):
        cleaned = cleaned[5:].rstrip("/")
        cleaned = cleaned.split("/", 1)[0]
    if not cleaned or cleaned.startswith("-"):
        return
    if not any(pat.match(cleaned) for pat in compiled_patterns):
        violations.append(
            f"Resource identifier '{cleaned}' violates cloud naming convention ({spec.naming_conventions})"
        )


def evaluate_artifact(code_text: str, spec: EvaluationSpec) -> EvaluationResult:
    """Evaluates code text against the provided evaluation specification."""
    violations: list[str] = []
    lines = code_text.splitlines()
    logical_lines = _join_logical_lines(lines)
    non_comment_text = "\n".join(text for _, text in logical_lines)

    # 1. Dialect Purity & Prohibited Patterns (Rule of Complete Omission)
    for token in spec.prohibited_tokens:
        if token.lower() in non_comment_text.lower():
            violations.append(
                f"Prohibited dialect token detected: '{token}' (Rule of Complete Omission)"
            )

    for regex_str in spec.prohibited_regexes:
        if re.search(regex_str, non_comment_text, flags=re.IGNORECASE):
            violations.append(f"Prohibited anti-pattern matched: '{regex_str}'")

    # 2. Explicit Required Global Tokens (if configured on spec)
    for token in spec.required_tokens:
        if token not in non_comment_text:
            violations.append(f"Missing required invariant token: '{token}'")

    # 3. Per-Command Invariant & Naming Checks across `gcloud` Invocations
    prompts_disabled_globally = bool(
        re.search(
            r"\bCLOUDSDK_CORE_DISABLE_PROMPTS\s*=\s*['\"]?1['\"]?", non_comment_text
        )
    )
    compiled_naming = [re.compile(p) for p in spec.naming_conventions]
    invocations = _extract_gcloud_invocations(logical_lines)

    for line_no, cmd_str, stdout_suppressed in invocations:
        tokens = _tokenize_safely(cmd_str)
        if not tokens or tokens[0] != "gcloud":
            continue

        # Separate non-flag positional words (groups, verb, resource arg) from flags
        non_flags: list[tuple[int, str]] = []
        has_project = False
        has_quiet = False
        has_format = False

        for idx, tok in enumerate(tokens[1:], start=1):
            if tok == "--":
                break
            if tok.startswith("-"):
                if tok == "--project" or tok.startswith("--project="):
                    has_project = True
                    if tok.startswith("--project=") and compiled_naming:
                        _validate_identifier(
                            tok.split("=", 1)[1], compiled_naming, violations, spec
                        )
                elif tok in ("--quiet", "-q"):
                    has_quiet = True
                elif tok == "--format" or tok.startswith("--format="):
                    has_format = True
            else:
                non_flags.append((idx, tok))

        effective_non_flags = non_flags
        while effective_non_flags and effective_non_flags[0][1] in _RELEASE_TRACKS:
            effective_non_flags = effective_non_flags[1:]

        top_group = effective_non_flags[0][1] if effective_non_flags else ""

        if (
            spec.require_per_command_project
            and top_group
            and top_group not in _LOCAL_GCLOUD_GROUPS
            and not has_project
        ):
            violations.append(
                f"Line {line_no}: Missing mandatory '--project' flag on API outcall: `{cmd_str}`"
            )

        if (
            spec.require_per_command_quiet
            and not prompts_disabled_globally
            and not has_quiet
        ):
            violations.append(
                f"Line {line_no}: Missing '--quiet' (or CLOUDSDK_CORE_DISABLE_PROMPTS=1) on: `{cmd_str}`"
            )

        # Identify verb (`list`, `describe`, `create`, `delete`, etc.)
        verb = ""
        verb_token_idx = -1
        for tok_idx, word in effective_non_flags[1:]:
            if word in _QUERY_VERBS or word in {"create", "delete"}:
                verb = word
                verb_token_idx = tok_idx
                break

        if (
            spec.require_query_format
            and verb in _QUERY_VERBS
            and not stdout_suppressed
            and not has_format
        ):
            violations.append(
                f"Line {line_no}: Query command '{verb}' missing structured '--format=' projection: `{cmd_str}`"
            )

        # RFC 1035 Cloud Resource Naming Verification on positional target after create/delete/describe
        if (
            compiled_naming
            and verb in {"create", "delete", "describe"}
            and verb_token_idx != -1
        ):
            next_idx = verb_token_idx + 1
            if next_idx < len(tokens):
                candidate = tokens[next_idx]
                if not candidate.startswith("-"):
                    _validate_identifier(candidate, compiled_naming, violations, spec)

    # 4. Mechanical Formatting Checks
    long_lines = [
        i + 1 for i, line in enumerate(lines) if len(line) > spec.max_line_length
    ]
    if long_lines:
        violations.append(
            f"Line length limit ({spec.max_line_length} chars) exceeded on lines: {long_lines[:5]}"
        )

    if spec.indent_step > 0:
        odd_indents = []
        for i, line in enumerate(lines):
            stripped = line.lstrip(" ")
            if stripped and not stripped.startswith(("-- ", "//", "#", "/*", "*")):
                indent = len(line) - len(stripped)
                if indent > 0 and (indent % spec.indent_step) != 0:
                    odd_indents.append(i + 1)
        if odd_indents:
            violations.append(
                f"Inconsistent indentation (must be multiple of {spec.indent_step}) on lines: {odd_indents[:5]}"
            )

    passed = len(violations) == 0
    metrics = {
        "line_count": len(lines),
        "word_count": len(code_text.split()),
        "gcloud_commands_checked": len(invocations),
        "prohibited_checks": len(spec.prohibited_tokens) + len(spec.prohibited_regexes),
        "required_checks": len(spec.required_tokens),
        "violations_count": len(violations),
    }

    return EvaluationResult(passed=passed, violations=violations, metrics=metrics)


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Evaluate code artifacts against skill invariants."
    )
    parser.add_argument(
        "--spec",
        type=Path,
        required=True,
        help="Path to evaluation specification JSON file.",
    )
    parser.add_argument(
        "--artifact",
        type=Path,
        required=True,
        help="Path to code artifact to evaluate.",
    )
    parser.add_argument(
        "--json", action="store_true", help="Output result as structured JSON."
    )

    args = parser.parse_args()

    if not args.spec.is_file():
        print(f"Error: Specification file not found: {args.spec}", file=sys.stderr)
        return 2

    if not args.artifact.is_file():
        print(f"Error: Artifact file not found: {args.artifact}", file=sys.stderr)
        return 2

    spec = EvaluationSpec.from_file(args.spec)
    with open(args.artifact, encoding="utf-8") as f:
        code_text = f.read()

    result = evaluate_artifact(code_text, spec)

    if args.json:
        print(json.dumps(result.to_dict(), indent=2))
    else:
        status_symbol = "PASS" if result.passed else "FAIL"
        print(f"=== Artifact Evaluation: {args.artifact.name} ===")
        print(f"Status: {status_symbol}")
        print(
            f"Lines: {result.metrics['line_count']} | Commands: {result.metrics['gcloud_commands_checked']} | Violations: {len(result.violations)}"
        )
        if result.violations:
            print("\nViolations:")
            for v in result.violations:
                print(f"  - {v}")

    return 0 if result.passed else 1


if __name__ == "__main__":
    sys.exit(main())
