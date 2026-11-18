# gcloud secrets locations describe

## NAME

gcloud secrets locations describe - describe a location

## SYNOPSIS

```bash
gcloud secrets locations describe LOCATION [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Describe a location available for storing secrets.

## EXAMPLES

Describe the location 'us-central1':

```bash
gcloud secrets locations describe us-central1
```

## POSITIONAL ARGUMENTS

> **Argument Group:** Location resource - The location to describe. This represents a Cloud resource. (NOTE) Some attributes are not given arguments in this group but can be set in other ways.

To set the `project` attribute:
* provide the argument `LOCATION` on the command line with a fully specified name;
* provide the argument `--project` on the command line;
* set the property `core/project`.

This must be specified.

- `LOCATION`

ID of the location or fully qualified identifier for the location.

To set the `location` attribute:
* provide the argument `LOCATION` on the command line.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
