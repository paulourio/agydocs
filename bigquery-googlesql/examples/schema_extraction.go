// Package main implements a production-grade BigQuery schema extractor,
// dry-run cost calculator, Storage Write API stream helper, and optional live
// query execution harness using the official Google Cloud BigQuery Go SDK.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/bigquery/storage/managedwriter"
	"google.golang.org/api/iterator"
)

const (
	// BytesPerTiB is 1 binary tebibyte (1024^4 = 1,099,511,627,776 bytes).
	BytesPerTiB int64 = 1 << 40
	// MinBillableBytes is BigQuery's 10 MiB minimum billing floor per query.
	MinBillableBytes int64 = 10 << 20
	// PricePerTiBUSD is standard BigQuery on-demand analysis pricing ($6.25 / TiB).
	PricePerTiBUSD float64 = 6.25
	// DefaultRPCTimeout bounds metadata, dry-run, and stream RPC calls.
	DefaultRPCTimeout = 30 * time.Second
)

var (
	validProjectIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]*$`)
	validDatasetIDRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	validTableIDRe   = regexp.MustCompile(`^[A-Za-z0-9_$-]+$`)
	validColumnIDRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// formatManagedWriterTable formats a BigQuery table resource string for managedwriter.
func formatManagedWriterTable(projectID, datasetID, tableID string) string {
	return fmt.Sprintf("projects/%s/datasets/%s/tables/%s", projectID, datasetID, tableID)
}

// calculateOnDemandCostUSD computes effective billable bytes and on-demand USD cost per TiB.
func calculateOnDemandCostUSD(bytesProcessed, bytesBilled int64) (int64, float64) {
	var effectiveBilled int64
	switch {
	case bytesBilled > 0:
		effectiveBilled = bytesBilled
	case bytesProcessed > 0:
		effectiveBilled = max(bytesProcessed, MinBillableBytes)
	default:
		effectiveBilled = 0
	}
	costUSD := (float64(effectiveBilled) / float64(BytesPerTiB)) * PricePerTiBUSD
	return effectiveBilled, costUSD
}

// buildColumnScanQuery builds a column-level projection query that scans physical column bytes
// rather than resolving purely from table footer metadata like SELECT COUNT(*).
func buildColumnScanQuery(projectID, datasetID, tableID string, schema bigquery.Schema) (string, error) {
	if len(schema) == 0 {
		return "", errors.New("table schema has zero columns")
	}
	if !validProjectIDRe.MatchString(projectID) {
		return "", fmt.Errorf("invalid project identifier %q", projectID)
	}
	if !validDatasetIDRe.MatchString(datasetID) {
		return "", fmt.Errorf("invalid dataset identifier %q", datasetID)
	}
	if !validTableIDRe.MatchString(tableID) {
		return "", fmt.Errorf("invalid table identifier %q", tableID)
	}
	firstCol := schema[0].Name
	if !validColumnIDRe.MatchString(firstCol) {
		return "", fmt.Errorf("invalid column identifier %q", firstCol)
	}
	return fmt.Sprintf(
		"SELECT COUNT(`%s`) AS non_null_qty FROM `%s.%s.%s`",
		firstCol,
		projectID,
		datasetID,
		tableID,
	), nil
}

// StreamDefaultRows opens a Storage Write API _default stream (at-least-once, immediate availability)
// via managedwriter and appends pre-serialized protobuf row payloads.
func StreamDefaultRows(
	ctx context.Context,
	projectID, datasetID, tableID string,
	rowPayloads [][]byte,
	extraOpts ...managedwriter.WriterOption,
) (int64, error) {
	mwClient, err := managedwriter.NewClient(ctx, projectID)
	if err != nil {
		return 0, fmt.Errorf("creating managedwriter client: %w", err)
	}
	defer func() { _ = mwClient.Close() }()

	destTable := formatManagedWriterTable(projectID, datasetID, tableID)
	opts := []managedwriter.WriterOption{
		managedwriter.WithDestinationTable(destTable),
		managedwriter.WithType(managedwriter.DefaultStream),
	}
	opts = append(opts, extraOpts...)

	ms, err := mwClient.NewManagedStream(ctx, opts...)
	if err != nil {
		return 0, fmt.Errorf("opening default managed stream for %s: %w", destTable, err)
	}
	defer func() { _ = ms.Close() }()

	appendRes, err := ms.AppendRows(ctx, rowPayloads)
	if err != nil {
		return 0, fmt.Errorf("appending rows to %s: %w", destTable, err)
	}

	offset, err := appendRes.GetResult(ctx)
	if err != nil {
		return 0, fmt.Errorf("awaiting append result for %s: %w", destTable, err)
	}
	return offset, nil
}

func main() {
	projectID := flag.String("project", "", "GCP Project ID")
	datasetID := flag.String("dataset", "", "BigQuery Dataset ID")
	tableID := flag.String("table", "", "BigQuery Table ID")
	outputFile := flag.String("output", "schema.json", "Output JSON schema file path")
	runLive := flag.Bool("run-live", false, "Execute live query against BigQuery (incurs compute costs)")
	demoWrite := flag.Bool("demo-write-api", false, "Display Storage Write API ManagedWriter configuration")
	flag.Parse()

	if *demoWrite {
		p := *projectID
		if p == "" {
			p = "my-project"
		}
		d := *datasetID
		if d == "" {
			d = "telem_traffic_01_lnd"
		}
		t := *tableID
		if t == "" {
			t = "event_fact"
		}
		fmt.Println("=== Storage Write API ManagedWriter Default Stream (Go) ===")
		fmt.Printf("Destination Resource : %s\n", formatManagedWriterTable(p, d, t))
		fmt.Printf("Stream Type          : %v (immediate commit, at-least-once)\n", managedwriter.DefaultStream)
		if *runLive {
			streamCtx, cancel := context.WithTimeout(context.Background(), DefaultRPCTimeout)
			defer cancel()
			offset, err := StreamDefaultRows(streamCtx, p, d, t, nil)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error streaming rows: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Appended at stream offset: %d\n", offset)
		}
		return
	}

	if *projectID == "" || *datasetID == "" || *tableID == "" {
		fmt.Println("Usage: go run schema_extraction.go -project=<proj> -dataset=<ds> -table=<tbl> [-output=schema.json] [-run-live] [-demo-write-api]")
		os.Exit(1)
	}

	baseCtx := context.Background()
	rpcCtx, rpcCancel := context.WithTimeout(baseCtx, DefaultRPCTimeout)
	defer rpcCancel()

	client, err := bigquery.NewClient(rpcCtx, *projectID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating BigQuery client: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = client.Close() }()

	// 1. Schema Extraction to Canonical JSON
	tableRef := client.Dataset(*datasetID).Table(*tableID)
	meta, err := tableRef.Metadata(rpcCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching table metadata: %v\n", err)
		os.Exit(1)
	}

	jsonBytes, err := meta.Schema.ToJSONFields()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting schema to JSON: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(*outputFile, jsonBytes, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving schema file: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Extracted schema saved to %s (%d fields)\n", *outputFile, len(meta.Schema))

	// 2. Perform Cost-Estimation Dry Run on Physical Column Stripe
	querySQL, err := buildColumnScanQuery(*projectID, *datasetID, *tableID, meta.Schema)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building dry-run query: %v\n", err)
		os.Exit(1)
	}
	query := client.Query(querySQL)
	query.DryRun = true

	// Invariant: Dry run queries must call Run(), never Read()
	job, err := query.Run(rpcCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error submitting dry run: %v\n", err)
		os.Exit(1)
	}

	// Invariant: Dry run jobs are not recorded in job history; call LastStatus()
	status := job.LastStatus()
	if status.Err() != nil {
		fmt.Fprintf(os.Stderr, "Dry run failed: %v\n", status.Err())
		os.Exit(1)
	}

	stats, ok := status.Statistics.Details.(*bigquery.QueryStatistics)
	if ok {
		effectiveBilled, costUSD := calculateOnDemandCostUSD(stats.TotalBytesProcessed, stats.TotalBytesBilled)
		fmt.Printf("Dry Run Successful:\n")
		fmt.Printf("  Total Bytes Processed: %d bytes (%.4f GiB)\n",
			stats.TotalBytesProcessed, float64(stats.TotalBytesProcessed)/(1024*1024*1024))
		fmt.Printf("  Total Bytes Billed:    %d bytes (%.2f MiB)\n",
			effectiveBilled, float64(effectiveBilled)/(1024*1024))
		fmt.Printf("  Estimated Cost (USD):  $%.4f (@ $6.25 / TiB)\n", costUSD)
	}

	// 3. Optional Live Execution with Context Timeout and Iterator Paging
	if !*runLive {
		fmt.Println("Skipping live query execution (pass -run-live to execute).")
		return
	}

	execCtx, cancel := context.WithTimeout(baseCtx, DefaultRPCTimeout)
	defer cancel()

	liveQuery := client.Query(querySQL)
	liveQuery.Priority = bigquery.BatchPriority
	liveQuery.Labels = map[string]string{
		"tool": "schema_extractor",
		"env":  "production",
	}

	it, err := liveQuery.Read(execCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing live query: %v\n", err)
		os.Exit(1)
	}

	for {
		var row []bigquery.Value
		err := it.Next(&row)
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading row: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Live Query Output: %v\n", row)
	}
}
