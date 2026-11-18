---
name: gcloud
description: >-
  Expert reference and operational tooling for the Google Cloud CLI (gcloud).
  Use this skill when authoring, reviewing, executing, or debugging gcloud commands,
  infrastructure deployment scripts, Workload Identity Federation, service account
  impersonation, resource filtering, and programmatic SDK integrations across Google Cloud Platform.
---

# Google Cloud CLI (gcloud) Engineering Skill

The Google Cloud CLI (`gcloud`) provides a unified command-line interface to manage resources hosted across Google Cloud Platform. The client serializes parameters into structured REST or gRPC requests directed to regional and global API control planes (`*.googleapis.com`).

```bash
# Baseline production invocation: explicit project, server-side filtering, and table projection
gcloud compute instances list \
  --project=core-infra-prod \
  --filter="status=RUNNING AND zone:us-central1-*" \
  --format="table(name, zone.basename(), machineType.basename(), networkInterfaces[0].networkIP)" \
  --quiet
```

---

## Core Engineering Invariants

Production shell scripts, pipelines, and autonomous agents must enforce seven non-negotiable engineering invariants:

- **Mandatory Project Parameter:** Set `--project=PROJECT_ID` on every command initiating project-scoped API outcalls. Never rely on ambient configuration defaults for API queries or resource mutations. Omitting the project flag risks cross-environment execution on shared build hosts.
- **Server-Side Filter Discipline:** Prune supported API listings (such as Compute Engine and IAM) via `--filter="EXPRESSION"`, pass positional `LOG_FILTER` expressions to `gcloud logging read`, and use `gs://bucket/prefix*` URLs for Cloud Storage prefix pruning. Never pipe unfiltered terminal output into `grep` or `awk`.
- **Deterministic Headless Execution:** Suppress interactive terminal prompts. Append `--quiet` (`-q`) or set the shell variable `export CLOUDSDK_CORE_DISABLE_PROMPTS=1`.
- **Keyless Identity Assumption:** Authenticate workloads via service account token exchange (`--impersonate-service-account`) or Workload Identity Federation (`gcloud iam workload-identity-pools`). Never download or commit static JSON private key files to disk.
- **Structured Machine Output Projections:** Extract operational parameters using `--format="value(...)"` or `--format="json"`. Prohibit fragile regex parsing of unstructured terminal tables.
- **Toolchain Hygiene and Complete Omission:** Standardize object storage transfers on `gcloud storage`. Omit deprecated utilities such as standalone `gsutil` or obsolete `gcloud docker` commands.
- **Idempotent Resource Mutation and LRO Error Verification:** Probe resource existence before creating new assets, and inspect both `status=DONE` and `error.errors` when polling asynchronous long-running operations (`--async`).

---

## Unified Technical Architecture and Routing Matrix

The skill enforces a two-tier knowledge architecture. Consult `references/` for synthesized architectural standards and operational invariants; consult [docs/INDEX.md](docs/INDEX.md) and `docs/` for exhaustive command parameter matrices across 784 mirrored specifications.

| Operational Domain | Primary Synthesized RFC | Exhaustive Upstream Dictionary | Core Subsystems and Mechanics |
| :--- | :--- | :--- | :--- |
| **CLI Architecture & Conventions** | [CLI Conventions](references/cli_architecture_and_conventions.md) | [Topic Catalog](docs/topic/) | Command grammar, `preview` track, `--flags-file`, container Python, exit codes |
| **Identity & Authentication** | [Identity Specification](references/authentication_and_identity.md) | [Auth Docs](docs/auth/), [Config Docs](docs/config/) | OAuth2 loopback, WIF mTLS & actor delegation, Workforce Pools, ADC |
| **Filtering & Formatting** | [Filtering & Projections](references/filtering_formatting_and_projections.md) | [Filters Topic](docs/topic/topic-filters.md), [Formats](docs/topic/topic-formats.md) | Server vs. client evaluation, RE2 regexes, transforms, `--flatten` |
| **Compute & Containers** | [Compute & Containers](references/compute_and_containers.md) | [Compute Docs](docs/compute/), [Container Docs](docs/container/), [Run Docs](docs/run/) | GCE lifecycle, GKE scale-to-zero, Cloud Run regional endpoints & worker pools |
| **Storage & Databases** | [Storage & Databases](references/storage_and_databases.md) | [Storage Docs](docs/storage/), [SQL Docs](docs/sql/), [Spanner Docs](docs/spanner/) | `gcloud storage` (`--do-not-decompress`), SQL Proxy v2 & blue-green, Spanner DDL |
| **IAM & Resource Hierarchy** | [IAM & Hierarchy](references/iam_and_resource_hierarchy.md) | [IAM Docs](docs/iam/), [Projects Docs](docs/projects/) | Additive bindings, `etag` concurrency, CEL conditions, Principal Access Boundaries |
| **Networking & Security** | [Networking & Security](references/networking_and_security.md) | [Compute Docs](docs/compute/), [Secrets Docs](docs/secrets/), [KMS Docs](docs/kms/), [Artifacts Docs](docs/artifacts/), [Services Docs](docs/services/) | VPC firewall policies, IAP ingress, Secret rotation, KMS PQC, restricted API keys |
| **Observability & Scripting** | [Observability & Automation](references/observability_and_automation.md) | [Logging Docs](docs/logging/), [Pub/Sub Docs](docs/pubsub/) | Log filter grammar, saved queries, audit sinks, bounded LRO error polling |
| **Client SDK Integration** | [Client SDKs Guide](references/client_sdks.md) | [CLI Trees Topic](docs/topic/topic-cli-trees.md) | Go and Python `execve` wrappers, track stripping, pre-subcommand flags |

---

## Production Quick Reference

| Operational Vector | Anti-Pattern | Recommended Production Pattern | Reference Guide |
| :--- | :--- | :--- | :--- |
| **Target Project Scope** | Omitting `--project` on API outcalls | Always passing `--project=PROJECT_ID` explicitly | [Conventions](references/cli_architecture_and_conventions.md) |
| **Compute Resource Querying** | `gcloud compute instances list \| grep RUNNING` | `gcloud compute instances list --project=P --filter="status=RUNNING"` | [Filtering](references/filtering_formatting_and_projections.md) |
| **Automated Runs** | Hanging interactive prompts in headless CI | Appending `--quiet` or `export CLOUDSDK_CORE_DISABLE_PROMPTS=1` | [Conventions](references/cli_architecture_and_conventions.md) |
| **Credential Management** | Downloading static service account JSON keys | `--impersonate-service-account` or Workload Identity Federation | [Identity](references/authentication_and_identity.md) |
| **Object Transfers** | Calling deprecated `gsutil cp` or `gsutil rsync` | Standardizing on `gcloud storage cp` and `gcloud storage rsync` | [Storage](references/storage_and_databases.md) |
| **Bucket Metadata Keys** | Projecting raw camelCase `timeCreated` without `--raw` | Projecting standardized `default_storage_class` and `creation_time` | [Storage](references/storage_and_databases.md) |
| **IAM Governance** | Blindly overwriting policies via `set-iam-policy` | Appending roles via `add-iam-policy-binding` or `etag`-verified JSON | [IAM](references/iam_and_resource_hierarchy.md) |
| **Async LRO Polling** | Treating `status=DONE` as success without error checks | Checking both `status=DONE` and empty `error.errors` with poll bounds | [Observability](references/observability_and_automation.md) |
| **Subprocess Execution** | String interpolation: `subprocess.run(f"...", shell=True)` | Argument vectors with global flags preceding subcommands (`shell=False`) | [Client SDKs](references/client_sdks.md) |

---

## Executable Tooling and Test Suites

- **Setup Guide:** Consult [Setup and Deployment Guide](README.md) for toolchain prerequisites and rule elevation blocks.
- **Documentation Ingestion:** Execute `bash scripts/fetch_docs.sh` to extract and cross-link 784 Calliope command specifications into [docs/INDEX.md](docs/INDEX.md).
- **Verification Runner:** Run `bash scripts/verify.sh` to execute all 21 shell, Go, Python (`ruff`, `pyright`, `unittest`), link-integrity, SSOT parity, and adversarial evaluation checks.
- **Reference Clients:** Inspect verified Go and Python programmatic wrappers and shell workflows in [examples/README.md](examples/README.md).
- **Anti-Patterns Catalog:** Consult [anti_patterns_catalog.md](resources/anti_patterns_catalog.md) for concrete failure modes and remediations.
- **Engineering Cheat Sheet:** Consult [cheat_sheet.md](resources/cheat_sheet.md) for high-frequency operational syntax.

---

## Scope Boundaries

This skill governs Google Cloud CLI (`gcloud`) command authoring, control-plane automation, keyless identity workflows, server-side and client-side resource projections, and programmatic `gcloud` subprocess wrappers in Go and Python. The following adjacent domains fall outside the scope of this skill:

- Analytical SQL authoring, `bq` CLI query optimization, and BigQuery ML modeling (governed by the `bigquery-googlesql` skill).
- Declarative multi-cloud state reconciliation engines such as Terraform HCL, OpenTofu, or Pulumi.
- Interactive Google Cloud Console browser workflows and Looker Studio dashboard authoring.
