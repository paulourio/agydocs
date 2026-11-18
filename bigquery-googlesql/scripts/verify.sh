#!/usr/bin/env bash
# BigQuery Skill Artifact Verification & Regression Harness
# Validates shell scripts, mocked CLI execution, Go/Python SDK clients, SQL formatting,
# and automated dialect/naming invariant evaluation.

set -euo pipefail

export PATH="${PATH}:${HOME}/go/bin:${HOME}/node_modules/.bin"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_ROOT="$(dirname "$SCRIPT_DIR")"
EXAMPLES_DIR="$SKILL_ROOT/examples"
RESOURCES_DIR="$SKILL_ROOT/resources"

PASS=0
FAIL=0

run_check() {
  local label="$1"
  shift
  printf "  %-52s" "$label"
  if "$@" >/dev/null 2>&1; then
    echo "PASS"
    PASS=$((PASS + 1))
  else
    echo "FAIL"
    FAIL=$((FAIL + 1))
  fi
}

test_mocked_dry_run() (
  local tmp_dir
  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' EXIT

  cat >"$tmp_dir/bq" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
# Verify query is piped via stdin rather than passed as positional argument
for arg in "$@"; do
  case "$arg" in
    query | --dry_run | --use_legacy_sql=false | --format=prettyjson | --project_id=*) ;;
    *)
      echo "Flag injection or unexpected positional arg: $arg" >&2
      exit 2
      ;;
  esac
done

sql_stdin="$(cat)"
if [[ -z "$sql_stdin" ]]; then
  echo "Expected non-empty SQL on stdin" >&2
  exit 3
fi

if [[ -n "${MOCK_STDERR_WARNING:-}" ]]; then
  echo "$MOCK_STDERR_WARNING" >&2
fi

cat <<JSON
{
  "statistics": {
    "query": {
      "statementType": "SELECT",
      "totalBytesProcessed": "${MOCK_BYTES_PROCESSED:-0}",
      "totalBytesBilled": "${MOCK_BYTES_BILLED:-0}",
      "referencedTables": [
        {
          "projectId": "corp-prod",
          "datasetId": "telem_traffic_01_lnd",
          "tableId": "event_fact"
        }
      ]
    }
  }
}
JSON
EOF
  chmod +x "$tmp_dir/bq"

  # 1. Leading '--' SQL comment file + 2 binary TiB + stderr warning -> $12.5000 (stderr isolated)
  local out_tib
  out_tib="$(
    PATH="$tmp_dir:$PATH" \
      MOCK_STDERR_WARNING="WARNING: bq CLI notice on stderr" \
      MOCK_BYTES_PROCESSED="2199023255552" \
      MOCK_BYTES_BILLED="2199023255552" \
      bash "$SCRIPT_DIR/dry_run.sh" -f "$EXAMPLES_DIR/scorecard_metrics.sql" -p corp-prod
  )"
  [[ "$out_tib" == *'$12.5000 (@ $6.25 / TiB on-demand)'* ]]
  [[ "$out_tib" == *'corp-prod:telem_traffic_01_lnd.event_fact'* ]]

  # 2. Sub-10 MiB scan (1 MiB = 1048576) -> 10 MiB (10,485,760 bytes) minimum billing floor
  local out_min
  out_min="$(
    PATH="$tmp_dir:$PATH" \
      MOCK_BYTES_PROCESSED="1048576" \
      MOCK_BYTES_BILLED="0" \
      bash "$SCRIPT_DIR/dry_run.sh" -q "-- leading comment
SELECT event_id FROM \`corp-prod.telem_traffic_01_lnd.event_fact\`"
  )"
  [[ "$out_min" == *'Total Bytes Billed    : 10,485,760 bytes'* ]]

  # 3. Missing flag arguments exit cleanly with error message rather than unbound $2 crash
  if bash "$SCRIPT_DIR/dry_run.sh" -q >/dev/null 2>&1; then
    return 1
  fi
  if bash "$SCRIPT_DIR/extract_schema.sh" -o >/dev/null 2>&1; then
    return 1
  fi
)

check_markdown_integrity() {
  python3 - "$SKILL_ROOT" <<'PY'
import concurrent.futures
import re
import subprocess
import sys
import textwrap
from pathlib import Path

root = Path(sys.argv[1])
sys.path.insert(0, str(root / "resources"))
sys.path.insert(0, str(root / "scripts"))
from eval_runner import EvaluationSpec, evaluate_artifact
from fetch_docs import mask_code_blocks

base_spec = EvaluationSpec.from_file(root / "resources" / "eval_spec.json")
md_spec = EvaluationSpec(
    tool_name=base_spec.tool_name,
    prohibited_tokens=base_spec.prohibited_tokens,
    required_tokens=[],
    naming_conventions=base_spec.naming_conventions,
    max_line_length=140,
    indent_step=0,
)
bqfmt_cfg = str(root / "examples" / "dot_bqfmt.toml")

md_files = [
    root / "SKILL.md",
    root / "README.md",
    *sorted((root / "references").glob("*.md")),
    *sorted((root / "resources").glob("*.md")),
]
link_files = [
    *md_files,
    root / "docs" / "README.md",
    root / "docs" / "INDEX.md",
]

md_link_re = re.compile(
    r"(?<!\\)\[(?:[^\[\]\\]|\\.|\[[^\[\]]*\])*?(?<!\\)\]\(([^)]+)\)"
)
heading_re = re.compile(r"^(#{1,6})\s+(.+?)\s*$", re.MULTILINE)


def slugify_heading(raw: str) -> set[str]:
    clean = re.sub(r"`([^`]*)`", r"\1", raw)
    clean = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", clean).strip().lower()
    s1 = re.sub(r"\s+", "-", re.sub(r"[^\w\s-]", "", clean))
    s2 = re.sub(r"-+", "-", re.sub(r"[^\w-]", "-", clean)).strip("-")
    explicit = set(re.findall(r"\{:\s*#([a-zA-Z0-9_-]+)\s*\}", raw))
    return {s1, s2} | explicit


anchors_cache: dict[Path, set[str]] = {}


def get_anchors(path: Path) -> set[str]:
    if path not in anchors_cache:
        txt = path.read_text(encoding="utf-8", errors="replace")
        slugs: set[str] = set()
        for m in heading_re.finditer(txt):
            slugs |= slugify_heading(m.group(2))
        for m in re.finditer(r'id=["\']([^"\']+)["\']', txt):
            slugs.add(m.group(1))
        anchors_cache[path] = {s.lower() for s in slugs}
    return anchors_cache[path]


errors: list[str] = []

# 1. Verify relative markdown links and heading anchors (and zero external URLs in authored docs)
for mf in link_files:
    if not mf.exists():
        continue
    masked, _ = mask_code_blocks(mf.read_text(encoding="utf-8", errors="replace"))
    is_authored = mf in md_files
    for m in md_link_re.finditer(masked):
        href = m.group(1).strip().split()[0]
        if href.startswith(("http://", "https://", "mailto:", "javascript:", "file://")):
            if is_authored and href.startswith(("http://", "https://")):
                errors.append(f"{mf.relative_to(root)}: external URL prohibited -> {href}")
            continue
        rel_part, _, frag = href.partition("#")
        target_path = mf.resolve() if not rel_part else (mf.parent / rel_part).resolve()
        if not target_path.exists():
            errors.append(f"{mf.relative_to(root)}: broken link -> {href}")
            continue
        if frag and target_path.suffix == ".md":
            if frag.lower() not in get_anchors(target_path):
                errors.append(f"{mf.relative_to(root)}: missing anchor #{frag} in {target_path.name}")

# 2. Verify eval_spec dialect & naming compliance + bqfmt formatting on markdown SQL/CLI blocks
fence_re = re.compile(r"(^[ \t]*)```(sql|bash)\n(.*?)\n[ \t]*```", re.MULTILINE | re.DOTALL)
sql_jobs: list[tuple[str, str]] = []
for mf in md_files:
    txt = mf.read_text(encoding="utf-8")
    rel = mf.relative_to(root)
    for bm in fence_re.finditer(txt):
        indent = bm.group(1)
        lang = bm.group(2)
        raw_body = bm.group(3)
        dedented = textwrap.dedent(raw_body) if indent else raw_body
        line_no = txt[: bm.start()].count("\n") + 1
        label = f"{rel}:L{line_no}"

        res = evaluate_artifact(dedented, md_spec)
        for v in res.violations:
            if "us.vertex_ai_conn" in v or "us-east4.vertex-connection" in v:
                continue
            errors.append(f"{label}: {v}")

        if lang == "sql":
            low = dedented.lower()
            if (
                dedented.lstrip().startswith("-- bqfmt:")
                or "syntax error:" in low
                or "-- illegal:" in low
            ):
                continue
            sql_jobs.append((label, dedented))


def check_one_bqfmt(item: tuple[str, str]) -> str | None:
    label, dedented = item
    proc = subprocess.run(
        ["bqfmt", "-config", bqfmt_cfg],
        input=dedented + "\n",
        text=True,
        capture_output=True,
        check=False,
    )
    if proc.returncode != 0:
        return f"{label}: bqfmt exited {proc.returncode}: {proc.stderr.strip()}"
    formatted = proc.stdout.rstrip("\n")
    if dedented.count("GROUP BY") != formatted.count("GROUP BY"):
        return f"{label}: bqfmt AST GROUP BY count mismatch"
    if formatted != dedented:
        return f"{label}: SQL block differs from canonical bqfmt output"
    return None


if subprocess.run(["which", "bqfmt"], capture_output=True, check=False).returncode == 0:
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        for err in pool.map(check_one_bqfmt, sql_jobs):
            if err:
                errors.append(err)

if errors:
    for err in errors:
        print(err, file=sys.stderr)
    sys.exit(1)
PY
}

check_gofmt() {
  local diff_out
  diff_out="$(gofmt -d "$EXAMPLES_DIR")"
  [[ -z "$diff_out" ]]
}

check_bqfmt_file() {
  local sql_file="$1"
  if head -n 1 "$sql_file" | grep -q '^-- bqfmt: skip'; then
    return 0
  fi
  local formatted
  formatted="$(bqfmt -config "$EXAMPLES_DIR/dot_bqfmt.toml" "$sql_file")"
  diff -u "$sql_file" - <<<"$formatted"
}

echo "=== BigQuery Skill Verification ==="
echo ""

# --- Shell checks ---
echo "[Shell]"
if command -v bash >/dev/null 2>&1; then
  for sh_file in "$SCRIPT_DIR"/*.sh; do
    run_check "bash -n ($(basename "$sh_file"))" bash -n "$sh_file"
  done
  run_check "dry_run.sh mocked CLI & TiB pricing test" test_mocked_dry_run
fi
if command -v shfmt >/dev/null 2>&1; then
  run_check "shfmt -d formatting check" shfmt -d "$SKILL_ROOT"
fi

echo ""

# --- Python checks ---
echo "[Python]"
if command -v python3 >/dev/null 2>&1; then
  run_check "unittest (examples/test_schema_extraction.py)" \
    python3 -m unittest "$EXAMPLES_DIR/test_schema_extraction.py"
  run_check "unittest (scripts/test_fetch_docs.py)" \
    python3 -m unittest "$SCRIPT_DIR/test_fetch_docs.py"
  run_check "unittest (resources/test_eval_runner.py)" \
    python3 -m unittest "$RESOURCES_DIR/test_eval_runner.py"
fi
if command -v ruff >/dev/null 2>&1; then
  run_check "ruff check" ruff check "$SKILL_ROOT"
  run_check "ruff format --check" ruff format --check "$SKILL_ROOT"
fi
if command -v pyright >/dev/null 2>&1; then
  run_check "pyright static type check" pyright "$SKILL_ROOT"
fi

echo ""

# --- Go checks ---
echo "[Go]"
if command -v go >/dev/null 2>&1; then
  run_check "gofmt diff check" check_gofmt
  run_check "go vet" go -C "$EXAMPLES_DIR" vet ./...
  run_check "go build" go -C "$EXAMPLES_DIR" build -o /dev/null ./...
  run_check "go test -race" go -C "$EXAMPLES_DIR" test -race -count=1 ./...
  if command -v golangci-lint >/dev/null 2>&1; then
    run_check "golangci-lint" bash -c "cd \"$EXAMPLES_DIR\" && golangci-lint run ./..."
  fi
fi

echo ""

# --- SQL Formatting & Invariant Evaluation ---
echo "[SQL & Eval Spec]"
if command -v bqfmt >/dev/null 2>&1; then
  for sql_file in "$EXAMPLES_DIR"/*.sql; do
    run_check "bqfmt check ($(basename "$sql_file"))" check_bqfmt_file "$sql_file"
  done
fi
if command -v python3 >/dev/null 2>&1; then
  for sql_file in "$EXAMPLES_DIR"/*.sql; do
    run_check "eval_runner ($(basename "$sql_file"))" \
      python3 "$RESOURCES_DIR/eval_runner.py" --spec "$RESOURCES_DIR/eval_spec.json" --artifact "$sql_file"
  done
  run_check "markdown SQL bqfmt, eval_spec & link integrity" check_markdown_integrity
fi

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="

if [[ "$FAIL" -gt 0 ]]; then
  exit 1
fi
