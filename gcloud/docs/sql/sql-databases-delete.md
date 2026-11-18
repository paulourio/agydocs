# gcloud sql databases delete

## NAME

gcloud sql databases delete - deletes a Cloud SQL database

## SYNOPSIS

```bash
gcloud sql databases delete DATABASE --instance=INSTANCE, -i INSTANCE [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

For MySQL, also deletes all files in the database directory.

## POSITIONAL ARGUMENTS

- `DATABASE`

Cloud SQL database name.

## REQUIRED FLAGS

- **--instance**=_INSTANCE_, **-i** _INSTANCE_

Cloud SQL instance ID.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
