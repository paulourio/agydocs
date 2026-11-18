# gcloud compute instances remove-tags

## NAME

gcloud compute instances remove-tags - remove tags from Compute Engine virtual machine instances

## SYNOPSIS

```bash
gcloud compute instances remove-tags INSTANCE_NAME (--all | --tags=TAG,[TAG,...]) [--zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute instances remove-tags* is used to remove tags from Compute Engine virtual
machine instances.

## EXAMPLES

To remove tags `_tag-1_` and `_tag-2_` from an instance named
`_test-instance_`, run:

```bash
gcloud compute instances remove-tags test-instance \
    --tags=tag-1,tag-2
```

## POSITIONAL ARGUMENTS

- `INSTANCE_NAME`

Name of the instance to set tags on. For details on valid instance names, refer to the criteria documented under the field 'name' at: https://cloud.google.com/compute/docs/reference/rest/v1/instances

## REQUIRED FLAGS

> **Argument Group:** Exactly one of these must be specified:

- `--all`

Remove all tags from the instance.

- `--tags=TAG,[TAG,...]`

Specifies strings to be removed from the instance tags.
Multiple tags can be removed by repeating this flag.

## OPTIONAL FLAGS

- `--zone=ZONE`

Zone of the instance to set tags on. If not specified, you might be prompted to select a zone (interactive mode
only). ``gcloud`` attempts to identify the appropriate zone by searching for
resources in your currently active project. If the zone cannot be determined,
``gcloud`` prompts you for a selection with all available Google Cloud Platform
zones.

To avoid prompting when this flag is omitted, the user can set the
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
