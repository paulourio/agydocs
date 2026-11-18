# gcloud compute snapshots remove-labels

## NAME

gcloud compute snapshots remove-labels - remove labels from Google Compute Engine snapshots

## SYNOPSIS

```bash
gcloud compute snapshots remove-labels SNAPSHOT_NAME (--all | --labels=KEY,[KEY,...]) [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute snapshots remove-labels* removes labels from a Google Compute Engine snapshot.

## EXAMPLES

To remove existing labels with key `_k0_` and `_k1_` from 'example-snapshot'

```bash
gcloud compute snapshots remove-labels example-snapshot \
    --labels=k0,k1
```

Labels can be used to identify the snapshot and to filter them. To find a
snapshot labeled with key-value pair `_k1_`, `_v2_`

```bash
gcloud compute snapshots list --filter='labels.k1:v2'
```

To list only the labels when describing a resource, use --format

```bash
gcloud compute snapshots describe example-snapshot \
    --format='default(labels)'
```

## POSITIONAL ARGUMENTS

- `SNAPSHOT_NAME`

Name of the snapshot to operate on.

## REQUIRED FLAGS

> **Argument Group:** Exactly one of these must be specified:

- `--all`

Remove all labels from the resource.

- `--labels=KEY,[KEY,...]`

A comma-separated list of label keys to remove from the resource.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
