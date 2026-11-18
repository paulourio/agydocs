# gcloud sql backups describe

## NAME

gcloud sql backups describe - retrieves information about a backup

## SYNOPSIS

```bash
gcloud sql backups describe ID [--instance=INSTANCE, -i INSTANCE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Retrieves information about a backup.

## POSITIONAL ARGUMENTS

- `ID`

The ID of the backup run. To find the ID, run the following command: [`gcloud sql backups list`](sql-backups-list.md) -i {instance}.Or, the NAME of the backup. To find the NAME, run the following command:  [`gcloud sql backups list`](sql-backups-list.md) --filter=instance:{instance}

## FLAGS

- **--instance**=_INSTANCE_, **-i** _INSTANCE_

Cloud SQL instance ID.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
