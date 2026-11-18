#!/usr/bin/env python3
"""Enterprise BigQuery Schema Extraction, Dry-Run Analysis, and Ingestion.

This utility demonstrates production patterns for Google Cloud BigQuery:
1. Extracting table schemas into canonical TableFieldSchema[] JSON representation.
2. Executing deterministic dry-run query simulations to calculate scan volume and costs.
3. Storage Write API streaming ingestion structure with protobuf record serialization.
"""

from __future__ import annotations

import argparse
import importlib
import json
import sys
from collections.abc import Sequence
from decimal import Decimal
from pathlib import Path
from typing import Any, Protocol

# Standard BigQuery on-demand analysis pricing ($6.25 per binary TiB scanned, 10 MiB min).
PRICE_PER_TIB_USD = Decimal("6.25")
BYTES_PER_TIB = Decimal(1024**4)
MIN_BILLABLE_BYTES = Decimal(10 * 1024 * 1024)
DEFAULT_RPC_TIMEOUT_SEC = 30.0


class PolicyTagsProtocol(Protocol):
    """Structural interface for BigQuery PolicyTagList."""

    @property
    def names(self) -> Sequence[str]: ...


class SchemaFieldProtocol(Protocol):
    """Structural interface for BigQuery SchemaField."""

    @property
    def name(self) -> str: ...

    @property
    def field_type(self) -> str: ...

    @property
    def mode(self) -> str: ...

    @property
    def description(self) -> str | None: ...

    @property
    def fields(self) -> Sequence[SchemaFieldProtocol]: ...

    @property
    def policy_tags(self) -> PolicyTagsProtocol | None: ...

    @property
    def default_value_expression(self) -> str | None: ...

    @property
    def rounding_mode(self) -> str | None: ...


def _load_bigquery_module() -> Any | None:
    """Dynamically imports google.cloud.bigquery if installed."""
    try:
        return importlib.import_module("google.cloud.bigquery")
    except ImportError:
        return None


def calculate_on_demand_cost(
    bytes_processed: int,
    price_per_tib: Decimal = PRICE_PER_TIB_USD,
    bytes_billed: int = 0,
) -> tuple[Decimal, Decimal]:
    """Computes effective billable bytes and on-demand USD cost per binary TiB (1024^4 bytes).

    Applies the 10 MiB minimum billing floor per query when bytes_processed > 0
    and bytes_billed is not explicitly reported. Returns (effective_billed_bytes, cost_usd).
    """
    scanned = Decimal(bytes_processed)
    billed = Decimal(bytes_billed)
    if billed > 0:
        effective_billed = billed
    elif scanned > 0:
        effective_billed = max(scanned, MIN_BILLABLE_BYTES)
    else:
        effective_billed = Decimal(0)

    est_cost = (effective_billed / BYTES_PER_TIB) * price_per_tib
    return effective_billed, est_cost


def field_to_dict(field: SchemaFieldProtocol) -> dict[str, Any]:
    """Recursively serializes a BigQuery SchemaField to canonical JSON dict."""
    field_dict: dict[str, Any] = {
        "name": field.name,
        "type": field.field_type,
        "mode": field.mode,
    }
    if field.description:
        field_dict["description"] = field.description

    if field.fields:
        field_dict["fields"] = [field_to_dict(sub) for sub in field.fields]

    if field.policy_tags:
        field_dict["policyTags"] = {"names": list(field.policy_tags.names)}

    default_expr = getattr(field, "default_value_expression", None)
    if default_expr:
        field_dict["defaultValueExpression"] = default_expr

    rounding_mode = getattr(field, "rounding_mode", None)
    if rounding_mode:
        field_dict["roundingMode"] = rounding_mode

    return field_dict


def schema_to_json(schema: Sequence[SchemaFieldProtocol], indent: int = 2) -> str:
    """Converts a BigQuery schema sequence into canonical TableFieldSchema[] JSON."""
    schema_list = [field_to_dict(f) for f in schema]
    return json.dumps(schema_list, indent=indent)


def export_schema(table_ref_str: str, output_path: Path | None) -> None:
    """Fetches table metadata and exports canonical schema JSON."""
    bq = _load_bigquery_module()
    if bq is None:
        sys.exit("Error: 'google-cloud-bigquery' package is required. Install via pip.")

    client = bq.Client()
    table = client.get_table(table_ref_str, timeout=DEFAULT_RPC_TIMEOUT_SEC)
    schema_json = schema_to_json(table.schema)

    if output_path:
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_text(schema_json + "\n", encoding="utf-8")
        print(f"Exported schema for {table_ref_str} to {output_path}")
    else:
        print(schema_json)


def dry_run_query(query_sql: str, project_id: str | None = None) -> None:
    """Executes a dry-run analysis for a SQL string to estimate scan size and cost."""
    bq = _load_bigquery_module()
    if bq is None:
        sys.exit("Error: 'google-cloud-bigquery' package is required. Install via pip.")

    client = bq.Client(project=project_id)
    job_config = bq.QueryJobConfig(
        dry_run=True,
        use_query_cache=False,
    )

    query_job = client.query(
        query_sql,
        job_config=job_config,
        timeout=DEFAULT_RPC_TIMEOUT_SEC,
    )

    bytes_scanned_int = int(query_job.total_bytes_processed or 0)
    bytes_billed_int = int(query_job.total_bytes_billed or 0)
    effective_billed, est_cost = calculate_on_demand_cost(
        bytes_processed=bytes_scanned_int,
        bytes_billed=bytes_billed_int,
    )
    bytes_scanned = Decimal(bytes_scanned_int)
    gib_scanned = bytes_scanned / Decimal(1024**3)

    print("=== BigQuery Dry-Run Execution Analysis ===")
    print(f"Total Bytes Processed : {bytes_scanned:,} bytes ({gib_scanned:.4f} GiB)")
    print(f"Total Bytes Billed    : {effective_billed:,} bytes")
    print(f"Estimated Scan Cost   : ${est_cost:.4f} USD (@ $6.25 / TiB)")

    if query_job.schema:
        print(f"Output Columns        : {len(query_job.schema)}")
        for col in query_job.schema:
            print(f"  - {col.name}: {col.field_type} ({col.mode})")


def storage_write_api_demo() -> None:
    """Demonstrates Storage Write API initialization and stream configuration."""
    print("=== Storage Write API Default Stream Ingestion Outline ===")
    outline = """
from google.cloud import bigquery_storage_v1
from google.cloud.bigquery_storage_v1 import types
from google.protobuf import descriptor_pb2

# 1. Initialize client
write_client = bigquery_storage_v1.BigQueryWriteClient()

# 2. Configure parent table and default stream (immediate commit, at-least-once)
parent = write_client.table_path(project_id, dataset_id, table_id)
stream_name = f"{parent}/streams/_default"

# 3. Create request stream using proto2 / proto3 compiled descriptors
request_template = types.AppendRowsRequest()
request_template.write_stream = stream_name

proto_schema = types.ProtoSchema()
proto_descriptor = descriptor_pb2.DescriptorProto()
# ... serialize protobuf descriptor ...
proto_schema.proto_descriptor = proto_descriptor
request_template.proto_rows.writer_schema = proto_schema

# 4. Stream rows using append_rows() bidirectional stream
# responses = write_client.append_rows(iter([request_template, row_request]))
"""
    print(outline)


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Enterprise BigQuery Schema and Dry-Run Utility",
    )
    subparsers = parser.add_subparsers(dest="command", required=True)

    # Subcommand: export-schema
    schema_parser = subparsers.add_parser(
        "export-schema", help="Export table schema to JSON"
    )
    schema_parser.add_argument("table", help="Table identifier (project.dataset.table)")
    schema_parser.add_argument(
        "-o", "--output", type=Path, help="Target JSON output file path"
    )

    # Subcommand: dry-run
    dry_parser = subparsers.add_parser("dry-run", help="Simulate query execution cost")
    query_group = dry_parser.add_mutually_exclusive_group(required=True)
    query_group.add_argument("-q", "--query", help="Raw SQL query string")
    query_group.add_argument("-f", "--file", type=Path, help="Path to SQL file")
    dry_parser.add_argument("-p", "--project", help="GCP project ID override")

    # Subcommand: storage-write-info
    subparsers.add_parser(
        "storage-write-info",
        help="Print Storage Write API configuration patterns",
    )

    args = parser.parse_args()

    if args.command == "export-schema":
        export_schema(args.table, args.output)
    elif args.command == "dry-run":
        if args.file:
            sql_content = args.file.read_text(encoding="utf-8")
        else:
            sql_content = args.query
        dry_run_query(sql_content, args.project)
    elif args.command == "storage-write-info":
        storage_write_api_demo()


if __name__ == "__main__":
    main()
