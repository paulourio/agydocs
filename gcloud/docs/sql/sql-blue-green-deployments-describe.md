# gcloud sql blue-green-deployments describe

## NAME

gcloud sql blue-green-deployments describe - retrieves information about a Cloud SQL blue-green deployment

## SYNOPSIS

```bash
gcloud sql blue-green-deployments describe DEPLOYMENT [--region=REGION] [--show-config-diff] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Retrieves information about a Cloud SQL blue-green deployment.

## EXAMPLES

To describe a blue-green deployment named `my-deployment` in region `us-central1`:

```bash
gcloud sql blue-green-deployments describe my-deployment \
    --region=us-central1
```

To describe a blue-green deployment and display configuration differences between source and target instances:

```bash
gcloud sql blue-green-deployments describe my-deployment \
    --region=us-central1 --show-config-diff
```

## POSITIONAL ARGUMENTS

- `DEPLOYMENT`

The ID of the blue-green deployment.

## FLAGS

- `--region=REGION`

Regional location (e.g. asia-east1, us-east1). See the full list of regions at https://cloud.google.com/sql/docs/instance-locations.

- `--show-config-diff`

Show the configuration difference between source and target instances.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
