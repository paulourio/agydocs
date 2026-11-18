# Google Cloud CLI Engineering Cheat Sheet

This cheat sheet provides production-ready command templates for identity management, compute provisioning, container orchestration, object storage transfers, IAM bindings, and operational diagnostics in the Google Cloud CLI (`gcloud`).

```bash
# Display active account, project, and default compute zone
gcloud config list --format="table(core.account, core.project, compute.zone)" --quiet
```

---

## 1. Identity, Profiles, and Configuration Management

Named configuration profiles isolate workstation credentials and default regions across development, staging, and production environments without mutating shared global state.

| Target Action | CLI Command Template | Core Flags and Modifiers |
| :--- | :--- | :--- |
| **Interactive Login** | `gcloud auth login` | `--no-launch-browser` for remote SSH hosts |
| **SDK Credentials** | `gcloud auth application-default login` | Writes local ADC token file for client SDKs |
| **Print Access Token** | `gcloud auth print-access-token` | Emits short-lived OAuth2 bearer token |
| **Create Profile** | `gcloud config configurations create <name>` | Initializes isolated named configuration |
| **Switch Profile** | `gcloud config configurations activate <name>` | Switches active workstation profile |

```bash
# Configure default properties inside an active staging profile
gcloud config set project staging-app-991 --quiet
gcloud config set compute/region us-central1 --quiet
gcloud config set compute/zone us-central1-a --quiet
```

---

## 2. Compute Engine and Persistent Storage

Compute Engine schedules virtual machines within zonal failure domains while persistent disks and regional snapshots decouple block storage durability from instance lifecycles.

```bash
# Create an e2-medium Compute Engine instance with explicit project and zone
gcloud compute instances create app-worker-01 \
  --project=staging-app-991 \
  --zone=us-central1-a \
  --machine-type=e2-medium \
  --image-family=debian-12 \
  --image-project=debian-cloud \
  --quiet

# List running instances in us-central1, projecting internal and external IPs
gcloud compute instances list \
  --project=staging-app-991 \
  --filter="status=RUNNING AND zone:us-central1-*" \
  --format="table(name, zone.basename(), networkInterfaces[0].networkIP:label=INTERNAL_IP, networkInterfaces[0].accessConfigs[0].natIP:label=EXTERNAL_IP)" \
  --quiet

# Create a 100GB SSD persistent disk
gcloud compute disks create disk-data-01 \
  --project=staging-app-991 \
  --zone=us-central1-a \
  --size=100GB \
  --type=pd-ssd \
  --quiet

# Capture a regional snapshot asynchronously
gcloud compute disks snapshot disk-data-01 \
  --project=staging-app-991 \
  --zone=us-central1-a \
  --snapshot-names=disk-data-01-snap \
  --storage-location=us-central1 \
  --async \
  --format="value(name)" \
  --quiet
```

---

## 3. Google Kubernetes Engine (GKE) and Cloud Run

GKE Autopilot provisions managed Kubernetes clusters with node auto-provisioning, while Cloud Run executes stateless HTTP containers and bounded batch jobs directly from Artifact Registry images.

```bash
# Create a regional GKE Autopilot cluster on the regular release channel
gcloud container clusters create-auto cluster-prod \
  --project=staging-app-991 \
  --region=us-central1 \
  --release-channel=regular \
  --quiet

# Populate local kubeconfig context with cluster credentials
gcloud container clusters get-credentials cluster-prod \
  --project=staging-app-991 \
  --region=us-central1 \
  --quiet

# Deploy a Cloud Run microservice over a regional endpoint with CPU bounds
gcloud run deploy api-service \
  --project=staging-app-991 \
  --endpoint-mode=regional \
  --image=us-central1-docker.pkg.dev/staging-app-991/apps/api:v1 \
  --region=us-central1 \
  --memory=512Mi \
  --cpu=1 \
  --concurrency=80 \
  --allow-unauthenticated \
  --quiet

# Deploy a pull-based Cloud Run background worker pool
gcloud run worker-pools deploy queue-consumer \
  --project=staging-app-991 \
  --image=us-central1-docker.pkg.dev/staging-app-991/apps/worker:v1 \
  --region=us-central1 \
  --instances=2 \
  --quiet

# Trigger an asynchronous Cloud Run batch job execution
gcloud run jobs execute data-cleanse \
  --project=staging-app-991 \
  --region=us-central1 \
  --async \
  --quiet
```

---

## 4. Cloud Storage and Cloud SQL Operations

The `gcloud storage` command group executes parallelized object transfers using standardized snake_case metadata fields, while `gcloud sql instances execute-sql` references Secret Manager versions directly without exposing passwords on CLI `argv`.

```bash
# Create a regional bucket with create-time labels, uniform access, and public prevention
gcloud storage buckets create gs://data-lake-prod-991 \
  --project=staging-app-991 \
  --location=us-central1 \
  --uniform-bucket-level-access \
  --public-access-prevention \
  --labels=env=staging,owner=data-eng \
  --quiet

# Upload a local build directory recursively with explicit project binding
gcloud storage cp -r ./dist/ gs://data-lake-prod-991/dist/ \
  --project=staging-app-991 \
  --quiet

# Synchronize compressed archives without client-side gzip decompression
gcloud storage rsync ./media/ gs://data-lake-prod-991/media/ \
  --project=staging-app-991 \
  --recursive \
  --do-not-decompress \
  --delete-unmatched-destination-objects \
  --quiet

# Run administrative SQL using a Secret Manager password version reference
gcloud sql instances execute-sql db-staging-01 \
  --project=staging-app-991 \
  --database=app_db \
  --user=db-admin \
  --password-secret-version=projects/staging-app-991/secrets/db-pw/versions/latest \
  --sql="ANALYZE;" \
  --quiet
```

---

## 5. IAM Policy and Keyless Identity Delegation

Additive IAM bindings and short-lived service account impersonation enforce least-privilege access across human operators and CI workloads without static private keys.

```bash
# Provision a dedicated workload service account
gcloud iam service-accounts create backend-worker \
  --project=staging-app-991 \
  --display-name="Backend Worker Service Account" \
  --quiet

# Grant narrow log-writer privileges to the service account
gcloud projects add-iam-policy-binding staging-app-991 \
  --member="serviceAccount:backend-worker@staging-app-991.iam.gserviceaccount.com" \
  --role="roles/logging.logWriter" \
  --quiet

# Execute an API query via short-lived service account impersonation
gcloud compute instances list \
  --project=staging-app-991 \
  --impersonate-service-account=backend-worker@staging-app-991.iam.gserviceaccount.com \
  --format="json" \
  --quiet
```

---

## 6. Observability and Operation Diagnostics

Cloud Logging evaluates positional filter expressions directly against indexed log storage, while Compute Engine operation descriptors expose completion status and structured error payloads.

```bash
# Query recent error logs from Cloud Run revisions using server-side positional filtering
gcloud logging read 'resource.type="cloud_run_revision" AND severity>=ERROR' \
  --project=staging-app-991 \
  --limit=20 \
  --format="table(timestamp.date('%Y-%m-%d %H:%M:%S'), severity, textPayload)" \
  --quiet

# Inspect both completion state and error payloads on a zonal operation
gcloud compute operations describe operation-1711283920-5e341-a \
  --project=staging-app-991 \
  --zone=us-central1-a \
  --format="value(status,error.errors)" \
  --quiet
```
