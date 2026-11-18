#!/usr/bin/env bash
# Stylometric Quality Gate Runner
# Automates execution and on-demand atomic compilation of the Go quality gate binary.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILL_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
BIN_DIR="${SKILL_DIR}/bin"
BIN_PATH="${BIN_DIR}/quality_gate"

# Rebuild binary atomically if missing or if any Go source / go.mod is newer than BIN_PATH
if [[ ! -x "${BIN_PATH}" ]] || [[ -n "$(find "${SKILL_DIR}/cmd" "${SKILL_DIR}/pkg" "${SKILL_DIR}/go.mod" \( -name '*.go' -o -name 'go.mod' \) -newer "${BIN_PATH}" -print -quit 2>/dev/null)" ]]; then
	mkdir -p "${BIN_DIR}"
	TMP_BIN="${BIN_PATH}.tmp.$$"
	trap 'rm -f "${TMP_BIN}"' EXIT
	echo "==> Building quality_gate binary..." >&2
	(cd "${SKILL_DIR}" && go build -o "${TMP_BIN}" ./cmd/quality_gate)
	mv -f "${TMP_BIN}" "${BIN_PATH}"
	trap - EXIT
fi

exec "${BIN_PATH}" "$@"
