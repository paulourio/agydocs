# gcloud sql operations describe

## NAME

gcloud sql operations describe - retrieves information about a Cloud SQL instance operation

## SYNOPSIS

```bash
gcloud sql operations describe OPERATION [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Retrieves information about a Cloud SQL instance operation.

## EXAMPLES

To describe an operation with the name "prod-operation-id", run:

```bash
gcloud sql operations describe prod-operation-id
```

## POSITIONAL ARGUMENTS

- `OPERATION`

Name that uniquely identifies the operation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
