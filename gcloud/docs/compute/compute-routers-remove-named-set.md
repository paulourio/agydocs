# gcloud compute routers remove-named-set

## NAME

gcloud compute routers remove-named-set - remove a named set from a Compute Engine router

## SYNOPSIS

```bash
gcloud compute routers remove-named-set NAME --set-name=SET_NAME [--region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute routers remove-named-set* removes a named set from a Compute Engine router.

## EXAMPLES

To remove named set `my-set` from router `my-router` in region `us-central1`, run:

```bash
gcloud compute routers remove-named-set my-router \
  --region=us-central1 --set-name=my-set
```

## POSITIONAL ARGUMENTS

- `NAME`

Name of the router to update.

## REQUIRED FLAGS

- `--set-name=SET_NAME`

Name of the named set to be removed.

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
