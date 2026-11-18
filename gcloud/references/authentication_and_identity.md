# Google Cloud CLI Identity and Credential Specification

This specification defines authentication flows, Workload Identity Federation, short-lived service account impersonation, Application Default Credentials (ADC), and profile isolation in the Google Cloud CLI (`gcloud`).

```bash
# Inspect active authenticated principal and configured project
gcloud auth list --filter="status=ACTIVE" --format="value(account)" --quiet
gcloud config get project --quiet
```

---

## 1. Identity Classes and Token Acquisition Flows

The CLI supports four primary authentication mechanisms across developer workstations, external CI/CD providers, and cloud compute hosts:

- **OAuth2 User Loopback:** Interactive developers run `gcloud auth login`, which binds an ephemeral loopback listener on `localhost` (or uses `--no-launch-browser` on remote hosts) to exchange authorization codes for refresh tokens persisted in `~/.config/gcloud/credentials.db`.
- **Workload Identity Federation (WIF):** External CI pipelines (GitHub Actions, GitLab CI, AWS, or Kubernetes clusters) exchange external OIDC or AWS STS tokens with the Google Security Token Service (`sts.googleapis.com`) for federated access tokens without storing any service account private keys.
- **Service Account Token Exchange:** Human operators and federated workloads pass `--impersonate-service-account` to call the IAM Credentials API (`iamcredentials.googleapis.com`), minting 3600-second OAuth2 bearer tokens.
- **Compute Metadata Server:** GCE instances, GKE Pods with Workload Identity, and Cloud Run revisions fetch short-lived tokens directly from the link-local metadata endpoint (`http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token`).

```
┌──────────────────────┐   OIDC / OAuth2     ┌───────────────────────────┐
│ Caller Principal     ├────────────────────►│ STS / IAM Credentials API │
│ (User or CI Runner)  │◄────────────────────┤ Mints 3600s Bearer Token  │
└──────────────────────┘   Ephemeral Token   └─────────────┬─────────────┘
                                                           │
                                                           ▼ Authorized RPC
                                                   Compute / Storage / SQL
```

Static JSON keys (`gcloud iam service-accounts keys create` and `activate-service-account --key-file`) persist non-rotating cryptographic material on disk and are prohibited in production workflows. On `gcloud auth` commands (`login`, `activate-service-account`, `print-access-token`, and `print-identity-token`), an explicit positional `ACCOUNT_NAME` takes precedence over `--account` (`594.0.0`). Enterprise Certificate-Based Access (`gcloud auth enterprise-certificate-config create`) routes exclusively through `ecp_http_proxy` following removal of the legacy `--tls-offload` flag (`585.0.0`).

---

## 2. Workload and Workforce Identity Federation

Workload Identity Pools trust external OIDC or X.509 issuers and map token claims (`sub`, `repository`, `ref`) to Google Cloud principals via CEL attribute conditions. Providers behind custom OIDC metadata paths bind `--discovery-uri` (`591.0.0`), while multi-hop service meshes authorize actor token delegation via `--actor-providers` and certificate-bound mTLS credentials (`--credential-cert-path`, `593.0.0`):

```bash
# Create a Workload Identity Pool in the global location
gcloud iam workload-identity-pools create github-ci-pool \
  --project=core-infra-prod \
  --location=global \
  --display-name="GitHub Actions CI Pool" \
  --quiet

# Register an OIDC provider restricting token exchange to a single repository org
gcloud iam workload-identity-pools providers create-oidc github-oidc \
  --project=core-infra-prod \
  --location=global \
  --workload-identity-pool=github-ci-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="attribute.repository.startsWith('acme-corp/')" \
  --quiet

# Generate a non-secret external credential configuration file for gcloud and ADC
gcloud iam workload-identity-pools create-cred-config \
  projects/123456789012/locations/global/workloadIdentityPools/github-ci-pool/providers/github-oidc \
  --service-account=ci-deployer@core-infra-prod.iam.gserviceaccount.com \
  --credential-source-file=/var/run/secrets/oidc/token \
  --output-file=wif-cred-config.json \
  --quiet
```

The generated `wif-cred-config.json` contains zero private keys; passing `gcloud auth login --cred-file=wif-cred-config.json --quiet` authenticates both `gcloud` and client SDKs via automatic token exchange. For human operators federated from corporate IdPs, `gcloud iam workforce-pools` manages SCIM group synchronization (`--scim-usage=enabled-for-users-groups`, `--attribute-sync-interval`) and immediate session termination (`gcloud iam workforce-pools subjects revoke-sessions`).

---

## 3. Inline Service Account Impersonation

Developers elevate privileges temporarily by impersonating narrowly scoped service accounts rather than holding standing project-editor rights:

```bash
# Grant token creator rights to an engineer on the target service account
gcloud iam service-accounts add-iam-policy-binding \
  infra-operator@core-infra-prod.iam.gserviceaccount.com \
  --project=core-infra-prod \
  --member="user:alice@example.com" \
  --role="roles/iam.serviceAccountTokenCreator" \
  --quiet

# Dispatch a Compute Engine query using inline service account impersonation
gcloud compute instances list \
  --project=core-infra-prod \
  --impersonate-service-account=infra-operator@core-infra-prod.iam.gserviceaccount.com \
  --format="json" \
  --quiet
```

---

## 4. Application Default Credentials (ADC) vs. CLI Store

The `gcloud` CLI maintains separate credential stores for CLI invocations and language SDKs (`google-cloud-*`):

| Credential Store | Provisioning Command | Local Storage Path | Consuming Runtime |
| :--- | :--- | :--- | :--- |
| **CLI Credential DB** | `gcloud auth login` | `~/.config/gcloud/credentials.db` | `gcloud` CLI subprocesses |
| **SDK Application Default** | `gcloud auth application-default login` | `~/.config/gcloud/application_default_credentials.json` | Go, Python, Java, and Node SDKs |
| **Impersonated ADC** | `gcloud auth application-default login --impersonate-service-account=SA` | `~/.config/gcloud/application_default_credentials.json` | Local SDK testing under SA privileges |

```bash
# Configure local ADC using keyless service account impersonation and explicit quota project
gcloud auth application-default login \
  --impersonate-service-account=app-dev@core-infra-prod.iam.gserviceaccount.com

gcloud auth application-default set-quota-project core-infra-prod --quiet
```

---

## 5. Named Configuration Profiles and OIDC Diagnostics

Engineers isolate workstation defaults across environments using named configurations while still passing `--project` explicitly on scripted API outcalls:

```bash
gcloud config configurations create staging-profile --quiet
gcloud config set project staging-billing-data --quiet
gcloud config set compute/region us-central1 --quiet
gcloud config configurations activate production-profile --quiet
```

To invoke authenticated Cloud Run or IAP endpoints directly over HTTP, mint an OIDC identity token bound to the target audience URL:

```bash
ID_TOKEN=$(gcloud auth print-identity-token \
  --impersonate-service-account=caller-sa@core-infra-prod.iam.gserviceaccount.com \
  --audiences="https://payments-api-uc.a.run.app" \
  --quiet)
```
