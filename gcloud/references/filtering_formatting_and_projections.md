# Resource Filtering, Formatting, and Projections Specification

This specification defines boolean filter compilation, server-side vs. client-side predicate evaluation, output formatters, transform functions, and array flattening in the Google Cloud CLI (`gcloud`).

```bash
# Query running instances in us-central1, projecting internal and external IPs
gcloud compute instances list \
  --project=core-infra-prod \
  --filter="status=RUNNING AND zone:us-central1-*" \
  --format="table(name, zone.basename(), networkInterfaces[0].networkIP:label=INTERNAL_IP, networkInterfaces[0].accessConfigs[0].natIP:label=EXTERNAL_IP)" \
  --quiet
```

---

## 1. Server-Side vs. Client-Side Evaluation Architecture

Calliope compiles `--filter` expressions into an abstract syntax tree (`resource_filter`), but execution placement depends strictly on the target service surface:

- **Server-Side Pushdown (`--filter`):** Discovery APIs with native filter parameters (such as Compute Engine, IAM, and Cloud Asset Inventory) translate supported `--filter` predicates into backend API query strings, pruning non-matching rows before network transmission.
- **Cloud Storage Prefix Wildcards (`gs://`):** `gcloud storage buckets list` and `gcloud storage objects list` evaluate `--filter` **100% client-side** after retrieving metadata records. To prune large buckets server-side, pass a prefix wildcard URL directly as a positional argument (`gcloud storage objects list gs://my-bucket/logs/2026-*`).
- **Cloud Logging Positional `LOG_FILTER`:** `gcloud logging read` pushes only its **positional** `LOG_FILTER` argument to the Cloud Logging indexing engine; passing the global `--filter` flag filters downloaded log entries client-side in memory.
- **Client-Side Projection (`--format` & `--flatten`):** All `--flatten` array expansions and `--format` projections execute locally inside `resource_projector` after API deserialization.

```
┌───────────────────────────┐   Supported API Pushdown     ┌───────────────────────────┐
│ Calliope Client Host      ├─────────────────────────────►│ Cloud API Control Plane   │
│ Evaluates --flatten,      │◄─────────────────────────────┤ Prunes via --filter,      │
│ residual --filter, format │      JSON Resource Stream    │ LOG_FILTER, or gs:// URL  │
└───────────────────────────┘                              └───────────────────────────┘
```

---

## 2. Filter Expression Grammar and Quoting Rules

Filter expressions combine `key operator value` terms using uppercase logical operators (`AND`, `OR`, `NOT`). Expressions mixing `AND` and `OR` require explicit parentheses to disambiguate precedence.

| Operator | Syntax Example | Evaluation Semantics |
| :--- | :--- | :--- |
| **Exact Equality** | `status=RUNNING` | Matches resource attributes equal to the target scalar. |
| **Inequality** | `status!=TERMINATED` | Excludes records matching the target value. |
| **Word / Prefix Match** | `zone:us-central1-*` | Anchored case-insensitive word or trailing-wildcard prefix match; `key:*` tests key presence. |
| **Regular Expression** | `name ~ "^prod-(app\|api)-[0-9]+$"` | Evaluates Python `re` locally and **RE2** on server APIs (avoid PCRE lookarounds/backreferences). |
| **Numeric & ISO Duration** | `creationTimestamp > -P7D AND sizeGb >= 100` | Compares numeric fields and ISO 8601 relative durations (`-P7D` = 7 days ago). |

### Quoting Multi-Word Literals
Unquoted filter values terminate at whitespace, and adjacent bare words evaluate as **implicit `AND` full-record searches**. Always wrap values containing spaces, parentheses, colons, or boolean keywords inside quotes:

```bash
# Quote multi-word string literals inside single-quoted shell arguments
gcloud iam service-accounts list \
  --project=core-infra-prod \
  --filter='displayName="Analytics Background Worker" AND disabled=false' \
  --format="value(email)" \
  --quiet

# Combine parenthesized disjunctions with tag array matching
gcloud compute instances list \
  --project=core-infra-prod \
  --filter="(status=RUNNING OR status=PROVISIONING) AND tags.items:frontend" \
  --format="json" \
  --quiet
```

---

## 3. Output Formatters and Projection Attributes

The `--format` flag selects the output serializer and optional column projection list:

- **`json` / `yaml`:** Structured serialization for programmatic SDKs and configuration diffs; supports key subsets such as `json(name, status)`.
- **`value(key1, key2)`:** Tab-delimited raw scalar output without headers; use `value[delimiter=','](...)` when fields may be empty or consumed by `IFS` loops.
- **`csv(key1, key2)`:** RFC 4180 comma-separated output with header row.
- **`get(key)`:** Extracts raw scalar payloads (such as base64 bytes) without formatting transforms.
- **`table(...)`:** Aligned human-readable columns supporting `:label=NAME`, `:sort=N` (negative reverses sort), and `:align=left|center|right`.

```bash
gcloud compute instances list \
  --project=core-infra-prod \
  --format="table(name:sort=1, zone.basename():label=ZONE, status.color(green=RUNNING, red=TERMINATED):label=STATUS)" \
  --quiet
```

---

## 4. Built-In Transform Functions

Transform functions reshape projected attributes inline during formatting:

| Transform Function | Example Invocation | Output Transformation |
| :--- | :--- | :--- |
| **`basename()`** | `zone.basename()` | Extracts the trailing segment of a slash-delimited resource URI. |
| **`date()`** | `creationTimestamp.date(format='%Y-%m-%d')` | Formats RFC 3339 timestamps using `strftime` directives. |
| **`color()`** | `status.color(green=RUNNING, red=TERMINATED)` | Wraps matching strings in ANSI terminal color sequences. |
| **`yesno()`** | `canIpForward.yesno(yes='TRUE', no='FALSE')` | Maps truthy and falsy values to explicit output labels. |
| **`segment(N)`** | `selfLink.segment(6)` | Splits a URI on `/` and returns the zero-indexed path token. |
| **`list()`** | `tags.items.list(separator=';')` | Joins repeated scalar elements with a custom delimiter. |

---

## 5. Array Flattening (`--flatten`)

Nested repeated structures (such as IAM `bindings[].members` or multi-NIC `networkInterfaces[]`) serialize as embedded arrays by default. Supplying `--flatten` unnests each array element into an independent projection record prior to filtering and table rendering:

```bash
# Unnest IAM bindings so each (role, member) pair renders as a distinct sorted row
gcloud projects get-iam-policy core-infra-prod \
  --flatten="bindings[].members" \
  --filter="bindings.role=roles/Owner OR bindings.role=roles/Editor" \
  --format="table(bindings.role:sort=1, bindings.members)" \
  --quiet
```
