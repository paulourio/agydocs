# gcloud compute network-firewall-policies associations update

## NAME

gcloud compute network-firewall-policies associations update - update association between a firewall policy and a network

## SYNOPSIS

```bash
gcloud compute network-firewall-policies associations update --firewall-policy=FIREWALL_POLICY --name=NAME --priority=PRIORITY [--firewall-policy-region=FIREWALL_POLICY_REGION | --global-firewall-policy] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies associations update* is used to update network firewall policy associations. A
network firewall policy is a set of rules that controls access to various
resources.

## EXAMPLES

To update priority of association named `_my-association_` on network
firewall policy with name `_my-policy_` in region `_region-a_`, run:

```bash
gcloud compute network-firewall-policies associations update \
    --firewall-policy=my-policy --name=my-association \
    --firewall-policy-region=region-a --priority=new-priority
```

## REQUIRED FLAGS

- `--firewall-policy=FIREWALL_POLICY`

Firewall policy ID with which to update association.

- `--name=NAME`

Name of the association.

- `--priority=PRIORITY`

Priority of the association.

## OPTIONAL FLAGS

> **Argument Group:** At most one of these can be specified:

- `--firewall-policy-region=FIREWALL_POLICY_REGION`

Region of the firewall policy to update. Overrides the default *compute/region* property value for this command invocation.

- `--global-firewall-policy`

If set, the firewall policy is global.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
