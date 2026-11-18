# gcloud compute network-firewall-policies mirroring-rules describe

## NAME

gcloud compute network-firewall-policies mirroring-rules describe - describes a Compute Engine network firewall policy pakcet mirroring rule

## SYNOPSIS

```bash
gcloud compute network-firewall-policies mirroring-rules describe PRIORITY --firewall-policy=FIREWALL_POLICY --global-firewall-policy [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies mirroring-rules describe* is used to describe network firewall policy packet mirroring
rules.

## EXAMPLES

To describe a rule with priority `_10_` in a global network firewall policy
with name `_my-policy_`, run:

```bash
gcloud compute network-firewall-policies mirroring-rules \
    describe 10 --firewall-policy=my-policy --global-firewall-policy
```

## POSITIONAL ARGUMENTS

- `PRIORITY`

Priority of the rule to be described. Valid in [0, 2147483547].

## REQUIRED FLAGS

- `--firewall-policy=FIREWALL_POLICY`

Firewall policy ID with which to describe rule.

- `--global-firewall-policy`

Use this flag to indicate that firewall policy is global.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
