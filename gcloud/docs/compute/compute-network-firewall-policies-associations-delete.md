# gcloud compute network-firewall-policies associations delete

## NAME

gcloud compute network-firewall-policies associations delete - delete a new association between a firewall policy and an network or folder resource

## SYNOPSIS

```bash
gcloud compute network-firewall-policies associations delete --firewall-policy=FIREWALL_POLICY --name=NAME [--firewall-policy-region=FIREWALL_POLICY_REGION | --global-firewall-policy] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies associations delete* is used to delete network firewall policy associations. An
network firewall policy is a set of rules that controls access to various
resources.

## EXAMPLES

To delete an association from a global network firewall policy with NAME
`_my-policy_` and association name `_my-association_`, run:

```bash
gcloud compute network-firewall-policies associations delete \
    --firewall-policy=my-policy --name=my-association \
    --global-firewall-policy
```

To delete an association from a regional network firewall policy with NAME
`_my-policy_` in region `_region-a_` and association name
`_my-association_`, run:

```bash
gcloud compute network-firewall-policies associations delete \
    --firewall-policy=my-policy --name=my-association \
    --firewall-policy-region=region-a
```

## REQUIRED FLAGS

- `--firewall-policy=FIREWALL_POLICY`

Name of the network firewall policy from which to delete the association. This value explicitly identifies the target network firewall policy whose link to a resource, such as a VPC network, is being removed (for example, `my-policy`).

- `--name=NAME`

Name of the association to delete.

## OPTIONAL FLAGS

> **Argument Group:** At most one of these can be specified:

- `--firewall-policy-region=FIREWALL_POLICY_REGION`

Google Cloud region string (for example, `us-central1`) of the network firewall policy whose association is being deleted. This value explicitly identifies the geographic location of the firewall policy and overrides any default `compute/region` property value configured for this command invocation.

- `--global-firewall-policy`

Indicate that the referenced network firewall policy is global in scope. When specified, the command targets and deletes the association from a global network firewall policy rather than a regional one. This flag is mutually exclusive with `--firewall-policy-region`.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
