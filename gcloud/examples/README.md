# Google Cloud CLI Reference SDK Clients and Examples

This directory contains verified reference implementations demonstrating programmatic `gcloud` subprocess wrappers, argument vector isolation, deterministic filter quoting, and idempotent operational shell workflows.

---

## 1. Directory Structure

The reference suite spans Go, Python, and Bash implementations:

```
examples/
├── README.md                     # Setup and verification instructions
├── go.mod                        # Go 1.22 module definition
├── client.go                     # Go programmatic client wrapper
├── client_test.go                # Go client unit tests
├── client.py                     # Python programmatic client wrapper
├── test_client.py                # Python client unit tests
├── provision_service_account.sh  # Idempotent IAM provisioning workflow
├── batch_snapshot_disks.sh       # Async disk snapshotting with bounded LRO error checks
└── query_infrastructure.sh       # Resource queries with standardized projections and flattening
```

Both SDK clients place global `gcloud` flags ahead of subcommand arguments to preserve `--` pass-through payloads, enforce explicit `--project` bindings on API outcalls, quote whitespace-bearing filter literals, and deserialize standardized `gcloud storage` JSON schemas.

---

## 2. Verification Commands

Execute the language-specific verification suites directly or via `bash scripts/verify.sh`:

```bash
# Verify Go client formatting, static analysis, and unit tests
go -C gcloud/examples vet ./...
go -C gcloud/examples test -v -count=1 ./...

# Verify Python client linting, static typing, and unit tests
ruff check gcloud/examples
pyright gcloud/examples
python3 -m unittest gcloud/examples/test_client.py

# Verify shell script syntax and 2-space formatting
bash -n gcloud/examples/*.sh
shfmt -i 2 -ci -d gcloud/examples/*.sh
```

Every test executes offline using deterministic mock runners without requiring live cloud credentials.
