# gcloud compute network-firewall-policies mirroring-rules delete

## NAME

gcloud compute network-firewall-policies mirroring-rules delete - deletes a Compute Engine network firewall policy packet mirroirng rule

## SYNOPSIS

```bash
gcloud compute network-firewall-policies mirroring-rules delete PRIORITY --firewall-policy=FIREWALL_POLICY --global-firewall-policy [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies mirroring-rules delete* is used to delete network firewall policy packet mirroring rules.

## EXAMPLES

To delete a rule with priority `_10_` in a global network firewall policy
with name `_my-policy_`, run:

```bash
gcloud compute network-firewall-policies mirroring-rules delete \
    10 --firewall-policy=my-policy --global-firewall-policy
```

## POSITIONAL ARGUMENTS

- `PRIORITY`

Priority of the rule to be deleted. Valid in [0, 2147483547].

## REQUIRED FLAGS

- `--firewall-policy=FIREWALL_POLICY`

Name of the network firewall policy containing the mirroring rule to be deleted (for example, `my-policy`). This flag requires a single string value identifying the parent policy resource from which the target rule is removed.

- `--global-firewall-policy`

Indicate that the target network firewall policy operates at the global scope. When specified, this flag directs the command to delete the mirroring rule from the global network firewall policy specified by `--firewall-policy`.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
