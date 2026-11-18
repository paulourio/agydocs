# BigQuery Pipe Query Syntax Specification

This document provides a technical specification of BigQuery Pipe Query Syntax (`|>`). It details the linear dataflow execution paradigm, the complete suite of supported pipe operators, statement integration with Data Definition Language (DDL) and Data Manipulation Language (DML), and practical debugging protocols.

```sql
FROM `corp-prod.retail_sales_04_anl.order_fact`
|> WHERE order_status_cd = 'COMPLETED'
|> EXTEND ROUND(order_amt * 0.90, 2) AS discounted_order_amt
|> AGGREGATE
     COUNT(*)                  AS order_tot_qty,
     SUM(discounted_order_amt) AS revenue_tot_amt
   GROUP BY customer_id
|> WHERE revenue_tot_amt > 1000.00
|> ORDER BY revenue_tot_amt DESC
|> LIMIT 50
```

---

## 1. The Pipe Paradigm: Linear Relational Dataflow

Classic SQL forces an inverted evaluation sequence where column projections appear textually prior to relational inputs. In contrast, BigQuery Pipe Syntax enforces a top-to-bottom algebraic dataflow starting directly from a relational data source.

```
Relational Dataflow Stream:
Source (`FROM`) -> Filter (`WHERE`) -> Derive (`EXTEND`) -> Group (`AGGREGATE`) -> Limit (`LIMIT`)
```

### 1.1 Structural Invariants
- **Source Initialization:** Every pipeline begins with a relational data source, typically `FROM table_name` or a parenthesized query expression `(SELECT ...)`.
- **Sequential Composition:** Each subsequent operation is prefixed by `|>`. The operator receives the relation emitted by the immediate upstream operator as its implicit input.
- **Lexical Scoping:** An operator can address only columns present in the incoming relation. Columns excluded by upstream operators cannot be referenced.
- **Unified Filtering:** The `|> WHERE` operator serves as a universal relational filter, replacing `WHERE`, `HAVING`, and `QUALIFY` based solely on where it appears in the pipeline.

### 1.2 Relational Pipes vs. Scalar Chained Function Calls
Engineers must maintain the structural distinction between relational pipe operators and scalar chained function calls:
- **Relational Pipes (`|>`):** Transform and repartition table streams across query execution stages. Each pipe operator takes a relation as input and emits a modified relation.
- **Scalar Chained Calls (`.`):** Transform individual scalar values from left to right within an expression (such as `(email).TRIM().LOWER()`).

These two features compose harmoniously. In pipe queries, scalar function chains evaluate inside `|> EXTEND`, `|> SET`, and `|> AGGREGATE` expressions:

```sql
FROM `retail_sales_04_anl.order_fact`
|> WHERE order_status_cd = 'COMPLETED'
|> EXTEND (customer_email_txt).TRIM().LOWER()        AS clean_email_txt,
          (order_amt * (1.0 - discount_rt)).ROUND(2) AS net_order_amt
|> AGGREGATE (net_order_amt).SUM().ROUND(2) AS revenue_tot_amt
   GROUP BY clean_email_txt
```

---

## 2. BigQuery Pipe Operator Suite

BigQuery supports a curated suite of pipe operators tailored to distributed data warehousing workloads.

### 2.1 Filtering and Projection Operators

#### 1. `|> WHERE`
Filters the input relation using a boolean predicate. Placing `|> WHERE` after `FROM` filters base rows; placing it after `AGGREGATE` filters aggregated groups; placing it after `EXTEND` filters window calculations.

```sql
FROM `retail_sales_04_anl.produce_sales_fact`
|> EXTEND ROW_NUMBER() OVER (
            PARTITION BY category_cd
                ORDER BY sales_qty DESC
          ) AS category_rank_qty
|> WHERE category_rank_qty <= 3
```

#### 2. `|> SELECT`
Produces a new relation containing only the listed columns, pruning unlisted attributes from the downstream stream.

```sql
FROM `retail_sales_04_anl.order_fact`
|> SELECT order_id, customer_id, ROUND(order_amt * 0.90, 2) AS discounted_order_amt
```

#### 3. `|> EXTEND`
Appends new computed columns to the input relation without dropping existing attributes. It serves as the primary mechanism for declaring analytical window calculations and derived values prior to filtering.

```sql
FROM `core_hr_04_anl.employee_dim`
|> EXTEND ROUND(
            AVG(salary_amt) OVER (PARTITION BY department_id),
            2
          ) AS dept_avg_salary_amt,
          ROUND(
            salary_amt - AVG(salary_amt) OVER (PARTITION BY department_id),
            2
          ) AS salary_diff_amt
```

#### 4. `|> SET`
Replaces the values of existing columns in-place using new evaluation expressions, functionally matching classic `SELECT * REPLACE (expr AS col)`.

```sql
FROM `telem_traffic_04_anl.web_session_fact`
|> SET session_duration_sec_qty = GREATEST(session_duration_sec_qty, 0)
```

#### 5. `|> DROP`
Removes specified columns from the input relation without requiring an exhaustive column projection list, functionally matching classic `SELECT * EXCEPT (col1, col2)`.

```sql
FROM `fin_ledger_04_anl.transaction_fact`
|> DROP internal_tracking_cd, transient_hd
```

#### 6. `|> RENAME`
Renames specified columns in the input relation: `|> RENAME old_name AS new_name [, ...]`.

```sql
FROM `retail_sales_04_anl.customer_dim`
|> RENAME id AS customer_id, addr_txt AS delivery_addr_txt
```

#### 7. `|> AS`
Assigns a new table alias to the input relation, invalidating prior table aliases. This operator is essential after schema-synthesizing operations prior to joins.

```sql
FROM `retail_sales_04_anl.order_fact`
|> AGGREGATE SUM(order_amt) AS customer_tot_amt
   GROUP BY customer_id
|> AS o
|> INNER JOIN
   `retail_sales_04_anl.customer_dim` AS c
   ON o.customer_id = c.customer_id
```

#### 8. `|> DISTINCT`
Prunes duplicate rows across all visible columns while preserving current table aliases.

```sql
FROM `telem_traffic_04_anl.page_view_fact`
|> SELECT user_id, page_path_txt
|> DISTINCT
```

---

### 2.2 Aggregation and Windowing Operators

#### 9. `|> AGGREGATE`
Performs explicit relational aggregation over declared grouping keys or across the entire table. Grouping columns are projected automatically into the resulting relation.

The operator natively supports multi-level aggregation expressions. Inner `GROUP BY` modifiers nest inside aggregate arguments to compute hierarchical summaries directly within the linear pipeline:

```sql
-- bqfmt: skip
FROM `retail_sales_04_anl.produce_sales_fact`
|> AGGREGATE
     COUNT(*)       AS item_tot_qty,
     SUM(sales_amt) AS sales_tot_amt ASC
   GROUP AND ORDER BY category_cd, item_nm DESC;

-- Multi-level aggregation in pipe syntax: Average daily revenue per region
FROM `retail_sales_04_anl.order_fact`
|> WHERE order_status_cd = 'COMPLETED'
|> AGGREGATE ROUND(AVG(SUM(order_amt) GROUP BY DATE(order_ts)), 2) AS avg_daily_revenue_amt
   GROUP BY region_cd;
```

---

### 2.3 Relational Joins and Set Operations

#### 10. `|> JOIN`
Merges the incoming pipeline stream (as the left input) with a right-hand relation: `|> [join_type] JOIN from_item [[AS] alias] [{ ON bool_expr | USING (column_list) }]`.

```sql
FROM `retail_sales_04_anl.order_fact` AS o
|> LEFT JOIN
   `retail_sales_04_anl.customer_dim` AS c
   ON o.customer_id = c.customer_id
|> LEFT JOIN
   UNNEST(o.line_items) AS items
```

#### 11. `|> CALL`
Invokes a Table-Valued Function (TVF), passing the pipe input table implicitly as the first relational argument.

```sql
FROM `telem_sensor_01_lnd.raw_metric_jnl`
|> CALL `telem_sensor_02_str.tvf_cleanse_anomalies`(3.5)
|> CALL `telem_sensor_02_str.tvf_normalize_timestamps`('UTC')
```

#### 12. `|> UNION`, `|> INTERSECT`, `|> EXCEPT`
Executes set operations between the pipeline stream and one or more parenthesized query blocks. While `|> UNION` supports `{ ALL | DISTINCT } [ BY NAME ]`, both `|> INTERSECT` and `|> EXCEPT` strictly mandate `DISTINCT`:

```sql
FROM `retail_na_04_anl.order_fact`
|> UNION ALL BY NAME
   (
     SELECT order_id, order_dt, order_amt
       FROM `retail_europe_04_anl.order_fact`
   ),
   (
     SELECT order_id, order_dt, order_amt
       FROM `retail_asia_04_anl.order_fact`
   )
```

---

### 2.4 Reshaping, Sampling, and Scoping Operators

#### 13. `|> PIVOT` and `|> UNPIVOT`
Applies row-to-column or column-to-row transformations directly within the linear dataflow.

```sql
FROM `fin_reporting_08_met.quarterly_metric_met`
|> PIVOT (
     SUM(revenue_amt)
     FOR quarter_cd IN ('Q1', 'Q2', 'Q3', 'Q4')
   )
|> UNPIVOT (
     revenue_amt
     FOR quarter_cd IN (q1, q2, q3, q4)
   )
```

#### 14. `|> TABLESAMPLE`
Selects a random sample of physical data blocks from the input relation using BigQuery block sampling.

```sql
FROM `telem_traffic_01_lnd.clickstream_jnl`
|> TABLESAMPLE SYSTEM (0.1 PERCENT)
```

#### 15. `|> MATCH_RECOGNIZE`
Applies complex row pattern recognition across partitioned, ordered streams within the pipeline.

```sql
FROM `fin_market_02_str.stock_tick_jnl`
|> MATCH_RECOGNIZE (
     PARTITION BY ticker_cd
     ORDER BY tick_ts
     MEASURES FIRST(price_amt) AS start_price_amt, LAST(price_amt) AS peak_price_amt
     PATTERN (up + down +)
     DEFINE
       up AS   price_amt > PREV(price_amt),
       down AS price_amt < PREV(price_amt)
   )
```

#### 16. `|> WITH`
Declares Common Table Expressions mid-pipeline: `|> WITH alias AS (query) [, ...]`. The `|> WITH` operator does not support recursive CTEs (`RECURSIVE` is prohibited). The pipeline input relation passes through completely unchanged to the subsequent operator.

```sql
FROM `retail_sales_04_anl.order_fact`
|> WITH
     tax_rates AS (
       SELECT state_cd, tax_rt
         FROM `fin_tax_04_anl.tax_rate_ref`
     )
|> INNER JOIN
   tax_rates
   USING (state_cd)
|> EXTEND ROUND(order_amt * tax_rt, 2) AS tax_due_amt
```

#### 17. `|> ORDER BY` and `|> LIMIT`
Sorts output tuples and bounds output row cardinality:

```sql
FROM `retail_sales_04_anl.order_fact`
|> ORDER BY order_dt DESC
|> LIMIT 100 OFFSET 20
```

---

## 3. Integrating Pipe Queries with BigQuery Statements

In BigQuery, pipe query expressions integrate natively with Data Definition Language (DDL) and Data Manipulation Language (DML) statements. Rather than placing destination operators at the tail of a pipe, developers write standard statement headers consuming a pipe query body.

### 3.1 Table Creation (CTAS)
Create persistent or temporary tables by assigning a pipe query expression to `AS`:

```sql
CREATE OR REPLACE TABLE `retail_sales_04_anl.daily_order_summary_agg`
PARTITION BY order_dt
  CLUSTER BY customer_id
AS (
  FROM `retail_sales_04_anl.order_fact`
  |> WHERE order_dt >= DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY)
  |> AGGREGATE
       COUNT(*)       AS order_qty,
       SUM(order_amt) AS spend_tot_amt
     GROUP BY customer_id, order_dt
)
```

### 3.2 Data Insertion
Append pipeline results into existing tables:

```sql
INSERT INTO `pay_clearing_04_anl.reconciled_payment_fact`
  (payment_id, account_id, cleared_amt)
FROM `pay_transfers_02_str.incoming_transfer_jnl`
|> WHERE transfer_status_cd = 'CLEARED'
|> SELECT transfer_id AS payment_id,
          account_id,
          transfer_amt AS cleared_amt
```

### 3.3 Data Export to Cloud Storage
Export query streams into Google Cloud Storage objects:

```sql
EXPORT DATA
OPTIONS (
  uri         = 'gs://my-bucket/exports/orders_*.parquet',
  format      = 'PARQUET',
  compression = 'SNAPPY'
)
AS (
  FROM `retail_sales_04_anl.order_fact`
  |> WHERE order_dt = CURRENT_DATE()
  |> DROP internal_note_txt, billing_hd
)
```

---

## 4. Compiler Execution Model: Compile-Time Scope vs. Physical Stages

Pipe syntax provides a linear compositional model without introducing execution overhead compared to handwritten classic SQL.

### 4.1 Zero-Cost Compile-Time Operators
Certain pipe operators mutate the compiler column visibility scope without generating physical relational scan nodes:
- The `|> DROP col1, col2` operator excludes identifiers from the active column list during query compilation. It emits zero physical projection or scan operators in the resulting execution graph.
- The `|> RENAME old_col AS new_col` operator updates column identifier bindings in compiler metadata. It renames output attributes without data movement or execution cycle consumption.
- The `|> AS alias` operator assigns a relation-level identifier alias in compiler scope with zero physical transformation overhead.

Because these operations evaluate entirely in compiler memory, engineers can prune unused fields and clarify column names frequently without performance penalties.

### 4.2 Physical Relational Operators
Other pipe operators generate corresponding physical relational nodes in the execution DAG:
- The `|> EXTEND expr AS col` operator wraps the current scan in a projection node, evaluating expressions during stage worker execution.
- The `|> WHERE condition` operator inserts a filter scan operator, pruning rows according to boolean predicate criteria.
- The `|> AGGREGATE ... GROUP BY ...` operator constructs an aggregate scan operator, establishing a stage boundary and writing intermediate partitions to the remote shuffle tier.
- The `|> JOIN ...` operator constructs a binary hash join operator, triggering broadcast or repartition shuffle mechanics across slot workers.

---

## 5. Interactive Debugging and Verification Protocol

BigQuery Pipe Syntax streamlines iterative query engineering by eliminating nested subquery wrappers.

### 5.1 Incremental Pipeline Testing
Engineers can isolate regressions by commenting out downstream operators. Each pipeline prefix forms an independently valid query:

```sql
FROM `telem_traffic_01_lnd.api_request_log`
|> WHERE response_status_cd >= 500
-- |> AGGREGATE COUNT(*) AS error_qty GROUP BY endpoint_txt
-- |> ORDER BY error_qty DESC
```

### 5.2 In-Place Window Inspection
Inspect intermediate rankings or deviations without nesting queries inside wrapper layers:

```sql
FROM `retail_sales_04_anl.transaction_fact`
|> EXTEND DENSE_RANK() OVER (
            PARTITION BY region_cd
                ORDER BY transaction_amt DESC
          ) AS region_rank_qty
|> WHERE region_rank_qty <= 5
```

---

## 6. Related References and Operational Tooling

- **Language Syntax:** Consult [Language and Syntax Reference](language_and_syntax.md) for classic clause sequence and semantics.
- **Query Optimization:** Consult [Query Design and Optimization Framework](query_design_and_optimization.md) for execution cost models and stage diagnostics.
- **Data Ingestion and Export:** Consult [Data Loading and Export](data_loading_and_export.md) for EXPORT DATA pipe integrations.
- **Machine Learning:** Consult [BigQuery Machine Learning](bigquery_ml.md) for ML.PREDICT pipe integration.


