#!/usr/bin/env bash
# Conventional Commits Skill Verification Suite
# Validates shell formatting, SKILL.md frontmatter, RFC 2119 specification completeness,
# inline example conformance, and positive/negative commit grammar controls.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_ROOT="$(dirname "$SCRIPT_DIR")"
SKILL_MD="$SKILL_ROOT/SKILL.md"
README_MD="$SKILL_ROOT/README.md"

PASS=0
FAIL=0

run_check() {
	local label="$1"
	shift
	printf "  %-50s" "$label"
	if "$@" >/dev/null 2>&1; then
		echo "✅ PASS"
		PASS=$((PASS + 1))
	else
		echo "❌ FAIL"
		FAIL=$((FAIL + 1))
	fi
}

echo "=== Conventional Commits Skill Verification ==="
echo ""

echo "[Shell Scripts]"
if command -v bash >/dev/null 2>&1; then
	run_check "bash syntax check (verify.sh)" \
		bash -n "$SCRIPT_DIR/verify.sh"
fi
if command -v shfmt >/dev/null 2>&1; then
	run_check "shfmt formatting check" \
		shfmt -d "$SCRIPT_DIR/verify.sh"
fi

echo ""
echo "[Skill Specification & Grammar Controls]"
run_check "SKILL.md and README.md presence" \
	test -f "$SKILL_MD" -a -f "$README_MD"

run_check "SKILL.md frontmatter metadata" \
	python3 - "$SKILL_MD" <<'PY'
import sys
from pathlib import Path

text = Path(sys.argv[1]).read_text(encoding="utf-8")
assert text.startswith("---\n"), "Missing opening YAML frontmatter delimiter"
parts = text.split("---", 2)
assert len(parts) >= 3, "Missing closing YAML frontmatter delimiter"
fm = parts[1]
assert "name: conventional-commits" in fm, "Frontmatter missing name: conventional-commits"
assert "description:" in fm and "1.0.0-beta.2" in fm, "Frontmatter missing v1.0.0-beta.2 description"
PY

run_check "RFC 2119 specification completeness (11 rules)" \
	python3 - "$SKILL_MD" <<'PY'
import re
import sys
from pathlib import Path

text = Path(sys.argv[1]).read_text(encoding="utf-8")
assert "RFC 2119" in text, "Missing RFC 2119 normative header"
spec_match = re.search(r"## Specification\n+(.*?)\n+---", text, flags=re.DOTALL)
assert spec_match, "Missing ## Specification section"
spec_body = spec_match.group(1)
numbers = [int(m.group(1)) for m in re.finditer(r"^(\d+)\.\s+", spec_body, flags=re.MULTILINE)]
assert numbers == list(range(1, 12)), f"Expected specification rules 1..11, got {numbers}"
for token in ("feat", "fix", "BREAKING CHANGE", "PATCH", "MINOR", "MAJOR"):
    assert token in text, f"Missing required specification token: {token}"
PY

run_check "SKILL.md example blocks conform to v1.0.0-beta.2" \
	python3 - "$SKILL_MD" <<'PY'
import re
import sys
from pathlib import Path

HEADER_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9_-]*(?:\([^()\r\n]+\))?: \S.*$")


def is_valid_conventional_commit(msg: str) -> bool:
    lines = msg.strip("\n").split("\n")
    if not lines or not HEADER_RE.match(lines[0]):
        return False
    if len(lines) > 1 and lines[1] != "":
        return False
    paragraphs = msg.strip("\n").split("\n\n")[1:]
    for para in paragraphs:
        if "BREAKING CHANGE" in para and not para.startswith("BREAKING CHANGE: "):
            return False
        if para.startswith("BREAKING CHANGE: ") and not para[len("BREAKING CHANGE: ") :].strip():
            return False
    return True


text = Path(sys.argv[1]).read_text(encoding="utf-8")
examples_match = re.search(r"## Examples\n+(.*?)\n+---", text, flags=re.DOTALL)
assert examples_match, "Missing ## Examples section"
blocks = re.findall(r"```\n(.*?)\n```", examples_match.group(1), flags=re.DOTALL)
assert len(blocks) >= 4, f"Expected at least 4 example blocks, found {len(blocks)}"
for idx, block in enumerate(blocks, 1):
    assert is_valid_conventional_commit(block), f"Example #{idx} failed validation:\n{block}"
PY

run_check "canonical positive commit controls" \
	python3 - <<'PY'
import re

HEADER_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9_-]*(?:\([^()\r\n]+\))?: \S.*$")


def validate(msg: str) -> tuple[bool, str]:
    lines = msg.split("\n")
    if not lines or not HEADER_RE.match(lines[0]):
        return False, "NONE"
    if len(lines) > 1 and lines[1] != "":
        return False, "NONE"
    commit_type = lines[0].split(":", 1)[0].split("(", 1)[0]
    paragraphs = msg.split("\n\n")[1:]
    breaking = False
    for para in paragraphs:
        if para.lower().startswith("breaking change"):
            if not para.startswith("BREAKING CHANGE: ") or not para[len("BREAKING CHANGE: ") :].strip():
                return False, "NONE"
            breaking = True
    if breaking:
        bump = "MAJOR"
    elif commit_type == "feat":
        bump = "MINOR"
    elif commit_type == "fix":
        bump = "PATCH"
    else:
        bump = "NONE"
    return True, bump


positives = [
    ("fix: patch null pointer in parser", "PATCH"),
    ("feat(storage): add streaming reader", "MINOR"),
    ("docs: update installation matrix", "NONE"),
    ("refactor(core): simplify state machine\n\nEliminate redundant lock acquisition.\n\nRefs #42", "NONE"),
    ("feat: redesign config schema\n\nBREAKING CHANGE: drop legacy v1 YAML keys", "MAJOR"),
    ("chore: drop Python 3.9 runtime\n\nUpgrade CI runners.\n\nBREAKING CHANGE: Python 3.10+ required", "MAJOR"),
]
for msg, expected_bump in positives:
    ok, bump = validate(msg)
    assert ok, f"Valid commit rejected: {msg!r}"
    assert bump == expected_bump, f"Expected bump {expected_bump}, got {bump} for {msg!r}"
PY

run_check "adversarial negative commit controls" \
	python3 - <<'PY'
import re

HEADER_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9_-]*(?:\([^()\r\n]+\))?: \S.*$")


def is_valid(msg: str) -> bool:
    lines = msg.split("\n")
    if not lines or not HEADER_RE.match(lines[0]):
        return False
    if len(lines) > 1 and lines[1] != "":
        return False
    paragraphs = msg.split("\n\n")[1:]
    for para in paragraphs:
        if para.lower().startswith("breaking change"):
            if not para.startswith("BREAKING CHANGE: ") or not para[len("BREAKING CHANGE: ") :].strip():
                return False
    return True


negatives = [
    "",
    "feat add feature without colon",
    "fix:missing space after colon",
    "feat: ",
    "feat(): empty scope",
    "feat(parser: unclosed scope",
    "feat: missing blank line before body\nimmediate second line",
    "feat: lowercase breaking notice\n\nbreaking change: invalid case",
    "feat: missing space in breaking notice\n\nBREAKING CHANGE:missing space",
    "feat: empty breaking description\n\nBREAKING CHANGE:   ",
]
for msg in negatives:
    assert not is_valid(msg), f"Malformed commit falsely accepted: {msg!r}"
PY

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="

if [[ "$FAIL" -gt 0 ]]; then
	exit 1
fi
