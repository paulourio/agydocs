# VPC Networking, Artifact Registry, Secret Manager, and KMS Specification

This specification defines custom-mode VPC topologies, IAP ingress firewall rules, Cloud NAT egress, Secret Manager payload handling, Cloud KMS CMEK key rings, and Artifact Registry repositories in the Google Cloud CLI (`gcloud`).

```bash
# Provision a custom-mode VPC with regional dynamic BGP routing
gcloud compute networks create core-vpc \
  --project=core-infra-prod \
  --subnet-mode=custom \
  --bgp-routing-mode=regional \
  --quiet
```

---

## 1. Custom VPC Subnets and Cloud NAT Outbound Routing

Custom-mode VPCs eliminate default global subnets (`10.128.0.0/9`), isolating CIDR allocations explicitly per region. Enabling Private Google Access (`--enable-private-ip-google-access`) permits VMs without public IPs to reach `*.googleapis.com` APIs over Google's internal backbone, while Cloud NAT provides outbound internet egress without inbound exposure:

```bash
gcloud compute networks subnets create core-subnet-central \
  --project=core-infra-prod \
  --network=core-vpc \
  --region=us-central1 \
  --range=10.10.0.0/20 \
  --enable-private-ip-google-access \
  --quiet

gcloud compute routers create core-router \
  --project=core-infra-prod \
  --network=core-vpc \
  --region=us-central1 \
  --quiet

gcloud compute routers nats create core-nat \
  --project=core-infra-prod \
  --router=core-router \
  --region=us-central1 \
  --auto-allocate-nat-external-ips \
  --nat-all-subnet-ip-ranges \
  --quiet
```

---

## 2. Zero-Trust Firewall Policies and IAP TCP Forwarding

Bind ingress rules to service-account identities, secure Resource Manager tags (`--src-network-context`), or network tags rather than `0.0.0.0/0`. Multi-VPC enterprises evaluate ordered rules centrally via `gcloud compute network-firewall-policies` (`associations create --priority`, `associations update`), while single-VPC projects apply `gcloud compute firewall-rules`. To enable SSH or TCP tunneling to private VMs via Identity-Aware Proxy, allow ingress strictly from Google's IAP forwarder block (`35.235.240.0/20`):

```bash
# Allow internal east-west traffic between tagged cluster nodes
gcloud compute firewall-rules create allow-internal-mesh \
  --project=core-infra-prod \
  --network=core-vpc \
  --direction=INGRESS \
  --priority=1000 \
  --action=ALLOW \
  --rules=tcp:8080,tcp:8443,icmp \
  --source-ranges=10.10.0.0/20 \
  --target-tags=cluster-node \
  --quiet

# Allow authenticated IAP TCP tunneling to SSH port 22 on private workers
gcloud compute firewall-rules create allow-iap-ssh \
  --project=core-infra-prod \
  --network=core-vpc \
  --direction=INGRESS \
  --priority=1000 \
  --action=ALLOW \
  --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 \
  --target-tags=worker \
  --quiet
```

---

## 3. Secret Manager Lifecycle, Rotation, and Binary-Safe Retrieval

Secret Manager separates logical secret containers (`secrets create`, supporting typed credentials via `--secret-type` and automated rotation via `enable-managed-rotation` and `rotate-secret` in `578.0.0`) from immutable payload revisions (`secrets versions add`). Stream secret bytes via `printf '%s'` over `stdin` (`--data-file=-`) to avoid trailing newlines and `echo` flag expansion, and write raw binary payloads via `--out-file` to prevent UTF-8 console transcoding corruption:

```bash
gcloud secrets create stripe-api-key \
  --project=core-infra-prod \
  --replication-policy=automatic \
  --labels=environment=prod,tier=backend \
  --quiet

printf '%s' "${STRIPE_SECRET_VALUE}" | gcloud secrets versions add stripe-api-key \
  --project=core-infra-prod \
  --data-file=- \
  --quiet

# Write secret version payload directly to a tmpfs path without stdout UTF-8 re-encoding
gcloud secrets versions access latest \
  --secret=stripe-api-key \
  --project=core-infra-prod \
  --out-file=/dev/shm/stripe-api-key \
  --quiet

# Grant secret-level accessor rights (never project-wide secretAccessor)
gcloud secrets add-iam-policy-binding stripe-api-key \
  --project=core-infra-prod \
  --member="serviceAccount:payments-run@core-infra-prod.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor" \
  --quiet
```

---

## 4. Cloud KMS CMEK Keys, Artifact Registry, and API Key Restrictions

Cloud KMS manages symmetric CMEK keys, post-quantum signing keys (`ML-DSA-44`, `ML-DSA-88`), ECDH KEM algorithms (`kem-ecdh-p256`, `kem-ecdh-p384`, `592.0.0`), project-level Autokey (`kms autokey-config`), and key retirement (`kms keys delete`, `558.0.0`). When provisioning service API keys via `gcloud services api-keys create` or `update`, SDK `586.0.0` enforces explicit `--api-target` service restrictions across GA and beta (`--clear-restrictions` was removed):

```bash
gcloud kms keyrings create database-keyring \
  --project=core-infra-prod \
  --location=us-central1 \
  --quiet

gcloud kms keys create db-primary-key \
  --project=core-infra-prod \
  --keyring=database-keyring \
  --location=us-central1 \
  --purpose=encryption \
  --rotation-period=90d \
  --next-rotation-time=2026-06-01T00:00:00Z \
  --quiet

# Provision a regional Docker OCI repository encrypted with the CMEK key
gcloud artifacts repositories create apps \
  --project=core-infra-prod \
  --location=us-central1 \
  --repository-format=docker \
  --kms-key=projects/core-infra-prod/locations/us-central1/keyRings/database-keyring/cryptoKeys/db-primary-key \
  --quiet
```
