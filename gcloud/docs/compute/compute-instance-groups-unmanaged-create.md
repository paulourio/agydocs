# gcloud compute instance-groups unmanaged create

## NAME

gcloud compute instance-groups unmanaged create - create a Compute Engine unmanaged instance group

## SYNOPSIS

```bash
gcloud compute instance-groups unmanaged create NAME [--description=DESCRIPTION] [--zone=ZONE] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute instance-groups unmanaged create* creates a new Compute Engine unmanaged
instance group.
For example:

```bash
gcloud compute instance-groups unmanaged create \
    example-instance-group --zone us-central1-a
```

The above example creates one unmanaged instance group called
'example-instance-group' in the `_us-central1-a_` zone.

## POSITIONAL ARGUMENTS

- `NAME`

Name of the instance group to create.

## FLAGS

- `--description=DESCRIPTION`

Specifies a textual description for the unmanaged instance group.

- `--zone=ZONE`

Zone of the instance group to create. If not specified and the `_compute/zone_` property isn't set, you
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
