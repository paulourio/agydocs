# gcloud compute network-firewall-policies describe

## NAME

gcloud compute network-firewall-policies describe - describe a Compute Engine network firewall policy

## SYNOPSIS

```bash
gcloud compute network-firewall-policies describe FIREWALL_POLICY [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies describe* is used to describe network firewall policies. A
network firewall policy is a set of rules that controls access to various
resources.

## EXAMPLES

To describe a global network firewall policy with name `_my-policy_`, run:

```bash
gcloud compute network-firewall-policies describe my-policy \
    --global
```

To describe a regional network firewall policy with name `_my-policy_`,
in region `_my-region_`, run:

```bash
gcloud compute network-firewall-policies describe my-policy \
    --region=my-region
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

Name or fully qualified URI of the network firewall policy to retrieve. This value must be a single string identifier referencing an existing policy (for example, `prod-firewall-policy`), rather than a complex configuration string, list, or file format.

## FLAGS

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to get. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
