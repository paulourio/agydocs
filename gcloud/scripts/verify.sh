#!/usr/bin/env bash
# Gcloud Skill Verification Smoke Test
# Validates shell syntax and formatting, Go SDK formatting and tests,
# Python SDK linting, formatting, static typing, and unit tests,
# Markdown link integrity, and evaluation runner assertions.
set -euo pipefail

export PATH="${PATH}:${GOPATH:-${HOME}/go}/bin:${HOME}/.local/bin"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_ROOT="$(dirname "${SCRIPT_DIR}")"
EXAMPLES_DIR="${SKILL_ROOT}/examples"
RESOURCES_DIR="${SKILL_ROOT}/resources"

PASS=0
FAIL=0

run_check() {
  local label="$1"
  shift
  printf "  %-45s" "${label}"
  if "$@" >/dev/null 2>&1; then
    echo "✅ PASS"
    PASS=$((PASS + 1))
  else
    echo "❌ FAIL"
    FAIL=$((FAIL + 1))
  fi
}

echo "=== Google Cloud CLI (gcloud) Skill Verification ==="
echo ""

# Shell syntax and formatting checks
echo "[Shell Scripts]"
if command -v bash >/dev/null 2>&1; then
  for script_file in "${SCRIPT_DIR}"/*.sh "${EXAMPLES_DIR}"/*.sh; do
    if [[ -f "${script_file}" ]]; then
      run_check "bash syntax check ($(basename "${script_file}"))" bash -n "${script_file}"
    fi
  done
fi

if command -v shfmt >/dev/null 2>&1; then
  run_check "shfmt formatting check (2-space indent)" shfmt -i 2 -ci -d "${EXAMPLES_DIR}"/*.sh "${SCRIPT_DIR}"/*.sh
else
  echo "  SKIP: shfmt utility not found in PATH"
fi

# Documentation Ingestion & Link Integrity Tests
echo ""
echo "[Documentation Ingestion & Link Integrity]"
if [[ -f "${SCRIPT_DIR}/test_fetch_docs.py" ]]; then
  run_check "fetch_docs unit tests" python3 -m unittest "${SCRIPT_DIR}/test_fetch_docs.py"
fi

run_check "markdown & mirror link integrity" python3 - "${SKILL_ROOT}" <<'PYEOF'
import re
import sys
from pathlib import Path

skill_root = Path(sys.argv[1])
sys.path.insert(0, str(skill_root / "scripts"))
import fetch_docs

targets = [
    skill_root / "SKILL.md",
    skill_root / "README.md",
    skill_root / "examples/README.md",
    skill_root / "docs/README.md",
    skill_root / "docs/INDEX.md",
    *sorted((skill_root / "references").glob("*.md")),
    *sorted((skill_root / "resources").glob("*.md")),
    *sorted(p for p in (skill_root / "docs").rglob("*.md") if p.name not in ("INDEX.md", "README.md")),
]
link_re = re.compile(r"\[([^\]]+)\]\(([^)\s]+)\)")
errors = []
for md in targets:
    raw = md.read_text(encoding="utf-8")
    if not raw.endswith("\n"):
        errors.append(f"{md.name}: missing trailing newline")
    masked, _ = fetch_docs.mask_code_blocks(raw)
    if "link:gcloud" in masked:
        errors.append(f"{md.name}: leaked link:gcloud macro")
    for m in link_re.finditer(masked):
        url = m.group(2).strip()
        if url.startswith(("http://", "https://", "mailto:", "#")):
            continue
        rel = url.split("#", 1)[0]
        if rel and not (md.parent / rel).resolve().exists():
            errors.append(f"{md.name} -> {url}")
if errors:
    sys.stderr.write("\n".join(errors[:20]) + "\n")
    sys.exit(1)
PYEOF

run_check "ssot version & document count parity" python3 - "${SKILL_ROOT}" <<'PYEOF'
import re
import sys
from pathlib import Path

skill_root = Path(sys.argv[1])
index_text = (skill_root / "docs/INDEX.md").read_text(encoding="utf-8")
m = re.search(r"SDK Version:\s*(\S+)\s*\|\s*Total Documents:\s*(\d+)", index_text)
if not m:
    sys.stderr.write("docs/INDEX.md missing SDK Version / Total Documents header\n")
    sys.exit(1)

sdk_version, doc_count = m.group(1), m.group(2)
actual_docs = sum(
    1
    for p in (skill_root / "docs").rglob("*.md")
    if p.name not in ("INDEX.md", "README.md")
)
errors = []
if int(doc_count) != actual_docs:
    errors.append(f"INDEX.md count ({doc_count}) != actual mirrored files ({actual_docs})")

docs_readme = (skill_root / "docs/README.md").read_text(encoding="utf-8")
if f"{doc_count} `gcloud` commands" not in docs_readme or f"Google Cloud SDK {sdk_version}" not in docs_readme:
    errors.append("docs/README.md out of sync with docs/INDEX.md")

skill_md = (skill_root / "SKILL.md").read_text(encoding="utf-8")
if f"across {doc_count} mirrored specifications" not in skill_md or f"cross-link {doc_count} Calliope command specifications" not in skill_md:
    errors.append(f"SKILL.md document count out of sync with INDEX.md ({doc_count})")

readme_md = (skill_root / "README.md").read_text(encoding="utf-8")
if sdk_version not in readme_md:
    errors.append(f"gcloud/README.md missing SDK version {sdk_version}")

repo_readme_path = skill_root.parent / "README.md"
if repo_readme_path.is_file():
    repo_readme = repo_readme_path.read_text(encoding="utf-8")
    if f"(`{sdk_version}`)" not in repo_readme or f"`{doc_count}`-page" not in repo_readme:
        errors.append(f"root README.md out of sync with SDK {sdk_version} / {doc_count} pages")

if errors:
    sys.stderr.write("\n".join(errors) + "\n")
    sys.exit(1)
PYEOF

# Go example verification
echo ""
echo "[Go SDK Client]"
if command -v go >/dev/null 2>&1 && [[ -f "${EXAMPLES_DIR}/go.mod" ]]; then
  run_check "gofmt diff check" bash -c "test -z \"\$(gofmt -d \"${EXAMPLES_DIR}\")\""
  run_check "go vet" go -C "${EXAMPLES_DIR}" vet ./...
  run_check "go test" go -C "${EXAMPLES_DIR}" test ./... -count=1 -short
else
  echo "  SKIP: Go runtime not available or no go.mod in examples/"
fi

# Python example verification
echo ""
echo "[Python SDK Client & Ingestion Pipeline]"
if command -v python3 >/dev/null 2>&1; then
  if command -v ruff >/dev/null 2>&1; then
    run_check "ruff linter check" ruff check "${SKILL_ROOT}"
    run_check "ruff formatting check" ruff format --check "${EXAMPLES_DIR}" "${SCRIPT_DIR}" "${RESOURCES_DIR}"
  fi
  if command -v pyright >/dev/null 2>&1; then
    run_check "pyright static type check" pyright "${EXAMPLES_DIR}" "${SCRIPT_DIR}" "${RESOURCES_DIR}"
  fi
  mapfile -t py_files < <(find "${EXAMPLES_DIR}" "${SCRIPT_DIR}" "${RESOURCES_DIR}" -maxdepth 1 -name "*.py" | sort)
  if ((${#py_files[@]} > 0)); then
    run_check "python3 syntax check" python3 -m py_compile "${py_files[@]}"
    run_check "python3 client unit tests" python3 -m unittest "${EXAMPLES_DIR}/test_client.py"
  fi
else
  echo "  SKIP: Python3 runtime not available"
fi

# Eval runner verification
echo ""
echo "[Automated Evaluation Runner]"
if [[ -f "${RESOURCES_DIR}/eval_runner.py" ]] && [[ -f "${RESOURCES_DIR}/test_eval_runner.py" ]]; then
  run_check "eval runner unit tests" python3 -m unittest "${RESOURCES_DIR}/test_eval_runner.py"
  if [[ -f "${RESOURCES_DIR}/eval_spec.json" ]]; then
    run_check "eval_spec (query_infrastructure.sh)" \
      python3 "${RESOURCES_DIR}/eval_runner.py" --spec "${RESOURCES_DIR}/eval_spec.json" --artifact "${EXAMPLES_DIR}/query_infrastructure.sh"
    run_check "eval_spec (batch_snapshot_disks.sh)" \
      python3 "${RESOURCES_DIR}/eval_runner.py" --spec "${RESOURCES_DIR}/eval_spec.json" --artifact "${EXAMPLES_DIR}/batch_snapshot_disks.sh"
    run_check "eval_spec (provision_service_account.sh)" \
      python3 "${RESOURCES_DIR}/eval_runner.py" --spec "${RESOURCES_DIR}/eval_spec.json" --artifact "${EXAMPLES_DIR}/provision_service_account.sh"
  fi
fi

echo ""
echo "=== Results: ${PASS} passed, ${FAIL} failed ==="

if ((FAIL > 0)); then
  exit 1
fi
