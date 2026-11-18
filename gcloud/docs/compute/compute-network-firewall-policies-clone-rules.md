# gcloud compute network-firewall-policies clone-rules

## NAME

gcloud compute network-firewall-policies clone-rules - replace the rules of a Compute Engine network firewall policy with rules from another policy

## SYNOPSIS

```bash
gcloud compute network-firewall-policies clone-rules FIREWALL_POLICY --source-firewall-policy=SOURCE_FIREWALL_POLICY [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies clone-rules* is used to replace the rules of network firewall policies. A
 network firewall policy is a set of rules that controls access to
 various resources.

## EXAMPLES

To clone the rules of a global network firewall policy with NAME
`_my-policy_`,
from another network firewall policy with NAME
`_source-policy_`, run:

```bash
gcloud compute network-firewall-policies clone-rules my-policy \
    --source-firewall-policy=source-policy --global
```

To clone the rules of a region network firewall policy with NAME
`_my-region-policy_`, in region `_region-a_`,
from another network firewall policy with NAME
`_source-policy_`, run:

```bash
gcloud compute network-firewall-policies clone-rules \
    my-region-policy --source-firewall-policy=source-policy \
    --region=region-a
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

Name or fully qualified URI of the destination network firewall policy receiving the cloned rules. This value is a standard string identifier (not a file path or complex configuration object) that specifies the target policy where rules from the source policy are copied. The format can be a simple short name (for example, `target-policy`) or a complete resource URI.

## REQUIRED FLAGS

- `--source-firewall-policy=SOURCE_FIREWALL_POLICY`

Name or fully qualified URI of the source network firewall policy from which to copy rules. This parameter identifies the existing policy acting as the template for the clone operation and must be provided as a single contiguous string.

## OPTIONAL FLAGS

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to clone-rules. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
