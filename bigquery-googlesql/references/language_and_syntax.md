# GoogleSQL Classic Query Syntax and Language Specification

This document provides a technical specification of the GoogleSQL declarative query syntax and relational language grammar. It details clause ordering, execution phases, relational table operators, window analytics, set operations, data definition statements, and procedural scripting blocks.

```sql
-- Canonical GoogleSQL Classic Query Structure
SELECT customer_id, SUM(order_amt) AS revenue_tot_amt
  FROM `corp-prod.retail_sales_04_anl.order_fact`
 WHERE order_status_cd = 'COMPLETED'
 GROUP BY customer_id
HAVING revenue_tot_amt > 1000.00
 ORDER BY revenue_tot_amt DESC
 LIMIT 50
```

---

## 1. Top-Level Clause Ordering and Execution Semantics

GoogleSQL enforces a declarative syntax grammar. In standard SQL, textual clause ordering diverges from the underlying logical evaluation sequence.

```
Textual Sequence:
WITH -> SELECT -> FROM -> WHERE -> GROUP BY -> HAVING -> QUALIFY -> WINDOW -> ORDER BY -> LIMIT

Logical Evaluation Pipeline:
WITH -> FROM -> WHERE -> GROUP BY -> HAVING -> WINDOW -> QUALIFY -> SELECT -> DISTINCT -> ORDER BY -> LIMIT
```

### 1.1 The Twelve Logical Execution Phases
Query execution proceeds through twelve distinct logical stages:
- **Phase 1 (`WITH` Common Table Expressions):** Evaluates declared CTE subqueries. In recursive queries, the engine executes anchor query branches before executing recursive member iterations.
- **Phase 2 (`FROM` Relational Ingestion):** Resolves base tables, joins, table-valued functions, unnesting arrays, sample clauses, pivots, and row pattern recognition.
- **Phase 3 (`WHERE` Row Filtering):** Applies boolean predicates to prune rows before grouping or analytical evaluation.
- **Phase 4 (`GROUP BY` Partitioning):** Groups rows across declared dimension keys, rollup hierarchies, or grouping sets, computing scalar aggregate expressions.
- **Phase 5 (`HAVING` Group Filtering):** Evaluates boolean predicates against grouped dimension columns and aggregated metric results.
- **Phase 6 (`WINDOW` Analytical Evaluation):** Calculates window functions across defined analytical partition boundaries and ordering frames.
- **Phase 7 (`QUALIFY` Window Filtering):** Evaluates boolean conditions directly against the output of window functions, discarding rows where the predicate evaluates to `FALSE` or `NULL`.
- **Phase 8 (`SELECT` Column Projection):** Projects scalar expressions, computes aliased column transformations, constructs nested structs, and evaluates `EXCEPT` or `REPLACE` modifiers.
- **Phase 9 (`DISTINCT` Deduplication):** Prunes duplicate output rows across projected attributes.
- **Phase 10 (Set Operations):** Combines adjacent relational streams via `UNION`, `INTERSECT`, or `EXCEPT`.
- **Phase 11 (`ORDER BY` Total Ordering):** Sorts rows across specified ordering keys, respecting collation rules and null handling.
- **Phase 12 (`LIMIT` and `OFFSET` Truncation):** Skips offset rows and restricts final row count emission.

---

## 2. Advanced Query Modifiers and Table Operators

GoogleSQL provides rich modifiers that alter tuple construction, array handling, and relational reshaping.

### 2.1 Projection Modifiers
- **`SELECT * EXCEPT (col1, col2)`:** Projects all columns while omitting explicitly excluded identifiers.
- **`SELECT * REPLACE (expression AS col1)`:** Projects all columns, substituting the value of `col1` with the evaluated expression. Both `EXCEPT` and `REPLACE` chain directly onto a single `*` wildcard without duplicating columns.
- **`SELECT AS STRUCT`:** Packages the entire projected row into an anonymous or typed `STRUCT` container where column aliases define field names.

```sql
SELECT * EXCEPT(internal_id)
       REPLACE(
         ROUND(item_qty * unit_price_amt, 2) AS total_price_amt
       )
  FROM `enterprise.retail_sales_04_anl.inventory_fact`;

SELECT AS STRUCT
       order_id, customer_id, order_amt
  FROM `enterprise.retail_sales_04_anl.order_fact`;
```

### 2.2 Relational Join Topologies
- **Standard Joins:** Supports `[INNER] JOIN`, `LEFT [OUTER] JOIN`, `RIGHT [OUTER] JOIN`, `FULL [OUTER] JOIN`, and `CROSS JOIN`.
- **Correlated Row-Wise Subquery Joins:** Execute correlated per-row subqueries that reference outer columns by combining `CROSS JOIN` or `LEFT JOIN` with `UNNEST(ARRAY(SELECT AS STRUCT ...))`:

```sql
SELECT a.account_id, recent_tx.transaction_id, recent_tx.transaction_amt
  FROM `enterprise.fin_ledger_04_anl.account_dim` AS a
       CROSS JOIN
       UNNEST(
         ARRAY(
           SELECT AS STRUCT
                  tx.transaction_id, tx.transaction_amt
             FROM `enterprise.fin_ledger_04_anl.transaction_fact` AS tx
            WHERE tx.account_id = a.account_id
            ORDER BY tx.transaction_ts DESC
            LIMIT 3
         )
       ) AS recent_tx
```

### 2.3 Array Unnesting, Offsets, and Subscripting
The `UNNEST` operator flattens an `ARRAY` expression into an independent relation containing one row per element.
- **`WITH OFFSET [AS alias]`:** Emits a zero-indexed `INT64` ordinal indicating array position.
- **Null and Empty Array Unnesting:** Unnesting empty (`[]`) or `NULL` arrays produces zero rows. When using comma cross-join syntax (`FROM orders, UNNEST(items)`), the inner join silently drops the entire parent row if the array is empty or `NULL`. To preserve parent rows, engineers must specify `LEFT JOIN UNNEST(items)`.
- **Array Element Restrictions:** Arrays cannot contain `NULL` elements directly. Defining an array literal containing `NULL` (such as `[1, 2, NULL]`) triggers a compilation error.
- **Safe Subscripting:** Accessing elements with `array_expr[OFFSET(0)]` (zero-based) or `array_expr[ORDINAL(1)]` (one-based) throws a runtime boundary error if the index is out of bounds. To return `NULL` safely instead of halting query execution, engineers must invoke `array_expr[SAFE_OFFSET(0)]` or `array_expr[SAFE_ORDINAL(1)]`.

```sql
-- Unnest with LEFT JOIN to preserve parent rows with empty arrays
SELECT c.customer_id, t.transaction_id, t.transaction_amt
  FROM `retail_sales_04_anl.customer_dim` AS c
       LEFT JOIN
       UNNEST(c.transactions) AS t;

-- Safe array subscripting protecting against out-of-bounds crashes
SELECT order_id,
       items[SAFE_OFFSET(0)].sku_cd          AS primary_sku_cd,
       items[SAFE_ORDINAL(1)].unit_price_amt AS primary_price_amt
  FROM `retail_sales_04_anl.order_fact`;
```

### 2.4 Reshaping Operators: `PIVOT` and `UNPIVOT`
- **`PIVOT`:** Rotates unique values from a column into distinct columns while computing aggregate functions across the remaining attributes.
- **`UNPIVOT`:** Rotates columns into key-value row representations, supporting `INCLUDE NULLS` or `EXCLUDE NULLS`.

```sql
-- PIVOT: Reshapes quarterly sales into distinct columns using a flat source CTE
WITH
  quarterly_sales AS (
    SELECT product_category_cd, sales_amt, sales_quarter_cd
      FROM `retail_sales_04_anl.quarterly_sales_agg`
  )
SELECT product_category_cd,
       q1_sales_amt,
       q2_sales_amt,
       q3_sales_amt,
       q4_sales_amt
  FROM quarterly_sales
       PIVOT (
         SUM(sales_amt)
         FOR sales_quarter_cd IN (
           'Q1' AS q1_sales_amt,
           'Q2' AS q2_sales_amt,
           'Q3' AS q3_sales_amt,
           'Q4' AS q4_sales_amt
         )
       );

-- UNPIVOT: Normalizes column metrics into row tuples
SELECT product_id, quarter_cd, revenue_amt
  FROM `retail_sales_04_anl.matrix_sales_agg`
       UNPIVOT (
         revenue_amt
         FOR quarter_cd IN (
           q1_revenue_amt AS 'Q1',
           q2_revenue_amt AS 'Q2'
         )
       );
```

### 2.5 `TABLESAMPLE` Statistical Sampling
The `TABLESAMPLE` operator reduces scan volume by reading a probabilistic sample of physical data blocks:
- **`SYSTEM (percentage PERCENT)`:** Selects physical data blocks randomly from Capacitor storage, delivering high scan throughput over petabyte tables without decoding unselected blocks.

```sql
SELECT event_id, user_id, payload_json
  FROM `telem_traffic_01_lnd.raw_event_jnl`
       TABLESAMPLE SYSTEM (1.0 PERCENT)
```

### 2.6 `MATCH_RECOGNIZE` Row Pattern Recognition
Performs regular-expression pattern matching across partitioned, ordered streams within the `FROM` clause of classic GoogleSQL queries:

- **`PARTITION BY` and `ORDER BY`:** Partitions input rows into independent sequence windows and sorts them chronologically.
- **`MEASURES`:** Defines output expressions computed over matching pattern variables (e.g. `FIRST()`, `LAST()`, `MAX()`).
- **`AFTER MATCH SKIP PAST LAST ROW`:** Governs where pattern recognition resumes after detecting a match.
- **`DEFINE`:** Specifies Boolean predicates defining each event variable. The `DEFINE` clause uses the dedicated navigation functions `PREV(col [, offset])` and `NEXT(col [, offset])` rather than analytic window functions (`LAG`/`LEAD`).

```sql
-- bqfmt: skip
SELECT ticker_cd,
       first_price_amt,
       peak_price_amt,
       trough_price_amt
  FROM `fin_market_02_str.stock_tick_jnl`
       MATCH_RECOGNIZE (
         PARTITION BY ticker_cd
         ORDER BY tick_ts
         MEASURES
           FIRST(price_amt) AS first_price_amt,
           MAX(price_amt)   AS peak_price_amt,
           LAST(price_amt)  AS trough_price_amt
         AFTER MATCH SKIP PAST LAST ROW
         PATTERN (up+ down+)
         DEFINE
           up   AS price_amt > PREV(price_amt),
           down AS price_amt < PREV(price_amt)
       );
```

---

## 3. Chained Function Calls (`.`) and Inline `WITH()` Expressions

GoogleSQL provides two complementary expression-level constructs that eliminate inside-out function nesting and duplicated scalar or post-aggregate calculations: chained function calls (`.`) and inline `WITH()` variable expressions.

```sql
-- Nested Function Calls (Inside-Out)
SELECT UPPER(TRIM(REGEXP_REPLACE(email_txt, r'@.*', ''))) AS user_nm
  FROM `enterprise.core_ident_04_anl.user_dim`;

-- Chained Function Evaluation (Left-to-Right)
SELECT (email_txt).REGEXP_REPLACE(r'@.*', '').TRIM().UPPER() AS user_nm
  FROM `enterprise.core_ident_04_anl.user_dim`;
```

### 3.1 Evaluation Mechanics and Argument Passing
In a chained call, each function treats the output of the preceding expression as its first positional argument. Subsequent function parameters declared within the invocation parentheses map to the second, third, and remaining positions of the target signature.

```sql
-- Equivalent: SUBSTR(CONCAT(prefix_cd, base_token_cd), 1, 8)
SELECT (prefix_cd).CONCAT(base_token_cd).SUBSTR(1, 8) AS short_token_cd
  FROM `enterprise.core_sec_02_str.key_ref`
```

### 3.2 Syntactic Invariants and Root Parenthesization Rules
Chained function calls must satisfy explicit parser rules:

- **Function-Rooted vs. Identifier-Rooted Chains:** If a chain originates from a bare column identifier, system variable, infix arithmetic expression, or analytic window call (`OVER (...)`), the opening expression must be enclosed in parentheses so the parser does not treat the dot as a `STRUCT` field navigation token. For example, `(customer_nm).TRIM()`, `(a - b).ABS()`, and `(SUM(x) OVER (...)).IFNULL(0)` require root parentheses. Conversely, when a chain originates from a standard function call, aggregate function call, `SAFE.`-prefixed call, `CAST`/`SAFE_CAST`, or `WITH()` expression, no outer parentheses are required around the root call (`MAX(order_amt).ROUND(2)`, `SAFE_DIVIDE(a, b).IFNULL(0.0).GREATEST(0.0).ROUND(4)`).
- **Positional Expression Constraint:** Each chained target function must take at least one argument, and its first parameter must accept a positional value expression. Functions whose first argument is a named parameter (`name => val`), table descriptor, machine learning model, or connection path cannot appear as subsequent links in scalar chains.
- **Standard Call Syntax on Chained Steps:** Every subsequent function in a chain must use standard comma-separated argument syntax. Language constructs using specialized keywords inside their parentheses (such as `.CAST(AS TYPE)`, `.EXTRACT(part FROM ...)`, or `CASE ... END`) cannot appear as chained methods. However, `CAST(x AS FLOAT64)` and `SAFE_CAST(x AS FLOAT64)` are valid **root** expressions at the start of a chain (for example, `SAFE_CAST(val_txt AS FLOAT64).IFNULL(0.0).ROUND(2)`).
- **Multi-Part Function Names:** Functions scoped under namespace prefixes (such as the `SAFE.` error-suppression prefix or dataset-qualified routines) require the function name itself to sit inside parentheses when invoked as a chained method:
  ```sql
  SELECT (balance_amt).(SAFE.SQRT)().ROUND(4)                     AS sqrt_balance_val,
         (payload_txt).(telem_traffic_02_str.fn_extract_geo_ip)() AS geo_location_cd
    FROM `enterprise.fin_ledger_04_anl.account_dim`
  ```

### 3.3 Aggregate and Post-Aggregate Chaining
Chained function syntax operates both when invoking an aggregate function on a parenthesized column and when applying scalar transformations (such as `.IFNULL()`, `.GREATEST()`, or `.ROUND()`) to the output of an aggregate function:

```sql
SELECT department_id,
       (employee_id).COUNT(DISTINCT)                                                   AS distinct_employee_qty,
       AVG(salary_amt).ROUND(2)                                                        AS avg_salary_amt,
       MAX(salary_amt).ROUND(2)                                                        AS max_salary_amt,
       SAFE_DIVIDE(SUM(bonus_amt), SUM(salary_amt)).IFNULL(0.0).GREATEST(0.0).ROUND(4) AS bonus_share_rt
  FROM `enterprise.core_hr_04_anl.employee_dim`
 GROUP BY department_id
```

### 3.4 Inline Expression Variables: The `WITH()` Expression
The `WITH()` expression binds one or more local variables within a scalar or post-aggregate expression and returns the evaluated `result_expression`:

```text
WITH(variable_name AS expression [, ...], result_expression)
```

- **Sequential Lexical Scope and Single Evaluation:** Each variable name must be unique within the `WITH()` block. Every assigned expression evaluates **once** (even for volatile functions such as `RAND()`, where `WITH(r AS RAND(), r - r)` deterministically yields `0.0`). Each variable is visible to all subsequent variable assignments and to `result_expression`.
- **Binding Aggregate and Analytic Results:** Aggregate and window function results can be stored directly in `WITH()` variables (`WITH(s AS SUM(x), c AS COUNT(x), SAFE_DIVIDE(s, c).ROUND(4))`), preventing duplicate aggregate expressions across numerators, denominators, and clamping bounds without introducing an extra CTE stage.
- **Compiler Restrictions:**
  1. Variables created inside `WITH()` **cannot** be passed as arguments *into* aggregate or analytic functions (`WITH(diff AS a - b, AVG(diff))` triggers a compilation error).
  2. `WITH()` expressions cannot be used inside templated SQL user-defined functions declared with `ANY TYPE` parameters.

```sql
WITH
  regional_orders AS (
    SELECT region_cd,
           order_amt,
           refund_amt,
           fee_amt,
           shipping_cost_amt
      FROM `enterprise.retail_sales_04_anl.order_fact`
     WHERE order_dt >= '2026-01-01'
  )
SELECT region_cd,
       -- Scalar WITH() binding in a row-level or grouped expression
       WITH(
         net_sales_amt AS SUM(order_amt) - SUM(refund_amt),
         cost_tot_amt  AS SUM(fee_amt) + SUM(shipping_cost_amt),
         profit_amt    AS net_sales_amt - cost_tot_amt,
         SAFE_DIVIDE(profit_amt, net_sales_amt).IFNULL(0.0).GREATEST(-1.0).ROUND(4)
       )                       AS operating_margin_rt,
       SUM(order_amt).ROUND(2) AS gross_sales_amt
  FROM regional_orders
 GROUP BY region_cd
```

### 3.5 Distinction from Pipe Syntax (`|>`)
Engineers must separate chained function calls from BigQuery Pipe Syntax (`|>`):
- **Pipe Syntax (`|>`)** operates across the relational dataflow level. Each pipe operator consumes a tabular relation and emits an altered relation.
- **Chained Function Calls (`.`) and `WITH()` Expressions** operate across scalar or post-aggregate expressions within individual column projections, filters, or window definitions.

Both mechanisms complement each other within unified query pipelines:

```sql
FROM `enterprise.retail_sales_04_anl.order_fact`
|> WHERE order_status_cd = 'COMPLETED'
|> EXTEND (order_note_txt).TRIM().UPPER()            AS clean_note_txt,
          (order_amt * (1.0 - discount_rt)).ROUND(2) AS final_order_amt
|> AGGREGATE SUM(final_order_amt).ROUND(2) AS revenue_tot_amt
   GROUP BY clean_note_txt
```

---

## 4. Aggregations, Window Functions, and `QUALIFY`

GoogleSQL provides analytical operations for multi-dimensional aggregation and window ranking.

### 4.1 Multi-Dimensional Grouping
- **`GROUP BY ALL`:** Infers all non-aggregated expressions in the `SELECT` list automatically.
- **`ROLLUP`:** Generates hierarchical aggregation subtotals from right to left across declared keys.
- **`CUBE`:** Produces all $2^n$ combinations of grouping columns.
- **`GROUPING SETS`:** Computes explicit aggregation subsets within a single query pass.
- **`GROUPING(column)`:** Returns `0` if the column is an active grouping element, and `1` if it has been aggregated into a subtotal.

```sql
SELECT region_cd,
       sales_channel_cd,
       GROUPING(region_cd) AS is_region_subtotal_ind,
       SUM(revenue_amt)    AS revenue_tot_amt
  FROM `retail_sales_04_anl.sales_fact`
 GROUP BY ROLLUP (region_cd, sales_channel_cd)
```

### 4.2 Window Functions, Frames, and the `QUALIFY` Clause
Window functions compute calculations across partitions without collapsing individual rows into groups.
- The `WINDOW` clause defines named, reusable window specifications.
- The `QUALIFY` clause filters rows directly using window function results, eliminating nested wrapper subqueries.

#### 4.2.1 Window Analytic Frames and Ordering Ties (`RANGE` vs. `ROWS`)
When an analytic window function includes an `ORDER BY` clause without an explicit frame specification, GoogleSQL applies the default frame `RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW`.

This default behaves differently than many developers anticipate when ordering keys contain duplicate values (ties):
- **`RANGE` Frame (Default):** Values identical to the current row in the ordering key are considered peers. The aggregation lumps all tied rows into the intermediate calculation simultaneously, emitting identical running totals for all duplicate keys.
- **`ROWS` Frame (Explicit):** Evaluates physical rows sequentially. To accumulate metrics strictly row-by-row regardless of duplicate ordering values, engineers must specify `ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW`.

```sql
SELECT customer_id,
       order_dt,
       order_amt,
       SUM(order_amt) OVER (
         PARTITION BY customer_id
             ORDER BY order_dt
              ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
       ) AS cum_order_amt
  FROM `retail_sales_04_anl.order_fact`;

 SELECT customer_id,
        order_id,
        order_amt,
        ROW_NUMBER() OVER w AS purchase_rank_qty
   FROM `retail_sales_04_anl.order_fact`
QUALIFY purchase_rank_qty <= 3
 WINDOW w AS (
          PARTITION BY customer_id
              ORDER BY order_amt DESC
        );
```

### 4.3 Multi-Level Aggregation (Nested Aggregations with GROUP BY Modifier)

GoogleSQL supports multi-level aggregation, allowing an aggregate function to take another aggregate function as an argument. This syntax enables nested summarization in a solitary query block without intermediate subqueries or Common Table Expressions.

```sql
-- bqfmt: skip
SELECT product_nm,
       ROUND(AVG(SUM(revenue_amt) GROUP BY DATE(sale_ts)), 2) AS avg_daily_sales_amt
  FROM `enterprise.retail_sales_04_anl.sales_fact`
 GROUP BY product_nm;
```

#### 4.3.1 Syntax Grammar
The grammar defines an outer aggregate wrapper enclosing an inner aggregate function with an internal `GROUP BY` modifier:

```text
outer_aggregate_function(
  [ DISTINCT ]
  inner_aggregate_function(expression)
  [ GROUP BY inner_grouping_expression [, ...] [ HAVING having_expression ] ]
)
```

The inner function computes an intermediate aggregate for each subgroup defined by the `GROUP BY` modifier. The optional inner `HAVING` clause filters intermediate groups before values enter the enclosing aggregate function.

#### 4.3.2 Execution Workings and Internal Reduction
The engine resolves multi-level aggregation through a coordinated two-phase evaluation within a single execution stage:
- **Phase 1 (Inner Grouping):** Worker slots partition incoming rows by the composite set of outer `GROUP BY` columns and inner `GROUP BY` modifier expressions. The engine evaluates the inner aggregate function across each partition. If an inner `HAVING` clause is present, the worker drops intermediate rows where the predicate evaluates to `FALSE` or `NULL`.
- **Phase 2 (Outer Aggregation):** The intermediate values flow directly into the outer aggregate function. The outer function summarizes these values across the primary query grouping keys.

This execution topology eliminates intermediate shuffle barriers and temporary table materialization. The physical planner executes both hierarchical levels in a unified pipeline, conserving slot memory and network bandwidth.

#### 4.3.3 Operational Use Cases (When to Use)
Multi-level aggregation addresses three primary architectural requirements:

- **Multi-Tier Hierarchical Metrics:** Compute statistical distributions over subgroup metrics within a single pass. Common patterns include averaging daily sales totals, finding peak hourly surges per merchant, or calculating quantiles of subgroup session lengths.
- **Eliminating Overcounting Across One-to-Many Joins:** When joining parent entities with child tables (such as customers to orders, or employees to dependents), child row cardinality duplicates parent attributes. Wrapping parent metrics in `ANY_VALUE(...) GROUP BY entity_id` guarantees that each parent value enters the outer aggregate calculation exactly once.
- **Query Simplification:** Inlining multi-stage reductions eliminates verbose CTE boilerplate and subquery indirection, improving query maintainability.

```sql
-- bqfmt: skip
-- Join deduplication: Evaluates salary once per employee regardless of dependent count
SELECT ROUND(AVG(ANY_VALUE(e.salary_amt) GROUP BY e.employee_id), 2) AS avg_salary_amt
  FROM `enterprise.core_hr_04_anl.employee_dim` AS e
       INNER JOIN
       `enterprise.core_hr_04_anl.dependent_dim` AS d
       USING (employee_id)
 WHERE d.relationship_cd = 'Child';
```

#### 4.3.4 When Not to Use (Architectural Alternatives)
Engineers must apply alternative language constructs under the following conditions:
- **Dimensional Subtotals and Grand Totals:** When reporting requires output rows at multiple aggregation granularities, use `ROLLUP`, `CUBE`, or `GROUPING SETS`. Multi-level aggregation collapses intermediate levels into a solitary output scalar rather than emitting multi-granularity rows.
- **Preserving Row-Level Lineage:** When queries require unaggregated row details alongside group totals, use analytic window functions (`OVER (PARTITION BY ...)`).
- **Nesting Depth Beyond Two Levels:** The query engine caps multi-level aggregation at two nested functions. When metrics mandate three or more reduction tiers, declare explicit Common Table Expressions.

#### 4.3.5 Syntactic Invariants and Engine Constraints
Multi-level aggregation queries must obey five explicit compiler invariants:
- **Nesting Boundary:** Queries cannot nest more than two aggregate functions. Constructs such as `SUM(AVG(MIN(x) GROUP BY y) GROUP BY z)` trigger a compilation error.
- **Prohibited Internal Clauses:** Inner aggregate invocations cannot contain `ORDER BY`, `LIMIT`, `IGNORE NULLS`, or `RESPECT NULLS`.
- **HAVING Restrictions:** The inner modifier supports standard boolean `HAVING` conditions, but rejects `HAVING MIN` and `HAVING MAX` clauses.
- **Incompatible Features:** Multi-level aggregates cannot execute inside `PIVOT` operators, `GROUPING()` functions, differential privacy routines, or queries specifying `AGGREGATION_THRESHOLD`. Collation on grouping keys is prohibited.
- **Non-Empty Argument Invariant:** The inner function must accept an explicit column or expression argument. Wildcard arguments (such as `COUNT(* GROUP BY col)`) are invalid.

Executable implementations of official and production patterns reside in [`multi_level_aggregation.sql`](../examples/multi_level_aggregation.sql).

---

## 5. Recursive Common Table Expressions

A recursive CTE computes transitive closures and hierarchical relationships using fixed-point iteration.

```sql
WITH RECURSIVE
  org_hierarchy AS (
    -- Anchor member
    SELECT employee_id, manager_id, 1 AS org_depth_qty
      FROM `core_hr_04_anl.employee_dim`
     WHERE manager_id IS NULL
     UNION ALL
    -- Recursive member
    SELECT e.employee_id, e.manager_id, h.org_depth_qty + 1
      FROM `core_hr_04_anl.employee_dim` AS e
           INNER JOIN
           org_hierarchy AS h
           ON e.manager_id = h.employee_id
     WHERE h.org_depth_qty < 20
  )
SELECT employee_id, manager_id, org_depth_qty
  FROM org_hierarchy
 ORDER BY org_depth_qty, employee_id
```

*Structural Invariants:*
- Anchor and recursive branches must be combined via `UNION ALL` (`UNION DISTINCT` is prohibited in recursive CTEs).
- The recursive member must reference the recursive target CTE exactly once in its `FROM` clause.
- Recursive members cannot include aggregate functions or window functions.

---

## 6. Native JSON Operations and Semi-Structured Data

GoogleSQL provides native binary `JSON` support. This format stores nested data structures efficiently and permits schema-agnostic querying without JSON string re-parsing.

### 6.1 Path Navigation and Subscripting
Engineers extract JSON elements using dot notation or bracket subscripting. Path expressions return values of type `JSON`:

```sql
SELECT payload_json.user.id               AS user_json,
       payload_json['user']['address'][0] AS primary_address_json
  FROM `enterprise.telem_traffic_01_lnd.event_raw`
```

### 6.2 Type Casting and Scalar Extraction
Because path navigation yields `JSON` tokens, engineers cast values to SQL primitive types using explicit scalar constructors:
- `STRING(json_expr)`: Extracts a scalar string without enclosing JSON quotes.
- `INT64(json_expr)`: Parses numeric JSON integers into 64-bit signed integers.
- `FLOAT64(json_expr)`: Parses floating-point numbers into 64-bit floats.
- `BOOL(json_expr)`: Converts JSON booleans into SQL booleans.

```sql
SELECT STRING(payload_json.user.email) AS email_txt,
       INT64(payload_json.user.age)    AS age_qty,
       BOOL(payload_json.is_active)    AS active_ind
  FROM `enterprise.telem_traffic_01_lnd.event_raw`
```

### 6.3 Safe Parsing and Lax Conversion Functions
- **`PARSE_JSON(string_expr)`:** Parses a JSON-formatted string into native `JSON`. If the string is malformed, evaluation fails.
- **`SAFE.PARSE_JSON(string_expr)`:** Returns `NULL` if the input string contains invalid JSON syntax.
- **`JSON_VALUE(json_expr [, json_path])`:** Extracts a scalar value as SQL `STRING`.
- **`JSON_QUERY(json_expr [, json_path])`:** Extracts a sub-object or array as native `JSON`.
- **`JSON_QUERY_ARRAY(json_expr [, json_path])`:** Extracts a JSON array as `ARRAY<JSON>`.
- **`JSON_VALUE_ARRAY(json_expr [, json_path])`:** Extracts a JSON array of scalar strings as `ARRAY<STRING>`.
- **`LAX_INT64(json_expr)`:** Extracts an integer or parses a numeric string as `INT64`, returning `NULL` on type mismatch.
- **`LAX_STRING(json_expr)`:** Converts scalar JSON strings, numbers, or booleans into SQL `STRING`.
- **`LAX_BOOL(json_expr)`:** Parses boolean literals or string boolean tokens into SQL `BOOL`.
- **`LAX_FLOAT64(json_expr)`:** Parses floating-point numbers or numeric strings into SQL `FLOAT64`.

### 6.4 Array Unnesting with JSON
Engineers combine `JSON_QUERY_ARRAY()` with `UNNEST()` to iterate over dynamic JSON collections:

```sql
SELECT e.event_id,
       STRING(item.sku) AS sku_cd,
       INT64(item.qty)  AS item_qty
  FROM `enterprise.telem_traffic_01_lnd.event_raw` AS e
       LEFT JOIN
       UNNEST(JSON_QUERY_ARRAY(e.payload_json.items)) AS item
```

---

## 7. Type Casting Semantics, Rounding, and Precision Controls

GoogleSQL enforces strict type safety and deterministic casting semantics across integer, floating-point, and high-precision decimal domains.

### 7.1 `CAST(... AS INT64)` Rounding vs. Truncation
In GoogleSQL, casting fractional values or fixed-point decimals to integers does not truncate toward zero. The specification mandates **round-half-away-from-zero**:
- The expression `CAST(1.4 AS INT64)` yields `1`.
- The expression `CAST(1.5 AS INT64)` yields `2`.
- The expression `CAST(-1.5 AS INT64)` yields `-2`.

If business logic requires truncation toward zero, engineers must explicitly invoke `TRUNC()`:
```sql
-- Rounding (Default GoogleSQL CAST semantics: half-away-from-zero)
SELECT CAST(1.5 AS INT64) AS rounded_val;

-- Truncation (Explicit integer truncation toward zero)
SELECT CAST(TRUNC(1.5) AS INT64) AS truncated_val;
```

### 7.2 Safe Casting with `SAFE_CAST`
Standard `CAST(expr AS target_type)` triggers a runtime query failure if the input string or value cannot be converted or causes numerical overflow. In contrast, `SAFE_CAST` returns `NULL` when conversion fails:
```sql
SELECT SAFE_CAST('2026-03-01' AS DATE)   AS valid_dt,
       SAFE_CAST('invalid_date' AS DATE) AS null_dt
```

### 7.3 Numeric Precision and Mantissa Capacity
Engineers select numeric representations based on dynamic range and precision requirements:

| Type | Storage Size | Precision Boundaries | Mathematical Semantics |
| :--- | :--- | :--- | :--- |
| **`INT64`** | 8 bytes | $[-2^{63}, 2^{63}-1]$ | Exact integer arithmetic |
| **`FLOAT64`** | 8 bytes | 53-bit mantissa ($\approx 15\text{--}17$ digits) | IEEE-754 double-precision floating point |
| **`NUMERIC`** | 16 bytes | 38 digits (29 integer, 9 fractional) | Exact decimal fixed-point (Scale $10^9$) |
| **`BIGNUMERIC`** | 32 bytes | 77 digits (39 integer, 38 fractional) | Exact decimal fixed-point (Scale $10^{38}$) |

When converting `NUMERIC` to `FLOAT64`, the engine preserves least-significant-bit rounding invariants to ensure IEEE-754 round-to-nearest-even tie-breaking never mistakes inexact quotients for exact halfway points.

### 7.4 Division Operators and Zero Divisor Protection
GoogleSQL differentiates between floating-point division and integer division:
- **Floating-Point Division (`/`):** The `/` operator always evaluates floating-point division returning `FLOAT64` (for example, `5 / 2` yields `2.5`).
- **Integer Division (`DIV`):** For integer division that truncates towards zero and returns an `INT64`, engineers must invoke `DIV(dividend, divisor)`. The expression `DIV(5, 2)` returns `2`.
- **Zero-Divisor Safety (`SAFE_DIVIDE`):** Dividing by zero via `/` or `DIV()` halts query execution with a runtime `division by zero` error. Use `SAFE_DIVIDE(x, y)` to return `NULL` cleanly when the divisor evaluates to zero or overflow occurs.

```sql
SELECT 5 / 2              AS float_quotient_val,
       DIV(5, 2)          AS int_quotient_qty,
       SAFE_DIVIDE(10, 0) AS safe_quotient_val
```

### 7.5 String Concatenation and Null Propagation in `CONCAT`
In GoogleSQL, `CONCAT(str1, str2, ...)` returns `NULL` if any argument evaluates to `NULL`. Concatenating nullable attributes (such as middle initials or secondary address lines) nullifies the entire resulting string. To preserve non-null fragments, wrap nullable columns in `IFNULL(col, '')` or use `FORMAT('%s%s', str1, IFNULL(str2, ''))`.

### 7.6 Temporal Functions, Timezones, and Boundary Crossings
Production queries in BigQuery execute in UTC by standard engineering policy (`CURRENT_DATE('UTC')`, `CURRENT_TIMESTAMP()`) unless explicitly documented in the query header that logic deliberately operates within a designated local civil timezone (such as `CURRENT_DATE('America/New_York')`).

- **Timezone Drift:** Omitting timezone parameters from `CURRENT_DATE()` defaults to UTC. Depending on the time of day, querying `CURRENT_DATE()` can evaluate to the subsequent calendar date relative to local civil business time.
- **Boundary Crossings in `DATE_DIFF`:** The `DATE_DIFF(later_date, earlier_date, date_part)` function counts the number of date part boundaries crossed between two dates, rather than elapsed time spans. For instance, `DATE_DIFF('2026-04-01', '2026-03-31', MONTH)` evaluates to `1` because a calendar month boundary was crossed, despite only twenty-four hours elapsing.
- **Daylight Saving Time Transitions:** Adding intervals via `TIMESTAMP_ADD(ts, INTERVAL 1 DAY)` increments absolute time by exactly 86,400 seconds. On days with Daylight Saving Time shifts (23 or 25 hours), timestamp arithmetic alters the wall-clock hour. In contrast, `DATETIME_ADD` increments civil calendar days while preserving wall-clock hours.

---

## 8. Related Specifications for DDL, Scripting, and DML

- **DDL Specifications:** Consult [Data Definition Language (DDL) Reference](ddl_reference.md) for datasets, partitioned/clustered tables, clones, snapshots, materialized views, search/vector indexes, UDFs, and TVFs.
- **Procedural Scripting:** Consult [Procedural SQL and Scripting](procedural_sql_and_scripting.md) for `BEGIN...END` blocks, `DECLARE`, loops, dynamic `EXECUTE IMMEDIATE`, exception handling, and system variables.
- **DML and Transactions:** Consult [DML and Transactions Guide](dml_and_transactions.md) for `INSERT`, `UPDATE`, `DELETE`, `MERGE` partition-pruned mutations, and multi-statement ACID transactions.
- **Pipe Syntax:** Consult [Pipe Query Syntax Reference](pipe_syntax.md) for linear relational pipeline operations.
- **Query Optimization:** Consult [Query Design and Optimization Framework](query_design_and_optimization.md) for execution cost models.
- **Machine Learning:** Consult [BigQuery Machine Learning](bigquery_ml.md) for in-database model declarations.

Executable implementations of production DDL and DML patterns reside in [`ddl_and_dml_patterns.sql`](../examples/ddl_and_dml_patterns.sql).



