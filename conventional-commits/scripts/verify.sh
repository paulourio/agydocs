#!/usr/bin/env bash
# Conventional Commits Skill Verification Suite
# Validates shell formatting, SKILL.md frontmatter, RFC 2119 specification completeness,
# atomic commit-craft invariants, inline example conformance, and grammar/hygiene controls.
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
	printf "  %-52s" "$label"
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
echo "[Skill Specification & Commit-Craft Controls]"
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
assert "atomic" in fm.lower(), "Frontmatter missing atomic commit trigger guidance"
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

run_check "commit-craft and atomic hygiene invariants" \
	python3 - "$SKILL_MD" <<'PY'
import sys
from pathlib import Path

text = Path(sys.argv[1]).read_text(encoding="utf-8")
required_concepts = [
    "Atomic Commits",
    "50",
    "72",
    "Imperative Mood",
    "trailing period",
    "What* and *Why",
    "git revert",
    "git bisect",
]
for concept in required_concepts:
    assert concept in text, f"Missing commit-craft invariant in SKILL.md: {concept}"
PY

run_check "SKILL.md example blocks pass strict hygiene lint" \
	python3 - "$SKILL_MD" <<'PY'
import re
import sys
from pathlib import Path

HEADER_RE = re.compile(r"^([a-zA-Z][a-zA-Z0-9_-]*)(?:\(([^()\r\n]+)\))?: (\S.*)$")
PAST_OR_GERUND = {
    "added", "adding", "fixed", "fixing", "updated", "updating",
    "removed", "removing", "changed", "changing", "tweaked", "tweaking",
}
VAGUE_PATTERNS = ("fix stuff", "fixed stuff", "tweaked a few things", "misc updates", "wip", "checkpoint")


def check_strict_commit(msg: str) -> None:
    lines = msg.strip("\n").split("\n")
    assert lines, "Empty commit message"
    header = lines[0]
    assert len(header) <= 72, f"Header exceeds 72 chars ({len(header)}): {header}"
    assert not header.endswith("."), f"Header ends with period: {header}"
    m = HEADER_RE.match(header)
    assert m, f"Header fails <type>[scope]: <description> grammar: {header}"
    desc = m.group(3)
    first_word = desc.split()[0]
    assert first_word.lower() not in PAST_OR_GERUND, f"Non-imperative verb {first_word!r} in: {header}"
    assert not (first_word[0].isupper() and not first_word.isupper() and first_word not in {"Polish", "README", "CHANGELOG"}), (
        f"Unexpected capitalized description start {first_word!r} in: {header}"
    )
    for vague in VAGUE_PATTERNS:
        assert vague not in desc.lower(), f"Vague description {vague!r} in: {header}"
    if len(lines) > 1:
        assert lines[1] == "", f"Missing blank line after header in:\n{msg}"
    for line in lines[2:]:
        if "://" not in line:
            assert len(line) <= 72, f"Body/footer line exceeds 72 chars ({len(line)}): {line}"
    paragraphs = msg.strip("\n").split("\n\n")[1:]
    for para in paragraphs:
        for pline in para.split("\n"):
            if pline.lower().startswith("breaking change"):
                assert pline.startswith("BREAKING CHANGE: ") and pline[len("BREAKING CHANGE: ") :].strip(), (
                    f"Malformed BREAKING CHANGE line: {pline}"
                )


text = Path(sys.argv[1]).read_text(encoding="utf-8")
examples_match = re.search(r"## Examples\n+(.*?)\n+---", text, flags=re.DOTALL)
assert examples_match, "Missing ## Examples section"
blocks = re.findall(r"```\n(.*?)\n```", examples_match.group(1), flags=re.DOTALL)
assert len(blocks) >= 5, f"Expected at least 5 example blocks, found {len(blocks)}"
for idx, block in enumerate(blocks, 1):
    check_strict_commit(block)
PY

run_check "canonical positive commit controls" \
	python3 - <<'PY'
import re

HEADER_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9_-]*(?:\([^()\r\n]+\))?: \S.*$")


def validate(msg: str) -> tuple[bool, str]:
    lines = msg.split("\n")
    if not lines or not HEADER_RE.match(lines[0]) or len(lines[0]) > 72 or lines[0].endswith("."):
        return False, "NONE"
    if len(lines) > 1 and lines[1] != "":
        return False, "NONE"
    for line in lines[2:]:
        if "://" not in line and len(line) > 72:
            return False, "NONE"
    commit_type = lines[0].split(":", 1)[0].split("(", 1)[0]
    paragraphs = msg.split("\n\n")[1:]
    breaking = False
    for para in paragraphs:
        for pline in para.split("\n"):
            if pline.lower().startswith("breaking change"):
                if not pline.startswith("BREAKING CHANGE: ") or not pline[len("BREAKING CHANGE: ") :].strip():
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
    (
        "refactor(core): simplify state machine transitions\n\n"
        "Eliminate redundant mutex acquisition across worker dispatch queues.\n\n"
        "Refs #42",
        "NONE",
    ),
    ("feat: redesign config schema\n\nBREAKING CHANGE: drop legacy v1 YAML keys", "MAJOR"),
    (
        "chore: drop Python 3.9 runtime\n\n"
        "Align CI matrix with upstream security support window.\n\n"
        "Closes #88\n"
        "BREAKING CHANGE: Python 3.10+ required",
        "MAJOR",
    ),
]
for msg, expected_bump in positives:
    ok, bump = validate(msg)
    assert ok, f"Valid commit rejected: {msg!r}"
    assert bump == expected_bump, f"Expected bump {expected_bump}, got {bump} for {msg!r}"
PY

run_check "adversarial negative controls (grammar)" \
	python3 - <<'PY'
import re

HEADER_RE = re.compile(r"^[a-zA-Z][a-zA-Z0-9_-]*(?:\([^()\r\n]+\))?: \S.*$")


def is_valid_grammar(msg: str) -> bool:
    lines = msg.split("\n")
    if not lines or not HEADER_RE.match(lines[0]):
        return False
    if len(lines) > 1 and lines[1] != "":
        return False
    paragraphs = msg.split("\n\n")[1:]
    for para in paragraphs:
        for pline in para.split("\n"):
            if pline.lower().startswith("breaking change"):
                if not pline.startswith("BREAKING CHANGE: ") or not pline[len("BREAKING CHANGE: ") :].strip():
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
    assert not is_valid_grammar(msg), f"Malformed grammar falsely accepted: {msg!r}"
PY

run_check "adversarial negative controls (hygiene & craft)" \
	python3 - <<'PY'
import re

HEADER_RE = re.compile(r"^([a-zA-Z][a-zA-Z0-9_-]*)(?:\(([^()\r\n]+)\))?: (\S.*)$")
NON_IMPERATIVE = {"added", "adding", "fixed", "fixing", "tweaked", "tweaking", "updated", "updating"}
VAGUE = ("fix stuff", "fixed stuff", "tweaked a few things", "misc updates", "wip", "checkpoint")


def is_hygienic(msg: str) -> bool:
    lines = msg.split("\n")
    if not lines:
        return False
    header = lines[0]
    if len(header) > 72 or header.endswith("."):
        return False
    m = HEADER_RE.match(header)
    if not m:
        return False
    desc = m.group(3)
    first_word = desc.split()[0]
    if first_word.lower() in NON_IMPERATIVE:
        return False
    if first_word[0].isupper() and not first_word.isupper():
        return False
    if any(v in desc.lower() for v in VAGUE):
        return False
    if len(lines) > 1 and lines[1] != "":
        return False
    for line in lines[2:]:
        if "://" not in line and len(line) > 72:
            return False
    return True


bad_hygiene = [
    "feat: add trailing period to subject.",
    "fix: fixed race condition in worker pool",
    "feat: adding support for JSON output",
    "feat: Add uppercase leading verb after type",
    "fix: fix stuff",
    "chore: tweaked a few things",
    "chore: wip",
    "feat(parser): exceed the seventy-two character hard ceiling on commit subject lines in git log",
    "fix: wrap body lines properly\n\nThis body line deliberately runs well past the seventy-two character terminal wrap margin.",
]
for msg in bad_hygiene:
    assert not is_hygienic(msg), f"Unhygienic commit falsely accepted: {msg!r}"
PY

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="

if [[ "$FAIL" -gt 0 ]]; then
	exit 1
fi
