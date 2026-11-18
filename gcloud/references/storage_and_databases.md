# Cloud Storage, Cloud SQL, and Cloud Spanner Specification

This specification defines `gcloud storage` bucket governance, standardized snake_case metadata projections, parallel object synchronization, Cloud SQL high-availability provisioning, and Cloud Spanner schema migrations.

```bash
# Create a regional bucket with create-time governance labels, uniform IAM, and public access prevention
gcloud storage buckets create gs://telemetry-data-prod \
  --project=core-infra-prod \
  --location=us-central1 \
  --default-storage-class=STANDARD \
  --uniform-bucket-level-access \
  --public-access-prevention \
  --labels=environment=prod,domain=telemetry \
  --quiet
```

---

## 1. Cloud Storage Operations and Metadata Schema (`gcloud storage`)

The `gcloud storage` surface replaces legacy `gsutil` with parallel multi-process/multi-thread transfers, automatic server-side hash validation on resumable uploads (`589.0.0`), and atomic intra-bucket `Objects:move` renames on `gcloud storage mv` (`567.0.0`). Signed URLs (`gcloud storage sign-url`) emit virtual-hosted-style endpoints by default (`547.0.0`).

### 1.1 Standardized Snake-Case Metadata vs. `--raw`
Unless `--raw` is passed, `gcloud storage buckets list` and `describe` normalize GCS metadata through `BucketDisplayTitlesAndDefaults` into snake_case keys (`name`, `storage_url`, `location`, `default_storage_class`, `creation_time`, `uniform_bucket_level_access`, `public_access_prevention`). Projecting raw REST camelCase names such as `timeCreated` or `uniformBucketLevelAccess` without `--raw` produces empty fields:

```bash
# Apply an object lifecycle retention rule bound to the target project
gcloud storage buckets update gs://telemetry-data-prod \
  --project=core-infra-prod \
  --lifecycle-file=lifecycle-policy.json \
  --quiet

# Inspect bucket security posture using standardized snake_case projection keys
gcloud storage buckets describe gs://telemetry-data-prod \
  --project=core-infra-prod \
  --format="yaml(location, default_storage_class, uniform_bucket_level_access, public_access_prevention)" \
  --quiet
```

### 1.2 Recursive Transfers, Gzip Preservation, and Prefix-Pruned Queries
Remember that `--filter` on `gcloud storage` executes client-side; always scope object listings with `gs://bucket/prefix*` URLs to prune scans on the server. Starting in SDK `576.0.0`, `gcloud storage rsync` decompresses downloaded gzip-encoded objects by default (matching `cp`); pass `--do-not-decompress` when mirroring compressed `.gz` artifacts verbatim:

```bash
# Upload local structured logs recursively
gcloud storage cp -r ./local-logs/ gs://telemetry-data-prod/logs/ \
  --project=core-infra-prod \
  --quiet

# Synchronize local archives with a bucket prefix while preserving raw gzip bytes on download
gcloud storage rsync ./assets/ gs://telemetry-data-prod/assets/ \
  --project=core-infra-prod \
  --recursive \
  --do-not-decompress \
  --delete-unmatched-destination-objects \
  --quiet

# List objects under a specific date prefix server-side before projecting metadata
gcloud storage objects list "gs://telemetry-data-prod/logs/2026-03-*" \
  --project=core-infra-prod \
  --format="table(name, size, creation_time)" \
  --quiet
```

---

## 2. Cloud SQL Provisioning, Auth Proxy v2, and Blue-Green Upgrades

Production Cloud SQL deployments enable regional synchronous high availability (`--availability-type=REGIONAL`), private VPC or Private Service Connect (`reconcile-networking`) endpoints, and transaction log archiving across `POSTGRES_18`, `POSTGRES_19` (`590.0.0`), and MySQL `9.7`. Engine recovery flags differ strictly by database family: **PostgreSQL and SQL Server require `--enable-point-in-time-recovery` (WAL archiving)**, whereas **`--enable-bin-log` applies exclusively to MySQL**. Near-zero-downtime major version upgrades execute via `gcloud sql blue-green-deployments` (`594.0.0`) after running `instances pre-check-major-version-upgrade`:

```bash
# Provision a regional HA PostgreSQL 18 instance with bounded storage growth and IAM auth
gcloud sql instances create db-analytics-prod \
  --project=core-infra-prod \
  --database-version=POSTGRES_18 \
  --tier=db-custom-4-16384 \
  --region=us-central1 \
  --availability-type=REGIONAL \
  --storage-auto-increase \
  --storage-auto-increase-limit=500 \
  --storage-size=100GB \
  --storage-type=SSD \
  --backup-start-time=03:00 \
  --enable-point-in-time-recovery \
  --database-flags=cloudsql.iam_authentication=on \
  --quiet
```

### 2.1 Keyless IAM Users, Auth Proxy v2, and Secret-Backed SQL Execution
Prefer Cloud IAM service account database principals (`--type=CLOUD_IAM_SERVICE_ACCOUNT`) over static CLI passwords. Legacy `cloud_sql_proxy` v1 was removed in SDK `582.0.0`; `gcloud sql connect` exclusively launches Cloud SQL Auth Proxy v2 (`cloud-sql-proxy`) with `--auto-iam-authn` and `--psc`. When running administrative SQL statements via `instances execute-sql`, reference Secret Manager versions via `--password-secret-version` (`575.0.0`) so credentials never appear in `/proc/<pid>/cmdline`:

```bash
gcloud sql databases create analytics_warehouse \
  --project=core-infra-prod \
  --instance=db-analytics-prod \
  --quiet

# Register a keyless IAM service account database user (omit the .gserviceaccount.com suffix on Postgres)
gcloud sql users create app-worker@core-infra-prod.iam \
  --project=core-infra-prod \
  --instance=db-analytics-prod \
  --type=CLOUD_IAM_SERVICE_ACCOUNT \
  --quiet

# Execute administrative DDL using a Secret Manager credential reference
gcloud sql instances execute-sql db-analytics-prod \
  --project=core-infra-prod \
  --database=analytics_warehouse \
  --user=db-admin \
  --password-secret-version=projects/core-infra-prod/secrets/db-admin-pw/versions/latest \
  --sql="VACUUM ANALYZE;" \
  --quiet

# Capture an on-demand pre-migration snapshot
gcloud sql backups create \
  --project=core-infra-prod \
  --instance=db-analytics-prod \
  --description="pre-migration-backup" \
  --quiet
```

---

## 3. Cloud Spanner Instances and Online DDL Updates

Cloud Spanner provisions compute in granular Processing Units (`1000` processing units = `1` node) or CPU-driven autoscaling bounds (`551.0.0`), attaches create-time `--labels` (`570.0.0`), supports reverting CMEK databases to Google-managed encryption via `databases update --clear-kms-keys` (`567.0.0`/`593.0.0`), and applies schema migrations online without table locks:

```bash
gcloud spanner instances create spanner-orders-prod \
  --project=core-infra-prod \
  --config=regional-us-central1 \
  --description="Production Orders Cluster" \
  --processing-units=500 \
  --labels=environment=prod,service=orders \
  --quiet

gcloud spanner databases create orders_db \
  --project=core-infra-prod \
  --instance=spanner-orders-prod \
  --quiet

gcloud spanner databases ddl update orders_db \
  --project=core-infra-prod \
  --instance=spanner-orders-prod \
  --ddl="CREATE TABLE Orders (OrderId STRING(36) NOT NULL, CustomerId STRING(36), OrderTotal NUMERIC) PRIMARY KEY (OrderId)" \
  --quiet
```
