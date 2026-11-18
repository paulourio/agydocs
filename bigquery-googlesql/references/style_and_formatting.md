# GoogleSQL Readability Guidelines, Style Standards, and Formatter Specification

This document specifies the structural readability rules, idiomatic expression patterns, and automated `bqfmt` formatting conventions for production GoogleSQL codebases. It covers flattening nested subqueries with Common Table Expressions (CTEs), eliminating duplicate calculations with inline `WITH()` expressions, chaining scalar and post-aggregate function calls left-to-right, and enforcing deterministic lexical and gutter alignment.

```sql
WITH
  completed_orders AS (
    SELECT customer_id, order_amt, fee_amt
      FROM `enterprise.retail_sales_04_anl.order_fact`
     WHERE order_status_cd = 'COMPLETED'
       AND transaction_dt >= '2026-01-01'
  ),
  customer_rollups AS (
    SELECT customer_id,
           SUM(order_amt).ROUND(2) AS spend_tot_amt,
           WITH(
             gross_amt   AS SUM(order_amt),
             fee_tot_amt AS SUM(fee_amt),
             SAFE_DIVIDE(gross_amt - fee_tot_amt, gross_amt).IFNULL(0.0).GREATEST(0.0).ROUND(4)
           ) AS net_margin_rt
      FROM completed_orders
     GROUP BY customer_id
    HAVING spend_tot_amt > 1000.00
  )
SELECT c.customer_id, (c.customer_nm).TRIM().UPPER() AS customer_nm, r.spend_tot_amt, r.net_margin_rt
  FROM customer_rollups AS r
       INNER JOIN
       `enterprise.retail_sales_04_anl.customer_dim` AS c
       ON r.customer_id = c.customer_id
 ORDER BY r.spend_tot_amt DESC
```

---

## 1. Lexical Casing Invariants

The `bqfmt` tool enforces explicit casing rules across SQL tokens.

| Element Category | Casing Rule | Canonical Example | Prohibited Non-Compliant Form |
| :--- | :--- | :--- | :--- |
| **SQL Keywords** | `UPPER_CASE` | `SELECT`, `FROM`, `WHERE`, `JOIN` | `select`, `From`, `where` |
| **Built-in Types** | `UPPER_CASE` | `INT64`, `NUMERIC`, `STRING`, `BOOL` | `int64`, `numeric`, `String` |
| **Built-in Functions** | `UPPER_CASE` | `SUM()`, `COUNT()`, `COALESCE()` | `sum()`, `count()`, `Coalesce()` |
| **Boolean & Null Literals** | `UPPER_CASE` | `TRUE`, `FALSE`, `NULL` | `true`, `false`, `null` |
| **Column Identifiers** | `LOWER_CASE` | `customer_id`, `event_timestamp` | `CustomerID`, `Customer_Id` |
| **Table Aliases** | `LOWER_CASE` | `AS o`, `AS cust`, `AS raw_events` | `AS O`, `AS Cust` |
| **Table Names** | `AS_IS` | `project-id.dataset.table_name` | Altering existing project or dataset case |
| **Pseudo-Columns** | `UPPER_CASE` | `_PARTITIONDATE`, `_PARTITIONTIME` | `_partitiondate`, `_table_suffix` |
| **String Literals** | Single Quotes | `'COMPLETED'`, `'US'` | `"COMPLETED"`, `"US"` |

---

## 2. Layout, Indentation, and Alignment Rules

Formatting rules preserve visual clarity while avoiding noisy Git diff churn across engineering repositories. Uniform formatting accelerates peer reviews.

### 2.1 Clause Alignment Gutter
The formatter aligns primary SQL clauses along a right-aligned keyword gutter so that query arguments start uniformly at column 8 (1-indexed). The `SELECT` clause sits flush at column 1 (0 leading spaces), while the `FROM` keyword indents by two spaces to place its final character at column 6. The `WHERE`, `LIMIT`, `GROUP BY`, and `ORDER BY` keywords indent by a single leading space, whereas `HAVING` and `QUALIFY` sit flush at column 1. Logical conjunctions (`AND`, `OR`) indent by three and four spaces respectively to place their final character at column 6. This layout aligns condition expressions at column 8.

| Clause Keyword | Leading Spaces | Keyword Character Span (1-Indexed) | Trailing Whitespace | Argument Start Column (1-Indexed) |
| :--- | :--- | :--- | :--- | :--- |
| `SELECT` | 0 | 1–6 | 1 space | Column 8 |
| `FROM` | 2 | 3–6 | 1 space | Column 8 |
| `WHERE` | 1 | 2–6 | 1 space | Column 8 |
| `HAVING` | 0 | 1–6 | 1 space | Column 8 |
| `AND` | 3 | 4–6 | 1 space | Column 8 |
| `OR` | 4 | 5–6 | 1 space | Column 8 |
| `LIMIT` | 1 | 2–6 | 1 space | Column 8 |
| `QUALIFY` | 0 | 1–7 | 1 space | Column 9 |
| `GROUP BY` | 1 | 2–9 | 1 space | Column 11 |
| `ORDER BY` | 1 | 2–9 | 1 space | Column 11 |

```sql
SELECT order_id, customer_id, order_amt
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_amt > 50.00
   AND order_status_cd = 'COMPLETED'
```

Under mixed `OR` disjunctions, `bqfmt` aligns condition expressions at column 12:

```sql
SELECT order_id, customer_id, order_amt
  FROM `retail_sales_04_anl.order_fact`
 WHERE     order_amt       > 50.00
       AND order_status_cd = 'COMPLETED'
    OR is_priority_customer_ind = TRUE
```

For multi-line column projections exceeding four attributes, the first column identifier follows `SELECT `, and each subsequent attribute indents by seven spaces to start at column 8:

```sql
SELECT order_id,
       customer_id,
       order_amt,
       order_status_cd,
       order_dt
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_amt > 50.00
   AND order_status_cd = 'COMPLETED'
```

### 2.2 Join Clause Structuring
Multi-line join expressions indent under the primary `FROM` relation to preserve parent-child hierarchy. The join operator indents by seven spaces, placing its text in line with the target table name declared in the preceding clause (column 8). The joined relation appears on the subsequent line with identical seven-space indentation, followed by the `ON` predicate starting on the next line with seven-space indentation.

```sql
SELECT o.order_id, c.customer_nm
  FROM `retail_sales_04_anl.order_fact` AS o
       INNER JOIN
       `retail_sales_04_anl.customer_dim` AS c
       ON o.customer_id = c.customer_id
```

### 2.3 Conditional Expression Formatting
The `indent_case_when = true` setting indents conditional branches inside `CASE` expressions. The `CASE` keyword occupies its own line or follows an existing projection comma. Simple scalar `WHEN condition THEN result` branches indent by two spaces relative to `CASE` on a single line (whereas `bqfmt` wraps subscripted or compound conditions across `WHEN` and `THEN` lines). The `ELSE` token indents to align beneath the `THEN` result column, and the concluding `END` token aligns flush with the opening `CASE`.

```sql
SELECT order_id,
       CASE
         WHEN order_amt >= 1000.00 THEN 'TIER_1'
         WHEN order_amt >= 500.00  THEN 'TIER_2'
                                   ELSE 'STANDARD'
       END AS customer_tier_cd
  FROM `retail_sales_04_anl.order_fact`
```

### 2.4 Single-Line Projection Limit
The formatter preserves short projections on a single line when the column count does not exceed four items and total width stays below 120 characters. Compact projections save vertical space. Projections exceeding four columns break across lines with vertical column alias alignment.

### 2.5 Agent Code Generation Style Card and Quality Checklist
Verify each requirement in this checklist before emitting GoogleSQL queries, views, or DDL statements:

1. **Subquery Flattening and Intermediate Materialization:**
   - Flatten nested derived tables (`FROM (SELECT ...)`) and inline join subqueries into top-level Common Table Expressions (`WITH cte AS (...)`) or linear Pipe Syntax (`|>`). Assign each CTE a single semantic responsibility and a descriptive domain identifier.
   - When an expensive intermediate result set feeds multiple consumer branches, materialize it once via `CREATE TEMP TABLE my_table AS SELECT ...`.
2. **Local Variable Assignment via `WITH()` Expressions:**
   - Eliminate duplicated scalar or post-aggregate subexpressions within a projection or filter by binding local variables inside `WITH(var_1 AS expr_1, var_2 AS expr_2, ..., result_expr)`.
3. **Left-to-Right Chained Function Calls (`.`):**
   - Replace inside-out nested function calls with left-to-right dot chains across both scalar pipelines and post-aggregation outputs (`MAX(order_amt).ROUND(2)`, `SAFE_DIVIDE(a, b).IFNULL(0.0).GREATEST(0.0).ROUND(4)`).
   - Omit outer parentheses when chaining directly onto a function call (`SUM(x).ROUND(2)`). Enclose bare column identifiers (`(customer_nm).TRIM().UPPER()`), binary arithmetic (`(a - b).ABS()`), and window expressions (`(SUM(x) OVER (...)).IFNULL(0)`) in parentheses before the leading dot.
4. **Concise Window, Conditional, and Grouping Idioms:**
   - Filter window outputs in-place with `QUALIFY`, consolidate shared analytic frames into a named `WINDOW` clause, replace `SUM(CASE WHEN ...)` with `COUNTIF(...)` or `LOGICAL_OR(...)`, and use `GROUP BY ALL` when grouping across all non-aggregated projections.
5. **Lexical Casing:**
   - Statement and clause keywords (`SELECT`, `FROM`, `WHERE`) must remain uppercase.
   - Built-in data types (`INT64`, `FLOAT64`, `STRING`, `DATE`) must remain uppercase.
   - Built-in scalar and aggregate functions (`COUNT`, `ROUND`, `APPROX_QUANTILES`) must remain uppercase.
   - Boolean and NULL literals (`TRUE`, `FALSE`, `NULL`) must remain uppercase.
   - String literals must use single quotes (`'string'`). Double quotes remain prohibited.
6. **Clause Alignment Gutter:**
   - Align primary clauses using canonical gutters: position `SELECT` at column 1, `FROM` at column 3, and `WHERE` at column 2.
   - Indent subsequent attributes in multi-line `SELECT` projections by seven spaces to start at column 8.
7. **Multi-Line Join Geometry:**
   - Indent multi-line joins by seven spaces under `FROM`. Place `INNER JOIN` on the first line, the joined relation on the second line, and `ON` on the third line.
8. **CASE Alignment:**
   - Place each `WHEN condition THEN result` expression on a single line. Align `ELSE` directly under the `THEN` result column. Position `END` flush with the governing `CASE` token.
9. **Transformed Float Rounding:**
   - Chain `.ROUND(N)` onto computed or aggregated `FLOAT64` projections (for example, `AVG(balance_amt).ROUND(2)` or `(psi_val).ROUND(4)` for statistical indices).
10. **Architectural Naming and Class Words:**
    - Format dataset identifiers as `<domain>_<subdomain>_<layer>` (for example, `risk_monitoring_08_met`).
    - Format table identifiers as `<entity>_<context>_<suffix>` (layers 01-04) or `<product>_<context>_<suffix>` (layers 05-08) with approved suffixes (`_met`, `_dim`, `_fact`, `_pred`, `_feat`).
    - Terminate column identifiers with approved ISO 11179 class words (`_id`, `_bk`, `_nm`, `_dt`, `_ts`, `_amt`, `_qty`, `_val`, `_rt`, `_p`, `_ind`, `_cd`).

---

## 3. Formatting Common Table Expressions (CTEs)

Common Table Expressions must remain readable across complex multi-branch analytical pipelines. The `WITH` keyword occupies its own line, each CTE identifier indents by two spaces, and inner queries indent by two additional spaces. The closing parenthesis aligns with the CTE identifier margin, and commas trail each closing parenthesis when declaring multiple CTEs.

```sql
WITH
  monthly_revenue AS (
    SELECT customer_id, SUM(invoice_amt) AS revenue_amt
      FROM `fin_billing_04_anl.invoice_fact`
     WHERE invoice_dt >= '2026-01-01'
     GROUP BY customer_id
  ),
  customer_tiers AS (
    SELECT customer_id, tier_nm
      FROM `crm_ident_04_anl.customer_dim`
     WHERE is_active_ind = TRUE
  )
SELECT m.customer_id, c.tier_nm, m.revenue_amt
  FROM monthly_revenue AS m
       INNER JOIN
       customer_tiers AS c
       ON m.customer_id = c.customer_id
```

---

## 4. Formatting Pipe Query Syntax (`|>`)

Pipe syntax constructs linear data pipelines without nested wrapper subqueries. Each pipe operator starts on a new line with the symbol `|> ` flush against the left margin. Operator keywords render in uppercase, and multi-column extensions indent subsequent expressions to align with the initial assignment. Within aggregate operators, aggregate expressions indent by five spaces with vertical alias alignment, while suffix grouping clauses indent by three spaces.

```sql
FROM `enterprise.telem_traffic_01_lnd.event_fact`
|> WHERE event_ts >= '2026-03-01'
|> EXTEND JSON_VALUE(payload_txt, '$.user_id') AS parsed_user_id,
          JSON_VALUE(payload_txt, '$.action')  AS action_cd
|> WHERE action_cd IN ('PURCHASE', 'CHECKOUT')
|> AGGREGATE
     COUNT(*)                       AS event_tot_qty,
     COUNT(DISTINCT parsed_user_id) AS unique_user_qty
   GROUP AND ORDER BY action_cd ASC
```

---

## 5. Writing Readable and Idiomatic GoogleSQL

Readable analytical SQL minimizes nesting depth, eliminates copy-pasted formulas, and orders operations in the exact sequence they execute: top-to-bottom across relational stages and left-to-right across scalar expressions.

### 5.1 Flattening Nested Subqueries with Linear CTEs (`WITH` Clause)
Deeply nested derived tables (`FROM (SELECT ... FROM (SELECT ...))`) and inline `JOIN (SELECT ...)` subqueries force readers to locate the innermost query block and trace logic inside-out. Flatten every multi-step query into sequential top-level Common Table Expressions (`WITH step_1 AS (...), step_2 AS (...)`) or linear Pipe Syntax (`|>`):

- **Single Semantic Responsibility:** Assign each CTE one well-defined transformation stage, such as partition-pruned base filtering, entity deduplication, grain aggregation, or analytical window enrichment.
- **Self-Documenting Stage Names:** Name CTEs after the business entity and state they produce (`filtered_orders`, `qualifying_customers`, `active_customers`) rather than generic placeholders (`t1`, `subq`, `temp_data`).
- **Zero Optimizer Penalty for Single-Use CTEs:** BigQuery inlines single-consumer CTEs directly into the logical execution DAG, delivering modular top-to-bottom readability with identical execution cost to a nested subquery.

```sql
-- Non-Compliant Form: Deeply nested derived tables force inside-out reading
SELECT c.region_cd, SUM(top_cust.spend_tot_amt).ROUND(2) AS regional_spend_amt
  FROM (
         SELECT customer_id, spend_tot_amt
           FROM (
                  SELECT customer_id, SUM(order_amt) AS spend_tot_amt
                    FROM `retail_sales_04_anl.order_fact`
                   WHERE order_dt >= '2026-01-01'
                     AND order_status_cd = 'COMPLETED'
                   GROUP BY customer_id
                )
          WHERE spend_tot_amt >= 500.00
       ) AS top_cust
       INNER JOIN
       (
         SELECT customer_id, region_cd
           FROM `retail_sales_04_anl.customer_dim`
          WHERE is_active_ind = TRUE
       ) AS c
       ON top_cust.customer_id = c.customer_id
 GROUP BY c.region_cd;

-- Compliant Form: Flattened top-level CTEs establish a linear top-to-bottom pipeline
WITH
  filtered_orders AS (
    SELECT customer_id, order_amt
      FROM `retail_sales_04_anl.order_fact`
     WHERE order_dt >= '2026-01-01'
       AND order_status_cd = 'COMPLETED'
  ),
  qualifying_customers AS (
    SELECT customer_id, SUM(order_amt) AS spend_tot_amt
      FROM filtered_orders
     GROUP BY customer_id
    HAVING spend_tot_amt >= 500.00
  ),
  active_customers AS (
    SELECT customer_id, region_cd
      FROM `retail_sales_04_anl.customer_dim`
     WHERE is_active_ind = TRUE
  )
SELECT c.region_cd, SUM(q.spend_tot_amt).ROUND(2) AS regional_spend_amt
  FROM qualifying_customers AS q
       INNER JOIN
       active_customers AS c
       ON q.customer_id = c.customer_id
 GROUP BY c.region_cd;
```

### 5.2 Eliminating Duplicate Subexpressions with Inline `WITH()` Expressions
In standard SQL, columns declared in a `SELECT` list cannot reference sibling column aliases within the same projection block. Without expression-level variables, engineers either copy-paste complex subexpressions across numerators, denominators, and `CASE` branches, or introduce an extra wrapper CTE solely to bind scalar intermediates.

GoogleSQL provides the inline `WITH(var_1 AS expr_1, var_2 AS expr_2, ..., result_expr)` expression to bind local variables inside any scalar or post-aggregate expression:

- **Single Evaluation and Sequential Scope:** Each `var_i` evaluates exactly once and is immediately visible to all subsequent variable assignments `var_j` ($j > i$) and to the final `result_expr`.
- **Post-Aggregate Variable Binding:** Aggregate and analytic outputs (`SUM(x)`, `COUNT(x)`, `SAFE_DIVIDE(...)`) can be assigned directly to `WITH()` variables to compute composite ratios or multi-term metrics cleanly in a single `GROUP BY` stage.
- **Compiler Boundary:** Variables bound inside `WITH()` cannot be passed as arguments *into* aggregate or analytic functions (`WITH(diff AS a - b, AVG(diff))` triggers a compilation error; compute aggregates first and bind their results, or use a CTE for pre-aggregation row expressions).

```sql
-- Non-Compliant Form: Duplicates (SUM(order_amt) - SUM(refund_amt)) across numerator, denominator, and reserve
SELECT merchant_id,
       ROUND(SAFE_DIVIDE((SUM(order_amt) - SUM(refund_amt)) - SUM(fee_amt), SUM(order_amt) - SUM(refund_amt)), 4) AS net_margin_rt,
       ROUND(((SUM(order_amt) - SUM(refund_amt)) - SUM(fee_amt)) * 0.10, 2)                                       AS reserve_hold_amt
  FROM `fin_ledger_04_anl.merchant_settlement_fact`
 WHERE settlement_dt >= '2026-01-01'
 GROUP BY merchant_id;

-- Compliant Form: Binds local variables once via WITH() and chains post-aggregation transforms
SELECT merchant_id,
       WITH(
         net_sales_amt AS SUM(order_amt) - SUM(refund_amt),
         total_fee_amt AS SUM(platform_fee_amt) + SUM(payment_fee_amt),
         SAFE_DIVIDE(net_sales_amt - total_fee_amt, net_sales_amt).IFNULL(0.0).GREATEST(0.0).ROUND(4)
       ) AS net_margin_rt
  FROM `fin_ledger_04_anl.merchant_settlement_fact`
 WHERE settlement_dt >= '2026-01-01'
 GROUP BY merchant_id;

-- Scalar WITH() Pipeline: Step-by-step local variable binding without extra CTE layers
SELECT event_id,
       WITH(
         z_val         AS SAFE_DIVIDE(latency_ms_val - baseline_mean_val, baseline_std_val).IFNULL(0.0),
         clamped_z_val AS (z_val).GREATEST(-3.0).LEAST(3.0),
         (1.0 / (1.0 + EXP(-clamped_z_val))).ROUND(4)
       ) AS anomaly_prob_p
  FROM `telem_traffic_04_anl.endpoint_latency_fact`
 WHERE event_dt = CURRENT_DATE();
```

### 5.3 Left-to-Right Chained Function Calls (`.`) on Scalars and Aggregates
Nested function calls (`ROUND(GREATEST(IFNULL(SAFE_DIVIDE(a, b), 0.0), 0.0), 4)`) separate function names from their trailing parameters (such as `, 0.0), 0.0), 4)`) and force inside-out reading. GoogleSQL chained function calls (`.`) pass the output of each expression as the first positional argument of the next function from left to right.

Apply chained calls consistently across both pure scalar transformations and post-aggregation expressions:

```sql
-- Non-Compliant Form: Inside-out nested function pyramids obscure transformation sequence
SELECT customer_id,
       UPPER(TRIM(REGEXP_REPLACE(customer_nm, r'\s+', ' ')))                                        AS normalized_customer_nm,
       ROUND(MAX(order_amt), 2)                                                                     AS peak_order_amt,
       ROUND(GREATEST(IFNULL(SAFE_DIVIDE(SUM(order_amt - cost_amt), SUM(order_amt)), 0.0), 0.0), 4) AS gross_margin_rt
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_dt >= '2026-01-01'
 GROUP BY customer_id;

-- Compliant Form: Left-to-right chained calls on scalars and post-aggregation outputs
SELECT customer_id,
       (customer_nm).REGEXP_REPLACE(r'\s+', ' ').TRIM().UPPER()                                  AS normalized_customer_nm,
       MAX(order_amt).ROUND(2)                                                                   AS peak_order_amt,
       SAFE_DIVIDE(SUM(order_amt - cost_amt), SUM(order_amt)).IFNULL(0.0).GREATEST(0.0).ROUND(4) AS gross_margin_rt
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_dt >= '2026-01-01'
 GROUP BY customer_id;
```

#### Parenthesization Rules for Chained Calls
Whether the root expression of a chain requires enclosing parentheses depends on its grammatical token class:

1. **Function-Rooted Chains (No Outer Parentheses Needed):** When a chain begins with an aggregate function (`MAX()`, `SUM()`, `AVG()`), a scalar function (`SAFE_DIVIDE()`, `REGEXP_EXTRACT()`, `DATE_DIFF()`), a `SAFE.`-prefixed call (`SAFE.SQRT()`), a type cast (`CAST(x AS FLOAT64)`, `SAFE_CAST(x AS FLOAT64)`), or a `WITH()` expression, chain `.FN()` directly onto the closing parenthesis without extra outer parentheses:
   - Post-aggregation rounding and null safety: `MAX(order_amt).ROUND(2)`, `SUM(order_amt).IFNULL(0.0).ROUND(2)`
   - Null-defaulting and clamping pipelines: `SAFE_DIVIDE(discount_amt, order_amt).IFNULL(0.0).GREATEST(0.0).ROUND(4)`
   - Cast-rooted pipelines: `SAFE_CAST(raw_score_txt AS FLOAT64).IFNULL(0.0).GREATEST(0.0).ROUND(3)` (while `.CAST(AS FLOAT64)` cannot appear mid-chain due to the `AS` keyword, `CAST(...)` and `SAFE_CAST(...)` are valid chain roots).
2. **Identifier, Arithmetic, and Window-Rooted Chains (Enclosing Parentheses Required):** When a chain starts from a bare column identifier (which would otherwise parse as `struct_col.field_name`), an infix arithmetic expression, or an analytic `OVER (...)` window expression, wrap the root expression in parentheses before the first dot:
   - Bare column identifier: `(customer_nm).TRIM().UPPER()`
   - Infix arithmetic expression: `(order_amt * (1.0 - discount_rt)).ROUND(2)`
   - Window expression: `(SUM(order_amt) OVER (PARTITION BY customer_id ORDER BY order_dt)).IFNULL(0.0).ROUND(2)`
3. **Mid-Chain Multi-Part Function Names:** When invoking a `SAFE.`-prefixed function or dataset-qualified UDF (`dataset.fn_name`) as a subsequent step in a chain, wrap the multi-part function name itself in parentheses: `(balance_amt).(SAFE.LOG10)().IFNULL(0.0).ROUND(4)`.

```sql
SELECT customer_id,
       -- 1. Function-rooted chains (scalar, aggregate, or SAFE_CAST): no outer parentheses needed
       MAX(order_amt).ROUND(2)                                                 AS max_order_amt,
       SUM(order_amt).IFNULL(0.0).ROUND(2)                                     AS revenue_tot_amt,
       SAFE_DIVIDE(discount_amt, order_amt).IFNULL(0.0).GREATEST(0.0).ROUND(4) AS discount_rt,
       SAFE_CAST(raw_score_txt AS FLOAT64).IFNULL(0.0).GREATEST(0.0).ROUND(3)  AS score_val,
       SAFE.SQRT(variance_val).IFNULL(0.0).ROUND(4)                            AS std_dev_val,
       -- 2. Identifier, arithmetic, or window-rooted chains: enclose root in parentheses
       (customer_nm).TRIM().UPPER()               AS customer_nm,
       (order_amt * (1.0 - discount_rt)).ROUND(2) AS net_order_amt,
       (SUM(order_amt) OVER (
          PARTITION BY customer_id
              ORDER BY order_dt
       )).IFNULL(0.0).ROUND(2) AS cum_spend_amt,
       -- 3. Mid-chain multi-part function names: enclose function name in parentheses
       (balance_amt).(SAFE.LOG10)().IFNULL(0.0).ROUND(4) AS log_balance_val
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_dt >= '2026-01-01'
```

### 5.4 Concise Filtering, Shared Windows, and Conditional Aggregation Idioms
Eliminate structural boilerplate across groupings, conditional counts, and analytic windows using native GoogleSQL clauses:

- **In-Place Window Filtering (`QUALIFY`):** Filter analytic ranking or moving-window predicates directly via `QUALIFY` instead of wrapping the query inside an outer `SELECT * FROM (...) WHERE rn <= 5`.
- **Shared Window Specifications (`WINDOW`):** When multiple analytic columns share identical partitioning and ordering rules, declare a named window (`WINDOW w AS (PARTITION BY ... ORDER BY ...)`) rather than duplicating `OVER (...)` inline.
- **Conditional Aggregation (`COUNTIF`, `LOGICAL_OR`, `LOGICAL_AND`):** Use `COUNTIF(predicate)` instead of `SUM(CASE WHEN predicate THEN 1 ELSE 0 END)` and `LOGICAL_OR(predicate)` instead of `MAX(CASE WHEN predicate THEN 1 ELSE 0 END) = 1`.
- **Binary Branching (`IF` vs. `CASE`):** Prefer `IF(cond, true_val, false_val)` for single-condition binary expressions; reserve multi-line `CASE WHEN ... THEN ... ELSE ... END` blocks for three or more branches.
- **Inferred Grouping (`GROUP BY ALL`):** Use `GROUP BY ALL` to infer grouping keys from all non-aggregated `SELECT` items automatically, avoiding brittle ordinal lists (`GROUP BY 1, 2, 3`) or duplicated dimension expressions.

```sql
 SELECT region_cd,
        sales_channel_cd,
        COUNTIF(order_status_cd = 'COMPLETED')                                AS completed_order_qty,
        LOGICAL_OR(order_amt >= 1000.0)                                       AS has_high_value_order_ind,
        IF(COUNTIF(order_status_cd = 'RETURNED') > 0, 'HAS_RETURNS', 'CLEAN') AS return_status_cd,
        SUM(order_amt).IFNULL(0.0).ROUND(2)                                   AS channel_revenue_amt,
        (AVG(SUM(order_amt)) OVER w).ROUND(2)                                 AS regional_channel_avg_amt
   FROM `retail_sales_04_anl.order_fact`
  WHERE order_dt >= '2026-01-01'
  GROUP BY ALL
QUALIFY ROW_NUMBER() OVER w <= 5
 WINDOW w AS (
          PARTITION BY region_cd
              ORDER BY SUM(order_amt) DESC
        )
```

---

## 6. Query Writing Style: Transformed FLOAT64 Precision Discipline

Calculations over `FLOAT64` data types (such as division, averages, ratios, percentages, discounts, exponential smoothing, or logarithmic scaling) introduce IEEE 754 binary floating-point representation artifacts. Persisting unrounded transformed fields into destination tables creates noisy outputs and conveys false precision.

### 6.1 Mandatory Rounding on Resulting Tables
Whenever a query computes, aggregates, or transforms `FLOAT64` values, and the resulting table or view schema exposes this field, engineers must explicitly chain `.ROUND(N)` (or wrap in `ROUND()`) on the terminal expression.

```sql
-- Non-Compliant Form: Exposes IEEE 754 precision artifacts (e.g. 14.200000000000003)
CREATE OR REPLACE TABLE `fin_ledger_04_anl.monthly_account_agg`
AS (
  SELECT account_id,
         AVG(balance_amt)           AS avg_balance_amt,
         SUM(fee_amt) / SUM(tx_amt) AS fee_rt
    FROM `fin_ledger_04_anl.daily_ledger_fact`
   GROUP BY account_id
);

-- Corrected Form: Enforces explicit, context-driven output precision via chained .ROUND()
CREATE OR REPLACE TABLE `fin_ledger_04_anl.monthly_account_agg`
AS (
  SELECT account_id,
         AVG(balance_amt).ROUND(2)                                   AS avg_balance_amt,
         SAFE_DIVIDE(SUM(fee_amt), SUM(tx_amt)).IFNULL(0.0).ROUND(4) AS fee_rt
    FROM `fin_ledger_04_anl.daily_ledger_fact`
   GROUP BY account_id
);
```

### 6.2 Context-Driven Sensible Precision
Sensible precision depends on the semantic domain of the data. Engineers must balance informativeness against visual and analytical noise. Avoid exaggerating precision beyond what the underlying data warrants:

- **Monetary and Currency Metrics:** Round to 2 decimal places (such as `ROUND(revenue, 2)`).
- **Percentages and Conversion Rates:** Round to 2 decimal places when expressed as percentages (such as `ROUND(rate * 100.0, 2)`), or to 4 decimal places when stored as fractional ratios (such as `0.1425`).
- **Performance Latencies and Sensor Telemetry:** Round to 1 or 2 decimal places (such as `ROUND(latency_ms, 1)`). Millisecond metrics rarely justify microsecond fractions.
- **Normalized Scores, Weights, and Statistical Indices:** Round to 3 or 4 decimal places. Extra digits beyond 4 decimal places usually represent floating-point noise rather than measurable variance.

Excessive precision increases cognitive overhead during data consumption without adding informational value. Calibrate the rounding parameter strictly to user and downstream system requirements.

### 6.3 Intermediate Calculations vs. Output Projections
The rounding rule applies to the final projected fields of tables and views. Intermediate expressions inside Common Table Expressions (CTEs) or subqueries should preserve raw `FLOAT64` precision to avoid accumulating rounding errors during intermediate arithmetic stages. Apply `ROUND()` at the terminal projection boundary that defines the resulting table.

---

## 7. Formatter Settings: `.bqfmt.toml`

The `bqfmt` tool resolves options by walking upward from the source file directory looking for `.bqfmt.toml`. The configuration requires a top-level `default_style` attribute pointing to a declared style block. A complete configuration template is provided in [`dot_bqfmt.toml`](../examples/dot_bqfmt.toml).

```toml
default_style = "default"

[[styles]]
name = "default"

[styles.options]
soft_max_cols = 120
newline_before_clause = true
align_logical_with_clauses = true
align_trailing_comments = true
column_list_trailing_comma = "AUTO"
indentation = 2
indent_case_when = true
indent_with_clause = true
indent_with_entries = true
min_joins_to_separate_in_blocks = 2
max_cols_for_single_line_select = 4
max_params_for_single_line_function = 1
function_catalog = "BIGQUERY"
function_name_style = "AS_IS"
builtin_function_name_style = "UPPER_CASE"
identifier_style = "LOWER_CASE"
keyword_style = "UPPER_CASE"
type_style = "UPPER_CASE"
bool_style = "UPPER_CASE"
null_style = "UPPER_CASE"
hex_style = "LOWER_CASE"
numeric_style = "LOWER_CASE"
pseudo_column_style = "UPPER_CASE"
table_name_style = "AS_IS"
string_style = "PREFER_SINGLE_QUOTE"
bytes_style = "PREFER_SINGLE_QUOTE"
```

### 7.1 Inline Modeline Directives
Files can override directory-level configuration using modeline comments placed at the top of the file.

```sql
-- bqfmt: indentation=4,soft_max_cols=100
SELECT event_id, user_id
  FROM `telem_traffic_01_lnd.event_fact`
```

To instruct `bqfmt` to bypass a specific file, declare the skip modeline.

```sql
-- bqfmt: skip
SELECT event_id, user_id
  FROM `telem_traffic_01_lnd.event_fact`
```

---

## 8. Formatter Parser Constraints

Engineers must account for `bqfmt` parsing constraints and AST serialization hazards when applying automated formatting.

- **Silent AST Stripping on Multi-Level Aggregates and Generated Columns:** Passing multi-level aggregate calls (`AVG(SUM(revenue) GROUP BY DATE(time))`) or `GENERATED ALWAYS AS (...) STORED` column declarations through `bqfmt` exits with return code `0` while **silently stripping** the inner `GROUP BY ... [HAVING ...]` modifier and the `GENERATED ALWAYS AS` expression from the emitted SQL. Any file or snippet containing multi-level aggregations or stored generated columns must declare `-- bqfmt: skip` on line 1.
- **CTE Grammar Invariant:** In GoogleSQL syntax, Common Table Expression blocks require an opening parenthesis immediately following the `AS` token (`WITH cte AS (...)`).
- **Unsupported Specialized DDL and GQL Constructs:** Because `bqfmt` predates `CREATE SEARCH INDEX`, `CREATE VECTOR INDEX`, `LOAD DATA`, `CREATE PROPERTY GRAPH`, and `GRAPH_TABLE`, protect scripts containing those statements with `-- bqfmt: skip` at line 1 and format surrounding clauses manually to the 8-column gutter standard.
- **Grammar Clause Ordering:** In GoogleSQL grammar, the `QUALIFY` clause must strictly precede the `WINDOW` clause. Placing `WINDOW` before `QUALIFY` causes `bqfmt` to abort with a syntax error.
- **Complete Statement Parsing:** The formatter evaluates code using `ParseScript`. Formatting isolated clause fragments produces a syntax error, requiring all test snippets to exist within complete query blocks.
- **Mandatory Default Style:** Omitting `default_style` from `.bqfmt.toml` causes the formatter to abort with a fatal validation error. Every configuration file must define `default_style = "default"`.

---

## 9. CLI Execution

Execute `bqfmt` to inspect or reformat SQL scripts across local development environments.

```bash
# Format a single SQL file and output to stdout
bqfmt query.sql

# Format all SQL files in-place recursively across a directory
bqfmt -w ./queries/

# Verify formatting inside continuous integration pipelines
bqfmt ./queries/
```

---

## 10. Related References and Operational Tooling

- **Language Syntax:** Consult [Language and Syntax Reference](language_and_syntax.md) for clause ordering grammar.
- **Pipe Syntax:** Consult [Pipe Query Syntax Reference](pipe_syntax.md) for linear pipeline conventions.
- **Workflows:** Consult [Engineering Workflows](engineering_workflows.md) for CI formatting gates.
- **Cheat Sheet:** Consult [Engineering Cheat Sheet](../resources/cheat_sheet.md) for quick syntax mapping.
