# Observability, Asynchronous Operations, and Scripting Discipline

This specification defines server-side Cloud Logging queries, centralized audit sinks, bounded long-running operation (LRO) error verification, and idempotent Bash automation in the Google Cloud CLI (`gcloud`).

```bash
# Query recent error logs from Cloud Run revisions using server-side positional filtering
gcloud logging read 'resource.type="cloud_run_revision" AND severity>=ERROR' \
  --project=core-infra-prod \
  --freshness=1h \
  --limit=25 \
  --format="table(timestamp.date('%Y-%m-%d %H:%M:%S'), severity, textPayload)" \
  --quiet
```

---

## 1. Cloud Logging Queries and Centralized Audit Sinks

### 1.1 Server-Side Positional `LOG_FILTER` Discipline
The command `gcloud logging read` evaluates its **positional** `LOG_FILTER` expression inside the Cloud Logging indexing engine, whereas the global `--filter` flag scans downloaded entries client-side. Bound time ranges with `--freshness` (default `1d`) or explicit RFC 3339 `timestamp>=` predicates to avoid scanning multi-terabyte `_Default` buckets, and persist reusable incident predicates via `gcloud logging saved-queries` (`566.0.0`):

```bash
# Filter structured JSON payload attributes directly inside the logging backend
gcloud logging read 'severity>=ERROR AND jsonPayload.status_code=500' \
  --project=core-infra-prod \
  --freshness=6h \
  --limit=50 \
  --format="json" \
  --quiet
```

### 1.2 Provisioning Log Sinks and Authorizing `writerIdentity`
Creating a log sink (`logging sinks create`) allocates a unique Google-managed service account (`writerIdentity`). The sink drops exported records silently until that `writerIdentity` receives publish/write permissions on the destination Pub/Sub topic, Cloud Storage bucket, or BigQuery dataset:

```bash
gcloud logging sinks create security-audit-sink \
  pubsub.googleapis.com/projects/core-infra-prod/topics/security-events \
  --project=core-infra-prod \
  --log-filter='logName:"cloudaudit.googleapis.com%2Factivity"' \
  --quiet

SINK_WRITER=$(gcloud logging sinks describe security-audit-sink \
  --project=core-infra-prod \
  --format="value(writerIdentity)" \
  --quiet)

gcloud pubsub topics add-iam-policy-binding security-events \
  --project=core-infra-prod \
  --member="${SINK_WRITER}" \
  --role="roles/pubsub.publisher" \
  --quiet
```

---

## 2. Bounded Asynchronous Operation Polling and Error Checking

Synchronous `gcloud` mutations cap poll retry intervals at 20 seconds (`559.0.0`) and print structured LRO error reasons and troubleshooting URLs on failure (`594.0.0`). Commands invoked with `--async` (such as `gcloud compute disks snapshot`, `gcloud compute instances create`, and `gcloud run jobs execute`; note that `gcloud compute instances delete` does **not** accept `--async`) return immediately with an operation resource.

In Compute Engine, **both succeeded and failed asynchronous operations terminate in `status=DONE`**, recording quota or state failures inside `error.errors[]`. Polling loops must enforce a maximum attempt budget and assert that `error.errors` is empty before continuing:

```bash
OP_NAME=$(gcloud compute disks snapshot data-disk-prod \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --snapshot-names=data-disk-prod-snap-01 \
  --storage-location=us-central1 \
  --async \
  --format="value(name)" \
  --quiet)

MAX_POLLS=60
for ((ATTEMPT = 1; ATTEMPT <= MAX_POLLS; ATTEMPT++)); do
  IFS=$'\t' read -r STATUS OP_ERR < <(
    gcloud compute operations describe "${OP_NAME}" \
      --project=core-infra-prod \
      --zone=us-central1-a \
      --format="value(status,error.errors)" \
      --quiet
  )
  if [[ "${STATUS}" == "DONE" ]]; then
    if [[ -n "${OP_ERR:-}" ]]; then
      echo "Operation ${OP_NAME} failed: ${OP_ERR}" >&2
      exit 1
    fi
    break
  fi
  if ((ATTEMPT == MAX_POLLS)); then
    echo "Operation ${OP_NAME} timed out in state ${STATUS}" >&2
    exit 1
  fi
  sleep 5
done
```

---

## 3. Idempotent Shell Scripting Standards

Deployment scripts must tolerate partial retries across CI pipeline restarts without failing on already-created assets.

### 3.1 Project-Scoped Existence Probes
Always pass `--project` and `--quiet` even on silent `describe` probes so ambient profile changes cannot cause false-negative existence checks:

```bash
#!/usr/bin/env bash
set -euo pipefail

export CLOUDSDK_CORE_DISABLE_PROMPTS=1

PROJECT_ID="core-infra-prod"
BUCKET_URL="gs://app-artifacts-prod-2026"

if ! gcloud storage buckets describe "${BUCKET_URL}" \
  --project="${PROJECT_ID}" \
  --quiet >/dev/null 2>&1; then
  gcloud storage buckets create "${BUCKET_URL}" \
    --project="${PROJECT_ID}" \
    --location=us-central1 \
    --uniform-bucket-level-access \
    --public-access-prevention \
    --quiet
fi
```
