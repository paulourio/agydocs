# gcloud run services replace

## NAME

gcloud run services replace - create or replace a service from a YAML service specification

## SYNOPSIS

```bash
gcloud run services replace [FILE] [--async] [--dry-run] [--endpoint-mode=ENDPOINT_MODE] [--region=REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Creates or replaces a service from a YAML service specification.

## EXAMPLES

To replace the specification for a service defined in myservice.yaml

```bash
gcloud run services replace myservice.yaml
```

## POSITIONAL ARGUMENTS

- [_FILE_]

The absolute path to the YAML file with a Knative service definition for the service to update or deploy. Defaults to `service.yaml` if not specified.

## FLAGS

- `--async`

Return immediately, without waiting for the operation in progress to
complete.

- `--dry-run`

If set to true, only validates the configuration. The configuration is not applied.

- `--endpoint-mode=ENDPOINT_MODE`

Specifies endpoint mode for a given command. Regional endpoints
provide enhanced data residency and reliability by ensuring your
request is handled entirely within the specified Google Cloud region.
This differs from global endpoints, which may process parts of the
request outside the target region. Overrides the default *regional/endpoint_mode* property value for this command invocation. _ENDPOINT_MODE_ must be one of:

- **global**: (Default) Use global rather than regional endpoints.
- **regional**: Only use regional endpoints. An error will be raised if a regional endpoint is not available for a given command.
- **regional-preferred**: Use regional endpoints when available, otherwise use global endpoints. Recommended for most users.
:::

- `--region=REGION`

Region in which the resource can be found. Alternatively, set the property [run/region].

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.

## REGIONAL ENDPOINTS

This command supports regional endpoints. To use regional endpoints for this command, use the `--endpoint-mode=regional-preferred` flag. To use regional endpoints by default, run `[`gcloud config set`](../config/config-set.md)  regional/endpoint_mode regional-preferred`.
