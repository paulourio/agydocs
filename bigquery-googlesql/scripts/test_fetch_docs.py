"""Unit tests for BigQuery Documentation Fetcher and Link Rewriter (fetch_docs.py)."""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from fetch_docs import (
    DEFAULT_CATALOG,
    build_url_mapping,
    categorize_path,
    generate_index,
    generate_index_markdown,
    mask_code_blocks,
    normalize_doc_path,
    rewrite_links,
    unmask_code_blocks,
)


class TestBigQueryDocFetcher(unittest.TestCase):
    def test_normalize_doc_path(self) -> None:
        cases = [
            (
                "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax.md.txt",
                "/bigquery/docs/reference/standard-sql/query-syntax",
            ),
            (
                "https://cloud.google.com/bigquery/docs/reference/standard-sql/pipe-syntax",
                "/bigquery/docs/reference/standard-sql/pipe-syntax",
            ),
            (
                "/bigquery/docs/information-schema-tables.md.txt",
                "/bigquery/docs/information-schema-tables",
            ),
            (
                "/bigquery/docs/reference/standard-sql/conversion_rules/",
                "/bigquery/docs/reference/standard-sql/conversion_rules",
            ),
            (
                "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/subqueries#concepts",
                "/bigquery/docs/reference/standard-sql/subqueries",
            ),
        ]
        for inp, expected in cases:
            with self.subTest(inp=inp):
                self.assertEqual(normalize_doc_path(inp), expected)

    def test_categorize_path(self) -> None:
        self.assertEqual(
            categorize_path("/bigquery/docs/reference/standard-sql/query-syntax"),
            "standard-sql",
        )
        self.assertEqual(
            categorize_path("/bigquery/docs/reference/standard-sql/pipe-syntax"),
            "standard-sql",
        )
        self.assertEqual(
            categorize_path(
                "/bigquery/docs/reference/standard-sql/geography_functions"
            ),
            "standard-sql",
        )
        self.assertEqual(
            categorize_path(
                "/bigquery/docs/reference/standard-sql/bigqueryml-syntax-create"
            ),
            "bigqueryml",
        )
        self.assertEqual(
            categorize_path(
                "/bigquery/docs/reference/standard-sql/bigqueryml-syntax-predict"
            ),
            "bigqueryml",
        )
        self.assertEqual(
            categorize_path("/bigquery/docs/information-schema-tables"),
            "information-schema",
        )
        self.assertEqual(
            categorize_path("/bigquery/docs/information-schema-jobs"),
            "information-schema",
        )
        self.assertEqual(
            categorize_path(
                "/bigquery/docs/reference/standard-sql/graph-query-statements"
            ),
            "graph",
        )
        self.assertEqual(
            categorize_path(
                "/bigquery/docs/reference/standard-sql/graph-gql-functions"
            ),
            "graph",
        )
        self.assertEqual(categorize_path("/bigquery/docs/graph-iso-standards"), "graph")
        self.assertEqual(
            categorize_path("/bigquery/docs/reference/system-procedures"), "system"
        )
        self.assertEqual(
            categorize_path("/bigquery/docs/reference/system-variables"), "system"
        )
        self.assertEqual(
            categorize_path("/bigquery/docs/reference/bq-cli-reference"), "system"
        )

    def test_code_block_masking(self) -> None:
        sample = """Prose before
```sql
SELECT 'https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax' AS url;
```
Middle prose with `inline_code_url` and `[nested](brackets)`.
````markdown
Fenced 4-backtick block with [link](https://example.com)
````
~~~yaml
key: val
~~~
Prose after"""
        masked, blocks = mask_code_blocks(sample)
        self.assertNotIn("SELECT 'https://docs.cloud.google.com", masked)
        self.assertNotIn("inline_code_url", masked)
        self.assertNotIn("Fenced 4-backtick", masked)

        unmasked = unmask_code_blocks(masked, blocks)
        self.assertEqual(unmasked, sample)

    def test_rewrite_links_including_cloud_google_com_alias(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            base = Path(tmpdir)
            sql_file = base / "standard-sql" / "query-syntax.md"
            pipe_file = base / "standard-sql" / "pipe-syntax.md"
            graph_file = base / "graph" / "graph-sql-queries.md"
            info_file = base / "information-schema" / "information-schema-tables.md"

            url_to_path = {
                "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax": sql_file,
                "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/pipe-syntax": pipe_file,
                "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/graph-sql-queries": graph_file,
                "https://docs.cloud.google.com/bigquery/docs/information-schema-tables": info_file,
            }

            content = """# Query Syntax

1. Internal self-anchor: [Aliases](https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax#implicit_aliases)
2. Same category: [Pipe Syntax](https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/pipe-syntax#from_queries)
3. Cross category via cloud.google.com: [Graph Queries](https://cloud.google.com/bigquery/docs/reference/standard-sql/graph-sql-queries#graph_table_operator)
4. Info Schema: [Tables View](/bigquery/docs/information-schema-tables)
5. Relative doc link: [Pipe Guide](pipe-syntax#pipes)
6. External link: [Google](https://google.com)
7. HTML tag: <a href="https://cloud.google.com/bigquery/docs/reference/standard-sql/pipe-syntax">HTML Pipe</a>
8. Reference link:
[ref1]: https://docs.cloud.google.com/bigquery/docs/information-schema-tables "Table info"

```sql
-- URL inside code block MUST be preserved:
SELECT * FROM `docs.cloud.google.com/bigquery/docs/reference/standard-sql/pipe-syntax`;
```
"""
            page_url = "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax"
            rewritten, count = rewrite_links(content, page_url, sql_file, url_to_path)

            self.assertGreater(count, 0)
            self.assertIn("[Aliases](#implicit_aliases)", rewritten)
            self.assertIn("[Pipe Syntax](pipe-syntax.md#from_queries)", rewritten)
            self.assertIn(
                "[Graph Queries](../graph/graph-sql-queries.md#graph_table_operator)",
                rewritten,
            )
            self.assertIn(
                "[Tables View](../information-schema/information-schema-tables.md)",
                rewritten,
            )
            self.assertIn("[Pipe Guide](pipe-syntax.md#pipes)", rewritten)
            self.assertIn("[Google](https://google.com)", rewritten)
            self.assertIn('<a href="pipe-syntax.md">HTML Pipe</a>', rewritten)
            self.assertIn(
                '[ref1]: ../information-schema/information-schema-tables.md "Table info"',
                rewritten,
            )
            self.assertIn(
                "SELECT * FROM `docs.cloud.google.com/bigquery/docs/reference/standard-sql/pipe-syntax`;",
                rewritten,
            )

    def test_build_url_mapping(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            base = Path(tmpdir)
            catalog = {
                "standard-sql": ["/bigquery/docs/reference/standard-sql/query-syntax"],
                "bigqueryml": [
                    "/bigquery/docs/reference/standard-sql/bigqueryml-syntax-create"
                ],
            }

            cat_map = build_url_mapping(catalog, base, layout="category")
            self.assertEqual(
                cat_map[
                    "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax"
                ],
                base / "standard-sql" / "query-syntax.md",
            )
            self.assertEqual(
                cat_map[
                    "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/bigqueryml-syntax-create"
                ],
                base / "bigqueryml" / "bigqueryml-syntax-create.md",
            )

            mir_map = build_url_mapping(catalog, base, layout="mirror")
            self.assertEqual(
                mir_map[
                    "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax"
                ],
                base
                / "bigquery"
                / "docs"
                / "reference"
                / "standard-sql"
                / "query-syntax.md",
            )

            flat_map = build_url_mapping(catalog, base, layout="flat")
            self.assertEqual(
                flat_map[
                    "https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/query-syntax"
                ],
                base / "query-syntax.md",
            )

    def test_catalog_contains_all_user_requested_urls(self) -> None:
        required_slugs = [
            "query-syntax",
            "pipe-syntax",
            "data-types",
            "lexical",
            "conversion_rules",
            "format-elements",
            "collation-concepts",
            "text-analysis",
            "functions-reference",
            "aggregate-function-calls",
            "window-function-calls",
            "operators",
            "subqueries",
            "functions-all",
            "window-functions",
            "data-definition-language",
            "data-manipulation-language",
            "dml-syntax",
            "data-control-language",
            "procedural-language",
            "export-statements",
            "load-statements",
            "debugging-statements",
            "bq-cli-reference",
            "system-procedures",
            "system-variables",
        ]
        all_paths = [p for paths in DEFAULT_CATALOG.values() for p in paths]
        all_slugs = {p.split("/")[-1] for p in all_paths}

        for slug in required_slugs:
            with self.subTest(slug=slug):
                self.assertIn(slug, all_slugs)

    def test_generate_index_and_readme_markdown(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            base = Path(tmpdir)
            (base / "standard-sql").mkdir(parents=True)
            (base / "standard-sql" / "query-syntax.md").write_text(
                "# Query syntax\n\nGoogleSQL query syntax.\n", encoding="utf-8"
            )
            (base / "bigqueryml").mkdir(parents=True)
            (base / "bigqueryml" / "bigqueryml-syntax-ai-generate.md").write_text(
                "# The AI.GENERATE function\n\nFoundation inference.\n",
                encoding="utf-8",
            )

            catalog = {
                "standard-sql": ["/bigquery/docs/reference/standard-sql/query-syntax"],
                "bigqueryml": [
                    "/bigquery/docs/reference/standard-sql/bigqueryml-syntax-ai-generate"
                ],
            }
            url_map = build_url_mapping(catalog, base, layout="category")
            readme_md = generate_index_markdown(catalog, url_map, base)
            self.assertIn(
                "# Official Google Cloud BigQuery Documentation Reference", readme_md
            )
            self.assertIn("standard-sql/query-syntax.md", readme_md)

            idx_file = generate_index(base, catalog)
            self.assertTrue(idx_file.is_file())
            idx_text = idx_file.read_text(encoding="utf-8")
            self.assertIn("# BigQuery Offline Documentation Topic Index", idx_text)
            self.assertIn("- [Query syntax](standard-sql/query-syntax.md)", idx_text)
            self.assertIn(
                "- [The AI.GENERATE function](bigqueryml/bigqueryml-syntax-ai-generate.md)",
                idx_text,
            )
            self.assertNotIn("https://docs.cloud.google.com", idx_text)


if __name__ == "__main__":
    unittest.main()
