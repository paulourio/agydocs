---
name: bigquery-googlesql
description: >-
  Expert reference and tooling for Google Cloud BigQuery and GoogleSQL (ZetaSQL).
  Use this skill when the user asks to write, optimize, debug, or format BigQuery queries
  (including Classic SQL and Pipe Syntax |>), query property graphs with GQL (CREATE PROPERTY
  GRAPH, GRAPH_TABLE), write procedural SQL scripts and orchestrate multi-statement transactions
  (BEGIN...END, DECLARE, dynamic SQL EXECUTE IMMEDIATE, exception handling, system procedures
  BQ.*, system variables @@*), run model-less foundation direct inference (AI.GENERATE,
  AI.SEARCH, AI.FORECAST), compute statistical scorecard metrics (Gini, AUC, KS, PSI),
  design partitioning and clustering strategies, triage stage execution metrics (shuffle
  spills, slot starvation, data skew), train or run BigQuery ML models (CREATE MODEL, ML.PREDICT),
  execute data movement (LOAD DATA, EXPORT DATA, scheduled queries), estimate scan costs via dry
  runs, or implement Go/Python BigQuery SDK pipelines.
---

# GoogleSQL and BigQuery Engineering Skill

Google Cloud BigQuery separates multi-tenant compute from petabyte-scale storage. Distributed Borg slots process analytical queries over an external Jupiter network fabric, reading columnar data persisted on Colossus. The GoogleSQL engine executes declarative relational queries, compiling expressions into physical execution directed acyclic graphs (DAGs). This skill provides reference architectures, syntax specifications, engine internal models, optimization protocols, formatting rules, and client tooling for GoogleSQL engineering.

```sql
-- Production baseline: sargable partition filtering and explicit projection
SELECT event_id, user_id, event_ts
  FROM `telem_traffic_01_lnd.event_fact`
 WHERE event_ts >= TIMESTAMP('2026-03-01 00:00:00 UTC')
   AND event_ts < TIMESTAMP('2026-03-08 00:00:00 UTC')
```

---

## Core Engineering Invariants

Production analytical queries and schema definitions must adhere to six non-negotiable engineering invariants:

- **Strict Column Projection:** Every query must project only necessary columns. Scanning unused columns forces Capacitor to read unneeded column stripes from Colossus disk blocks, burning memory bandwidth and increasing scan costs. Wildcard projection (`SELECT *`) is permissible only when conditioned on certainty of correctness: specifically, when every schema column is verifiably required by downstream logic, or when selecting from localized intermediate structures (such as Common Table Expressions and temporary tables) where the author maintains full schema control. Conversely, `SELECT *` is strictly prohibited on external tables (BigLake, object tables, CSV/JSON, Google Sheets) due to lack of schema control and risk of uncontrolled schema drift, and on persistent warehouse tables when only a subset of attributes is needed.
- **Partition and Cluster Gating:** Analytical queries across partitioned tables must supply static or bounded partition filters in top-level `WHERE` clauses. The storage engine uses partition headers to eliminate unreferenced blocks before reading data chunks. Pruning saves budget.
- **Flattening Relational Structure and Controlling CTE Materialization:** Flatten nested derived tables (`FROM (SELECT ...)`) and inline join subqueries into sequential, single-purpose Common Table Expressions (`WITH cte AS (...)`) or linear Pipe Syntax (`|>`) pipelines so queries read from top to bottom. Because BigQuery treats CTEs as non-materialized inline views by default, referencing a complex CTE across multiple consumer branches can trigger repeated evaluation; materialize shared heavy reductions into a temporary table (`CREATE TEMP TABLE ... AS SELECT ...`) to evaluate rows once and collect fresh optimizer statistics.
- **Numeric Precision Discipline:** Store quantitative metrics in `INT64` or `FLOAT64` where exact decimal precision (such as currency) is unnecessary. The `NUMERIC` type requires 16 bytes per value and `BIGNUMERIC` requires 32 bytes per value, doubling or quadrupling memory footprint, cache line usage, and network shuffle wire transfer compared to 8-byte `INT64` or `FLOAT64` values. When projecting computed, aggregated, or transformed `FLOAT64` fields into resulting tables, chain `.ROUND(N)` onto the terminal scalar or aggregate expression (for example, `AVG(balance_amt).ROUND(2)`) to enforce sensible precision and suppress uninformative IEEE 754 noise.
- **Mitigating Key Skew in Distributed Joins:** In large-scale shuffle joins, skewed join keys concentrate disproportionate row volumes onto solitary Borg slots, generating long tail execution latency. Salting skewed keys distributes compute work uniformly across the worker pool. Prevent stragglers.
- **Universal Code Style, Readability Idioms, and Architectural Naming Compliance:** Every emitted query, routine, and DDL statement must strictly conform to [Style and Formatting Guidelines](references/style_and_formatting.md) and [Naming Conventions](references/naming_conventions.md):
  - **Left-to-Right Chained Function Calls (`.`):** Replace inside-out nested function wrappers with dot-chained calls across both scalar pipelines and post-aggregation expressions (`MAX(order_amt).ROUND(2)`, `SAFE_DIVIDE(net_amt, gross_amt).IFNULL(0.0).GREATEST(0.0).ROUND(4)`, `(customer_nm).TRIM().UPPER()`). Function-rooted chains (`MAX(x).ROUND(2)`, `FN(x).IFNULL(0)`) require no extra outer parentheses around the leading function call; bare column identifiers, arithmetic expressions, and window calls require enclosing parentheses before the first dot (`(col).TRIM()`, `(a - b).ABS()`, `(SUM(x) OVER (...)).IFNULL(0)`).
  - **Inline Local Variables (`WITH()` Expressions):** Use `WITH(var_1 AS expr_1, var_2 AS expr_2, ..., result_expr)` to bind local intermediate values within a scalar or post-aggregate expression, avoiding duplicate complex subexpressions or extra CTE layers when referencing intermediate calculations in the same `SELECT` list.
  - **Concise Filtering and Grouping Idioms:** Filter window functions in-place with `QUALIFY`, share repeated analytic frames via named `WINDOW` clauses, express conditional counts/booleans with `COUNTIF` and `LOGICAL_OR` / `LOGICAL_AND`, and use `GROUP BY ALL` to infer grouping keys from the projection list.
  - **Lexical Casing:** Keywords (`SELECT`, `FROM`, `WHERE`), data types (`INT64`, `FLOAT64`, `STRING`), built-in functions (`COUNT`, `ROUND`, `APPROX_QUANTILES`), and literals (`TRUE`, `FALSE`, `NULL`) must remain uppercase. String literals must use single quotes (`'val'`).
  - **Clause Alignment Gutter:** Primary clauses align to a right-aligned gutter starting arguments at column 8 (`SELECT `, `  FROM `, ` WHERE `, `HAVING `, `   AND `, `    OR `). Multi-line column projections indent subsequent attributes by seven spaces.
  - **Multi-Line Join Geometry:** Multi-line joins indent by seven spaces under `FROM` (`       INNER JOIN\n       table\n       ON condition`).
  - **Conditional Formatting (`CASE`):** Place `WHEN condition THEN result` on a single line, align `ELSE` with the `THEN` result column, and align `END` flush with `CASE`.
  - **Architectural Naming:** Dataset identifiers must declare domain, subdomain, and lifecycle layer (`<domain>_<subdomain>_<layer>`, such as `risk_monitoring_08_met`). Table identifiers must declare approved suffixes (`_fact`, `_dim`, `_met`, `_pred`, `_feat`, `_jnl`). Column identifiers must conclude with ISO 11179 class words (`_id`, `_bk`, `_nm`, `_dt`, `_ts`, `_amt`, `_qty`, `_val`, `_rt`, `_p`, `_ind`, `_cd`).

---

## Unified Technical Architecture and Routing Matrix

| Operational Goal / Domain | Primary Specification Link | Subsystem Scope and Core Topics |
| :--- | :--- | :--- |
| **Drafting or Refactoring Classic SQL** | [Language Reference](references/language_and_syntax.md) | 12 execution phases, `WITH()` expressions, chained calls, UNNEST, PIVOT, QUALIFY, JSON |
| **Constructing Pipe Syntax Pipelines** | [Pipe Syntax Guide](references/pipe_syntax.md) | Linear relational dataflows (`\|>`), 21 pipe operators, CTE and TVF composition |
| **Accelerating Slow or Expensive Queries** | [Query Optimization](references/query_design_and_optimization.md) | 7-phase optimization framework, CTE flattening vs materialization, BI Engine |
| **Triaging Slot Spills and Data Skew** | [Planning & Execution](references/query_planning_and_execution.md) | Borg slots, DAG repartitioning, shuffle spills to Colossus |
| **Configuring Partitions and Clusters** | [Partitioning & Clustering](references/partitioning_and_clustering_guide.md) | Sizing boundaries ($\ge 10\text{ GB}$ vs $\ge 1\text{ GB}$), column order ($C_1 \to C_4$) |
| **Training and Evaluating ML Models** | [BigQuery ML Reference](references/bigquery_ml.md) | `CREATE MODEL`, `ML.PREDICT`, `VECTOR_SEARCH`, `ARIMA_PLUS`, `TRANSFORM` |
| **Evaluating Scorecards and Risk Models** | [Scorecard & Risk Patterns](examples/scorecard_metrics.sql) | Gini coefficient, ROC-AUC, KS statistic, PSI drift, trapezoidal integration |
| **Ingesting Files, Exports & Streams** | [Data Loading & Export](references/data_loading_and_export.md) | `LOAD DATA`, `EXPORT DATA`, continuous queries, streaming exports, BigQuery DTS |
| **Creating Tables, Views, or Routines** | [DDL Reference](references/ddl_reference.md) | `CREATE TABLE`, clones, snapshots, TVFs, vector indexes, stored procedures |
| **Executing Batched Mutations or MERGE** | [DML & Transactions](references/dml_and_transactions.md) | Batched mutations, delete masks, multi-statement ACID |
| **Auditing Metadata and Compute Billing** | [INFORMATION_SCHEMA](references/information_schema_reference.md) | System views, job timelines, table storage footprints, slot reservations |
| **Setting Table and Field Parameters** | [Table Parameters Guide](references/table_and_field_options.md) | Retention, rounding modes, policy tags, billing models |
| **Inspecting Columnar Storage Layouts** | [Storage Architecture](references/storage_and_capacitor.md) | Dremel repetition/definition levels, columnar encodings, Capacitor files |
| **Optimizing Shuffle & Expression Placement** | [Query Optimization](references/query_design_and_optimization.md) | Shuffle boundary type-slimming, reduction ratios, operator placement |
| **Standardizing Resource Identifiers** | [Naming Conventions](references/naming_conventions.md) | Three-tier hierarchy, ISO 11179 grammar, suffix catalog |
| **Structuring Enterprise Lifecycles** | [Data Architecture](references/data_architecture_and_lifecycle.md) | Eight-tier data lifecycle (`01_landing` to `08_metrics`), table lifecycles |
| **Applying FinOps and Security Tags** | [Resource Tagging](references/resource_tagging_and_metadata.md) | FinOps tags, SDK query labels, Dataplex policy tags |
| **Querying Property Graphs with GQL** | [Graph & GQL Reference](references/graph_and_gql_reference.md) | `CREATE PROPERTY GRAPH`, `GRAPH_TABLE`, GPML path patterns, path quantifiers, GQL functions |
| **Writing Procedural SQL and Scripts** | [Procedural Scripting Guide](references/procedural_sql_and_scripting.md) | Multi-statement blocks, `DECLARE`, loops, dynamic SQL, exception handling, system variables |
| **Executing End-to-End Workflows** | [Engineering Workflows](references/engineering_workflows.md) | Query authoring, stage performance triage, schema migrations, CI gating |
| **Formatting Code and Enforcing CI Gates**| [Style & Formatting](references/style_and_formatting.md) | Readable SQL idioms (CTEs, `WITH()`, chaining), `bqfmt` rules, `.bqfmt.toml` |
| **Automating via CLI, Go, or Python** | [Tooling, CLI & SDKs](references/tooling_cli_and_sdks.md) | `bq` CLI flags, Go client, Python client, Storage Write API |

---

## Production Quick Reference

| Operational Domain | Anti-Pattern | Recommended Production Pattern | Reference Link |
| :--- | :--- | :--- | :--- |
| **Storage Retrieval** | Unnecessary `SELECT *` or wildcard scans on external tables | Project explicit column lists; use `SELECT *` only when all columns are needed or from local CTEs/temp tables | [Storage Internals](references/storage_and_capacitor.md) |
| **Partition Filtering** | `WHERE DATE(ts) = '2026-03-01'` | `WHERE ts >= '2026-03-01' AND ts < '2026-03-02'` (sargable) | [Query Design](references/query_design_and_optimization.md) |
| **Subquery Flattening** | Nested derived tables (`FROM (SELECT ...)`) | Flatten into linear top-level CTEs (`WITH step AS (...)`) or Pipe syntax (`\|>`) | [Style Guide](references/style_and_formatting.md) |
| **Local Expression Reuse**| Duplicating complex scalar or aggregate formulas | Bind local variables via `WITH(a AS expr1, b AS expr2, result_expr)` | [Style Guide](references/style_and_formatting.md) |
| **Expression Chaining** | Inside-out nested calls (`ROUND(GREATEST(IFNULL(fn(x), 0), 0), 2)`) | Chained calls on scalars & aggregates: `fn(x).IFNULL(0).GREATEST(0).ROUND(2)`, `MAX(x).ROUND(2)` | [Style Guide](references/style_and_formatting.md) |
| **Multi-Level Aggregation** | Multi-stage CTEs for two-tier rollups or join deduplication | Nested aggregates: `AVG(SUM(v) GROUP BY k)` | [Language Syntax](references/language_and_syntax.md) |
| **Repeated CTE Ingestion** | Complex CTE re-evaluated across multiple join branches | Materialize via `CREATE TEMP TABLE` to evaluate once | [Optimization Rules](references/query_design_and_optimization.md) |
| **Join Execution** | Joining two large tables without pre-filtering | Filter both sides before join; ensure smaller side broadcasts | [Planning & Execution](references/query_planning_and_execution.md) |
| **Deduplication** | Correlated subqueries or large self-joins | Window function with `QUALIFY ROW_NUMBER() OVER (...) = 1` | [Language Syntax](references/language_and_syntax.md) |
| **Cardinality Aggregation** | `COUNT(DISTINCT large_id)` | `APPROX_COUNT_DISTINCT(large_id)` for massive telemetry sets | [Cheat Sheet](resources/cheat_sheet.md) |
| **High-Precision Decimals** | Defaulting to `BIGNUMERIC` everywhere | Use `INT64` (e.g. micros/cents) or standard `NUMERIC` | [Language Syntax](references/language_and_syntax.md) |
| **Float Output Precision** | Unrounded transformed `FLOAT64` noise | Chain `.ROUND(N)` onto output expressions (`AVG(x).ROUND(2)`, `SAFE_DIVIDE(a, b).ROUND(4)`) | [Style Guide](references/style_and_formatting.md) |
| **Three-Valued Logic** | `NOT IN (subquery)` returning zero rows on NULL | Use `NOT EXISTS (SELECT 1 ...)` or anti-join | [Anti-Patterns Catalog](resources/anti_patterns_catalog.md) |
| **Array Unnesting** | Comma `UNNEST` dropping parent rows on empty arrays | Use `LEFT JOIN UNNEST(array_col)` to preserve parent records | [Language Syntax](references/language_and_syntax.md) |
| **Temporal Standard** | Unspecified timezones causing day-boundary drift | Standardize on UTC; document exceptions when working in local civil zones | [Language Syntax](references/language_and_syntax.md) |
| **Schema Definitions** | Unpartitioned tables without constraints | Partitioned, clustered tables with non-enforced PKs and partition filters | [DDL Reference](references/ddl_reference.md) |
| **Data Mutations** | High-frequency single-row DML | Batched MERGE with partition boundary pruning | [DML & Transactions](references/dml_and_transactions.md) |
| **Graph & GQL Traversals** | Unbounded path matching (`-[e]->*`) without bounds | Bounded path quantifiers (`-[e]->{1, 4}`) with `IS_ACYCLIC(p)` | [Graph & GQL Reference](references/graph_and_gql_reference.md) |
| **Procedural Transactions**| Unguarded `ROLLBACK` in an exception handler fails with no open transaction and hides the original error | Track the transaction in a `BOOL` variable, roll back only while it is `TRUE`, then `RAISE` | [Procedural Scripting](references/procedural_sql_and_scripting.md) |
| **Foundation Inference** | Unbounded `AI.GENERATE` on unpartitioned tables | Partition-bounded filtering or materialized temporary inference tables | [BigQuery ML Reference](references/bigquery_ml.md) |
| **System Telemetry** | Blind console inspection | Query `region-*.INFORMATION_SCHEMA.JOBS_BY_PROJECT` filtered on `creation_time` | [System Views](references/information_schema_reference.md) |
| **Code Formatting** | Inconsistent indentation and lower-case SQL | Automated formatting with `bqfmt` (8-col clause gutters, 2-space nested indent, uppercase) | [Style Guide](references/style_and_formatting.md) |
| **CI Cost Verification** | Blind execution of test queries | Automated dry runs checking bytes processed via CLI or SDK | [Tooling & SDKs](references/tooling_cli_and_sdks.md) |

---

## Production Resources and Executable Tooling

- **Setup and Requirements:** Consult [Setup and Installation Guide](README.md) for toolchain dependencies and agent hook configuration.
- **Cheat Sheets:** Consult [Engineering Cheat Sheet](resources/cheat_sheet.md) for clause mapping, execution limits, and CLI commands.
- **Anti-Patterns Catalog:** Consult [Anti-Patterns Catalog](resources/anti_patterns_catalog.md) for mechanical failures and refactoring patterns.
- **Schema Templates:** Consult [Schema Templates](resources/schema_templates.md) for canonical `TableFieldSchema[]` definitions.
- **Formatter Configuration:** Deploy [Production bqfmt Configuration](examples/dot_bqfmt.toml) for automated SQL style enforcement.
- **SQL Patterns:** Inspect [Classic vs Pipe Syntax](examples/classic_vs_pipe_syntax.sql), [Scorecard & Risk Patterns](examples/scorecard_metrics.sql), [Optimized Query Patterns](examples/optimized_patterns.sql), [Incremental Merge Pattern](examples/incremental_merge_pattern.sql), [Multi-Level Aggregation](examples/multi_level_aggregation.sql), [Graph and GQL Patterns](examples/graph_and_gql_patterns.sql), and [DDL and DML Patterns](examples/ddl_and_dml_patterns.sql).
- **Client Utilities:** Review [Go Schema Client](examples/schema_extraction.go) (with [Go Tests](examples/schema_extraction_test.go)) and [Python Schema Utility](examples/schema_extraction.py) (with [Python Tests](examples/test_schema_extraction.py)).
- **Automation Scripts:** Execute [Dry-Run Estimator](scripts/dry_run.sh), [Schema Exporter](scripts/extract_schema.sh), and [Artifact Verifier](scripts/verify.sh).
- **Official Documentation Suite:** Route exact function signatures and view schemas via the [Offline Topic Index](docs/INDEX.md) and [Documentation Catalog](docs/README.md), covering [GoogleSQL Syntax](docs/standard-sql/query-syntax.md), [BigQuery ML](docs/bigqueryml/bigqueryml-syntax-create.md), [Graph GQL](docs/graph/graph-query-statements.md), and [System Views](docs/information-schema/information-schema-tables.md). Refresh documents using the [Documentation Fetcher](scripts/fetch_docs.sh).

---

## Scope Boundaries

This skill covers analytical query engineering, columnar storage architecture, runtime performance diagnostics, schema management, procedural scripting, graph queries (GQL), access policies, external tables, and in-database machine learning in BigQuery. The following areas fall outside the operational scope of this skill:
- Remote external functions invoking Cloud Functions or Cloud Run microservice endpoints.
- Cloud Dataprep visual pipeline orchestration.
- Looker Studio semantic modeling and business intelligence visualization authoring.
