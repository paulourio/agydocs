# gcloud compute routers nats rules list

## NAME

gcloud compute routers nats rules list - lists the NATs on a Compute Engine router

## SYNOPSIS

```bash
gcloud compute routers nats rules list --nat=NAT --router=ROUTER [--region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute routers nats rules list* is used to list the Rule on a Compute Engine NAT.

## EXAMPLES

To list all Rules in Nat `_n1_` in router `_r1_` in region `_us-central1_`,
run:

```bash
gcloud compute routers nats rules list --nat=n1 --router=r1 \
  --region=us-central1.
```

## REQUIRED FLAGS

- `--nat=NAT`

Name of the NAT that contains the Rule

- `--router=ROUTER`

Router to use for NAT.

## OPTIONAL FLAGS

- `--region=REGION`

Region of the NAT containing the Rules to list. If not specified, you might be prompted to select a region (interactive mode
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
