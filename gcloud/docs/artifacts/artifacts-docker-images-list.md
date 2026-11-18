# gcloud artifacts docker images list

## NAME

gcloud artifacts docker images list - list Artifact Registry container images

## SYNOPSIS

```bash
gcloud artifacts docker images list [IMAGE_PATH] [--include-tags] [--occurrence-filter=OCCURRENCE_FILTER; default='kind="BUILD" OR kind="IMAGE" OR kind="DISCOVERY" OR kind="SBOM_REFERENCE"'] [--show-occurrences] [--show-occurrences-from=SHOW_OCCURRENCES_FROM; default=10] [--filter=EXPRESSION] [--limit=LIMIT] [--page-size=PAGE_SIZE] [--sort-by=[FIELD,...]] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

List all Artifact Registry container images in the specified repository or
image path.

A valid Docker repository has the format of
LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID

A valid image has the format of
LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE_PATH

To specify the maximum number of images to list, use the --limit flag.

## EXAMPLES

To list images in the default repository, as specified by the
`core/project`, `artifacts/location`, and `artifacts/repository`
properties:

```bash
gcloud artifacts docker images list
```

To list images with tags in the default repository:

```bash
gcloud artifacts docker images list --include-tags
```

To list images under repository `my-repo`, project `my-project`, in `us-central1`:

```bash
gcloud artifacts docker images list \
  us-central1-docker.pkg.dev/my-project/my-repo
```

The following command lists a maximum of five images:

```bash
gcloud artifacts docker images list \
  us-central1-docker.pkg.dev/my-project/my-repo --limit=5
```

## POSITIONAL ARGUMENTS

- [_IMAGE_PATH_]

An Artifact Registry repository or a container image.
If not specified, the values of the `core/project`, `artifacts/location`,
and `artifacts/repository` properties are used.

A valid docker repository has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID

A valid image has the format of
  LOCATION-docker.pkg.dev/PROJECT-ID/REPOSITORY-ID/IMAGE_PATH

## FLAGS

- `--include-tags`

If specified, tags associated with each image digest are displayed up to a maximum of 100 tags per version.

- **--occurrence-filter**=_OCCURRENCE_FILTER_; default=```'kind="BUILD" OR kind="IMAGE" OR kind="DISCOVERY" OR kind="SBOM_REFERENCE"'```

A filter for the occurrences which will be summarized.

- `--show-occurrences`

Show summaries of the various occurrence types.

- **--show-occurrences-from**=_SHOW_OCCURRENCES_FROM_; default=10

The number of the most recent images for which to summarize occurrences.

## LIST COMMAND FLAGS

- `--filter=EXPRESSION`

Apply a Boolean filter _EXPRESSION_ to each resource item to be listed.
If the expression evaluates `True`, then that item is listed. For more
details and examples of filter expressions, run [`gcloud topic filters`](../topic/topic-filters.md). This
flag interacts with other flags that are applied in this order: *--flatten*,
*--sort-by*, *--filter*, *--limit*.

- `--limit=LIMIT`

Maximum number of resources to list. The default is *unlimited*.
This flag interacts with other flags that are applied in this order:
*--flatten*, *--sort-by*, *--filter*, *--limit*.

- `--page-size=PAGE_SIZE`

Some services group resource list output into pages. This flag specifies
the maximum number of resources per page. The default is determined by the
service if it supports paging, otherwise it is *unlimited* (no paging).
Paging may be applied before or after *--filter* and *--limit* depending
on the service.

- `--sort-by=[FIELD,...]`

Comma-separated list of resource field key names to sort by. The
default order is ascending. Prefix a field with ``~'' for descending
order on that field. This flag interacts with other flags that are applied
in this order: *--flatten*, *--sort-by*, *--filter*, *--limit*.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
