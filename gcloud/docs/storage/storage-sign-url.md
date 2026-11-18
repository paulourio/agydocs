# gcloud storage sign-url

## NAME

gcloud storage sign-url - generate a URL with embedded authentication that can be used by anyone

## SYNOPSIS

```bash
gcloud storage sign-url URL [URL ...] [--duration=DURATION, -d DURATION; default=3600] [--headers=[KEY=VALUE,...]] [--http-verb=HTTP_VERB, -m HTTP_VERB; default="GET"] [--path-style-url] [--private-key-file=PRIVATE_KEY_FILE] [--private-key-password=PRIVATE_KEY_PASSWORD, -p PRIVATE_KEY_PASSWORD] [--query-params=[KEY=VALUE,...]] [--region=REGION, -r REGION] [GCLOUD_WIDE_FLAG ...]
```

## DESCRIPTION

*gcloud storage sign-url* will generate a signed URL that embeds authentication data so
the URL can be used by someone who does not have a Google account. Use the
global `_--impersonate-service-account_` flag to specify the service
account that will be used to sign the specified URL or authenticate with
a service account directly. Otherwise, a service account key is required.
Please see the [Signed URLs documentation](https://cloud.google.com/storage/docs/access-control/signed-urls)
for background about signed URLs.

Note, `gcloud storage sign-url` does not support operations on sub-directories. For
example, unless you have an object named `some-directory/` stored inside
the bucket `some-bucket`, the following command returns an error:
`gcloud storage sign-url gs://some-bucket/some-directory/`.

## EXAMPLES

To create a signed url for downloading an object valid for 10 minutes with
the credentials of an impersonated service account:

```bash
gcloud storage sign-url gs://my-bucket/file.txt --duration=10m \
    --impersonate-service-account=sa@my-project.iam.gserviceaccount.\
```

  com

To create a signed url that will bill to my-billing-project when already
authenticated as a service account:

```bash
gcloud storage sign-url gs://my-bucket/file.txt \
    --query-params=userProject=my-billing-project
```

To create a signed url, valid for one hour, for uploading a plain text
file via HTTP PUT:

```bash
gcloud storage sign-url gs://my-bucket/file.txt --http-verb=PUT \
    --duration=1h --headers=content-type=text/plain \
    --impersonate-service-account=sa@my-project.iam.gserviceaccount.\
```

  com

To create a signed URL that initiates a resumable upload for a plain text
file using a private key file:

```bash
gcloud storage sign-url gs://my-bucket/file.txt --http-verb=POST \
    --headers=x-goog-resumable=start,content-type=text/plain \
    --private-key-file=key.json
```

## POSITIONAL ARGUMENTS

- _URL_ [_URL_ ...]

The URLs to be signed. May contain wildcards.

## FLAGS

- **--duration**=_DURATION_, **-d** _DURATION_; default=3600

Specifies the duration that the signed url should be valid for,
default duration is 1 hour. For example 10s for 10 seconds.
See [`gcloud topic datetimes`](../topic/topic-datetimes.md) for information on duration formats.

The max duration allowed is 12 hours. This limitation exists because
the system-managed key used to sign the URL may not remain valid
after 12 hours.

Alternatively, the max duration allowed is 7 days when signing with
either the `_--private-key-file_` flag or an account that authorized
with `_gcloud auth activate-service-account_`.

- `--headers=[KEY=VALUE,...]`

Specifies the headers to be used in the signed request.
Possible headers are listed in the XML API's documentation:
https://cloud.google.com/storage/docs/xml-api/reference-headers#headers

- **--http-verb**=_HTTP_VERB_, **-m** _HTTP_VERB_; default="GET"

Specifies the HTTP verb to be authorized for use with the signed
URL, default is GET. When using a signed URL to start
a resumable upload session, you will need to specify the
`_x-goog-resumable:start_` header in the request or else signature
validation will fail.

- `--path-style-url`

Generate path-style signed URL.

By default, virtual hosted-style signed URL is generated, except for
[domain-named buckets](https://cloud.google.com/storage/docs/domain-name-verification).
Use this flag to force the generation of path-style signed URL.
Signed URL generated for domain-named buckets is always path-style.
Learn more about the two URL styles
[here](https://cloud.google.com/storage/docs/request-endpoints#xml-api).

- `--private-key-file=PRIVATE_KEY_FILE`

The service account private key used to generate the cryptographic
signature for the generated URL. Must be in PKCS12 or JSON format.
If encrypted, will prompt for the passphrase used to protect the
private key file (default `_notasecret_`).

Note: Service account keys are a security risk if not managed
correctly. Review [best practices for managing service account keys](https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys)
before using this option.

- **--private-key-password**=_PRIVATE_KEY_PASSWORD_, **-p** _PRIVATE_KEY_PASSWORD_

Specifies the PRIVATE_KEY_FILE password instead of prompting.

- `--query-params=[KEY=VALUE,...]`

Specifies the query parameters to be used in the signed request.
Possible query parameters are listed in the XML API's documentation:
https://cloud.google.com/storage/docs/xml-api/reference-headers#query

- **--region**=_REGION_, **-r** _REGION_

Specifies the region in which the resources for which you are
creating signed URLs are stored.

Default value is `_auto_` which will cause gcloud storage sign-url to fetch the
region for the resource. When auto-detecting the region, the current
user's credentials, not the credentials from PRIVATE_KEY_FILE,
are used to fetch the bucket's metadata.

## GCLOUD WIDE FLAGS

These flags are available to all commands: --access-token-file, --account, --billing-project, --configuration, --flags-file, --flatten, --format, --help, --impersonate-service-account, --log-http, --project, --quiet, --trace-token, --user-output-enabled, --verbosity.

Run *`gcloud help` for details.
