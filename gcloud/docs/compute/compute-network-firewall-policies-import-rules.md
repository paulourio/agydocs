# gcloud compute network-firewall-policies import-rules

## NAME

gcloud compute network-firewall-policies import-rules - import a Compute Engine network firewall policy rules

## SYNOPSIS

```bash
gcloud compute network-firewall-policies import-rules FIREWALL_POLICY [--source=SOURCE] [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Imports Firewall Policy rules configuration from a file.

## EXAMPLES

Firewall Policy rules can be imported by running:

```bash
gcloud compute network-firewall-policies import-rules \
    FIREWALL_POLICY --source=<path-to-file> --global
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

Name or fully qualified URI of the network firewall policy to which the rules are imported. This positional argument accepts a single string identifier referencing an existing policy, explicitly distinguishing it from a file path or complex configuration map.

## FLAGS

- `--source=SOURCE`

Path to a YAML file containing configuration export data.
          Alternatively, you may omit this flag to read from standard input. For a schema describing the export/import format, see:
          $CLOUDSDKROOT/lib/googlecloudsdk/schemas/compute/v1/FirewallPolicy.yaml.

      Note: $CLOUDSDKROOT represents the Google Cloud CLI's installation directory.

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to import-rules. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
