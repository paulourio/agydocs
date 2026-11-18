# gcloud compute routers add-named-set

## NAME

gcloud compute routers add-named-set - add an empty named set to a Compute Engine router

## SYNOPSIS

```bash
gcloud compute routers add-named-set NAME --set-name=SET_NAME --set-type=SET_TYPE [--region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute routers add-named-set* adds an empty named set to a Compute Engine router.

## EXAMPLES

To add a prefix named set `my-set` to a router `my-router` in region `us-central1`, run:

```bash
gcloud compute routers add-named-set my-router \
  --region=us-central1 --set-name=my-set --set-type=PREFIX
```

## POSITIONAL ARGUMENTS

- `NAME`

Name of the router to update.

## REQUIRED FLAGS

- `--set-name=SET_NAME`

Name of the named set to add.

- `--set-type=SET_TYPE`

Type of the set's elements. _SET_TYPE_ must be one of:

- **COMMUNITY**: The Named Set is a Community Named Set.
- **PREFIX**: The Named Set is a Prefix Named Set.
:::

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
