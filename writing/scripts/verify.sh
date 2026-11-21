#!/usr/bin/env bash
# Technical Writing Skill Verification Suite
# Validates shell scripts, SKILL.md frontmatter/portability, Markdown links,
# SSOT threshold-matrix parity against pkg/gate/types.go, Go static analysis,
# race-checked unit tests, and strict self-audit compliance.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_ROOT="$(dirname "$SCRIPT_DIR")"

PASS=0
FAIL=0

run_check() {
	local label="$1"
	shift
	printf "  %-54s" "$label"
	if "$@" >/dev/null 2>&1; then
		echo "✅ PASS"
		PASS=$((PASS + 1))
	else
		echo "❌ FAIL"
		FAIL=$((FAIL + 1))
	fi
}

echo "=== Technical Writing Skill Verification ==="
echo ""

echo "[Shell Scripts]"
if command -v bash >/dev/null 2>&1; then
	run_check "bash syntax check (quality_gate.sh, verify.sh)" \
		bash -n "$SCRIPT_DIR/quality_gate.sh" "$SCRIPT_DIR/verify.sh"
fi
if command -v shfmt >/dev/null 2>&1; then
	run_check "shfmt formatting check" \
		shfmt -d "$SCRIPT_DIR"
fi

echo ""
echo "[Skill Metadata, Portability & Links]"
run_check "SKILL.md frontmatter & path portability" \
	python3 - "$SKILL_ROOT/SKILL.md" <<'PY'
import sys
from pathlib import Path

text = Path(sys.argv[1]).read_text(encoding="utf-8")
assert text.startswith("---\n"), "Missing opening YAML frontmatter delimiter"
parts = text.split("---", 2)
assert len(parts) >= 3, "Missing closing YAML frontmatter delimiter"
fm = parts[1]
assert "name: writing" in fm, "Frontmatter missing name: writing"
assert "description:" in fm, "Frontmatter missing description"
assert "Not for" in fm, "Frontmatter description missing negative trigger boundary"
assert "compatibility:" in fm, "Frontmatter missing compatibility field"
assert "~/.gemini/" not in text, "Hardcoded machine-specific ~/.gemini/ path found in SKILL.md"
PY

run_check "Markdown relative link integrity (writing/**/*.md)" \
	python3 - "$SKILL_ROOT" <<'PY'
import re
import sys
from pathlib import Path

root = Path(sys.argv[1])
broken = []
for md in sorted(root.rglob("*.md")):
    txt = md.read_text(encoding="utf-8")
    cleaned = re.sub(r"```.*?```", "", txt, flags=re.DOTALL)
    cleaned = re.sub(r"(`+)(?!`).*?\1", "", cleaned)
    for m in re.finditer(r"\[([^\]]+)\]\(([^)\s]+)\)", cleaned):
        target = m.group(2)
        if target.startswith(("http://", "https://", "#", "mailto:")):
            continue
        target_path = target.split("#", 1)[0]
        if not target_path:
            continue
        if not (md.parent / target_path).resolve().exists():
            broken.append(f"{md.relative_to(root)} -> {target}")
assert not broken, f"Broken links: {broken}"
PY

run_check "SSOT threshold-matrix parity vs pkg/gate/types.go" \
	python3 - "$SKILL_ROOT" <<'PY'
import re
import sys
from pathlib import Path

root = Path(sys.argv[1])
types_src = (root / "pkg" / "gate" / "types.go").read_text(encoding="utf-8")

# Parse canonical Profiles map from types.go
profiles = {}
for m in re.finditer(r'"(rfc|paper|essay|tutorial|chat|briefing)":\s*\{(.*?)\n\t\},', types_src, flags=re.DOTALL):
    name, body = m.group(1), m.group(2)
    def grab(field):
        fm = re.search(rf"{field}:\s*([^\n,]+)", body)
        assert fm, f"Missing {field} for {name}"
        return fm.group(1).strip()
    lag_raw = grab("MaxConcreteAnchorLagWords")
    lag_val = None if lag_raw == "nil" else int(re.search(r"intPtr\((\d+)\)", lag_raw).group(1))
    profiles[name] = {
        "cv_min": float(grab("TargetBurstinessMin")),
        "cv_max": float(grab("TargetBurstinessMax")),
        "ovh": float(grab("MaxSyntacticOverhead")),
        "znom": float(grab("MaxZombieNominalsPct")),
        "em": float(grab("MaxEmDashesPer100w")),
        "pbr": float(grab("MinPunctuationBalance")),
        "dai": float(grab("MinDemonstrativeAnchoring")),
        "lag": lag_val,
        "hvi": float(grab("MinHVI")),
        "tpi": float(grab("MinTPI")),
    }
assert set(profiles) == {"rfc", "paper", "essay", "tutorial", "chat", "briefing"}

def parse_num(cell):
    nums = re.findall(r"\d+(?:,\d+)*(?:\.\d+)?", cell)
    return [float(n.replace(",", "")) for n in nums]

def check_full_matrix(md_path: Path):
    txt = md_path.read_text(encoding="utf-8")
    # Locate the profile threshold table header
    lines = txt.splitlines()
    hdr_idx = None
    for i, line in enumerate(lines):
        if line.startswith("| Metric |") and "`rfc`" in line and "`paper`" in line:
            hdr_idx = i
            break
    assert hdr_idx is not None, f"Missing threshold matrix in {md_path}"
    cols = re.findall(r"`(rfc|paper|essay|tutorial|chat|briefing)`", lines[hdr_idx])
    assert len(cols) == 6, f"Expected 6 profiles in header of {md_path}, got {cols}"

    rows = {}
    for line in lines[hdr_idx + 2 :]:
        if not line.startswith("|"):
            break
        cells = [c.strip() for c in line.strip("|").split("|")]
        if len(cells) == 7:
            rows[cells[0].lower()] = dict(zip(cols, cells[1:]))

    def find_row(substr):
        for k, v in rows.items():
            if substr in k:
                return v
        raise AssertionError(f"Missing row '{substr}' in {md_path}")

    for prof, cfg in profiles.items():
        # Burstiness (either combined row or Min/Max rows)
        if any("burstiness min" in k for k in rows):
            assert abs(parse_num(find_row("burstiness min")[prof])[0] - cfg["cv_min"]) < 1e-6
            assert abs(parse_num(find_row("burstiness max")[prof])[0] - cfg["cv_max"]) < 1e-6
        else:
            nums = parse_num(find_row("burstiness")[prof])
            assert abs(nums[0] - cfg["cv_min"]) < 1e-6 and abs(nums[1] - cfg["cv_max"]) < 1e-6
        assert abs(parse_num(find_row("overhead")[prof])[0] - cfg["ovh"]) < 1e-6
        assert abs(parse_num(find_row("zombie")[prof])[0] - cfg["znom"]) < 1e-6
        assert abs(parse_num(find_row("em-dash")[prof])[0] - cfg["em"]) < 1e-6
        assert abs(parse_num(find_row("punctuation")[prof])[0] - cfg["pbr"]) < 1e-6
        assert abs(parse_num(find_row("demonstrative")[prof])[0] - cfg["dai"]) < 1e-6
        lag_cell = find_row("anchor lag")[prof]
        if cfg["lag"] is None:
            assert any(tok in lag_cell.lower() for tok in ("n/a", "none", "unconstrained", "nil")), f"Expected nil lag in {md_path} {prof}: {lag_cell}"
        else:
            assert int(parse_num(lag_cell)[0]) == cfg["lag"], f"Lag mismatch in {md_path} {prof}: {lag_cell} vs {cfg['lag']}"
        assert abs(parse_num(find_row("hvi")[prof])[0] - cfg["hvi"]) < 1e-6
        assert abs(parse_num(find_row("tpi")[prof])[0] - cfg["tpi"]) < 1e-6

for rel in ("SKILL.md", "README.md", "resources/metric_cheat_sheet.md"):
    check_full_matrix(root / rel)

ref_map = {
    "rfc": "references/technical_systems.md",
    "paper": "references/scientific_papers.md",
    "essay": "references/global_guidance.md",
    "tutorial": "references/guides_tutorials.md",
    "chat": "references/conversational_pairing.md",
    "briefing": "references/briefing_format.md",
}
for prof, rel in ref_map.items():
    cfg = profiles[prof]
    txt = (root / rel).read_text(encoding="utf-8")
    lines = txt.splitlines()
    hdr_idx = next((i for i, l in enumerate(lines) if l.startswith("| Metric | Profile Target |")), None)
    assert hdr_idx is not None, f"Missing Profile Target table in {rel}"
    ref_rows = {}
    for l in lines[hdr_idx + 2 :]:
        if not l.startswith("|"):
            break
        cells = [c.strip() for c in l.strip("|").split("|")]
        if len(cells) >= 2:
            ref_rows[cells[0].lower()] = cells[1]
    def rfind(sub):
        for k, v in ref_rows.items():
            if sub in k:
                return v
        raise AssertionError(f"Missing row '{sub}' in {rel}")
    b_nums = parse_num(rfind("burstiness"))
    assert abs(b_nums[0] - cfg["cv_min"]) < 1e-6 and abs(b_nums[1] - cfg["cv_max"]) < 1e-6, f"CV mismatch in {rel}"
    assert abs(parse_num(rfind("overhead"))[0] - cfg["ovh"]) < 1e-6, f"Overhead mismatch in {rel}"
    assert abs(parse_num(rfind("zombie"))[0] - cfg["znom"]) < 1e-6, f"Zombie mismatch in {rel}"
    assert abs(parse_num(rfind("em-dash"))[0] - cfg["em"]) < 1e-6, f"Em-dash mismatch in {rel}"
    assert abs(parse_num(rfind("punctuation"))[0] - cfg["pbr"]) < 1e-6, f"PBR mismatch in {rel}"
    assert abs(parse_num(rfind("demonstrative"))[0] - cfg["dai"]) < 1e-6, f"DAI mismatch in {rel}"
    comp = parse_num(rfind("composite"))
    assert abs(comp[0] - cfg["hvi"]) < 1e-6 and abs(comp[1] - cfg["tpi"]) < 1e-6, f"HVI/TPI mismatch in {rel}"
PY

echo ""
echo "[Go Engine Static Analysis & Tests]"
run_check "go vet ./..." \
	bash -c "cd '$SKILL_ROOT' && go vet ./..."
if command -v golangci-lint >/dev/null 2>&1; then
	run_check "golangci-lint run ./..." \
		bash -c "cd '$SKILL_ROOT' && golangci-lint run ./..."
fi
run_check "go test -race -short -count=1 ./..." \
	bash -c "cd '$SKILL_ROOT' && go test -race -short -count=1 ./..."
run_check "go test -count=1 ./... (full suite + corpora)" \
	bash -c "cd '$SKILL_ROOT' && go test -count=1 ./..."

echo ""
echo "[Strict Self-Audit via quality_gate.sh]"
run_check "strict self-audit (rfc profile docs)" \
	"$SCRIPT_DIR/quality_gate.sh" "$SKILL_ROOT/README.md" "$SKILL_ROOT/references/technical_systems.md" "$SKILL_ROOT/resources/metric_cheat_sheet.md" "$SKILL_ROOT/benchmarks/rfc_kernel_bypass.md" --profile rfc --level strict --workers 8
run_check "strict self-audit (paper profile docs)" \
	"$SCRIPT_DIR/quality_gate.sh" "$SKILL_ROOT/references/scientific_papers.md" "$SKILL_ROOT/benchmarks/paper_async_fixed_point.md" --profile paper --level strict --workers 8
run_check "strict self-audit (tutorial profile docs)" \
	"$SCRIPT_DIR/quality_gate.sh" "$SKILL_ROOT/references/guides_tutorials.md" "$SKILL_ROOT/benchmarks/tutorial_lockfree_spsc.md" --profile tutorial --level strict --workers 8
run_check "strict self-audit (essay profile docs)" \
	"$SCRIPT_DIR/quality_gate.sh" "$SKILL_ROOT/SKILL.md" "$SKILL_ROOT/README.md" "$SKILL_ROOT/references/global_guidance.md" "$SKILL_ROOT/resources/anti_patterns_catalog.md" "$SKILL_ROOT/examples/before_after_transformations.md" "$SKILL_ROOT/benchmarks/essay_leaky_abstractions.md" --profile essay --level strict --workers 8
run_check "strict self-audit (chat & briefing profile docs)" \
	bash -c "'$SCRIPT_DIR/quality_gate.sh' '$SKILL_ROOT/references/conversational_pairing.md' '$SKILL_ROOT/benchmarks/chat_socket_starvation.md' --profile chat --level strict --workers 8 && '$SCRIPT_DIR/quality_gate.sh' '$SKILL_ROOT/references/briefing_format.md' '$SKILL_ROOT/benchmarks/briefing_incident_summary.md' --profile briefing --level strict --workers 8"

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="

if [[ "$FAIL" -gt 0 ]]; then
	exit 1
fi
