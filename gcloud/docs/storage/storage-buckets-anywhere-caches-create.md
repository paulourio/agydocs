# gcloud storage buckets anywhere-caches create

## NAME

gcloud storage buckets anywhere-caches create - create Anywhere Cache instances for a bucket

## SYNOPSIS

```bash
gcloud storage buckets anywhere-caches create URL_ _ZONE [ZONE ...] [--[no-]enable-ingest-on-write] [--ttl=TTL] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

Create Anywhere Cache instances.
Only one cache instance per zone can be created for each bucket.

## EXAMPLES

The following command creates an anywhere cache instance for bucket
in `_asia-south2-b_` zone:

```bash
gcloud storage buckets anywhere-caches create gs://my-bucket \
    asia-south2-b
```

The following command creates anywhere cache instances for bucket
in `_asia-south2-b_`, and `_asia-east1-a_` zone:

```bash
gcloud storage buckets anywhere-caches create gs://my-bucket \
    asia-south2-b asia-east1-a
```

The following command creates an anywhere cache instance for bucket
in `_asia-south2-b_` zone, with ttl for cache entry as 6 hours, and
admission policy as `_ADMIT_ON_SECOND_MISS_`:

```bash
gcloud storage buckets anywhere-caches create gs://my-bucket \
    asia-south2-b --ttl=6h --admission-policy='ADMIT_ON_SECOND_MISS'
```

## POSITIONAL ARGUMENTS

- `URL`

Specifies the URL of the bucket where the Anywhere Cache should be created.

- _ZONE_ [_ZONE_ ...]

Specifies the name of the zonal locations where the Anywhere Cache should be created.

## FLAGS

- `--[no-]enable-ingest-on-write`

Enables the Ingest-on-Write feature on the bucket. Use *--enable-ingest-on-write* to enable and *--no-enable-ingest-on-write* to disable.

- `--ttl=TTL`

Cache entry time-to-live. Default to 24h if not provided.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
