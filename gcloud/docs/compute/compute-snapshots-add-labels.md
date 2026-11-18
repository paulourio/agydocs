# gcloud compute snapshots add-labels

## NAME

gcloud compute snapshots add-labels - add labels to Google Compute Engine snapshots

## SYNOPSIS

```bash
gcloud compute snapshots add-labels SNAPSHOT_NAME --labels=[KEY=VALUE,...] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute snapshots add-labels* adds labels to a Google Compute Engine snapshot.

## EXAMPLES

To add key-value pairs `_k0_`=`_v0_` and `_k1_`=`_v1_` to 'example-snapshot'

```bash
gcloud compute snapshots add-labels example-snapshot \
    --labels=k0=v0,k1=v1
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

- `--labels=[KEY=VALUE,...]`

A list of labels to add.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
