# gcloud container operations wait

## NAME

gcloud container operations wait - poll an operation for completion

## SYNOPSIS

```bash
gcloud container operations wait OPERATION_ID [--location=LOCATION | --region=REGION | --zone=ZONE, -z ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Poll an operation for completion.

## EXAMPLES

To poll an operation for completion, run:

```bash
gcloud container operations wait sample-operation-id
```

## POSITIONAL ARGUMENTS

- `OPERATION_ID`

The operation id to poll.

## FLAGS

> **Argument Group:** At most one of these can be specified:

- `--location=LOCATION`

Compute zone or region (e.g. us-central1-a or us-central1) for the cluster. Overrides the default compute/region or compute/zone value for this command invocation. Prefer using this flag over the --region or --zone flags.

- `--region=REGION`

Compute region (e.g. us-central1) for a regional cluster. Overrides the default compute/region property value for this command invocation.

- **--zone**=_ZONE_, **-z** _ZONE_

Compute zone (e.g. us-central1-a) for a zonal cluster. Overrides the default compute/zone property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
