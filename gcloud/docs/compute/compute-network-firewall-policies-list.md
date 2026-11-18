# gcloud compute network-firewall-policies list

## NAME

gcloud compute network-firewall-policies list - list Compute Engine network firewall policies

## SYNOPSIS

```bash
gcloud compute network-firewall-policies list [NAME ...] [--regexp=REGEXP, -r REGEXP] [--global | --regions=[REGION,...]] [--filter=EXPRESSION] [--limit=LIMIT] [--page-size=PAGE_SIZE] [--sort-by=[FIELD,...]] [--uri] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud compute network-firewall-policies list* is used to list network firewall policies. A network
firewall policy is a set of rules that controls access to various resources.

## EXAMPLES

To list global network firewall policies under project
`_my-project_`, run:

```bash
gcloud compute network-firewall-policies list \
    --project=my-project --global
```

To list regional network firewall policies under project
`_my-project_`, specify a list of regions with `_--regions_`:

```bash
gcloud compute network-firewall-policies list \
    --project=my-project --regions="region-a, region-b"
```

To list all global and regional network firewall policies under project
`_my-project_`, omit `_--global_` and `_--regions_`:

```bash
gcloud compute network-firewall-policies list --project=my-project
```

## POSITIONAL ARGUMENTS

- [_NAME_ ...]

(DEPRECATED) If provided, show details for the specified names and/or URIs of resources.

Argument `NAME` is deprecated. Use `--filter="name=( 'NAME' ... )"` instead.

## FLAGS

- **--regexp**=_REGEXP_, **-r** _REGEXP_

(DEPRECATED)         Regular expression to filter the names of the results  on. Any names
        that do not match the entire regular expression will be filtered out.

Flag `--regexp` is deprecated. Use `--filter="name~'REGEXP'"` instead.

> **Argument Group:** At most one of these can be specified:

- `--global`

If provided, only global resources are shown.

- `--regions=[REGION,...]`

If provided, only regional resources are shown. If arguments are provided, only resources from the given regions are shown.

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

- `--uri`

Print a list of resource URIs instead of the default output, and change the
command output to a list of URIs. If this flag is used with *--format*,
the formatting is applied on this URI list. To display URIs alongside other
keys instead, use the *uri()* transform.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
