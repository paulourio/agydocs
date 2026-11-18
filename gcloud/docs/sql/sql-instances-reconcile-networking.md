# gcloud sql instances reconcile-networking

## NAME

gcloud sql instances reconcile-networking - reconciles network infrastructure for a Cloud SQL instance

## SYNOPSIS

```bash
gcloud sql instances reconcile-networking INSTANCE [--async] [--force] [--networks=[NETWORK,...]] [--psc-dns] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Reconciles network infrastructure (e.g. Service Connection Maps, Automated
DNS Records) for a Cloud SQL instance.

## EXAMPLES

To reconcile PSC DNS networking for a Cloud SQL instance:

```bash
gcloud sql instances reconcile-networking instance-foo --psc-dns
```

To reconcile PSC DNS networking for specific consumer VPC networks:

```bash
gcloud sql instances reconcile-networking instance-foo --psc-dns \
  --networks=projects/p1/global/networks/n1,projects/p2/global/\
```

  networks/n2

To force PSC DNS reconciliation:

```bash
gcloud sql instances reconcile-networking instance-foo --psc-dns \
  --force
```

## POSITIONAL ARGUMENTS

- `INSTANCE`

Cloud SQL instance ID.

## FLAGS

- `--async`

Return immediately, without waiting for the operation in progress to
complete.

- `--force`

Forces service connection mapping disablement and enablement during PSC networking reconciliation. Bypasses safety checks and may cause transient connectivity disruption for connected VPCs while the networking settings are reapplied.

- `--networks=[NETWORK,...]`

List of specific consumer VPC networks to reconcile, specified as full resource paths (e.g. `projects/my-consumer-project/global/networks/prod-vpc`). If omitted, reconciles all consumer networks associated with the instance.

- `--psc-dns`

Reconciles the instance's Private Service Connect (PSC) DNS records. If the DNS zones or records associated with the PSC endpoints are missing or incorrect, they will be recreated or updated.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
