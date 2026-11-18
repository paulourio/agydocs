# gcloud compute network-firewall-policies update

## NAME

gcloud compute network-firewall-policies update - update a Compute Engine network firewall policy

## SYNOPSIS

```bash
gcloud compute network-firewall-policies update FIREWALL_POLICY [--description=DESCRIPTION] [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies update* is used to update network firewall policies. A network
firewall policy is a set of rules that controls access to various resources.

## EXAMPLES

To update a global network firewall policy with name `_my-policy_`,
to change the description to `_New description_`, run:

```bash
gcloud compute network-firewall-policies update my-policy \
    --description='New description' --global
```

To update a regional network firewall policy with name `_my-policy_`,
in region `_my-region_`,
to change the description to `_New description_`, run:

```bash
gcloud compute network-firewall-policies update my-policy \
    --description='New description' --region=my-region
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

name of the network firewall policy to update.

## FLAGS

- `--description=DESCRIPTION`

An optional, textual description for the network firewall policy.

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to update. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
