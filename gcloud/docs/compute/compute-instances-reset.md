# gcloud compute instances reset

## NAME

gcloud compute instances reset - reset a virtual machine instance

## SYNOPSIS

```bash
gcloud compute instances reset INSTANCE_NAMES [INSTANCE_NAMES ...] [--zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute instances reset* is used to perform a hard reset on a
Compute Engine virtual machine.

This will not perform a clean shutdown of the guest OS on the instance.

## EXAMPLES

To reset an instance named `_test-instance_`, run:

```bash
gcloud compute instances reset test-instance
```

## POSITIONAL ARGUMENTS

- _INSTANCE_NAMES_ [_INSTANCE_NAMES_ ...]

Names of the instances to operate on. For details on valid instance names, refer to the criteria documented under the field 'name' at: https://cloud.google.com/compute/docs/reference/rest/v1/instances

## FLAGS

- `--zone=ZONE`

Zone of the instances to operate on. If not specified, you might be prompted to select a zone (interactive mode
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
