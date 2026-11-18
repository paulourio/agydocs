#!/usr/bin/env python3
"""
Unit tests for Google Cloud CLI Documentation Fetcher and Link Rewriter (fetch_docs.py).
"""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from fetch_docs import (
    categorize_path,
    convert_calliope_markdown_to_gfm,
    convert_raw_help_to_markdown,
    generate_index_markdown,
    mask_code_blocks,
    normalize_doc_path,
    rewrite_links,
    unmask_code_blocks,
)


class TestGcloudDocFetcher(unittest.TestCase):
    def test_normalize_doc_path(self) -> None:
        cases = [
            (
                "https://cloud.google.com/sdk/gcloud/reference/compute/instances/create",
                "compute/instances/create",
            ),
            (
                "https://docs.cloud.google.com/sdk/gcloud/reference/run/worker-pools/deploy",
                "run/worker-pools/deploy",
            ),
            (
                "https://cloud.google.com/sdk/gcloud/reference/topic/filters.html",
                "topic/filters",
            ),
            (
                "/sdk/gcloud/reference/container/clusters/create.md.txt",
                "container/clusters/create",
            ),
            ("sdk/gcloud/reference/auth/login", "auth/login"),
            ("gcloud/secrets/versions/access", "secrets/versions/access"),
            ("gcloud.compute.instances.list", "compute/instances/list"),
            ("gcloud.topic.formats", "topic/formats"),
            ("compute/disks/create/", "compute/disks/create"),
        ]
        for inp, expected in cases:
            with self.subTest(inp=inp):
                self.assertEqual(normalize_doc_path(inp), expected)

    def test_categorize_path(self) -> None:
        self.assertEqual(categorize_path("topic/filters"), "topic")
        self.assertEqual(categorize_path("compute/instances/create"), "compute")
        self.assertEqual(categorize_path("container/clusters/create-auto"), "container")
        self.assertEqual(categorize_path("run/deploy"), "run")
        self.assertEqual(categorize_path("storage/buckets/create"), "storage")
        self.assertEqual(categorize_path("iam/service-accounts/keys/create"), "iam")
        self.assertEqual(categorize_path("secrets/versions/access"), "secrets")
        self.assertEqual(categorize_path("kms/keys/create"), "kms")
        self.assertEqual(categorize_path("spanner/databases/ddl/update"), "spanner")
        self.assertEqual(categorize_path("artifacts/repositories/create"), "artifacts")
        self.assertEqual(categorize_path("sql/instances/create"), "sql")
        self.assertEqual(categorize_path("unknown/command"), "general")

    def test_code_block_masking(self) -> None:
        sample = """Prose before code block
```bash
gcloud compute instances list --filter="zone:us-central1-*"
```
Middle text with inline command `gcloud topic formats` and brackets [anchor](target).
~~~yaml
service: my-service
port: 8080
~~~
Final paragraph."""
        masked, blocks = mask_code_blocks(sample)
        self.assertNotIn("gcloud compute instances list", masked)
        self.assertNotIn("`gcloud topic formats`", masked)
        self.assertNotIn("service: my-service", masked)

        unmasked = unmask_code_blocks(masked, blocks)
        self.assertEqual(unmasked, sample)

    def test_convert_calliope_markdown_to_gfm(self) -> None:
        raw_calliope = """# GCLOUD_SECRETS_VERSIONS_ACCESS(1)

## NAME

gcloud secrets versions access - access a secret version's data

## SYNOPSIS

`gcloud secrets versions access` (_VERSION_ : *--secret*=_SECRET_) [_GCLOUD_WIDE_FLAG ..._]

## DESCRIPTION

Access the data for the specified secret version.
+
Additional paragraph after AsciiDoc continuation.

## EXAMPLES

Access version 123:

  $ gcloud secrets versions access 123 \\
      --secret=my-secret

## POSITIONAL ARGUMENTS

:: Version resource - Numeric secret version.

_VERSION_:::
ID of the version.

*--secret*=_SECRET_:::
The secret of the version.
"""
        gfm = convert_calliope_markdown_to_gfm(
            raw_calliope, "gcloud secrets versions access"
        )
        self.assertTrue(gfm.startswith("# gcloud secrets versions access\n"))
        self.assertTrue(gfm.endswith("\n"))
        self.assertIn(
            "```bash\ngcloud secrets versions access (VERSION : --secret=SECRET) [GCLOUD_WIDE_FLAG ...]\n```",
            gfm,
        )
        self.assertIn(
            "```bash\ngcloud secrets versions access 123 \\\n    --secret=my-secret\n```",
            gfm,
        )
        self.assertIn(
            "> **Argument Group:** Version resource - Numeric secret version.", gfm
        )
        self.assertIn("- `VERSION`", gfm)
        self.assertIn("- `--secret=SECRET`", gfm)
        self.assertNotIn("\n+\n", gfm)

    def test_convert_raw_help_no_mid_sentence_h3_or_indented_prose(self) -> None:
        raw_help = """NAME
    gcloud topic filters - resource filters supplementary help

SYNOPSIS
    gcloud topic filters [GCLOUD_WIDE_FLAG ...]

DESCRIPTION
    To authorize gcloud to access Google Cloud using an existing service
    account while also specifying a project, run:

  Filter Expressions

    A filter expression is a Boolean function.
"""
        md = convert_raw_help_to_markdown(raw_help, "gcloud topic filters")
        self.assertIn("# gcloud topic filters", md)
        self.assertIn("### Filter Expressions", md)
        # Wrapped prose must NOT become an H3 heading or 4-space indented code block
        self.assertNotIn("### To authorize gcloud", md)
        self.assertIn(
            "To authorize gcloud to access Google Cloud using an existing service\naccount while",
            md,
        )
        self.assertTrue(md.endswith("\n"))

    def test_rewrite_links_shields_h1_and_code_blocks(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            base = Path(tmpdir)
            filter_file = base / "topic" / "topic-filters.md"
            format_file = base / "topic" / "topic-formats.md"
            instance_file = base / "compute" / "compute-instances-list.md"
            filter_file.parent.mkdir(parents=True, exist_ok=True)
            instance_file.parent.mkdir(parents=True, exist_ok=True)

            doc_mapping = {
                "topic/filters": filter_file,
                "topic/formats": format_file,
                "compute/instances/list": instance_file,
            }

            content = """# gcloud topic filters

Refer to gcloud topic formats and link:gcloud/compute/instances/list[gcloud compute instances list].
Self mention gcloud topic filters and *link:gcloud[gcloud]* must not self-link.
Empty anchor: [](https://cloud.google.com/sdk/docs/authorizing)
Empty docs.cloud ref: [](https://docs.cloud.google.com/sdk/gcloud/reference/topic/formats#transforms)
Also see [Compute Instances](https://cloud.google.com/sdk/gcloud/reference/compute/instances/list#flags).
Also see [Docs Host Instances](https://docs.cloud.google.com/sdk/gcloud/reference/compute/instances/list#examples).
```bash
gcloud topic formats
```
"""
            rewritten = rewrite_links(content, filter_file, doc_mapping)
            # H1 header must remain plain `# gcloud topic filters` (never self-linked!)
            self.assertTrue(rewritten.startswith("# gcloud topic filters\n"))
            self.assertIn("[`gcloud topic formats`](topic-formats.md)", rewritten)
            self.assertIn(
                "[`gcloud compute instances list`](../compute/compute-instances-list.md)",
                rewritten,
            )
            self.assertIn("`gcloud`", rewritten)
            self.assertNotIn("link:gcloud", rewritten)
            self.assertIn("<https://cloud.google.com/sdk/docs/authorizing>", rewritten)
            self.assertIn(
                "[`gcloud topic formats`](topic-formats.md#transforms)",
                rewritten,
            )
            self.assertIn(
                "[Compute Instances](../compute/compute-instances-list.md#flags)",
                rewritten,
            )
            self.assertIn(
                "[Docs Host Instances](../compute/compute-instances-list.md#examples)",
                rewritten,
            )
            self.assertIn("```bash\ngcloud topic formats\n```", rewritten)
            self.assertTrue(rewritten.endswith("\n"))

    def test_generate_index_markdown(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            base = Path(tmpdir)
            doc_mapping = {
                "compute/instances/create": base
                / "compute"
                / "compute-instances-create.md",
                "storage/buckets/create": base
                / "storage"
                / "storage-buckets-create.md",
                "topic/filters": base / "topic" / "topic-filters.md",
            }
            index = generate_index_markdown(base, doc_mapping, sdk_version="594.0.0")
            self.assertIn("# Google Cloud CLI Documentation Catalog", index)
            self.assertIn("SDK Version: 594.0.0 | Total Documents: 3", index)
            self.assertIn("### COMPUTE", index)
            self.assertIn("### STORAGE", index)
            self.assertIn("### TOPIC", index)
            self.assertIn("`gcloud compute instances create`", index)
            self.assertTrue(index.endswith("\n"))


if __name__ == "__main__":
    unittest.main()
