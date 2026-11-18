// Package examples provides production-grade programmatic client wrappers for the Google Cloud CLI (gcloud).
package examples

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"
)

var (
	// ErrCommandExecution indicates a non-zero exit status from gcloud.
	ErrCommandExecution = errors.New("gcloud command execution failed")
	// ErrInvalidArguments indicates missing or malformed CLI arguments.
	ErrInvalidArguments = errors.New("invalid gcloud arguments")
	// ErrTimeout indicates a context deadline expiration.
	ErrTimeout = errors.New("gcloud command timed out")
	// ErrCanceled indicates explicit caller context cancellation.
	ErrCanceled = errors.New("gcloud command canceled")
)

// localSubcommands enumerates gcloud groups that do not dispatch project-scoped API requests.
var localSubcommands = map[string]bool{
	"auth":       true,
	"components": true,
	"config":     true,
	"help":       true,
	"info":       true,
	"projects":   true,
	"topic":      true,
	"version":    true,
}

// releaseTracks enumerates Calliope release-track prefixes that may precede the primary command group.
var releaseTracks = map[string]bool{
	"alpha":   true,
	"beta":    true,
	"preview": true,
}

func resolvePrimaryGroup(subcommandArgs []string) string {
	for _, tok := range subcommandArgs {
		if tok == "--" || strings.HasPrefix(tok, "-") {
			break
		}
		if releaseTracks[tok] {
			continue
		}
		return tok
	}
	return ""
}

// ClientOptions configures programmatic gcloud execution parameters.
type ClientOptions struct {
	BinaryPath                string
	Project                   string
	ImpersonateServiceAccount string
	Configuration             string
	DefaultTimeout            time.Duration
}

// Client wraps gcloud binary execution with structured parsing and error isolation.
type Client struct {
	opts ClientOptions
}

// NewClient creates a configured gcloud Client instance.
func NewClient(opts ClientOptions) (*Client, error) {
	if opts.BinaryPath == "" {
		opts.BinaryPath = "gcloud"
	}
	if opts.DefaultTimeout <= 0 {
		opts.DefaultTimeout = 30 * time.Second
	}
	return &Client{opts: opts}, nil
}

// ComputeInstance represents a Compute Engine virtual machine descriptor.
type ComputeInstance struct {
	ID                string             `json:"id"`
	Name              string             `json:"name"`
	Zone              string             `json:"zone"`
	Status            string             `json:"status"`
	MachineType       string             `json:"machineType"`
	CreationTimestamp string             `json:"creationTimestamp"`
	NetworkInterfaces []NetworkInterface `json:"networkInterfaces,omitempty"`
	Labels            map[string]string  `json:"labels,omitempty"`
}

// NetworkInterface models network IP attachments on an instance.
type NetworkInterface struct {
	Network       string         `json:"network"`
	NetworkIP     string         `json:"networkIP"`
	AccessConfigs []AccessConfig `json:"accessConfigs,omitempty"`
}

// AccessConfig represents external NAT IPs on a network interface.
type AccessConfig struct {
	Name  string `json:"name"`
	NatIP string `json:"natIP"`
	Type  string `json:"type"`
}

// StorageBucket represents the standardized JSON schema emitted by `gcloud storage buckets list --format=json`.
type StorageBucket struct {
	Name                     string `json:"name"`
	StorageURL               string `json:"storage_url"`
	Location                 string `json:"location"`
	DefaultStorageClass      string `json:"default_storage_class"`
	CreationTime             string `json:"creation_time"`
	UniformBucketLevelAccess bool   `json:"uniform_bucket_level_access"`
	PublicAccessPrevention   string `json:"public_access_prevention,omitempty"`
}

// CommandRunner defines the execution contract for running gcloud commands.
type CommandRunner func(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error)

// DefaultCommandRunner executes binary commands via os/exec without shell interpolation.
func DefaultCommandRunner(ctx context.Context, name string, args ...string) ([]byte, []byte, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(cmd.Environ(), "CLOUDSDK_CORE_DISABLE_PROMPTS=1")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}
	return stdout.Bytes(), stderr.Bytes(), exitCode, err
}

func hasExplicitProjectFlag(args []string) bool {
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "--project" || strings.HasPrefix(a, "--project=") {
			return true
		}
	}
	return false
}

// BuildCommandArgs compiles gcloud-wide flags before subcommand arguments so `--` pass-through payloads remain intact.
func (c *Client) BuildCommandArgs(subcommandArgs []string, format string) []string {
	var args []string

	if c.opts.Project != "" && !hasExplicitProjectFlag(subcommandArgs) {
		args = append(args, fmt.Sprintf("--project=%s", c.opts.Project))
	}
	if c.opts.ImpersonateServiceAccount != "" {
		args = append(args, fmt.Sprintf("--impersonate-service-account=%s", c.opts.ImpersonateServiceAccount))
	}
	if c.opts.Configuration != "" {
		args = append(args, fmt.Sprintf("--configuration=%s", c.opts.Configuration))
	}

	args = append(args, "--quiet")
	if format != "" {
		args = append(args, fmt.Sprintf("--format=%s", format))
	}

	args = append(args, subcommandArgs...)
	return args
}

// ExecuteRaw dispatches a gcloud command using the provided runner, enforcing project scope and context timeouts.
func (c *Client) ExecuteRaw(ctx context.Context, runner CommandRunner, subcommandArgs []string, format string) ([]byte, error) {
	if len(subcommandArgs) == 0 {
		return nil, fmt.Errorf("%w: subcommandArgs cannot be empty", ErrInvalidArguments)
	}

	firstGroup := resolvePrimaryGroup(subcommandArgs)
	if firstGroup != "" && !localSubcommands[firstGroup] && c.opts.Project == "" && !hasExplicitProjectFlag(subcommandArgs) {
		return nil, fmt.Errorf("%w: --project is mandatory for %q API outcalls", ErrInvalidArguments, firstGroup)
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.opts.DefaultTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.opts.DefaultTimeout)
		defer cancel()
	}

	args := c.BuildCommandArgs(subcommandArgs, format)
	stdout, stderr, exitCode, err := runner(ctx, c.opts.BinaryPath, args...)

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("%w: %w", ErrTimeout, ctx.Err())
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return nil, fmt.Errorf("%w: %w", ErrCanceled, ctx.Err())
	}

	if exitCode != 0 || err != nil {
		errMessage := strings.TrimSpace(string(stderr))
		if errMessage == "" && err != nil {
			errMessage = err.Error()
		}
		return nil, fmt.Errorf("%w (exit %d): %s", ErrCommandExecution, exitCode, errMessage)
	}

	return stdout, nil
}

// ExecuteJSON parses JSON output from gcloud into the target destination.
func (c *Client) ExecuteJSON(ctx context.Context, runner CommandRunner, subcommandArgs []string, target any) error {
	raw, err := c.ExecuteRaw(ctx, runner, subcommandArgs, "json")
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("failed to unmarshal gcloud JSON response: %w", err)
	}
	return nil
}

// ListInstances lists Compute Engine virtual machines with optional server-side filter predicates.
func (c *Client) ListInstances(ctx context.Context, runner CommandRunner, filterExpr string) ([]ComputeInstance, error) {
	sub := []string{"compute", "instances", "list"}
	if filterExpr != "" {
		sub = append(sub, fmt.Sprintf("--filter=%s", filterExpr))
	}
	var instances []ComputeInstance
	if err := c.ExecuteJSON(ctx, runner, sub, &instances); err != nil {
		return nil, err
	}
	return instances, nil
}

// ListBuckets lists Cloud Storage buckets mapped to standardized `gcloud storage` JSON fields.
func (c *Client) ListBuckets(ctx context.Context, runner CommandRunner) ([]StorageBucket, error) {
	var buckets []StorageBucket
	if err := c.ExecuteJSON(ctx, runner, []string{"storage", "buckets", "list"}, &buckets); err != nil {
		return nil, err
	}
	return buckets, nil
}

func formatFilterLiteral(val string) string {
	if val == "" {
		return `""`
	}
	upper := strings.ToUpper(val)
	needsQuote := upper == "AND" || upper == "OR" || upper == "NOT" ||
		strings.ContainsAny(val, " \t\n\r\"'():=<>~!")
	if !needsQuote {
		return val
	}
	escaped := strings.ReplaceAll(val, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return fmt.Sprintf(`"%s"`, escaped)
}

// BuildFilterExpression compiles deterministic, properly quoted boolean filter predicates for gcloud.
func BuildFilterExpression(terms map[string]string) string {
	if len(terms) == 0 {
		return ""
	}
	keys := make([]string, 0, len(terms))
	for k := range terms {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		v := terms[k]
		formattedVal := formatFilterLiteral(v)
		if strings.Contains(v, "*") {
			parts = append(parts, fmt.Sprintf("%s:%s", k, formattedVal))
		} else {
			parts = append(parts, fmt.Sprintf("%s=%s", k, formattedVal))
		}
	}
	return strings.Join(parts, " AND ")
}
