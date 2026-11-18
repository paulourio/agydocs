# gcloud compute disks delete

## NAME

gcloud compute disks delete - delete a Compute Engine disk

## SYNOPSIS

```bash
gcloud compute disks delete DISK_NAME [DISK_NAME ...] [--region=REGION | --zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute disks delete* deletes a Compute Engine disk. A disk can be
deleted only if it is not attached to any virtual machine instances.

## EXAMPLES

To delete the disk 'my-disk' in zone 'us-east1-a', run:

```bash
gcloud compute disks delete my-disk --zone=us-east1-a
```

## POSITIONAL ARGUMENTS

- _DISK_NAME_ [_DISK_NAME_ ...]

Names of the disks to delete.

## FLAGS

> **Argument Group:** At most one of these can be specified:

- `--region=REGION`

Region of the disks to delete. If not specified, you might be prompted to select a region (interactive mode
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

Zone of the disks to delete. If not specified and the `_compute/zone_` property isn't set, you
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
