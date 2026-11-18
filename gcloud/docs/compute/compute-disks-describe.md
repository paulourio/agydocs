# gcloud compute disks describe

## NAME

gcloud compute disks describe - describe a Compute Engine disk

## SYNOPSIS

```bash
gcloud compute disks describe DISK_NAME [--region=REGION | --zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute disks describe* displays all data associated with a Compute Engine
disk in a project.

## EXAMPLES

To describe the disk 'my-disk' in zone 'us-east1-a', run:

```bash
gcloud compute disks describe my-disk --zone=us-east1-a
```

## POSITIONAL ARGUMENTS

- `DISK_NAME`

Name of the disk to describe.

## FLAGS

> **Argument Group:** At most one of these can be specified:

- `--region=REGION`

Region of the disk to describe. If not specified, you might be prompted to select a region (interactive mode
only).

To avoid prompting when this flag is omitted, you can set the
`_compute/region_` property:

```bash
gcloud config set compute/region REGION
```

A list of regions can be fetched by running:

```bash
gcloud compute regions list
```

To unset the property, run:

```bash
gcloud config unset compute/region
```

Alternatively, the region can be stored in the environment
variable `_CLOUDSDK_COMPUTE_REGION_`.

- `--zone=ZONE`

Zone of the disk to describe. If not specified and the `_compute/zone_` property isn't set, you
might be prompted to select a zone (interactive mode only).

To avoid prompting when this flag is omitted, you can set the
`_compute/zone_` property:

```bash
gcloud config set compute/zone ZONE
```

A list of zones can be fetched by running:

```bash
gcloud compute zones list
```

To unset the property, run:

```bash
gcloud config unset compute/zone
```

Alternatively, the zone can be stored in the environment variable
`_CLOUDSDK_COMPUTE_ZONE_`.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
