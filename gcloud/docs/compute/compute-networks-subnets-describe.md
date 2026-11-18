# gcloud compute networks subnets describe

## NAME

gcloud compute networks subnets describe - describe a Compute Engine subnetwork

## SYNOPSIS

```bash
gcloud compute networks subnets describe NAME [--region=REGION] [--view=VIEW] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute networks subnets describe* displays all data associated with a Compute Engine
subnetwork.

## EXAMPLES

To display all data associated with subnetwork subnet-1, run:

$ gcloud compute networks subnets describe subnet-1

## POSITIONAL ARGUMENTS

- `NAME`

Name of the subnetwork to describe.

## FLAGS

- `--region=REGION`

Region of the subnetwork to describe. If not specified, you might be prompted to select a region (interactive mode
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

- `--view=VIEW`

Specifies the information to include in the output. _VIEW_ must be (only one value is supported):

- **WITH_UTILIZATION**: Output includes the IP address utilization data of all subnetwork ranges, showing total allocated and free IPv4 and IPv6 IP addresses.
:::

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
