# gcloud compute disks resize

## NAME

gcloud compute disks resize - resize a disk or disks

## SYNOPSIS

```bash
gcloud compute disks resize DISK_NAME [DISK_NAME ...] --size=SIZE [--region=REGION | --zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute disks resize* resizes a Compute Engine disk(s).

Only increasing disk size is supported. Disks can be resized
regardless of whether they are attached.

## EXAMPLES

To resize a disk called example-disk-1 to new size 6TB, run:

```bash
gcloud compute disks resize example-disk-1 --size=6TB
```

To resize two disks called example-disk-2 and example-disk-3 to
new size 6TB, run:

```bash
gcloud compute disks resize example-disk-2 example-disk-3 \
   --size=6TB
```

This assumes that original size of each of these disks is 6TB or less.

## POSITIONAL ARGUMENTS

- _DISK_NAME_ [_DISK_NAME_ ...]

Names of the disks to operate on.

## REQUIRED FLAGS

- `--size=SIZE`

Indicates the new size of the disks. The value must be a whole
number followed by a size unit of `_GB_` for gigabyte, or
`_TB_` for terabyte. If no size unit is specified, GB is
assumed. For example, `_10GB_` will produce 10 gigabyte disks.
Disk size must be a multiple of 1 GB.

## OPTIONAL FLAGS

> **Argument Group:** At most one of these can be specified:

- `--region=REGION`

Region of the disks to operate on. If not specified, you might be prompted to select a region (interactive mode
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

Zone of the disks to operate on. If not specified and the `_compute/zone_` property isn't set, you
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
