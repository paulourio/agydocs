# Google Cloud CLI Programmatic SDK Integration

This specification defines patterns for invoking the Google Cloud CLI (`gcloud`) programmatically from Go and Python when native Cloud Client Libraries do not cover administrative CLI workflows. It details `execve` argument vector safety, pre-subcommand global flag ordering, deterministic filter quoting, JSON deserialization, and deadline classification.

```go
// Canonical Go execution: global flags precede subcommands, bounded by context timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

cmd := exec.CommandContext(
	ctx,
	"gcloud",
	"--project=core-infra-prod",
	"--quiet",
	"--format=json",
	"compute", "instances", "list",
)
output, err := cmd.Output()
```

---

## 1. Subprocess Isolation and Pre-Subcommand Flag Placement

Programmatic wrappers invoke `gcloud` directly via OS argument vectors (`exec.CommandContext` in Go, `subprocess.run(..., shell=False)` in Python), enforcing four structural invariants:

- **Zero Shell Interpolation:** Never construct CLI strings for `/bin/sh` (`shell=True`). Passing discrete argument slices prevents shell metacharacter injection on user-supplied resource names or filter values.
- **Pre-Subcommand Global Flags:** Place `--project`, `--impersonate-service-account`, `--configuration`, `--quiet`, and `--format` **immediately after `gcloud` and before the subcommand path**. Appending global flags at the end of the slice breaks commands using `--` pass-through arguments (such as `gcloud compute ssh vm-01 -- uname -r`) by forwarding `gcloud` flags to the remote guest process.
- **Mandatory Project Enforcement:** Strip leading release-track prefixes (`alpha`, `beta`, `preview`) and reject API-outcall subcommands locally before spawning a child process whenever `project` is unset (permitting only local groups such as `version`, `info`, `components`, `auth`, `config`, `projects`, and `topic`).
- **Stream Separation and Prompt Disabling:** Inject `CLOUDSDK_CORE_DISABLE_PROMPTS=1` into the child environment, capture `stdout` and `stderr` into separate buffers, and unmarshal `stdout` only on exit status `0`.

```
┌───────────────────────┐   execve(argv)   ┌──────────────────────────┐
│ Application Runtime   ├─────────────────►│ gcloud Binary            │
│ (Go / Python Client)  │◄─────────────────┤ JSON Stream -> stdout    │
└───────────────────────┘   Exit Code 0    │ Diagnostics -> stderr    │
                                           └──────────────────────────┘
```

---

## 2. Standardized JSON Schema Deserialization

Always pass `--format=json` and map payloads into typed records matching `gcloud`'s actual output schema. Note that Compute Engine emits Discovery camelCase keys (`machineType`, `creationTimestamp`), whereas `gcloud storage buckets list --format=json` emits standardized snake_case keys (`default_storage_class`, `creation_time`, `uniform_bucket_level_access`) unless `--raw` is requested:

```go
type StorageBucket struct {
	Name                     string `json:"name"`
	StorageURL               string `json:"storage_url"`
	Location                 string `json:"location"`
	DefaultStorageClass      string `json:"default_storage_class"`
	CreationTime             string `json:"creation_time"`
	UniformBucketLevelAccess bool   `json:"uniform_bucket_level_access"`
}
```

```python
from dataclasses import dataclass


@dataclass(frozen=True)
class StorageBucket:
    name: str
    storage_url: str
    location: str
    default_storage_class: str
    creation_time: str
    uniform_bucket_level_access: bool = False
```

---

## 3. Deterministic Filter Quoting and Timeout Classification

### 3.1 Quoting Multi-Word Filter Literals
In Calliope filter expressions, unquoted whitespace splits a value into implicit `AND` full-record searches (`displayName=Analytics Worker` evaluates as `displayName=Analytics AND Worker`). Filter builders must sort map keys deterministically and quote/escape any literal containing whitespace, quotes, parentheses, colons, or boolean keywords (`AND`, `OR`, `NOT`).

### 3.2 Enforcing Default Deadlines and Distinguishing Cancellation
Wrappers must attach a fallback `DefaultTimeout` whenever callers pass an unbounded `context.Background()`, and distinguish deadline expiration (`context.DeadlineExceeded` / `subprocess.TimeoutExpired`) from explicit caller cancellation (`context.Canceled`):

```python
import subprocess

res = subprocess.run(
    [
        "gcloud",
        "--project=core-infra-prod",
        "--quiet",
        "--format=json",
        "storage",
        "buckets",
        "list",
    ],
    capture_output=True,
    text=True,
    timeout=15.0,
    shell=False,
    check=True,
)
```

Consult [`examples/client.go`](../examples/client.go) and [`examples/client.py`](../examples/client.py) for complete tested implementations.
