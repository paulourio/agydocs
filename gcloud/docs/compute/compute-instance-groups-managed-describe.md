# gcloud compute instance-groups managed describe

## NAME

gcloud compute instance-groups managed describe - display detailed information about an instance group

## SYNOPSIS

```bash
gcloud compute instance-groups managed describe NAME [--region=REGION | --zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute instance-groups managed describe* displays all data associated with an instance group in a project.

## EXAMPLES

To get details about a regional instance group in the `_us-central1_` regions, run:

```bash
gcloud compute instance-groups managed describe \
    --region=us-central1
```

To get details about a zonal instance group in the `_us-central1-b_` zone, run:

```bash
gcloud compute instance-groups managed describe \
    --zone=us-central1-b
```

## POSITIONAL ARGUMENTS

- `NAME`

Name of the managed instance group to describe.

## FLAGS

> **Argument Group:** At most one of these can be specified:

- `--region=REGION`

Region of the managed instance group to describe. If not specified, you might be prompted to select a region (interactive mode
only).

A list of regions can be fetched by running:

```bash
gcloud compute regions list
```

Overrides the default *compute/region* property value for this command invocation.

- `--zone=ZONE`

Zone of the managed instance group to describe. If not specified, you might be prompted to select a zone (interactive mode
only).

A list of zones can be fetched by running:

```bash
gcloud compute zones list
```

Overrides the default *compute/zone* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
