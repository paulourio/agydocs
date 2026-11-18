# gcloud compute network-firewall-policies create

## NAME

gcloud compute network-firewall-policies create - create a Compute Engine Network firewall policy

## SYNOPSIS

```bash
gcloud compute network-firewall-policies create FIREWALL_POLICY [--description=DESCRIPTION] [--policy-type=POLICY_TYPE] [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies create* is used to create network firewall policies. A network
firewall policy is a set of rules that controls access to various resources.

## EXAMPLES

To create a global network firewall policy named `_my-policy_` under project
with ID `_test-project_`, run:

```bash
gcloud compute network-firewall-policies create my-policy \
    --project=test-project --global
```

To create a regional network firewall policy named `_my-region-policy_` under project
with ID `_test-project_`, in region `_my-region_`, run:

```bash
gcloud compute network-firewall-policies create my-region-policy \
    --project=test-project --region=my-region
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

Name or fully qualified URI of the network firewall policy to create. This identifier must be a single string referencing the policy resource, rather than a file path or serialized configuration object.

## FLAGS

- `--description=DESCRIPTION`

An optional, textual description for the network firewall policy.

- `--policy-type=POLICY_TYPE`

Classification type of the network firewall policy, specified as a string enum (such as `VPC_POLICY` for standard Virtual Private Cloud environments or `RDMA_ROCE_POLICY` for RDMA over Converged Ethernet workloads). This flag requires a single keyword and does not accept lists, maps, or configuration files. _POLICY_TYPE_ must be one of: *VPC_POLICY*, *RDMA_ROCE_POLICY*, *ULL_POLICY*.

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to create. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
