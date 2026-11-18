package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"cloud.google.com/go/bigquery"
)

func TestSchemaToJSONFields(t *testing.T) {
	schema := bigquery.Schema{
		{
			Name:        "event_id",
			Type:        bigquery.StringFieldType,
			Required:    true,
			Description: "Primary UUID event key",
		},
		{
			Name:     "event_ts",
			Type:     bigquery.TimestampFieldType,
			Required: true,
		},
		{
			Name:     "user_id",
			Type:     bigquery.IntegerFieldType,
			Repeated: false,
		},
		{
			Name:     "line_items",
			Type:     bigquery.RecordFieldType,
			Repeated: true,
			Schema: bigquery.Schema{
				{
					Name:     "item_id",
					Type:     bigquery.StringFieldType,
					Required: true,
				},
				{
					Name:     "price_amt",
					Type:     bigquery.NumericFieldType,
					Required: true,
				},
			},
		},
	}

	jsonBytes, err := schema.ToJSONFields()
	if err != nil {
		t.Fatalf("Failed to serialize schema to JSON: %v", err)
	}

	var parsed []map[string]any
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Serialized schema is not valid JSON: %v", err)
	}

	if len(parsed) != 4 {
		t.Errorf("Expected 4 fields, got %d", len(parsed))
	}

	if parsed[0]["name"] != "event_id" || parsed[0]["type"] != "STRING" || parsed[0]["mode"] != "REQUIRED" {
		t.Errorf("Unexpected field 0 properties: %v", parsed[0])
	}

	recordField := parsed[3]
	if recordField["name"] != "line_items" || recordField["type"] != "RECORD" || recordField["mode"] != "REPEATED" {
		t.Errorf("Unexpected record field properties: %v", recordField)
	}

	subfields, ok := recordField["fields"].([]any)
	if !ok || len(subfields) != 2 {
		t.Errorf("Expected 2 subfields in record, got %v", recordField["fields"])
	}
}

func TestFormatManagedWriterTable(t *testing.T) {
	got := formatManagedWriterTable("corp-prod", "telem_traffic_01_lnd", "event_fact")
	want := "projects/corp-prod/datasets/telem_traffic_01_lnd/tables/event_fact"
	if got != want {
		t.Errorf("formatManagedWriterTable = %q, want %q", got, want)
	}
}

func TestBuildColumnScanQuery(t *testing.T) {
	schema := bigquery.Schema{
		{Name: "event_id", Type: bigquery.StringFieldType, Required: true},
	}
	got, err := buildColumnScanQuery("corp-prod", "telem_traffic_01_lnd", "event_fact", schema)
	if err != nil {
		t.Fatalf("buildColumnScanQuery unexpected error: %v", err)
	}
	if strings.Contains(got, "COUNT(*)") {
		t.Errorf("dry-run query must project an explicit column rather than metadata-only COUNT(*): %s", got)
	}
	want := "SELECT COUNT(`event_id`) AS non_null_qty FROM `corp-prod.telem_traffic_01_lnd.event_fact`"
	if got != want {
		t.Errorf("buildColumnScanQuery = %q, want %q", got, want)
	}

	if _, err := buildColumnScanQuery("corp-prod", "telem_traffic_01_lnd", "event_fact", nil); err == nil {
		t.Errorf("expected error on empty schema")
	}
	if _, err := buildColumnScanQuery("corp-prod`; DROP TABLE x; --", "telem_traffic_01_lnd", "event_fact", schema); err == nil {
		t.Errorf("expected error on backtick injection in projectID")
	}
	if _, err := buildColumnScanQuery("corp-prod", "bad-dataset`", "event_fact", schema); err == nil {
		t.Errorf("expected error on invalid datasetID")
	}
	badColSchema := bigquery.Schema{
		{Name: "event_id` FROM other --", Type: bigquery.StringFieldType},
	}
	if _, err := buildColumnScanQuery("corp-prod", "telem_traffic_01_lnd", "event_fact", badColSchema); err == nil {
		t.Errorf("expected error on backtick injection in column name")
	}
}

func TestCalculateOnDemandCostUSD(t *testing.T) {
	// 0 bytes -> $0.00
	billed, cost := calculateOnDemandCostUSD(0, 0)
	if billed != 0 || cost != 0 {
		t.Errorf("zero scan expected (0, 0), got (%d, %f)", billed, cost)
	}

	// 1 MiB -> billed at 10 MiB minimum
	billed, cost = calculateOnDemandCostUSD(1<<20, 0)
	if billed != MinBillableBytes {
		t.Errorf("expected 10 MiB minimum (%d), got %d", MinBillableBytes, billed)
	}
	wantMinCost := (float64(MinBillableBytes) / float64(BytesPerTiB)) * 6.25
	if math.Abs(cost-wantMinCost) > 1e-12 {
		t.Errorf("expected min cost %g, got %g", wantMinCost, cost)
	}

	// 2 TiB (binary 2 * 1024^4 bytes) -> exact $12.50
	billed, cost = calculateOnDemandCostUSD(2*BytesPerTiB, 2*BytesPerTiB)
	if billed != 2*BytesPerTiB || math.Abs(cost-12.50) > 1e-12 {
		t.Errorf("expected (2 TiB, $12.50), got (%d, %f)", billed, cost)
	}
}
