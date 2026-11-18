#!/usr/bin/env python3
"""Automated prompt evaluation runner for tool skills.

Asserts dialect purity, architectural token requirements, ISO 11179 naming compliance,
and formatting consistency against agent-generated code artifacts.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

SQL_TYPE_KEYWORDS: set[str] = {
    "INT64",
    "INT",
    "SMALLINT",
    "INTEGER",
    "BIGINT",
    "TINYINT",
    "BYTEINT",
    "FLOAT64",
    "NUMERIC",
    "DECIMAL",
    "BIGNUMERIC",
    "BIGDECIMAL",
    "BOOL",
    "BOOLEAN",
    "STRING",
    "BYTES",
    "DATE",
    "DATETIME",
    "TIME",
    "TIMESTAMP",
    "INTERVAL",
    "GEOGRAPHY",
    "JSON",
    "ARRAY",
    "STRUCT",
    "RANGE",
}

SQL_RESERVED_WORDS: set[str] = {
    "SELECT",
    "FROM",
    "WHERE",
    "GROUP",
    "BY",
    "ORDER",
    "JOIN",
    "ON",
    "LEFT",
    "RIGHT",
    "INNER",
    "OUTER",
    "CROSS",
    "FULL",
    "AS",
    "WITH",
    "AND",
    "OR",
    "NOT",
    "IN",
    "IS",
    "NULL",
    "TRUE",
    "FALSE",
    "COUNT",
    "SUM",
    "AVG",
    "MIN",
    "MAX",
    "TABLE",
    "VIEW",
    "PARTITION",
    "CLUSTER",
    "OPTIONS",
    "PRIMARY",
    "FOREIGN",
    "KEY",
    "REFERENCES",
    "ENFORCED",
    "CASE",
    "WHEN",
    "THEN",
    "ELSE",
    "END",
}


@dataclass
class EvaluationSpec:
    """Specification defining required invariants and constraints for code artifacts."""

    tool_name: str
    prohibited_tokens: list[str] = field(default_factory=list)
    required_tokens: list[str] = field(default_factory=list)
    naming_conventions: list[str] = field(default_factory=list)
    max_line_length: int = 120
    indent_step: int = 2

    @classmethod
    def from_dict(cls, data: dict[str, Any]) -> EvaluationSpec:
        return cls(
            tool_name=data.get("tool_name", "generic_tool"),
            prohibited_tokens=data.get("prohibited_tokens", []),
            required_tokens=data.get("required_tokens", []),
            naming_conventions=data.get("naming_conventions", []),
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


def _strip_comments_and_strings(code_text: str) -> str:
    """Removes line comments and single-quoted string literals prior to identifier extraction."""
    without_comments = re.sub(r"--[^\n]*", "", code_text)
    without_block = re.sub(r"/\*.*?\*/", "", without_comments, flags=re.DOTALL)
    return re.sub(r"'(?:''|\\'|[^'])*'", "''", without_block)


def _extract_declared_identifiers(code_text: str) -> list[str]:
    """Extracts declared projection aliases and DDL column names for naming validation."""
    sanitized = _strip_comments_and_strings(code_text)
    candidates: list[str] = []

    # 1. Projection aliases (`... AS alias_nm`), excluding CTEs (`AS (`) and CAST(`AS TYPE`)
    for match in re.finditer(
        r"\bAS\s+([a-zA-Z_][a-zA-Z0-9_]*)\b(?!\s*\()",
        sanitized,
        flags=re.IGNORECASE,
    ):
        ident = match.group(1)
        upper = ident.upper()
        if upper in SQL_TYPE_KEYWORDS or upper in SQL_RESERVED_WORDS:
            continue
        candidates.append(ident)

    # 2. DDL column definitions (`  col_nm STRING ...`)
    type_union = "|".join(sorted(SQL_TYPE_KEYWORDS, key=len, reverse=True))
    ddl_col_re = re.compile(
        rf"^\s*([a-zA-Z_][a-zA-Z0-9_]*)\s+(?:{type_union})\b",
        flags=re.MULTILINE,
    )
    for match in ddl_col_re.finditer(sanitized):
        ident = match.group(1)
        upper = ident.upper()
        if upper in SQL_TYPE_KEYWORDS or upper in SQL_RESERVED_WORDS:
            continue
        candidates.append(ident)

    seen: set[str] = set()
    ordered: list[str] = []
    for ident in candidates:
        if ident not in seen:
            seen.add(ident)
            ordered.append(ident)
    return ordered


def evaluate_artifact(code_text: str, spec: EvaluationSpec) -> EvaluationResult:
    """Evaluates code text against the provided evaluation specification."""
    violations: list[str] = []
    lines = code_text.splitlines()

    # 1. Dialect Purity (Rule of Complete Omission)
    for token in spec.prohibited_tokens:
        if token.lower() in code_text.lower():
            violations.append(
                f"Prohibited dialect token detected: '{token}' (Rule of Complete Omission)"
            )

    # 2. Required Architectural Tokens (Sargable filters, explicit materialization)
    for token in spec.required_tokens:
        if token not in code_text:
            violations.append(f"Missing required invariant token: '{token}'")

    # 3. ISO 11179 Architectural Naming Verification
    if spec.naming_conventions:
        compiled_patterns = [re.compile(p) for p in spec.naming_conventions]
        for ident in _extract_declared_identifiers(code_text):
            if not any(pat.search(ident) for pat in compiled_patterns):
                violations.append(
                    f"Declared identifier '{ident}' violates naming conventions ({spec.naming_conventions})"
                )

    # 4. Mechanical Formatting Checks
    long_lines = [
        i + 1 for i, line in enumerate(lines) if len(line) > spec.max_line_length
    ]
    if long_lines:
        violations.append(
            f"Line length limit ({spec.max_line_length} chars) exceeded on lines: {long_lines[:5]}"
        )

    # Indentation step consistency check (skipped if indent_step <= 0)
    if spec.indent_step > 0:
        odd_indents = []
        for i, line in enumerate(lines):
            stripped = line.lstrip(" ")
            if stripped and not stripped.startswith(("--", "//", "#", "/*", "*")):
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
        "prohibited_checks": len(spec.prohibited_tokens),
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
        status_symbol = "🟢 PASS" if result.passed else "🔴 FAIL"
        print(f"=== Artifact Evaluation: {args.artifact.name} ===")
        print(f"Status: {status_symbol}")
        print(
            f"Lines: {result.metrics['line_count']} | Violations: {len(result.violations)}"
        )
        if result.violations:
            print("\nViolations:")
            for v in result.violations:
                print(f"  ❌ {v}")

    return 0 if result.passed else 1


if __name__ == "__main__":
    sys.exit(main())
