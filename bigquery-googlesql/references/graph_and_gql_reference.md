# GoogleSQL Graph Query Language (GQL) and Property Graphs Specification

This specification defines the architectural model, schema declarations, pattern matching syntax, path quantifiers, and analytical functions for property graphs in GoogleSQL and BigQuery. It details graph creation, relational data mapping, linear pattern execution, path cost metrics, and information schema introspection.

```sql
-- bqfmt: skip
-- Canonical GoogleSQL Property Graph and GQL Pattern
CREATE OR REPLACE PROPERTY GRAPH `fin_network_04_anl.transfers_network_graph`
  NODE TABLES (
    `fin_network_04_anl.account_dim`
      KEY (account_id)
      LABEL Account
      PROPERTIES (account_id, owner_nm, balance_amt)
  )
  EDGE TABLES (
    `fin_network_04_anl.transfer_fact`
      KEY (transfer_id)
      SOURCE KEY (src_account_id) REFERENCES `fin_network_04_anl.account_dim` (account_id)
      DESTINATION KEY (dst_account_id) REFERENCES `fin_network_04_anl.account_dim` (account_id)
      LABEL Transfers
      PROPERTIES (transfer_id, transfer_amt, transfer_ts)
  );

-- Bounded multi-hop traversal evaluating transaction flows
SELECT src_owner_nm, dst_owner_nm, hop_qty
  FROM GRAPH_TABLE (
    `fin_network_04_anl.transfers_network_graph`
    MATCH p = (src:Account)-[t:Transfers]->{1, 3}(dst:Account)
    WHERE src.account_id != dst.account_id
    RETURN src.owner_nm   AS src_owner_nm,
           dst.owner_nm   AS dst_owner_nm,
           PATH_LENGTH(p) AS hop_qty
  );
```

---

## 1. Graph Architecture, Working Tables, and Launch Lifecycle

BigQuery Property Graph enables graph query capabilities directly on relational tables without exporting records to external graph engines.

### 1.1 Architecture and Relational Pipeline

Property graphs function as declarative metadata abstractions layered over existing relational tables. The database does not maintain redundant graph-native data structures on Colossus. Instead, the query compiler converts graph patterns into distributed relational execution DAGs.

```text
+-----------------------------------------------------------------------------------+
| Relational Storage Layer (Capacitor Columnar Files on Colossus)                   |
| - Node Tables: Primary entity records (Customers, Accounts, Devices)              |
| - Edge Tables: Relationship foreign key tuples (Transfers, Owns, Follows)         |
+-----------------------------------------------------------------------------------+
                                         |
                                         v
+-----------------------------------------------------------------------------------+
| Property Graph Catalog Metadata (Declarative Graph Schemas)                       |
| - Schema validation: Keys, labels, exposed properties, edge directionality        |
| - Introspection: INFORMATION_SCHEMA.PROPERTY_GRAPHS                               |
+-----------------------------------------------------------------------------------+
                                         |
                                         v
+-----------------------------------------------------------------------------------+
| GQL Compiler and Execution Planner                                                |
| - Lowers MATCH patterns into Hash Joins, Broadcast Joins, and Recursive Scans     |
| - Prunes unreferenced properties using standard Capacitor columnar skip lists     |
| - Evaluates cost metrics, shortest paths, and topological cycle predicates        |
+-----------------------------------------------------------------------------------+
```

### 1.2 Feature Availability and Launch Status

Graph features operate under designated Google Cloud launch stages:
- **Preview Feature Status:** Property Graph creation (`CREATE PROPERTY GRAPH`) and the `GRAPH_TABLE` operator are in Preview. Syntax, keywords, and engine execution behaviors remain subject to backward-compatible adjustments.
- **Preview Terminology:** Graph capabilities run without separate instance provisioning. Billing tracks normal slot usage during query execution.
- **Resource Locality:** The property graph metadata object and all underlying node and edge tables must reside in identical dataset projects and regional locations.

---

## 2. Property Graph Schema Definition (`CREATE PROPERTY GRAPH`)

Engineers define property graphs using declarative Data Definition Language statements. A graph consists of one or more node tables and optional edge tables.

### 2.1 Grammar and Structural Rules

```text
CREATE [ OR REPLACE ] PROPERTY GRAPH [ IF NOT EXISTS ] graph_name
  NODE TABLES ( node_table_element [, ...] )
  [ EDGE TABLES ( edge_table_element [, ...] ) ];
```

- **`graph_name`:** Fully qualified or relative identifier (`project.dataset.graph_name`).
- **`NODE TABLES`:** Relational tables providing entity vertex definitions.
- **`EDGE TABLES`:** Relational tables mapping directed connections from source nodes to destination nodes.

### 2.2 Node Table Element Definition

Each node element maps a relational table to a graph vertex classification:

```text
table_name [ AS alias ]
  [ KEY ( key_column [, ...] ) ]
  [ LABEL label_name ]
  [ { PROPERTIES ( column [, ...] ) | PROPERTIES ALL COLUMNS | NO PROPERTIES } ]
```

- **`KEY`:** Identifies unique columns defining vertex identity. If omitted, the engine uses the table primary key.
- **`LABEL`:** Assigns a semantic label (such as `Account` or `Person`). If omitted, the label defaults to the table name.
- **`PROPERTIES`:** Declares columns exposed to graph pattern queries. Specifying `PROPERTIES ALL COLUMNS` exposes every column. Specifying `NO PROPERTIES` conceals all attributes.

### 2.3 Edge Table Element Definition

Edge elements link source vertex keys to destination vertex keys:

```text
table_name [ AS alias ]
  [ KEY ( key_column [, ...] ) ]
  SOURCE KEY ( source_foreign_key [, ...] ) REFERENCES source_node_table [ ( source_node_key [, ...] ) ]
  DESTINATION KEY ( dest_foreign_key [, ...] ) REFERENCES dest_node_table [ ( dest_node_key [, ...] ) ]
  [ LABEL label_name ]
  [ { PROPERTIES ( column [, ...] ) | PROPERTIES ALL COLUMNS | NO PROPERTIES } ]
```

- **`SOURCE KEY`:** Foreign key columns identifying the originating vertex.
- **`DESTINATION KEY`:** Foreign key columns identifying the terminating vertex.
- **`REFERENCES`:** Declares the target node table element matching the source or destination endpoints.

### 2.4 Complete Financial Network Schema Example

```sql
-- bqfmt: skip
CREATE OR REPLACE PROPERTY GRAPH `fin_network_04_anl.fraud_detection_graph`
  NODE TABLES (
    `fin_network_04_anl.person_dim`
      KEY (person_id)
      LABEL Person
      PROPERTIES (person_id, person_nm, tax_bk),
    `fin_network_04_anl.account_dim`
      KEY (account_id)
      LABEL Account
      PROPERTIES (account_id, currency_cd, opened_dt)
  )
  EDGE TABLES (
    `fin_network_04_anl.account_ownership_brdg`
      KEY (ownership_id)
      SOURCE KEY (person_id) REFERENCES `fin_network_04_anl.person_dim` (person_id)
      DESTINATION KEY (account_id) REFERENCES `fin_network_04_anl.account_dim` (account_id)
      LABEL Owns
      NO PROPERTIES,
    `fin_network_04_anl.transfer_fact`
      KEY (transfer_id)
      SOURCE KEY (src_account_id) REFERENCES `fin_network_04_anl.account_dim` (account_id)
      DESTINATION KEY (dst_account_id) REFERENCES `fin_network_04_anl.account_dim` (account_id)
      LABEL Transfers
      PROPERTIES (transfer_id, transfer_amt, transfer_ts)
  );
```

### 2.5 Dropping Property Graphs

Drop statements remove graph definitions from dataset namespaces without altering underlying relational tables:

```sql
-- bqfmt: skip
DROP PROPERTY GRAPH IF EXISTS `fin_network_04_anl.fraud_detection_graph`;
```

---

## 3. Querying Graphs in SQL: `GRAPH_TABLE` and Pipe Syntax

GoogleSQL exposes graph pattern matching through the `GRAPH_TABLE` table-valued operator. The operator executes graph logic and yields a tabular relation for downstream relational processing.

### 3.1 `GRAPH_TABLE` Syntax Structure

The `GRAPH_TABLE` operator appears directly inside the SQL `FROM` clause:

```text
FROM GRAPH_TABLE (
  property_graph_name
  multi_linear_query_statement
) [ [ AS ] alias ]
```

Inside the operator block, engineers formulate standard GQL query statements:
- `MATCH`: Defines topological node and edge traversal patterns.
- `WHERE`: Filters paths using property expressions and graph predicates.
- `LET`: Binds intermediate calculated variables and horizontal aggregations over group arrays.
- `RETURN`: Projects graph attributes into standard relational columns.

```sql
-- bqfmt: skip
SELECT src_person_nm, dst_person_nm, sent_amt
  FROM GRAPH_TABLE (
    `fin_network_04_anl.fraud_detection_graph`
    MATCH (p1:Person)-[:Owns]->(a1:Account)-[t:Transfers]->(a2:Account)<-[:Owns]-(p2:Person)
    WHERE t.transfer_amt > 50000.00
      AND p1.person_id != p2.person_id
    RETURN p1.person_nm   AS src_person_nm,
           p2.person_nm   AS dst_person_nm,
           t.transfer_amt AS sent_amt
  )
 ORDER BY sent_amt DESC
 LIMIT 100;
```

### 3.2 Integration with GoogleSQL Pipe Syntax

Because `GRAPH_TABLE` evaluates to a standard relational tabular stream, engineers compose it directly within Pipe Syntax queries:

```sql
-- bqfmt: skip
FROM GRAPH_TABLE (
  `fin_network_04_anl.fraud_detection_graph`
  MATCH (src:Account)-[t:Transfers]->(dst:Account)
  RETURN src.account_id AS src_account_id,
         dst.account_id AS dst_account_id,
         t.transfer_amt AS transfer_amt
)
|> WHERE transfer_amt > 10000.00
|> AGGREGATE
     COUNT(*)          AS transfer_qty,
     SUM(transfer_amt) AS gross_transfer_amt
   GROUP BY src_account_id
|> WHERE transfer_qty >= 5
|> ORDER BY gross_transfer_amt DESC;
```

---

## 4. Pattern Matching and Graph Pattern Matching Language (GPML)

Graph Pattern Matching Language syntax models directional entities and multi-hop paths.

### 4.1 Basic Element Patterns

- **Nodes:** Enclosed in parentheses `(variable:Label {property_filters})`.
- **Edges:** Enclosed in square brackets `-[variable:Label {property_filters}]->`.
- **Directionality:**
  - Directed forward: `(a)-[e]->(b)`
  - Directed backward: `(a)<-[e]-(b)`
  - Undirected or bidirectional: `(a)-[e]-(b)`

### 4.2 Property Filter Expressions

Inline property filters declare equality conditions inside braces `{}`:

```text
-- Inline equality filter
MATCH (a:Account {currency_cd: 'USD', opened_dt: CURRENT_DATE()})

-- Equivalent WHERE clause filter
MATCH (a:Account)
WHERE a.currency_cd = 'USD' AND a.opened_dt = CURRENT_DATE()
```

### 4.3 Quantified Path Patterns and Bounded Multi-Hop Traversals

Quantified path patterns match paths of variable or repeated length. Quantifiers follow subpaths or edge brackets.

| Quantifier Pattern | Repetition Range | Semantic Meaning |
| :--- | :--- | :--- |
| `-[e:Transfers]->{3}` | Exact: $3$ hops | Traverses exactly three consecutive edge steps |
| `-[e:Transfers]->{1, 5}` | Bounded: $1$ to $5$ hops | Matches paths between one and five hops |
| `-[e:Transfers]->{, 4}` | Bounded upper: $0$ to $4$ hops | Matches up to four hops (including zero-length paths) |
| `-[e:Transfers]->{2, }` | Bounded lower: $\ge 2$ hops | Matches two or more hops up to system execution limits |
| `-[e:Transfers]->+` | One or more: $\ge 1$ | Syntactic abbreviation for `{1, }` |
| `-[e:Transfers]->*` | Zero or more: $\ge 0$ | Syntactic abbreviation for `{0, }` |

To measure hop counts on quantified group edge variables (`ARRAY<GRAPH_ELEMENT>`), invoke `ARRAY_LENGTH(t)` or bind a horizontal `LET hop_qty = COUNT(t)` expression; reserve `PATH_LENGTH(p)` exclusively for `GRAPH_PATH` variables (`p`):

```sql
-- bqfmt: skip
-- Find accounts separated by 2 to 4 transfer hops using group edge array length
SELECT start_account_id, end_account_id, hop_qty
  FROM GRAPH_TABLE (
    `fin_network_04_anl.fraud_detection_graph`
    MATCH (a:Account)-[t:Transfers]->{2, 4}(b:Account)
    LET hop_qty = ARRAY_LENGTH(t)
    RETURN a.account_id AS start_account_id,
           b.account_id AS end_account_id,
           hop_qty      AS hop_qty
  );
```

### 4.4 Group Variables and Horizontal Aggregations

When an edge or node variable is declared inside a quantified path pattern, it binds as a **group variable** (`ARRAY` of traversed elements). Horizontal aggregate functions (`COUNT`, `SUM`, `AVG`, `ARRAY_AGG`) over a group variable are permitted exclusively inside `LET`, `FILTER`, or `WHERE` clauses, never directly inside `RETURN` alongside ungrouped node properties:

```sql
-- bqfmt: skip
SELECT final_account_id, path_actor_id_arr, transfer_chain_arr
  FROM GRAPH_TABLE (
    `fin_network_04_anl.fraud_detection_graph`
    MATCH ((acc:Account)-[tx:Transfers]->()){1, 3}(final_acc:Account)
    LET path_actor_id_arr = ARRAY_AGG(acc.account_id),
        transfer_chain_arr = ARRAY_AGG(tx.transfer_amt)
    RETURN final_acc.account_id AS final_account_id,
           path_actor_id_arr    AS path_actor_id_arr,
           transfer_chain_arr   AS transfer_chain_arr
  );
```

---

## 5. Path Search Prefixes and Cost Expressions

When multiple paths link two nodes, path search prefixes partition candidate matches by their start and end vertices and select paths from each endpoint partition.

### 5.1 Path Search Prefix Catalog

BigQuery GQL supports exactly four path search prefixes:

| Search Prefix | Result Guarantee | Behavioral Mechanics |
| :--- | :--- | :--- |
| `ALL` | All matching paths (default) | Emits every path matching the pattern for each endpoint pair |
| `ANY` | Arbitrary single path per pair | Returns one valid path matching the pattern from each endpoint pair |
| `ANY SHORTEST` | Solitary minimal-hop path | Returns one path with the fewest edges per endpoint pair, breaking ties arbitrarily |
| `ANY CHEAPEST` | Solitary minimal-cost path | Returns one path minimizing cumulative edge `COST` per endpoint pair, breaking ties arbitrarily |

### 5.2 Cost Expressions for Weighted Graphs

Cheapest path search (`ANY CHEAPEST`) requires a `COST` expression on quantified edge patterns, with cumulative cost summarized via a `LET` horizontal aggregate:

```sql
-- bqfmt: skip
-- Find lowest cumulative fee route between accounts within 5 hops
SELECT src_account_id, dst_account_id, total_cost_amt
  FROM GRAPH_TABLE (
    `fin_network_04_anl.fraud_detection_graph`
    MATCH ANY CHEAPEST (a:Account)-[t:Transfers COST t.transfer_amt WHERE t.transfer_amt > 0]->{1, 5}(b:Account)
    WHERE a.account_id = 101 AND b.account_id = 999
    LET total_cost_amt = SUM(t.transfer_amt)
    RETURN a.account_id   AS src_account_id,
           b.account_id   AS dst_account_id,
           total_cost_amt AS total_cost_amt
  );
```

Edge `COST` expressions must evaluate to **strictly positive finite** numeric values (`COST > 0` of type `INT64`, `FLOAT64`, `NUMERIC`, or `BIGNUMERIC`). Zero (`0`), negative weights, `NULL`, `NaN`, and `Inf` raise a runtime execution error.

---

## 6. Built-In GQL Functions Reference

GoogleSQL provides twelve specialized GQL functions for inspecting graph entities, extracting paths, and evaluating topologies.

### 6.1 Function Catalog Specification

| Function Signature | Return Type | Functional Description |
| :--- | :--- | :--- |
| `DESTINATION_NODE_ID(edge)` | `STRING` | Extracts unique opaque identifier of edge destination node. |
| `SOURCE_NODE_ID(edge)` | `STRING` | Extracts unique opaque identifier of edge source node. |
| `ELEMENT_ID(element)` | `STRING` | Returns unique opaque identifier for node or edge element. |
| `LABELS(element)` | `ARRAY<STRING>` | Returns list of string labels attached to graph element. |
| `PATH_FIRST(path)` | `GRAPH_ELEMENT` | Returns initial starting node element of graph path. |
| `PATH_LAST(path)` | `GRAPH_ELEMENT` | Returns terminal ending node element of graph path. |
| `PATH_LENGTH(path)` | `INT64` | Returns integer edge count across a `GRAPH_PATH` value (`p`). |
| `NODES(path)` | `ARRAY<GRAPH_ELEMENT>` | Returns ordered array of node elements comprising path. |
| `EDGES(path)` | `ARRAY<GRAPH_ELEMENT>` | Returns ordered array of edge elements comprising path. |
| `IS_ACYCLIC(path)` | `BOOL` | Returns `TRUE` if path contains zero repeated node elements (rejects closed cycles). |
| `IS_SIMPLE(path)` | `BOOL` | Returns `TRUE` if path has no repeated edges and no repeated nodes, except start and end nodes may match in a closed simple cycle. |
| `IS_TRAIL(path)` | `BOOL` | Returns `TRUE` if path contains zero repeated edge elements. |

### 6.2 Path Inspection Examples

```sql
-- bqfmt: skip
SELECT path_hop_qty, is_cycle_free_ind, first_node_id, last_node_id
  FROM GRAPH_TABLE (
    `fin_network_04_anl.transfers_network_graph`
    MATCH p = (a:Account)-[t:Transfers]->{1, 4}(b:Account)
    WHERE a.account_id = 5001
    RETURN PATH_LENGTH(p)            AS path_hop_qty,
           IS_ACYCLIC(p)             AS is_cycle_free_ind,
           ELEMENT_ID(PATH_FIRST(p)) AS first_node_id,
           ELEMENT_ID(PATH_LAST(p))  AS last_node_id
  );
```

---

## 7. Graph Predicates and Logical Operators

Graph predicates evaluate topological constraints across pattern variables.

### 7.1 Graph Predicates Specification

| Predicate Syntax | Evaluation Type | Behavioral Rules |
| :--- | :--- | :--- |
| `ALL_DIFFERENT(e1, e2, ...)` | `BOOL` | Confirms all scalar element arguments bind to distinct graph elements. Throws error if any element evaluates to `NULL`. |
| `node IS [NOT] SOURCE OF edge` | `BOOL` | Tests whether node element represents origin of edge. |
| `node IS [NOT] DESTINATION OF edge`| `BOOL` | Tests whether node element represents termination of edge. |
| `SAME(e1, e2, ...)` | `BOOL` | Asserts that listed elements bind to identical node or edge. |

```sql
-- bqfmt: skip
-- Detect circular wash trading between three distinct accounts
SELECT a1_account_id, a2_account_id, a3_account_id
  FROM GRAPH_TABLE (
    `fin_network_04_anl.fraud_detection_graph`
    MATCH (a1:Account)-[t1:Transfers]->(a2:Account)-[t2:Transfers]->(a3:Account)-[t3:Transfers]->(a1)
    WHERE ALL_DIFFERENT(t1, t2, t3)
      AND ALL_DIFFERENT(a1, a2, a3)
    RETURN a1.account_id AS a1_account_id,
           a2.account_id AS a2_account_id,
           a3.account_id AS a3_account_id
  );
```

### 7.2 Label Logical Expressions

Within node and edge pattern labels, GoogleSQL supports compact logical operators:
- **`&` (AND):** Matches vertices having both labels (`(n:Customer & Borrower)`).
- **`|` (OR):** Matches vertices having either label (`(n:Person | Corporation)`).
- **`!` (NOT):** Matches vertices lacking designated label (`(n:Account & !Blocked)`).

---

## 8. Relational Flattening: `GRAPH_EXPAND` and Schema Introspection

For operational pipelines requiring automated flattened denormalization, BigQuery provides the `GRAPH_EXPAND` Table-Valued Function and administrative procedures.

### 8.1 The `GRAPH_EXPAND` TVF

The `GRAPH_EXPAND` function flattens acyclic, single-root hierarchical graph definitions into a denormalized relational table using automated `LEFT JOIN` operations across node and edge schemas:

```sql
SELECT *
  FROM GRAPH_EXPAND('fin_network_04_anl.fraud_detection_graph')
```

Output column names derive from `<Label>_<property_name>` (for example, `Person_person_nm`, `Account_currency_cd`).

> **Query Cache Invalidation Caveat:** Modifications to underlying node tables, edge tables, or property graph definitions do **not** invalidate cached query results for `GRAPH_EXPAND`. Always disable query result caching (`use_query_cache = FALSE` in SDK job configurations or `--nouse_cache` in `bq query`) when calling `GRAPH_EXPAND` in production pipelines.

### 8.2 Inspecting Expanded Schema with `BQ.SHOW_GRAPH_EXPAND_SCHEMA`

Engineers inspect the dynamically derived schema of an expanded graph before running queries:

```sql
DECLARE expanded_schema_txt STRING;

CALL BQ.SHOW_GRAPH_EXPAND_SCHEMA('fin_network_04_anl.fraud_detection_graph', expanded_schema_txt);

SELECT expanded_schema_txt;
```

---

## 9. System Catalog Auditing (`INFORMATION_SCHEMA.PROPERTY_GRAPHS`)

Query `INFORMATION_SCHEMA.PROPERTY_GRAPHS` to inspect graph catalog definitions and active states:

```sql
SELECT property_graph_name, property_graph_catalog, property_graph_schema, last_modified_time
  FROM `fin_network_04_anl.INFORMATION_SCHEMA.PROPERTY_GRAPHS`
 WHERE property_graph_name = 'fraud_detection_graph'
```

---

## 10. Graph Engineering Anti-Patterns and Execution Safeguards

Graph queries generate intense compute loads when queries lack bounds. Engineers must observe these safeguards:

- **Unbounded Multi-Hop Traversal:** Executing `-[e:Transfers]->*` without an upper bound invites exponential graph explosion. Always declare explicit upper bounds (such as `{1, 4}`).
- **Cartesian Disconnected Matching:** Writing disconnected match patterns (`MATCH (a:Account), (b:Person)`) generates full Cartesian products between entity populations.
- **Bare Projection of Graph Elements:** Selecting bare graph elements (`RETURN p`) causes compilation failure. Project explicit primitive scalar attributes (`RETURN a.account_id, t.transfer_amt`).
- **Null Safety in Property Filters:** Property filters like `{status_cd: NULL}` do not evaluate standard SQL null comparisons. Formulate explicit `WHERE element.status_cd IS NULL` filters instead.

---

## 11. Related References and Operational Tooling

- **DDL Specifications:** Consult [DDL Reference](ddl_reference.md) for underlying primary and foreign key declarations.
- **Pipe Syntax:** Consult [Pipe Query Syntax Reference](pipe_syntax.md) for linear pipeline composition with `GRAPH_TABLE`.
- **System Views:** Consult [INFORMATION_SCHEMA Reference](information_schema_reference.md) for graph catalog metadata views.
- **SQL Patterns:** Inspect runnable graph patterns in [Graph and GQL Patterns](../examples/graph_and_gql_patterns.sql).
