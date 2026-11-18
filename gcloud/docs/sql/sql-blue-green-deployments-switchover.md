# gcloud sql blue-green-deployments switchover

## NAME

gcloud sql blue-green-deployments switchover - performs switchover for a Cloud SQL blue-green deployment

## SYNOPSIS

```bash
gcloud sql blue-green-deployments switchover DEPLOYMENT [--async] [--region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Performs switchover for a Cloud SQL blue-green deployment.

## EXAMPLES

To switch over a blue-green deployment named `my-deployment` in region `us-central1`:

```bash
gcloud sql blue-green-deployments switchover my-deployment \
    --region=us-central1
```

## POSITIONAL ARGUMENTS

- `DEPLOYMENT`

The ID of the blue-green deployment.

## FLAGS

- `--async`

Return immediately, without waiting for the operation in progress to
complete.

- `--region=REGION`

Regional location (e.g. asia-east1, us-east1). See the full list of regions at https://cloud.google.com/sql/docs/instance-locations.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
