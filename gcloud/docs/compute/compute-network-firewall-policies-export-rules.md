# gcloud compute network-firewall-policies export-rules

## NAME

gcloud compute network-firewall-policies export-rules - export Compute Engine network firewall policy rules

## SYNOPSIS

```bash
gcloud compute network-firewall-policies export-rules FIREWALL_POLICY [--destination=DESTINATION] [--global | --region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Exports Firewall Policy rules configuration to a file.

## EXAMPLES

Firewall Policy rules can be exported by running:

```bash
gcloud compute network-firewall-policies export-rules \
    FIREWALL_POLICY --destination=<path-to-file> --global
```

## POSITIONAL ARGUMENTS

- `FIREWALL_POLICY`

Name or fully qualified URI of the network firewall policy from which to export rules. This argument accepts a single string identifier referencing an existing network firewall policy, rather than a configuration file path or list.

## FLAGS

- `--destination=DESTINATION`

Path to a YAML file where the configuration will be exported.
          Alternatively, you may omit this flag to write to standard output. For a schema describing the export/import format, see:
          $CLOUDSDKROOT/lib/googlecloudsdk/schemas/compute/v1/FirewallPolicy.yaml.

> **Argument Group:** At most one of these can be specified:

- `--global`

If set, the firewall policy is global.

- `--region=REGION`

Region of the firewall policy to export-rules. Overrides the default *compute/region* property value for this command invocation.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
