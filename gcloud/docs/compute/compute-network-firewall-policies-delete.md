# gcloud compute network-firewall-policies delete

## NAME

gcloud compute network-firewall-policies delete - delete a Compute Engine network firewall policy

## SYNOPSIS

```bash
gcloud compute network-firewall-policies delete FIREWALL_POLICY [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies delete* is used to delete network firewall policies. A network
firewall policy is a set of rules that controls access to various resources.

## EXAMPLES

To delete a global network firewall policy with name `_my-policy_`, run:

```bash
gcloud compute network-firewall-policies delete my-policy --global
```

To delete a regional network firewall policy with name `_my-policy_`,
in region `_my-region_`, run:

```bash
gcloud compute network-firewall-policies delete my-policy \
    --region=my-region
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

Name of the network firewall policy to delete. This must be specified as a standard short name string containing only lowercase letters, numbers, and hyphens (for example, `my-firewall-policy`), or as a fully qualified resource URI. Deletion fails if the policy is currently associated with any VPC networks; all network associations must be removed before the policy can be deleted.

## FLAGS

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to delete. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
