#!/usr/bin/env bash
# batch_snapshot_disks.sh: Server-side filtered disk querying and async snapshotting with bounded LRO error checking.
set -euo pipefail

export CLOUDSDK_CORE_DISABLE_PROMPTS=1

PROJECT_ID="${1:-core-infra-prod}"
TARGET_ZONE="${2:-us-central1-a}"
RETENTION_TAG="${3:-daily}"
TIMESTAMP="$(date +%Y%m%d%H%M%S)"
MAX_POLL_ATTEMPTS=60

echo "==> Querying persistent disks in zone ${TARGET_ZONE} matching tag ${RETENTION_TAG}..."
DISKS=$(gcloud compute disks list \
  --project="${PROJECT_ID}" \
  --filter="zone:${TARGET_ZONE} AND labels.backup:${RETENTION_TAG}" \
  --format="value(name)" \
  --quiet)

if [[ -z "${DISKS}" ]]; then
  echo "No disks found matching criteria. Exiting."
  exit 0
fi

OPERATIONS=()

while IFS= read -r DISK; do
  [[ -z "${DISK}" ]] && continue
  # Enforce GCE 63-char RFC 1035 limit (42-char prefix + 6-char '-snap-' + 14-char timestamp <= 62 chars)
  DISK_PREFIX="${DISK:0:42}"
  DISK_PREFIX="${DISK_PREFIX%-}"
  SNAP_NAME="${DISK_PREFIX}-snap-${TIMESTAMP}"

  echo "==> Initiating asynchronous snapshot for disk ${DISK} -> ${SNAP_NAME}..."
  OP_NAME=$(gcloud compute disks snapshot "${DISK}" \
    --project="${PROJECT_ID}" \
    --zone="${TARGET_ZONE}" \
    --snapshot-names="${SNAP_NAME}" \
    --storage-location="us-central1" \
    --labels="source-disk=${DISK},backup-tag=${RETENTION_TAG}" \
    --async \
    --format="value(name)" \
    --quiet)

  echo "    Dispatched operation: ${OP_NAME}"
  OPERATIONS+=("${OP_NAME}")
done <<<"${DISKS}"

echo "==> Polling ${#OPERATIONS[@]} snapshot operations until completion..."
for OP in "${OPERATIONS[@]}"; do
  ATTEMPT=0
  while true; do
    ATTEMPT=$((ATTEMPT + 1))
    IFS=$'\t' read -r STATUS OP_ERROR < <(
      gcloud compute operations describe "${OP}" \
        --project="${PROJECT_ID}" \
        --zone="${TARGET_ZONE}" \
        --format="value(status,error.errors)" \
        --quiet
    )

    if [[ "${STATUS}" == "DONE" ]]; then
      if [[ -n "${OP_ERROR:-}" ]]; then
        echo "Error: Operation ${OP} failed: ${OP_ERROR}" >&2
        exit 1
      fi
      echo "Operation ${OP} completed cleanly."
      break
    fi

    if ((ATTEMPT >= MAX_POLL_ATTEMPTS)); then
      echo "Error: Operation ${OP} timed out in state ${STATUS} after ${MAX_POLL_ATTEMPTS} polls." >&2
      exit 1
    fi

    echo "    Operation ${OP} is ${STATUS} (poll ${ATTEMPT}/${MAX_POLL_ATTEMPTS}). Waiting 5 seconds..."
    sleep 5
  done
done

echo "All snapshot operations finished cleanly."
