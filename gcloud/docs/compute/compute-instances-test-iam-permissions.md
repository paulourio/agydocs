# gcloud compute instances test-iam-permissions

## NAME

gcloud compute instances test-iam-permissions - test IAM permissions for a Compute Engine instance

## SYNOPSIS

```bash
gcloud compute instances test-iam-permissions INSTANCE_NAME --permissions=PERMISSIONS [--zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

`_gcloud compute instances test-iam-permissions_` tests IAM permissions for a Compute Engine instance.

## EXAMPLES

To test if the caller has `compute.instances.get` permission on `instance-1`:

```bash
gcloud compute instances test-iam-permissions instance-1 \
    --permissions=compute.instances.get
```

## POSITIONAL ARGUMENTS

- `INSTANCE_NAME`

Name of the instance to operate on. For details on valid instance names, refer to the criteria documented under the field 'name' at: https://cloud.google.com/compute/docs/reference/rest/v1/instances

## REQUIRED FLAGS

- `--permissions=PERMISSIONS`

Single IAM permission to test.

## OPTIONAL FLAGS

- `--zone=ZONE`

Zone of the instance to operate on. If not specified, you might be prompted to select a zone (interactive mode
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
