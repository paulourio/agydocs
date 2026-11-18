# Compute Engine, GKE, and Cloud Run Specification

This specification defines virtual machine provisioning, IAP-tunneled administration, GKE Autopilot and node-pool lifecycle operations, and Cloud Run service and job deployments in the Google Cloud CLI (`gcloud`).

```bash
# Provision a private e2-standard-4 VM with Shielded VM integrity monitoring and no public IP
gcloud compute instances create worker-prod-01 \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --machine-type=e2-standard-4 \
  --subnet=core-subnet-central \
  --no-address \
  --service-account=worker-sa@core-infra-prod.iam.gserviceaccount.com \
  --scopes=https://www.googleapis.com/auth/cloud-platform \
  --boot-disk-size=50GB \
  --boot-disk-type=pd-ssd \
  --image-family=debian-12 \
  --image-project=debian-cloud \
  --shielded-secure-boot \
  --tags=worker,internal-only \
  --quiet
```

---

## 1. Compute Engine Instances, IAP Tunnels, and Block Storage

Compute Engine resources bind to zonal (`--zone`), regional (`--region`), or global control-plane scopes. Production VMs omit external NAT addresses (`--no-address`), authenticate via dedicated service accounts with `cloud-platform` scope (enforcing access boundaries via IAM roles), and accept administrative access over Identity-Aware Proxy (IAP) TCP tunnels:

```bash
# Open an authenticated SSH session to a private VM over IAP without public IP exposure
gcloud compute ssh worker-prod-01 \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --tunnel-through-iap \
  --quiet \
  -- uname -sr

# Forward local port 5432 to a remote VM port over an encrypted IAP WebSocket tunnel
gcloud compute start-iap-tunnel worker-prod-01 5432 \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --local-host-port=localhost:15432 \
  --quiet
```

### Independent Persistent Disks, Templates, and Lifecycle Hygiene
Decoupling data volumes from boot disks preserves stateful storage across instance replacements. Stream startup scripts or guest attributes directly from `stdin` via `--metadata-from-file=startup-script=-` (`588.0.0`), configure bounded OS drain hooks via `--graceful-shutdown` and `--graceful-shutdown-max-duration` (`580.0.0`), and version-control VM schemas via `gcloud compute instance-templates export` and `import` (`590.0.0`). Omit removed `gcloud compute instances move` calls and deprecated CSEK flags (`--csek-key-file`), encrypting disks via Cloud KMS CMEK (`--kms-key`):

```bash
gcloud compute disks create data-disk-prod \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --size=200GB \
  --type=pd-balanced \
  --quiet

gcloud compute instances attach-disk worker-prod-01 \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --disk=data-disk-prod \
  --mode=rw \
  --quiet

gcloud compute disks snapshot data-disk-prod \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --snapshot-names=data-disk-prod-snap-20260324 \
  --storage-location=us-central1 \
  --quiet
```

---

## 2. Google Kubernetes Engine (GKE) Clusters and Node Pools

GKE Autopilot (`clusters create-auto`) manages node provisioning, security hardening, and Workload Identity automatically across regional control planes, supporting full cluster scale-to-zero via `--enable-cluster-scale-to-zero` and `--cluster-scale-to-zero-delay` (`594.0.0`). Always assign an explicit release channel (`rapid`, `regular`, `stable`, or `extended`; `--release-channel=None` is deprecated). Standard clusters can omit the default node pool at creation via `--num-nodes=0` (rejecting default-pool-only flags such as `--machine-type` or `--workload-metadata`), isolate accelerators in dedicated `node-pools`, apply non-disruptive node mutations via `--node-config-update-mode=LIVE_UPDATE_WITHOUT_DRAIN` (`591.0.0`), and gate minor control-plane rollouts with `--control-plane-soak-duration` and `clusters complete-control-plane-upgrade` (`576.0.0`):

```bash
# Provision a regional GKE Autopilot cluster on the regular release channel
gcloud container clusters create-auto cluster-prod-01 \
  --project=core-infra-prod \
  --region=us-central1 \
  --network=core-vpc \
  --subnetwork=gke-subnet \
  --release-channel=regular \
  --quiet

# Populate kubeconfig using the gke-gcloud-auth-plugin exec credential provider
gcloud container clusters get-credentials cluster-prod-01 \
  --project=core-infra-prod \
  --region=us-central1 \
  --quiet

# Provision an autoscaled L4 GPU node pool inside a GKE Standard cluster
gcloud container node-pools create gpu-workers \
  --project=core-infra-prod \
  --cluster=standard-ml-cluster \
  --region=us-central1 \
  --machine-type=g2-standard-8 \
  --accelerator=type=nvidia-l4,count=1 \
  --enable-autoscaling \
  --min-nodes=0 \
  --max-nodes=5 \
  --quiet
```

---

## 3. Cloud Run Services, Worker Pools, and Batch Jobs

Cloud Run deploys immutable container revisions backed by Artifact Registry digests. Pass `--endpoint-mode=regional` (`594.0.0`) to isolate deployments to regional control planes, `--iap` (`558.0.0`) to enforce Identity-Aware Proxy ingress, and `--scaling-cpu-target` (up to `0.90`) or `--readiness-probe` to tune revision autoscaling. Progressive rollouts stage revisions with `--no-traffic` before shifting traffic via `services update-traffic`:

```bash
# Deploy a canary revision over a regional API endpoint with explicit CPU scaling bounds
gcloud run deploy payments-api \
  --project=core-infra-prod \
  --endpoint-mode=regional \
  --image=us-central1-docker.pkg.dev/core-infra-prod/apps/payments:v1.5 \
  --region=us-central1 \
  --service-account=payments-run@core-infra-prod.iam.gserviceaccount.com \
  --memory=1Gi \
  --cpu=2 \
  --concurrency=80 \
  --scaling-cpu-target=0.75 \
  --min-instances=1 \
  --max-instances=20 \
  --tag=canary \
  --no-traffic \
  --quiet

# Shift 10% of ingress traffic to the canary tag for progressive validation
gcloud run services update-traffic payments-api \
  --project=core-infra-prod \
  --region=us-central1 \
  --to-tags=canary=10 \
  --quiet
```

Continuous pull-based background consumers run on `gcloud run worker-pools` (`565.0.0`), whereas bounded batch tasks run on `gcloud run jobs` (with `jobs executions describe-latest` inspecting the most recent run):

```bash
# Deploy a continuous pull-based Pub/Sub consumer worker pool
gcloud run worker-pools deploy events-consumer \
  --project=core-infra-prod \
  --image=us-central1-docker.pkg.dev/core-infra-prod/apps/consumer:v1.2 \
  --region=us-central1 \
  --service-account=consumer-run@core-infra-prod.iam.gserviceaccount.com \
  --instances=2 \
  --quiet

gcloud run jobs create db-migrate \
  --project=core-infra-prod \
  --image=us-central1-docker.pkg.dev/core-infra-prod/apps/migrator:v1.0 \
  --region=us-central1 \
  --tasks=1 \
  --max-retries=3 \
  --quiet

gcloud run jobs execute db-migrate \
  --project=core-infra-prod \
  --region=us-central1 \
  --async \
  --quiet
```

---

## 4. Verifying Asynchronous Compute Operations

When mutating commands run with `--async`, Compute Engine returns an operation resource that transitions through `PENDING`, `RUNNING`, and `DONE`. Because failed operations also reach `status=DONE`, callers must inspect both `status` and `error.errors`:

```bash
gcloud compute operations describe operation-1711283920-5e341-a \
  --project=core-infra-prod \
  --zone=us-central1-a \
  --format="value(status,error.errors)" \
  --quiet
```
