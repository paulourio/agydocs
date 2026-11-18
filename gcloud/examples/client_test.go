package examples

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestBuildCommandArgsPreSubcommandOrdering(t *testing.T) {
	client, err := NewClient(ClientOptions{
		BinaryPath:                "/usr/bin/gcloud",
		Project:                   "test-proj-123",
		ImpersonateServiceAccount: "test-sa@test-proj-123.iam.gserviceaccount.com",
		Configuration:             "test-config",
	})
	if err != nil {
		t.Fatalf("unexpected NewClient error: %v", err)
	}

	// Verify global flags precede subcommand so `--` pass-through arguments stay intact
	args := client.BuildCommandArgs([]string{"compute", "ssh", "vm-01", "--", "-L", "8080:localhost:80"}, "json")

	expectedFlags := []string{
		"--project=test-proj-123",
		"--impersonate-service-account=test-sa@test-proj-123.iam.gserviceaccount.com",
		"--configuration=test-config",
		"--quiet",
		"--format=json",
		"compute",
		"ssh",
		"vm-01",
		"--",
		"-L",
		"8080:localhost:80",
	}

	if len(args) != len(expectedFlags) {
		t.Fatalf("expected %d args, got %d: %v", len(expectedFlags), len(args), args)
	}

	for i, exp := range expectedFlags {
		if args[i] != exp {
			t.Errorf("arg[%d] expected '%s', got '%s'", i, exp, args[i])
		}
	}
}

func TestBuildFilterExpressionDeterministicAndQuoted(t *testing.T) {
	terms := map[string]string{
		"zone":        "us-central1-*",
		"status":      "RUNNING",
		"displayName": "Analytics Background Worker",
	}
	expected := `displayName="Analytics Background Worker" AND status=RUNNING AND zone:us-central1-*`

	for i := 0; i < 10; i++ {
		expr := BuildFilterExpression(terms)
		if expr != expected {
			t.Fatalf("iteration %d: expected %q, got %q", i, expected, expr)
		}
	}
}

func TestMissingProjectRejectedOnAPIOutcall(t *testing.T) {
	client, err := NewClient(ClientOptions{})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}
	mockRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		return []byte("[]"), nil, 0, nil
	}
	_, err = client.ListInstances(context.Background(), mockRunner, "")
	if !errors.Is(err, ErrInvalidArguments) {
		t.Fatalf("expected ErrInvalidArguments when Project is empty, got %v", err)
	}

	// `gcloud preview compute ...` must also enforce mandatory --project
	_, err = client.ExecuteRaw(context.Background(), mockRunner, []string{"preview", "compute", "instances", "list"}, "json")
	if !errors.Is(err, ErrInvalidArguments) {
		t.Fatalf("expected ErrInvalidArguments on preview compute without Project, got %v", err)
	}

	// Local SDK groups (`components`, `beta auth`) must execute without --project
	for _, localSub := range [][]string{
		{"components", "list"},
		{"beta", "auth", "list"},
	} {
		if _, err := client.ExecuteRaw(context.Background(), mockRunner, localSub, "json"); err != nil {
			t.Fatalf("expected local command %v to succeed without --project, got %v", localSub, err)
		}
	}
}

func TestListInstancesAndBucketsSuccess(t *testing.T) {
	client, err := NewClient(ClientOptions{
		Project:        "core-infra-prod",
		DefaultTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	vmRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		if _, hasDeadline := ctx.Deadline(); !hasDeadline {
			t.Errorf("expected DefaultTimeout deadline to be attached to context")
		}
		payload := `[
			{
				"id": "1001",
				"name": "worker-01",
				"zone": "us-central1-a",
				"status": "RUNNING",
				"machineType": "e2-medium",
				"creationTimestamp": "2026-03-24T10:00:00Z",
				"networkInterfaces": [
					{
						"network": "core-vpc",
						"networkIP": "10.10.0.5",
						"accessConfigs": [
							{"name": "external-nat", "natIP": "35.200.10.20", "type": "ONE_TO_ONE_NAT"}
						]
					}
				]
			}
		]`
		return []byte(payload), nil, 0, nil
	}

	instances, err := client.ListInstances(context.Background(), vmRunner, "status=RUNNING")
	if err != nil {
		t.Fatalf("ListInstances unexpected error: %v", err)
	}
	if len(instances) != 1 || instances[0].Name != "worker-01" {
		t.Fatalf("unexpected instances: %+v", instances)
	}

	bucketRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		payload := `[
			{
				"name": "telemetry-data-prod",
				"storage_url": "gs://telemetry-data-prod/",
				"location": "US-CENTRAL1",
				"default_storage_class": "STANDARD",
				"creation_time": "2026-03-24T12:00:00+0000",
				"uniform_bucket_level_access": true,
				"public_access_prevention": "enforced"
			}
		]`
		return []byte(payload), nil, 0, nil
	}

	buckets, err := client.ListBuckets(context.Background(), bucketRunner)
	if err != nil {
		t.Fatalf("ListBuckets unexpected error: %v", err)
	}
	if len(buckets) != 1 {
		t.Fatalf("expected 1 bucket, got %d", len(buckets))
	}
	b := buckets[0]
	if b.DefaultStorageClass != "STANDARD" || b.CreationTime != "2026-03-24T12:00:00+0000" || !b.UniformBucketLevelAccess {
		t.Errorf("unexpected bucket deserialization: %+v", b)
	}
}

func TestExecuteErrorHandling(t *testing.T) {
	client, err := NewClient(ClientOptions{Project: "core-infra-prod"})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	mockRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		return nil, []byte("ERROR: (gcloud.compute.instances.create) Quota 'CPUS' exceeded. Limit: 24.0"), 1, errors.New("exit status 1")
	}

	var instances []ComputeInstance
	err = client.ExecuteJSON(context.Background(), mockRunner, []string{"compute", "instances", "create", "test-vm"}, &instances)
	if !errors.Is(err, ErrCommandExecution) {
		t.Fatalf("expected ErrCommandExecution, got %v", err)
	}
	if !strings.Contains(err.Error(), "Quota 'CPUS' exceeded") {
		t.Errorf("expected error message to contain quota details, got '%v'", err)
	}
}

func TestTimeoutVsCanceledClassification(t *testing.T) {
	client, err := NewClient(ClientOptions{Project: "core-infra-prod"})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	// Explicit cancellation -> ErrCanceled
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	mockRunner := func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
		return nil, nil, -1, ctx.Err()
	}
	err = client.ExecuteJSON(cancelCtx, mockRunner, []string{"compute", "instances", "list"}, &[]ComputeInstance{})
	if !errors.Is(err, ErrCanceled) {
		t.Errorf("expected ErrCanceled on canceled context, got %v", err)
	}

	// Deadline exceeded -> ErrTimeout
	timeoutCtx, cancelTimeout := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancelTimeout()
	time.Sleep(1 * time.Millisecond)
	err = client.ExecuteJSON(timeoutCtx, mockRunner, []string{"compute", "instances", "list"}, &[]ComputeInstance{})
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("expected ErrTimeout on expired deadline, got %v", err)
	}
}
