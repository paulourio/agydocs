# Google Cloud CLI Anti-Patterns and Failure Modes Catalog

This catalog documents recurring operational failure modes, credential leaks, silent error masking, and quota bottlenecks encountered when automating the Google Cloud CLI (`gcloud`). Each entry specifies the underlying mechanical failure, root cause, and production remediation.

```bash
# Anti-Pattern: Unfiltered listing piped into shell grep without project or quiet flags
gcloud compute instances list | grep RUNNING

# Production Pattern: Explicit project scope, server-side filtering, and value projection
gcloud compute instances list \
  --project=core-infra-prod \
  --filter="status=RUNNING" \
  --format="value(name)" \
  --quiet
```

---

## 1. Summary of Operational Anti-Patterns

| Anti-Pattern ID | Operational Category | Mechanical Failure Mode | Production Remediation |
| :--- | :--- | :--- | :--- |
| **AP-001** | Pipeline Runners | Interactive prompt blocks stdin indefinitely in headless CI | Append `--quiet` or export `CLOUDSDK_CORE_DISABLE_PROMPTS=1` |
| **AP-002** | Query Performance | Client-side `grep` or GCS `--filter` scans full inventories | Use server-side `--filter`, positional `LOG_FILTER`, or `gs://` prefixes |
| **AP-003** | Access Governance | Blind `set-iam-policy` wipes out concurrent role bindings | Use `add-iam-policy-binding` or preserve JSON `etag` fields |
| **AP-004** | Credential Control | Static JSON service account keys persist unrotated on disk | Use `--impersonate-service-account` or Workload Identity Federation |
| **AP-005** | Toolchain & Schema | Legacy `gsutil` or raw camelCase keys drop bucket fields | Use `gcloud storage` with snake_case keys (`default_storage_class`) |
| **AP-006** | Subprocess Safety | Shell interpolation (`shell=True`) enables command injection | Pass `execve` argument arrays with global flags before subcommands |
| **AP-007** | LRO Verification | Polling `status=DONE` alone masks failed async operations | Bounded poll loops verifying both `status=DONE` and empty `error.errors` |
| **AP-008** | Multi-Tenant Safety | Omitting `--project` mutates resources in ambient profiles | Declare `--project=PROJECT_ID` on every project-scoped API outcall |
| **AP-009** | Container Runtimes | `CLOUDSDK_PYTHON=python3` or removed v1 components abort CI | Leave `CLOUDSDK_PYTHON` unset; replace `cloud_sql_proxy` v1 with v2 |

---

## 2. Detailed Failure Modes and Remediations

### AP-001: Interactive Prompt Freezes in Headless Runners
- **Mechanical Failure:** Commands encountering ambiguous zones, confirmation gates, or missing component installations read from `stdin`. Because non-interactive CI runners attach no operator terminal, the child process blocks until the external build orchestrator aborts the job on timeout.
- **Root Cause:** Default `gcloud` execution assumes an interactive TTY session unless explicitly suppressed.
- **Remediation:** Append `--quiet` (`-q`) to every command invocation or export `CLOUDSDK_CORE_DISABLE_PROMPTS=1` at the top of the automation script.

### AP-002: Client-Side Filtering Exhausting API Read Quotas
- **Mechanical Failure:** Scripts fetch entire resource collections and pipe tabular output into `grep` or `awk`, or pass `--filter` to `gcloud storage objects list` across million-object buckets. Full-inventory pagination saturates network egress and triggers HTTP 429 quota exhaustion.
- **Root Cause:** Confusing client-side post-filtering with server-side index pruning.
- **Remediation:** Pass `--filter="EXPRESSION"` on APIs supporting server-side pushdown (such as Compute Engine), pass positional `LOG_FILTER` strings to `gcloud logging read`, and use `gs://bucket/prefix*` URL wildcards for Cloud Storage prefix filtering.

### AP-003: Destructive IAM Overwrites via Unchecked Policy Replacement
- **Mechanical Failure:** Applying a hand-crafted policy file via `gcloud projects set-iam-policy` replaces the entire project IAM policy document atomically, stripping Google-managed service agent bindings and locking out cluster control planes.
- **Root Cause:** `set-iam-policy` performs full document replacement rather than additive binding merges.
- **Remediation:** Prefer `add-iam-policy-binding` and `remove-iam-policy-binding` for single-role updates. When modifying complex conditional bindings, export the current policy as JSON, preserve its concurrency `etag` field, and submit the modified document so concurrent changes fail safely with HTTP 409 Conflict.

### AP-004: Static Service Account Key Leakage
- **Mechanical Failure:** Provisioning downloadable keys via `gcloud iam service-accounts keys create` or authenticating via `activate-service-account --key-file` writes non-expiring RSA private keys to local filesystems, creating long-lived exfiltration targets in build caches and developer home directories.
- **Root Cause:** Using static cryptographic key files instead of federated OAuth2 token exchange.
- **Remediation:** Authenticate developer sessions via `--impersonate-service-account` (minting 1-hour tokens through the IAM Credentials API) and authenticate external CI runners via Workload Identity Federation (`gcloud iam workload-identity-pools`).

### AP-005: Legacy Storage Tooling and Mismatched Metadata Schemas
- **Mechanical Failure:** Invoking standalone `gsutil` bypasses unified `gcloud` credential stores, while projecting raw GCS REST camelCase names (such as `timeCreated` or `uniformBucketLevelAccess`) on `gcloud storage buckets list` emits blank columns or empty struct fields.
- **Root Cause:** `gcloud storage` standardizes bucket and object metadata into snake_case keys (`creation_time`, `default_storage_class`, `uniform_bucket_level_access`) unless `--raw` is specified.
- **Remediation:** Standardize transfers on `gcloud storage cp` and `rsync`, and bind projections and JSON structs to the standardized snake_case schema.

### AP-006: Subprocess Shell Injection and Pass-Through Flag Collisions
- **Mechanical Failure:** Invoking `subprocess.run(f"gcloud compute instances delete {name}", shell=True)` exposes the host to arbitrary command execution on untrusted identifiers, while appending `--quiet` after `--` on pass-through commands (`gcloud compute ssh vm -- cmd`) forwards `gcloud` flags to the remote guest process.
- **Root Cause:** Routing CLI arguments through `/bin/sh` and appending global flags at the tail of the argument slice.
- **Remediation:** Execute `gcloud` directly via argument vectors (`shell=False`, `exec.CommandContext`) and place global flags (`--project`, `--quiet`, `--format`) immediately after the `gcloud` binary before the subcommand path.

### AP-007: Unchecked Asynchronous Operations and False `DONE` Successes
- **Mechanical Failure:** Dispatching `--async` mutations without polling causes downstream race conditions, while polling `gcloud compute operations describe --format="value(status)"` in an unbounded loop and breaking on `STATUS == "DONE"` silently treats failed operations (such as quota rejections) as successful.
- **Root Cause:** Compute Engine transitions both succeeded and failed asynchronous operations to `status=DONE`, recording failures inside `error.errors[]`.
- **Remediation:** Enforce a bounded poll counter and project `--format="value(status,error.errors)"`, aborting with a non-zero exit code whenever `error.errors` is non-empty.

### AP-008: Ambient Project Drift Across Concurrent Workers
- **Mechanical Failure:** Commands omitting `--project` inherit whichever project is currently written to `~/.config/gcloud/active_config`. Concurrent jobs sharing a build agent overwrite that file and mutate infrastructure in the wrong environment.
- **Root Cause:** Coupling API target scope to mutable workstation profile files.
- **Remediation:** Pass `--project=PROJECT_ID` explicitly on every project-scoped `gcloud` invocation (or isolate ephemeral runner state via per-process `CLOUDSDK_CONFIG` directories).

### AP-009: Container `CLOUDSDK_PYTHON` Overrides and Removed Legacy Components
- **Mechanical Failure:** CI pipelines running `google/cloud-sdk` container images (`:latest`, `:slim`, `:debian_component_based`, `:alpine`) fail on every `gcloud`, `bq`, or `gsutil` call when `CLOUDSDK_PYTHON=python3` is exported, or fail during setup when installing removed components (`cloud_sql_proxy`, `gcloud-man-pages`, `kustomize`, `kpt`, `cloud-build-local`).
- **Root Cause:** Official Cloud SDK container images removed system `python3` in SDK `589.0.0`/`592.0.0` in favor of bundled Python `3.14`, and SDK `582.0.0`–`590.0.0` retired legacy v1 proxy and external OSS components.
- **Remediation:** Leave `CLOUDSDK_PYTHON` unset so `gcloud` binds its bundled interpreter, invoke `gcloud sql connect` (Cloud SQL Auth Proxy v2) instead of `cloud_sql_proxy`, and query `--help` instead of `gcloud-man-pages`.
