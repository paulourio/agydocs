# gcloud compute network-firewall-policies associations create

## NAME

gcloud compute network-firewall-policies associations create - create a new association between a firewall policy and a network

## SYNOPSIS

```bash
gcloud compute network-firewall-policies associations create --firewall-policy=FIREWALL_POLICY --network=NETWORK [--name=NAME] [--priority=PRIORITY] [--associated-policy-to-be-replaced=ASSOCIATED_POLICY_TO_BE_REPLACED | --replace-association-on-target] [--firewall-policy-region=FIREWALL_POLICY_REGION | --global-firewall-policy] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies associations create* is used to create network firewall policy associations. A
network firewall policy is a set of rules that controls access to various
resources.

## EXAMPLES

To associate a global network firewall policy with name `_my-policy_`
to network `_my-network_` with an association named `_my-association_`, run:

```bash
gcloud compute network-firewall-policies associations create \
    --firewall-policy=my-policy --network=my-network \
    --name=my-association --global-firewall-policy
```

To associate a network firewall policy with name `_my-region-policy_` in
region `_region-a_`
to network `_my-network_` with an association named `_my-association_`, run:

```bash
gcloud compute network-firewall-policies associations create \
    --firewall-policy=my-policy --network=my-network \
    --name=my-association --firewall-policy-region=region-a
```

## REQUIRED FLAGS

- `--firewall-policy=FIREWALL_POLICY`

Name of the network firewall policy to associate with a target resource, such as a VPC network. This value must be provided as a string representing the short name of the policy (for example, `my-policy`).

- `--network=NETWORK`

Name of the network with which the association is created.

## OPTIONAL FLAGS

- `--name=NAME`

Name of the association.

- `--priority=PRIORITY`

Priority of the association.

> **Argument Group:** At most one of these can be specified:

- `--associated-policy-to-be-replaced=ASSOCIATED_POLICY_TO_BE_REPLACED`

Name of an already associated firewall policy to replace.

- `--replace-association-on-target`

By default, if you attempt to insert an association to a network that is already associated with a firewall policy the method will fail. If this is set, the existing association will be deleted at the same time that the new association is created.

> **Argument Group:** At most one of these can be specified:

- `--firewall-policy-region=FIREWALL_POLICY_REGION`

Region of the network firewall policy for which to create the association, specified as a string identifier (for example, `us-central1`). Providing this value overrides the default `compute/region` property value for this command invocation.

- `--global-firewall-policy`

Indicate that the associated network firewall policy is a global resource. When specified, the command locates the policy provided via the `--firewall-policy` flag within the global scope instead of a regional scope. This flag is mutually exclusive with `--firewall-policy-region`.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
