# IAM Policy and Resource Hierarchy Specification

This specification defines resource hierarchy inheritance, additive IAM policy mutations, `etag` optimistic concurrency control, CEL conditional access bindings, and custom role governance in the Google Cloud CLI (`gcloud`).

```bash
# Grant temporary Compute Viewer rights bounded by a CEL expiration timestamp
gcloud projects add-iam-policy-binding core-infra-prod \
  --member="user:engineer@example.com" \
  --role="roles/compute.viewer" \
  --condition='expression=request.time < timestamp("2026-12-31T00:00:00Z"),title=temporary_access' \
  --quiet
```

---

## 1. Resource Hierarchy and Policy Evaluation Order

Google Cloud organizes assets into a four-layer directed tree where IAM allow and deny policies propagate downward from ancestor containers to leaf resources:

```
┌─────────────────────────────────┐
│ Organization (organizations/*)  │  Root Guardrails & Deny Policies
└───────────────┬─────────────────┘
                ▼
┌─────────────────────────────────┐
│ Folder (folders/*)              │  Business Unit & Environment Isolation
└───────────────┬─────────────────┘
                ▼
┌─────────────────────────────────┐
│ Project (projects/*)            │  Trust, Quota & Billing Container
└───────────────┬─────────────────┘
                ▼
┌─────────────────────────────────┐
│ Resource (Buckets / Instances)  │  Leaf Asset Bindings
└─────────────────────────────────┘
```

Runtime authorization evaluates policies under three invariants:
- **Monotonic Allow Unions:** Effective allow permissions equal the union of bindings granted on the resource and all ancestor nodes; a project policy cannot strip an allow role inherited from a parent folder.
- **Explicit Deny Precedence:** IAM v2 Deny Policies (`gcloud iam policies`) short-circuit evaluation; any matching deny rule overrides allow bindings at every hierarchy level.
- **Principal Access Boundaries (PAB):** Principal Access Boundary policies (`gcloud iam principal-access-boundary-policies`, `gcloud iam access-policies`, and GA `gcloud resource-manager boundaries` / `boundary-configs` in `590.0.0`) intersect identity privileges with eligible target resources (`policy-bindings create --target-resource`), blocking cross-tenant lateral access even when broad allow roles exist.

---

## 2. Additive Bindings vs. `etag`-Guarded Policy Replacement

IAM policies behave as versioned documents protected by optimistic concurrency tokens (`etag`).

### 2.1 Atomic Additive Mutations
For routine role grants and revocations, always execute `add-iam-policy-binding` and `remove-iam-policy-binding`. Calliope performs an internal read-modify-write loop with automatic retry on concurrent `etag` collisions without disturbing unrelated bindings:

```bash
# Bind narrow object-viewer access to a backend service account
gcloud projects add-iam-policy-binding core-infra-prod \
  --member="serviceAccount:app-backend@core-infra-prod.iam.gserviceaccount.com" \
  --role="roles/storage.objectViewer" \
  --quiet

# Revoke a contractor role binding cleanly
gcloud projects remove-iam-policy-binding core-infra-prod \
  --member="user:contractor@example.com" \
  --role="roles/viewer" \
  --condition=None \
  --quiet
```

### 2.2 Optimistic Concurrency Control (`etag`) on Bulk Updates
When bulk-editing audit configs or multi-condition bindings via `set-iam-policy`, export the active policy in JSON format and **preserve the top-level `etag` string**. If another pipeline mutates the project policy before `set-iam-policy` runs, the control plane rejects the stale `etag` with `HTTP 409 ABORTED` rather than silently wiping out concurrent changes:

```bash
# Export full policy document including version=3 and etag concurrency token
gcloud projects get-iam-policy core-infra-prod --format=json --quiet > policy.json

# Submit modified policy; control plane validates etag before committing
gcloud projects set-iam-policy core-infra-prod policy.json --quiet
```

---

## 3. Service Account Isolation and Custom Role Authoring

Assign every microservice or batch pipeline a dedicated service account rather than relying on the over-privileged Compute Engine default service account (`PROJECT_NUMBER-compute@developer.gserviceaccount.com`):

```bash
# Provision a dedicated service identity for an API gateway workload
gcloud iam service-accounts create api-gateway-sa \
  --project=core-infra-prod \
  --display-name="API Gateway Service Account" \
  --description="Authorizes API Gateway backend RPC calls" \
  --quiet

# Audit active and disabled service accounts across the project
gcloud iam service-accounts list \
  --project=core-infra-prod \
  --format="table(email, displayName, disabled)" \
  --quiet
```

When predefined IAM roles bundle unneeded mutating permissions, define a custom role scoped strictly to required RPC methods:

```bash
gcloud iam roles create customInstanceMonitor \
  --project=core-infra-prod \
  --title="Custom Instance Monitor" \
  --description="Read-only inspection of VM instances and persistent disks" \
  --permissions="compute.instances.get,compute.instances.list,compute.disks.get" \
  --stage=GA \
  --quiet
```
