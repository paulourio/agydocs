# gcloud compute routers remove-interface

## NAME

gcloud compute routers remove-interface - remove an interface from a Compute Engine router

## SYNOPSIS

```bash
gcloud compute routers remove-interface NAME (--interface-name=INTERFACE_NAME | --interface-names=[INTERFACE_NAME,...]) [--region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute routers remove-interface* removes an interface from a Compute Engine router.

## POSITIONAL ARGUMENTS

- `NAME`

Name of the router to update.

## REQUIRED FLAGS

> **Argument Group:** Exactly one of these must be specified:

- `--interface-name=INTERFACE_NAME`

The name of the interface being removed.

- `--interface-names=[INTERFACE_NAME,...]`

The list of names for interfaces being removed.

## OPTIONAL FLAGS

- `--region=REGION`

Region of the router to update. If not specified, you might be prompted to select a region (interactive mode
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

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
