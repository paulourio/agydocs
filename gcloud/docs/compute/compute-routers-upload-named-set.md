# gcloud compute routers upload-named-set

## NAME

gcloud compute routers upload-named-set - upload a named set into a Compute Engine router

## SYNOPSIS

```bash
gcloud compute routers upload-named-set NAME --file-name=FILE_NAME [--file-format=FILE_FORMAT] [--region=REGION] [--set-name=SET_NAME] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute routers upload-named-set* uploads a named set into a Compute Engine router.

## EXAMPLES

To upload a named set from YAML file `my-set.yaml` to router `my-router` in region `us-central1`, run:

```bash
gcloud compute routers upload-named-set my-router \
  --region=us-central1 --file-name=my-set.yaml
```

## POSITIONAL ARGUMENTS

- `NAME`

Name of the router to upload the named set to.

## REQUIRED FLAGS

- `--file-name=FILE_NAME`

Local path to the file defining the named set

## OPTIONAL FLAGS

- `--file-format=FILE_FORMAT`

Format of the file passed to --file-name. _FILE_FORMAT_ must be one of: *json*, *yaml*.

- `--region=REGION`

Region of the router to upload the named set to. If not specified, you might be prompted to select a region (interactive mode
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

- `--set-name=SET_NAME`

Name of the named set to add/replace.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
