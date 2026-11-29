# BigQuery and GoogleSQL Anti-Patterns Catalog

This catalog documents common query anti-patterns observed in BigQuery and GoogleSQL codebases. It provides the architectural failure mechanism, slot resource impact, and corrected implementations for each pattern.

```sql
-- Anti-Pattern: Self-Join for Deduplication (High Slot MS, Heavy Shuffle)
SELECT o.*
  FROM `retail_sales_04_anl.order_fact` AS o
       INNER JOIN
       (
         SELECT customer_id, MAX(order_ts) AS max_order_ts
           FROM `retail_sales_04_anl.order_fact`
          GROUP BY customer_id
       ) AS latest
       ON  o.customer_id = latest.customer_id
       AND o.order_ts    = latest.max_order_ts
```

---

## 1. Unnecessary Full Column Projection (`SELECT *`)

### Mechanical Failure and Risk Boundaries
Capacitor stores table columns in isolated physical chunks on Colossus. Declaring `SELECT *` forces worker slots to request, transfer, and decode every column in the schema, bypassing columnar projection pruning.

- **Persistent Tables:** Scanning unneeded columns inflates memory bandwidth and increases scan costs.
- **External Tables (Strictly Prohibited):** Using `SELECT *` on external tables (BigLake, object tables, Cloud Storage formats, Google Drive, Sheets) introduces severe operational failure risks. External schemas evolve without database control; upstream producers can append wide columns or alter layouts, unexpectedly multiplying scan volume by orders of magnitude or breaking downstream contracts.

### Conditioned Exceptions (When `SELECT *` Is Permissible)
Wildcard projection is valid when conditioned on certainty of correctness:
1. **Verifiably Complete Consumption:** When downstream computations or destination pipelines genuinely require all schema columns.
2. **Localized Intermediate Representations (CTEs and Temp Tables):** Projecting `SELECT *` from localized structures (such as `CREATE TEMP TABLE` or CTEs) is completely permissible because the author explicitly defines, bounds, and isolates the projected schema.

```sql
-- Anti-Pattern 1: Unnecessary column scan on wide persistent table (85 columns read)
SELECT *
  FROM `telem_traffic_01_lnd.raw_event_jnl`
 WHERE event_dt = CURRENT_DATE();

-- Anti-Pattern 2: Wildcard scan on external table with uncontrolled schema drift
SELECT *
  FROM `ext_partner_01_lnd.partner_event_raw`;

-- Compliant Form 1: Explicit column projection on persistent storage
SELECT event_id, user_id, event_ts
  FROM `telem_traffic_01_lnd.raw_event_jnl`
 WHERE event_dt = CURRENT_DATE();

-- Compliant Form 2: Localized projection from an author-controlled CTE
WITH
  filtered_events AS (
    SELECT event_id, user_id, event_ts
      FROM `telem_traffic_01_lnd.raw_event_jnl`
     WHERE event_dt = CURRENT_DATE()
  )
SELECT *
  FROM filtered_events;
```

---

## 2. Function-Wrapped Partition Filtering

### Mechanical Failure
Wrapping a partition column inside a scalar function prevents the logical optimizer from resolving static pruning constraints when compiling queries. The query coordinator fails to prune unselected partition directories, initiating a full table scan. Pruning fails completely.

```sql
-- Non-Compliant Form (Evaluates function on every row; scans entire table)
SELECT COUNT(*) AS action_qty
  FROM `telem_traffic_04_anl.user_action_fact`
 WHERE EXTRACT(YEAR FROM event_ts) = 2026
   AND EXTRACT(MONTH FROM event_ts) = 3;

-- Corrected Form (Static bounds enable compilation-time partition pruning)
SELECT COUNT(*) AS action_qty
  FROM `telem_traffic_04_anl.user_action_fact`
 WHERE event_ts >= '2026-03-01 00:00:00 UTC'
   AND event_ts < '2026-04-01 00:00:00 UTC';
```

---

## 3. Self-Joins for Record Deduplication

### Mechanical Failure
Joining a table with an aggregated subquery of itself requires two full scans of the base relation. Both scans redistribute rows across the network shuffle tier, multiplying total slot compute time. Avoid self-joins.

```sql
-- Non-Compliant Form (Two table scans plus distributed hash join)
SELECT o.order_id, o.customer_id, o.order_amt
  FROM `retail_sales_04_anl.order_fact` AS o
       INNER JOIN
       (
         SELECT customer_id, MAX(order_ts) AS latest_order_ts
           FROM `retail_sales_04_anl.order_fact`
          GROUP BY customer_id
       ) AS m
       ON  o.customer_id = m.customer_id
       AND o.order_ts    = m.latest_order_ts;

-- Corrected Form (Single table scan with in-memory window filter)
 SELECT order_id, customer_id, order_amt
   FROM `retail_sales_04_anl.order_fact`
QUALIFY ROW_NUMBER() OVER (
          PARTITION BY customer_id
              ORDER BY order_ts DESC
        ) = 1;
```

---

## 4. Unpinned Multiple CTE Re-Evaluation

### Mechanical Failure
By default, Common Table Expressions act as inline syntactic macros. When a query references a complex CTE in multiple join branches, BigQuery may re-evaluate the CTE pipeline repeatedly, multiplying compute slots and shuffle memory pressure. Pin shared CTEs.

```sql
-- Non-Compliant Form (May evaluate daily_totals twice across separate joins)
WITH
  daily_totals AS (
    SELECT customer_id, SUM(transaction_amt) AS spend_tot_amt
      FROM `fin_ledger_04_anl.transaction_fact`
     WHERE transaction_dt = CURRENT_DATE()
     GROUP BY customer_id
  )
SELECT a.customer_id, a.spend_tot_amt, b.credit_limit_amt
  FROM daily_totals AS a
       LEFT JOIN
       `fin_ledger_04_anl.credit_limit_dim` AS b
       ON a.customer_id = b.customer_id
 UNION ALL
SELECT c.customer_id, c.spend_tot_amt, 0
  FROM daily_totals AS c
 WHERE c.spend_tot_amt > 5000.00;

-- Corrected Form (Materializes intermediate state into a temporary table)
CREATE TEMP TABLE temp_daily_spend_agg
AS (
  SELECT customer_id, SUM(transaction_amt) AS spend_tot_amt
    FROM `fin_ledger_04_anl.transaction_fact`
   WHERE transaction_dt = CURRENT_DATE()
   GROUP BY customer_id
);

SELECT a.customer_id, a.spend_tot_amt, b.credit_limit_amt
  FROM temp_daily_spend_agg AS a
       LEFT JOIN
       `fin_ledger_04_anl.credit_limit_dim` AS b
       ON a.customer_id = b.customer_id
 UNION ALL
SELECT c.customer_id, c.spend_tot_amt, 0
  FROM temp_daily_spend_agg AS c
 WHERE c.spend_tot_amt > 5000.00;
```

---

## 5. Unfiltered Cross Joins and Cartesian Expansion

### Mechanical Failure
Omitting join conditions generates the Cartesian product ($M \times N$) of input relations. This intermediate volume exhausts worker RAM buffers, forcing gigabytes of shuffle spill to persistent storage. Spills kill throughput.

```sql
-- Non-Compliant Form (Emits billions of synthetic tuples into shuffle)
SELECT o.order_id, p.promotion_cd
  FROM `retail_sales_04_anl.order_fact` AS o
       CROSS JOIN
       `retail_promo_04_anl.promotion_dim` AS p
 WHERE o.order_amt >= p.min_order_amt;

-- Corrected Form (Translates condition into an explicit theta join)
SELECT o.order_id, p.promotion_cd
  FROM `retail_sales_04_anl.order_fact` AS o
       INNER JOIN
       `retail_promo_04_anl.promotion_dim` AS p
       ON o.order_amt >= p.min_order_amt;
```

---

## 6. Shuffling Raw `NUMERIC` Instead of Converting Late

### Mechanical Failure
As documented in the GoogleSQL engine analysis, `NUMERIC` occupies 16 bytes and executes through scalar ALU carry chains. Shuffling raw `NUMERIC` columns doubles network bandwidth compared to 8-byte `FLOAT64` values. Cast early.

```sql
-- Non-Compliant Form (Shuffles 16-byte NUMERIC values across 100M keys)
SELECT account_id,
       CAST(SUM(transaction_amt) AS FLOAT64).ROUND(2) AS transaction_tot_amt
  FROM `fin_ledger_04_anl.ledger_entry_fact`
 GROUP BY account_id;

-- Corrected Form (Converts to FLOAT64 before shuffle when approximate precision suffices)
SELECT account_id,
       SUM(
         CAST(transaction_amt AS FLOAT64)
       ).ROUND(2) AS transaction_tot_amt
  FROM `fin_ledger_04_anl.ledger_entry_fact`
 GROUP BY account_id;
```
*(Note: Maintain raw `NUMERIC` arithmetic throughout when financial currency precision mandates zero decimal rounding drift).*

---

## 7. Projecting Unrounded `FLOAT64` Calculations in Output Tables

### Mechanical Failure
Arithmetic over `FLOAT64` expressions produces IEEE 754 representation artifacts with noisy trailing decimal fractions. Exposing raw, unrounded transformed floats in resulting tables or views clutters downstream consumption and implies false precision. Restrict output precision by chaining `.ROUND(N)` onto transformed expressions calibrated to domain context.

```sql
-- Non-Compliant Form (Emits unrounded IEEE 754 floating-point noise)
CREATE OR REPLACE TABLE `retail_sales_08_met.daily_order_metric_met`
AS (
  SELECT customer_id,
         AVG(order_amt)                                AS avg_order_amt,
         SUM(order_amt * discount_rt) / SUM(order_amt) AS effective_discount_rt
    FROM `retail_sales_04_anl.order_fact`
   GROUP BY customer_id
);

-- Corrected Form (Chains .ROUND() onto output fields calibrated to domain precision)
CREATE OR REPLACE TABLE `retail_sales_08_met.daily_order_metric_met`
AS (
  SELECT customer_id,
         AVG(order_amt).ROUND(2)                                                        AS avg_order_amt,
         SAFE_DIVIDE(SUM(order_amt * discount_rt), SUM(order_amt)).IFNULL(0.0).ROUND(4) AS effective_discount_rt
    FROM `retail_sales_04_anl.order_fact`
   GROUP BY customer_id
);
```

---

## 8. The `NOT IN` Subquery with `NULL` Values

### Mechanical Failure
Under ANSI SQL three-valued logic, boolean comparisons against `NULL` yield `UNKNOWN`. The expression `x NOT IN (val1, val2, NULL)` expands logically to the conjunction `x != val1 AND x != val2 AND x != NULL`. Because `x != NULL` evaluates to `UNKNOWN`, the conjoined boolean predicate can never evaluate to `TRUE`. If the subquery in a `NOT IN` clause produces even a single `NULL` value (or if the evaluated column is nullable), the entire `NOT IN` predicate evaluates to `UNKNOWN` or `FALSE` for every candidate row. The query returns zero rows silently without throwing an error.

```sql
-- Non-Compliant Form (Returns zero rows if churned_customer_dim contains any NULL customer_id)
SELECT c.customer_id, c.customer_nm
  FROM `retail_sales_04_anl.customer_dim` AS c
 WHERE c.customer_id NOT IN (
         SELECT customer_id
           FROM `crm_intel_04_anl.churned_customer_dim`
       );

-- Corrected Form 1: NOT EXISTS preserves correct set exclusion semantics
SELECT c.customer_id, c.customer_nm
  FROM `retail_sales_04_anl.customer_dim` AS c
 WHERE NOT EXISTS(
             SELECT 1
               FROM `crm_intel_04_anl.churned_customer_dim` AS ch
              WHERE ch.customer_id = c.customer_id
       );

-- Corrected Form 2: Anti-join via LEFT JOIN ... WHERE IS NULL
SELECT c.customer_id, c.customer_nm
  FROM `retail_sales_04_anl.customer_dim` AS c
       LEFT JOIN
       `crm_intel_04_anl.churned_customer_dim` AS ch
       ON c.customer_id = ch.customer_id
 WHERE ch.customer_id IS NULL;
```

---

## 9. Comma `UNNEST` Silently Dropping Rows on Empty or NULL Arrays

### Mechanical Failure
The comma cross join syntax `FROM table, UNNEST(array_column)` executes an inner relational product between each parent row and the unnested elements of its array. If `array_column` is an empty array (`[]`) or evaluates to `NULL`, unnesting produces zero child tuples. Consequently, the inner join drops the entire parent row from the query output. When calculating parent-level totals or reporting across all entities, this behavior silently discards entities with zero child events.

```sql
-- Non-Compliant Form (Silently drops customers who have placed zero orders)
SELECT c.customer_id, t.transaction_id, t.transaction_amt
  FROM `retail_sales_04_anl.customer_dim` AS c,
       UNNEST(c.transactions) AS t;

-- Corrected Form (LEFT JOIN preserves parent customer records lacking transactions)
SELECT c.customer_id, t.transaction_id, t.transaction_amt
  FROM `retail_sales_04_anl.customer_dim` AS c
       LEFT JOIN
       UNNEST(c.transactions) AS t;
```

---

## 10. Relying on Non-Enforced Primary Keys and Duplication Fan-Out

### Mechanical Failure
GoogleSQL permits declaring `PRIMARY KEY (column) NOT ENFORCED` on persistent tables. However, the storage subsystem does not validate uniqueness during ingest (`INSERT`, `LOAD DATA`, or `MERGE`). Upstream ingestion pipelines can append duplicate records without compiler or storage errors.

Crucially, the BigQuery query optimizer leverages declared primary and foreign key constraints as trusted metadata to eliminate joins, reorder join trees, and push down aggregates. If duplicate records exist in a table declared with a non-enforced primary key:
1. Downstream joins may produce unexpected row fan-out, multiplying metric totals.
2. The query optimizer may eliminate dimension joins under the false assumption that every child row joins to exactly one parent row, silently corrupting analytical metrics.

Always enforce uniqueness upstream, or explicitly deduplicate candidate tables prior to join evaluation:

```sql
-- Non-Compliant Form (Relies on non-enforced primary key; fans out on duplicates)
SELECT o.order_id, c.customer_id, c.customer_nm
  FROM `retail_sales_04_anl.order_fact` AS o
       INNER JOIN
       `retail_sales_04_anl.customer_dim` AS c
       ON o.customer_id = c.customer_id;

-- Corrected Form (Explicitly deduplicates on primary key prior to joining)
WITH
  unique_customers AS (
     SELECT customer_id, customer_nm
       FROM `retail_sales_04_anl.customer_dim`
    QUALIFY ROW_NUMBER() OVER (
              PARTITION BY customer_id
                  ORDER BY update_ts DESC
            ) = 1
  )
SELECT o.order_id, c.customer_id, c.customer_nm
  FROM `retail_sales_04_anl.order_fact` AS o
       INNER JOIN
       unique_customers AS c
       ON o.customer_id = c.customer_id;
```

---

## 11. DML and Concurrency Anti-Patterns

### 11.1 High-Frequency Single-Row Mutations
Executing thousands of standalone `INSERT`, `UPDATE`, or `DELETE` statements exhausts project slot quotas. Each statement creates a separate query job compilation DAG and writes small uncoalesced mutation deltas to Capacitor metadata. Slot starvation follows.
Stage incoming mutation records in memory or micro-batch staging tables. Then apply a single set-based `MERGE` statement or stream records through the Storage Write API.

```sql
-- Non-Compliant Form (Iterative single-row updates consume massive slot quotas)
FOR row_rec IN (
  SELECT order_id, new_status_cd
    FROM `retail_sales_02_str.order_update_stg`
)
DO
  UPDATE `retail_sales_04_anl.order_fact`
     SET order_status_cd = row_rec.new_status_cd
   WHERE order_id = row_rec.order_id;
END FOR;

-- Corrected Form (Single atomic set-based MERGE)
MERGE INTO `retail_sales_04_anl.order_fact` AS target
USING `retail_sales_02_str.order_update_stg` AS source
   ON target.order_id = source.order_id
 WHEN MATCHED THEN
      UPDATE SET
        target.order_status_cd = source.new_status_cd;
```

### 11.2 Unguarded ROLLBACK in Exception Handlers
An error raised before `BEGIN TRANSACTION` or after `COMMIT TRANSACTION` still reaches `EXCEPTION WHEN ERROR THEN`. A `ROLLBACK TRANSACTION` there fails with "There is no active transaction to rollback", and that error replaces the one the handler caught, which hides the real cause. Wrapping the rollback in a nested `BEGIN ... EXCEPTION` block does not help, because the handler does not catch that error, and BigQuery defines no `@@in_transaction` variable.
Track the transaction in a `BOOL` variable: set it after `BEGIN TRANSACTION`, clear it after `COMMIT TRANSACTION`, roll back only while it is `TRUE`, and re-raise the original error.

```sql
-- Non-Compliant Form (an error before BEGIN TRANSACTION or after COMMIT makes the ROLLBACK fail and hides the original error)
BEGIN
  BEGIN TRANSACTION;

  UPDATE `fin_ledger_04_anl.account_dim`
     SET balance_amt = balance_amt - 100
   WHERE account_id = 'A';

  UPDATE `fin_ledger_04_anl.account_dim`
     SET balance_amt = balance_amt + 100
   WHERE account_id = 'B';

  COMMIT TRANSACTION;
EXCEPTION WHEN ERROR THEN
  ROLLBACK TRANSACTION;

  RAISE;
END;

-- Corrected Form (rolls back only while the transaction is open, then re-raises the original error)
DECLARE in_tx BOOL DEFAULT FALSE;

BEGIN
  BEGIN TRANSACTION;

  SET in_tx = TRUE;

  UPDATE `fin_ledger_04_anl.account_dim`
     SET balance_amt = balance_amt - 100
   WHERE account_id = 'A';

  UPDATE `fin_ledger_04_anl.account_dim`
     SET balance_amt = balance_amt + 100
   WHERE account_id = 'B';

  COMMIT TRANSACTION;

  SET in_tx = FALSE;
EXCEPTION WHEN ERROR THEN
  IF in_tx THEN
    ROLLBACK TRANSACTION;
  END IF;

  RAISE;
END;
```

### 11.3 MERGE Partition Purge Trap
Combining partition boundary predicates in the `ON` join clause with a `WHEN NOT MATCHED BY SOURCE THEN DELETE` clause purges historical data. Target rows failing the `ON` condition classify as unmatched by the source relation. When an engineer places lookback bounds in the `ON` clause, all historical partitions evaluate to false and undergo deletion.
Confine the `ON` condition to key equality. Place partition lookback filters directly on the `WHEN NOT MATCHED BY SOURCE` clause.

```sql
-- Non-Compliant Form (Places partition boundary in ON clause, purging historical partitions)
MERGE INTO `telem_traffic_01_lnd.daily_event_jnl` AS target
USING `telem_traffic_02_str.event_delta_stg` AS source
   ON     target.event_dt >= '2026-03-24'
      AND target.event_id = source.event_id
 WHEN MATCHED THEN
      UPDATE SET
        target.payload_txt = source.payload_txt
 WHEN NOT MATCHED BY SOURCE THEN
      DELETE;

-- Corrected Form (Bounds purge scope explicitly on the match clause)
MERGE INTO `telem_traffic_01_lnd.daily_event_jnl` AS target
USING `telem_traffic_02_str.event_delta_stg` AS source
   ON     target.event_dt = source.event_dt
      AND target.event_id = source.event_id
 WHEN MATCHED THEN
      UPDATE SET
        target.payload_txt = source.payload_txt
 WHEN NOT MATCHED BY SOURCE AND target.event_dt = '2026-03-24' THEN
      DELETE;
```

---

## 12. Machine Learning and Generative AI Anti-Patterns

### 12.1 Unbounded Full-Table Foundation Model Inference
Calling `AI.GENERATE` or remote Vertex AI models directly over large unpartitioned tables dispatches millions of external API calls. This saturates project API quotas, triggers HTTP 429 timeouts, and incurs runaway inference billing costs.
Filter candidate tables with explicit partition boundaries before running foundation models.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Dispatches 50 million API calls over unpartitioned table)
SELECT customer_id,
       AI.GENERATE(feedback_txt, connection_id => 'us.vertex_conn').result AS sentiment_txt
  FROM `crm_care_04_anl.customer_feedback_fact`;

-- Corrected Form (Filters recent unanalyzed records with explicit bounds)
SELECT customer_id,
       AI.GENERATE(feedback_txt, connection_id => 'us.vertex_conn').result AS sentiment_txt
  FROM `crm_care_04_anl.customer_feedback_fact`
 WHERE feedback_dt >= DATE_SUB(CURRENT_DATE(), INTERVAL 1 DAY)
   AND sentiment_status_cd = 'PENDING';
```

### 12.2 Missing Window Specification on Preprocessing Scalers
Built-in feature scalers such as `ML.STANDARD_SCALER` compute mean and variance over the full training partition. Omitting the mandatory empty analytic clause `OVER ()` triggers a compilation syntax error.
Supply the empty `OVER ()` analytic clause on all Tier 1 distribution transformers in the `TRANSFORM` definition.

```sql
-- Non-Compliant Form (Syntax error: scaler requires empty window specification)
CREATE OR REPLACE MODEL `risk_scoring_06_trn.mdl_loan_risk`
TRANSFORM (
  ML.STANDARD_SCALER(income_amt) AS scaled_income_val,
  is_defaulted_ind
)
OPTIONS (
  model_type       = 'LOGISTIC_REG',
  input_label_cols = ['is_defaulted_ind']
)
AS (
  SELECT income_amt, is_defaulted_ind
    FROM `lend_loan_04_anl.loan_application_fact`
);

-- Corrected Form (Valid analytic window specification)
CREATE OR REPLACE MODEL `risk_scoring_06_trn.mdl_loan_risk`
TRANSFORM (
  ML.STANDARD_SCALER(income_amt) OVER () AS scaled_income_val,
  is_defaulted_ind
)
OPTIONS (
  model_type       = 'LOGISTIC_REG',
  input_label_cols = ['is_defaulted_ind']
)
AS (
  SELECT income_amt, is_defaulted_ind
    FROM `lend_loan_04_anl.loan_application_fact`
);
```

### 12.3 Training-Serving Skew from External Ad-Hoc Transforms
Preprocessing features in upstream SQL scripts before training decouples scaling parameters from the compiled model. Production inference pipelines must replicate identical transformations manually. Any divergence in rounding, null imputation, or categorical mappings skews prediction scores.
Embed all feature scaling and encoding steps directly inside the model `TRANSFORM` clause.

```sql
-- Non-Compliant Form (Decoupled transforms force duplicate inference logic)
CREATE TEMP TABLE temp_prepped_feature_stg
AS (
  SELECT (age_qty - 35.0) / 12.0 AS scaled_age_val, target_val
    FROM `risk_scoring_06_trn.applicant_training_mtx`
);

CREATE MODEL `risk_scoring_06_trn.mdl_applicant_score`
OPTIONS (
  model_type       = 'LINEAR_REG',
  input_label_cols = ['target_val']
)
AS (
  SELECT *
    FROM temp_prepped_feature_stg
);

-- Corrected Form (Embeds preprocessing into compiled model artifact)
CREATE MODEL `risk_scoring_06_trn.mdl_applicant_score`
TRANSFORM (
  ML.STANDARD_SCALER(age_qty) OVER () AS scaled_age_val,
  target_val
)
OPTIONS (
  model_type       = 'LINEAR_REG',
  input_label_cols = ['target_val']
)
AS (
  SELECT age_qty, target_val
    FROM `risk_scoring_06_trn.applicant_training_mtx`
);
```

### 12.4 Point-in-Time Temporal Feature Leakage
Joining predictive event tables to current entity snapshots incorporates feature values generated after the target event occurred. The resulting model learns from future information, producing inflated training accuracy that fails in production.
Execute point-in-time joins using `ML.ENTITY_FEATURES_AT_TIME` to select only feature snapshots that preceded each event.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Joins future feature values to historic events)
SELECT t.transaction_id, f.credit_scorecard_val
  FROM `fin_ledger_04_anl.transaction_fact` AS t
       INNER JOIN
       `risk_scoring_05_feat.customer_daily_feat` AS f
       ON t.customer_id = f.customer_id;

-- Corrected Form (Enforces strict point-in-time cutoffs on standardized entity_id/time columns)
SELECT entity_id,
       time                 AS cutoff_ts,
       credit_scorecard_val
  FROM ML.ENTITY_FEATURES_AT_TIME(
         TABLE `risk_scoring_05_feat.customer_daily_feat`,
         (
           SELECT CAST(customer_id AS STRING) AS entity_id,
                  transaction_ts              AS time
             FROM `fin_ledger_04_anl.transaction_fact`
            WHERE transaction_dt >= DATE '2026-03-01'
         ),
         num_rows             => 1,
         ignore_feature_nulls => TRUE
       );
```

### 12.5 CTE Inlining of Remote Model Endpoints
BigQuery treats Common Table Expressions as inline logical views. Referencing a CTE that contains `AI.EMBED` or `AI.GENERATE` across multiple query branches invokes remote model APIs repeatedly for identical input rows.
Materialize the intermediate embedding vectors (`.result`) into a temporary table once and evaluate exact vector distances with `COSINE_DISTANCE`.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Inlines CTE, invoking external embedding API multiple times)
WITH
  item_embeddings AS (
    SELECT item_id,
           AI.EMBED(
             item_desc,
             connection_id => 'us.vertex_conn',
             endpoint      => 'gemini-embedding-001'
           ).result AS embedding_vec
      FROM `ecom_catalog_04_anl.item_dim`
  )
SELECT a.item_id AS src_item_id,
       b.item_id AS dst_item_id
  FROM item_embeddings AS a
       INNER JOIN
       item_embeddings AS b
       ON a.item_id < b.item_id
 WHERE COSINE_DISTANCE(a.embedding_vec, b.embedding_vec) < 0.15;

-- Corrected Form (Materializes embedding vectors once before pairwise comparison)
CREATE TEMP TABLE temp_item_embedding_stg
AS (
  SELECT item_id,
         AI.EMBED(
           item_desc,
           connection_id => 'us.vertex_conn',
           endpoint      => 'gemini-embedding-001'
         ).result AS embedding_vec
    FROM `ecom_catalog_04_anl.item_dim`
);

SELECT a.item_id AS src_item_id,
       b.item_id AS dst_item_id
  FROM temp_item_embedding_stg AS a
       INNER JOIN
       temp_item_embedding_stg AS b
       ON a.item_id < b.item_id
 WHERE COSINE_DISTANCE(a.embedding_vec, b.embedding_vec) < 0.15;
```

---

## 13. Graph and GQL Anti-Patterns
 
### 13.1 Unbounded Path Quantifiers in Graph Traversals
Traversing property graphs with unbounded path quantifiers such as `-[e:Transfers]->*` instructs the engine to enumerate all possible paths across cyclic networks. Combinatorial expansion exhausts Borg slot memory.
Enforce finite path lengths with bounded quantifiers `{m, n}` and apply the cycle prevention filter `WHERE IS_ACYCLIC(path)`.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Unbounded traversal causes combinatorial explosion)
SELECT *
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH (src:Account)-[e:Transfers]->*(dst:Account)
         RETURN src.account_id AS src_account_id, dst.account_id AS dst_account_id
       );

-- Corrected Form (Bounded traversal with cycle prevention)
SELECT *
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH p = (src:Account)-[e:Transfers]->{1, 4}(dst:Account)
         WHERE IS_ACYCLIC(p)
         RETURN src.account_id AS src_account_id,
                dst.account_id AS dst_account_id,
                PATH_LENGTH(p) AS hop_qty
       );
```

### 13.2 Projecting Raw Graph Element Tokens
Graph node and edge variables reference complex internal element descriptors. Attempting to project raw element tokens directly in the `RETURN` clause triggers query compilation failures.
Project explicit scalar properties, serialize elements to JSON via `TO_JSON()`, or invoke element inspection functions such as `LABELS()` and `ELEMENT_ID()`.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Compilation error: cannot return raw graph node element directly)
SELECT *
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH (n:Account)
         RETURN n
       );

-- Corrected Form (Projects scalar properties and element identifiers)
SELECT *
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH (n:Account)
         RETURN n.account_id,
                LABELS(n)     AS account_label_arr,
                ELEMENT_ID(n) AS node_id
       );
```

### 13.3 Property Lookup Trap in Three-Valued Logic
Comparing graph element properties using standard equality against `NULL` evaluates to unknown. The engine silently discards nodes with missing property definitions.
Check property definitions explicitly using `IS NOT NULL` or coalesce expressions.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Drops nodes where credit_tier_cd property is missing)
SELECT *
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH (n:Account)
         WHERE n.credit_tier_cd = NULL
         RETURN n.account_id
       );

-- Corrected Form (Checks nullness explicitly)
SELECT *
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH (n:Account)
         WHERE n.credit_tier_cd IS NULL
         RETURN n.account_id
       );
```

### 13.4 Horizontal Subquery Scope Leakage
Relational subqueries placed in an external `SELECT` clause cannot access path variables declared within `GRAPH_TABLE`. The engine cannot resolve graph element references outside the graph pattern scope.
Extract all required path properties within the `RETURN` clause before applying external relational operations.

```sql
-- bqfmt: skip
-- Non-Compliant Form (Subquery cannot access internal path variable p)
SELECT g.src_account_id,
       (SELECT COUNT(*) FROM UNNEST(NODES(p))) AS node_qty
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH p = (src:Account)-[e:Transfers]->{1, 3}(dst:Account)
         RETURN src.account_id AS src_account_id
       ) AS g;

-- Corrected Form (Computes path metric inside GRAPH_TABLE RETURN clause)
SELECT g.src_account_id, g.node_qty
  FROM GRAPH_TABLE (
         `fin_network_04_anl.fin_network_graph`
         MATCH p = (src:Account)-[e:Transfers]->{1, 3}(dst:Account)
         RETURN src.account_id     AS src_account_id,
                PATH_LENGTH(p) + 1 AS node_qty
       ) AS g;
```

---

## 14. Readability and Expression Complexity Anti-Patterns

### 14.1 Deeply Nested Derived Tables (`FROM (SELECT ...)`)
Nesting derived subqueries inside `FROM` and `JOIN` clauses forces engineers to locate the innermost parentheses and trace execution bottom-up. Because BigQuery inlines single-consumer Common Table Expressions into the identical execution DAG, inline derived tables add cognitive complexity with zero performance benefit.
Flatten multi-step relational transformations into sequential top-level CTEs (`WITH step_1 AS (...), step_2 AS (...)`) or linear Pipe Syntax (`|>`).

```sql
-- Non-Compliant Form (Nested derived tables force bottom-up reading)
SELECT c.tier_cd, AVG(cust_agg.order_tot_amt).ROUND(2) AS avg_tier_spend_amt
  FROM (
         SELECT customer_id, SUM(order_amt) AS order_tot_amt
           FROM `retail_sales_04_anl.order_fact`
          WHERE order_dt >= '2026-01-01'
            AND order_status_cd = 'COMPLETED'
          GROUP BY customer_id
       ) AS cust_agg
       INNER JOIN
       (
         SELECT customer_id, tier_cd
           FROM `retail_sales_04_anl.customer_dim`
          WHERE is_active_ind = TRUE
       ) AS c
       ON cust_agg.customer_id = c.customer_id
 GROUP BY c.tier_cd;

-- Corrected Form (Flattened top-level CTEs execute identically while reading top-to-bottom)
WITH
  customer_spend AS (
    SELECT customer_id, SUM(order_amt) AS order_tot_amt
      FROM `retail_sales_04_anl.order_fact`
     WHERE order_dt >= '2026-01-01'
       AND order_status_cd = 'COMPLETED'
     GROUP BY customer_id
  ),
  active_customers AS (
    SELECT customer_id, tier_cd
      FROM `retail_sales_04_anl.customer_dim`
     WHERE is_active_ind = TRUE
  )
SELECT c.tier_cd, AVG(s.order_tot_amt).ROUND(2) AS avg_tier_spend_amt
  FROM customer_spend AS s
       INNER JOIN
       active_customers AS c
       ON s.customer_id = c.customer_id
 GROUP BY c.tier_cd;
```

### 14.2 Duplicated Complex Subexpressions in Projections
Copy-pasting composite arithmetic or aggregate expressions across numerators, denominators, and `CASE` branches bloats projections and risks maintenance drift when business rules change.
Bind local expression variables once using `WITH(var_1 AS expr_1, var_2 AS expr_2, ..., result_expr)`.

```sql
-- Non-Compliant Form (Duplicates aggregate subexpressions across numerator, denominator, and reserve)
SELECT merchant_id,
       ROUND(SAFE_DIVIDE((SUM(order_amt) - SUM(refund_amt)) - SUM(fee_amt), SUM(order_amt) - SUM(refund_amt)), 4) AS net_margin_rt,
       ROUND(((SUM(order_amt) - SUM(refund_amt)) - SUM(fee_amt)) * 0.10, 2)                                       AS reserve_hold_amt
  FROM `fin_ledger_04_anl.merchant_settlement_fact`
 WHERE settlement_dt >= '2026-01-01'
 GROUP BY merchant_id;

-- Corrected Form (Binds local variables once inside WITH() and chains output rounding)
SELECT merchant_id,
       WITH(
         net_sales_amt AS SUM(order_amt) - SUM(refund_amt),
         fee_tot_amt   AS SUM(fee_amt),
         SAFE_DIVIDE(net_sales_amt - fee_tot_amt, net_sales_amt).IFNULL(0.0).ROUND(4)
       ) AS net_margin_rt,
       WITH(
         net_sales_amt AS SUM(order_amt) - SUM(refund_amt),
         fee_tot_amt   AS SUM(fee_amt),
         ((net_sales_amt - fee_tot_amt) * 0.10).GREATEST(0.0).ROUND(2)
       ) AS reserve_hold_amt
  FROM `fin_ledger_04_anl.merchant_settlement_fact`
 WHERE settlement_dt >= '2026-01-01'
 GROUP BY merchant_id;
```

### 14.3 Inside-Out Nested Scalar and Post-Aggregate Function Pyramids
Nesting scalar functions inside-out (`ROUND(GREATEST(IFNULL(SAFE_DIVIDE(a, b), 0.0), 0.0), 4)`) separates function identifiers from their trailing arguments (`0.0), 0.0), 4)`).
Chain scalar transformations left-to-right using dot notation (`.`) on both scalar and aggregate expressions.

```sql
-- Non-Compliant Form (Inside-out nested pyramid separates functions from trailing parameters)
SELECT customer_id,
       ROUND(MAX(order_amt), 2)                                                                     AS max_order_amt,
       ROUND(GREATEST(IFNULL(SAFE_DIVIDE(SUM(order_amt - cost_amt), SUM(order_amt)), 0.0), 0.0), 4) AS margin_rt
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_dt >= '2026-01-01'
 GROUP BY customer_id;

-- Corrected Form (Left-to-right chained calls on post-aggregate and scalar expressions)
SELECT customer_id,
       MAX(order_amt).ROUND(2)                                                                   AS max_order_amt,
       SAFE_DIVIDE(SUM(order_amt - cost_amt), SUM(order_amt)).IFNULL(0.0).GREATEST(0.0).ROUND(4) AS margin_rt
  FROM `retail_sales_04_anl.order_fact`
 WHERE order_dt >= '2026-01-01'
 GROUP BY customer_id;
```

