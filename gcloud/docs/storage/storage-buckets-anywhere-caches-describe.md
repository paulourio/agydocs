# gcloud storage buckets anywhere-caches describe

## NAME

gcloud storage buckets anywhere-caches describe - returns details of Anywhere Cache instance of a bucket

## SYNOPSIS

```bash
gcloud storage buckets anywhere-caches describe ID [--raw] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Desribes a single Anywhere Cache instance if it exists.

## EXAMPLES

The following command describes the anywhere cache instance of bucket
`_my-bucket_` having anywhere_cache_id `_my-cache-id_`:

```bash
gcloud storage buckets anywhere-caches describe \
    my-bucket/my-cache-id
```

## POSITIONAL ARGUMENTS

- `ID`

Identifier for a Anywhere Cache instance. It is a combination of bucket_name/anywhere_cache_id, For example : test-bucket/my-cache-id.

## FLAGS

- `--raw`

Shows metadata in the format returned by the API instead of standardizing it.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
