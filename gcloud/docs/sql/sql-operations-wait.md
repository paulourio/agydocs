# gcloud sql operations wait

## NAME

gcloud sql operations wait - waits for one or more operations to complete

## SYNOPSIS

```bash
gcloud sql operations wait OPERATION [OPERATION ...] [--timeout=TIMEOUT; default=300] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Waits for one or more operations to complete.

## POSITIONAL ARGUMENTS

- _OPERATION_ [_OPERATION_ ...]

An identifier that uniquely identifies the operation.

## FLAGS

- **--timeout**=_TIMEOUT_; default=300

Maximum number of seconds to wait for an operation to complete. By default, wait for 300s. Set to *unlimited* to wait indefinitely.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
