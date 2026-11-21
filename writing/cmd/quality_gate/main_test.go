package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildBinary(t *testing.T) string {
	binPath := filepath.Join(t.TempDir(), "quality_gate")
	cmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v, output: %s", err, string(out))
	}
	return binPath
}

func TestCLIExitCodeZeroOnPass(t *testing.T) {
	binPath := buildBinary(t)
	cleanText := "Raft serializes mutations to an append-only log. " +
		"The leader flushes entries to disk before responding. " +
		"This invariant prevents split-brain scenarios."

	cmd := exec.Command(binPath, "--profile", "rfc")
	cmd.Stdin = strings.NewReader(cleanText)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Expected exit code 0, got err: %v, stderr: %s", err, stderr.String())
	}
}

func TestCLIExitCodeOneOnFail(t *testing.T) {
	binPath := buildBinary(t)
	slopText := "Let us delve into this rich tapestry of cloud microservices."

	cmd := exec.Command(binPath, "--profile", "rfc")
	cmd.Stdin = strings.NewReader(slopText)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		t.Fatalf("Expected exit code 1, but command exited with 0")
	}
	if !strings.Contains(stdout.String(), "VIOLATIONS DETECTED") {
		t.Errorf("Expected 'VIOLATIONS DETECTED' in stdout, got: %s", stdout.String())
	}
}

func TestCLIJSONOutput(t *testing.T) {
	binPath := buildBinary(t)
	cleanText := "The leader writes to disk. This write ensures persistence."

	cmd := exec.Command(binPath, "--profile", "rfc", "--json")
	cmd.Stdin = strings.NewReader(cleanText)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		t.Fatalf("Expected exit code 0, got err: %v, stderr: %s", err, stderr.String())
	}

	var data map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &data); err != nil {
		t.Fatalf("Failed to parse JSON output: %v\nOutput: %s", err, stdout.String())
	}

	if _, ok := data["metrics"]; !ok {
		t.Errorf("Missing 'metrics' key in JSON")
	}
	if _, ok := data["violations"]; !ok {
		t.Errorf("Missing 'violations' key in JSON")
	}
	if data["profile"] != "rfc" {
		t.Errorf("Expected profile 'rfc', got %v", data["profile"])
	}
	if data["passed"] != true {
		t.Errorf("Expected passed true, got %v", data["passed"])
	}
}

func TestCLIDoubleDashPositionalFileStartingWithHyphen(t *testing.T) {
	binPath := buildBinary(t)
	tmpDir := t.TempDir()
	dashFile := filepath.Join(tmpDir, "-draft.md")
	cleanText := "The leader writes to disk. This write ensures persistence."
	if err := os.WriteFile(dashFile, []byte(cleanText), 0644); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	cmd := exec.Command(binPath, "--profile", "rfc", "--cache=false", "--", "-draft.md")
	cmd.Dir = tmpDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("Expected exit code 0 for positional file after --, got err: %v, stderr: %s, stdout: %s", err, stderr.String(), stdout.String())
	}
}

func TestCLIDotParentAndHiddenTargetDirectories(t *testing.T) {
	binPath := buildBinary(t)
	rootDir := t.TempDir()

	cleanDoc := []byte("Raft serializes mutations to an append-only log. This invariant preserves safety.")
	slopDoc := []byte("Let us delve into this rich tapestry of microservices.")

	// Create visible docs, a hidden .agents/skills tree, and a hidden .git child directory with slop
	if err := os.WriteFile(filepath.Join(rootDir, "spec.md"), cleanDoc, 0644); err != nil {
		t.Fatalf("WriteFile spec.md err: %v", err)
	}
	subDir := filepath.Join(rootDir, "sub")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("MkdirAll sub err: %v", err)
	}
	agentsSkillsDir := filepath.Join(rootDir, ".agents", "skills")
	if err := os.MkdirAll(agentsSkillsDir, 0755); err != nil {
		t.Fatalf("MkdirAll .agents/skills err: %v", err)
	}
	if err := os.WriteFile(filepath.Join(agentsSkillsDir, "SKILL.md"), cleanDoc, 0644); err != nil {
		t.Fatalf("WriteFile .agents/skills/SKILL.md err: %v", err)
	}
	// Hidden child directories below root (.git and .agents/.cache) MUST be skipped
	gitDir := filepath.Join(rootDir, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatalf("MkdirAll .git err: %v", err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "slop.md"), slopDoc, 0644); err != nil {
		t.Fatalf("WriteFile .git/slop.md err: %v", err)
	}
	agentsCacheDir := filepath.Join(rootDir, ".agents", ".ruff_cache")
	if err := os.MkdirAll(agentsCacheDir, 0755); err != nil {
		t.Fatalf("MkdirAll .agents/.ruff_cache err: %v", err)
	}
	if err := os.WriteFile(filepath.Join(agentsCacheDir, "slop.md"), slopDoc, 0644); err != nil {
		t.Fatalf("WriteFile .agents/.ruff_cache/slop.md err: %v", err)
	}

	// 1. quality_gate . (from rootDir)
	cmdDot := exec.Command(binPath, "--profile", "rfc", "--cache", "false", ".")
	cmdDot.Dir = rootDir
	if out, err := cmdDot.CombinedOutput(); err != nil {
		t.Fatalf("quality_gate . failed: %v\nOutput: %s", err, string(out))
	}

	// 2. quality_gate .. (from rootDir/sub)
	cmdParent := exec.Command(binPath, "--profile", "rfc", "--cache", "false", "..")
	cmdParent.Dir = subDir
	if out, err := cmdParent.CombinedOutput(); err != nil {
		t.Fatalf("quality_gate .. failed: %v\nOutput: %s", err, string(out))
	}

	// 3. quality_gate .agents (from rootDir)
	cmdAgents := exec.Command(binPath, "--profile", "rfc", "--cache", "false", ".agents")
	cmdAgents.Dir = rootDir
	if out, err := cmdAgents.CombinedOutput(); err != nil {
		t.Fatalf("quality_gate .agents failed: %v\nOutput: %s", err, string(out))
	}
}

func TestCLIFormatValidationAndBooleanFlagPreSorting(t *testing.T) {
	binPath := buildBinary(t)
	tmpDir := t.TempDir()
	docPath := filepath.Join(tmpDir, "doc.md")
	cleanText := "The leader writes entries to disk. This write guarantees persistence."
	if err := os.WriteFile(docPath, []byte(cleanText), 0644); err != nil {
		t.Fatalf("WriteFile err: %v", err)
	}

	// 1. Invalid --format must exit 2
	cmdInvalid := exec.Command(binPath, "--profile", "rfc", "--format", "invalid", docPath)
	var stderr bytes.Buffer
	cmdInvalid.Stderr = &stderr
	err := cmdInvalid.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
		t.Fatalf("Expected exit code 2 for --format invalid, got err=%v stderr=%s", err, stderr.String())
	}

	// 2. --format json must emit valid JSON and exit 0, even with space-separated "--cache false" after filename
	cmdFmtJSON := exec.Command(binPath, docPath, "--profile", "rfc", "--format", "json", "--cache", "false")
	var stdout bytes.Buffer
	cmdFmtJSON.Stdout = &stdout
	cmdFmtJSON.Stderr = &stderr
	if err := cmdFmtJSON.Run(); err != nil {
		t.Fatalf("Expected exit code 0 for --format json --cache false, got err=%v stderr=%s", err, stderr.String())
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("Expected valid JSON from --format json, got err=%v output=%s", err, stdout.String())
	}
	if parsed["passed"] != true {
		t.Errorf("Expected passed=true, got %v", parsed["passed"])
	}

	// 3. Trailing value flag without argument must exit 2 instead of swallowing positional filename
	cmdMissingVal := exec.Command(binPath, docPath, "--profile")
	stderr.Reset()
	cmdMissingVal.Stderr = &stderr
	err = cmdMissingVal.Run()
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 || !strings.Contains(stderr.String(), "flag needs an argument") {
		t.Fatalf("Expected exit code 2 with 'flag needs an argument' for trailing --profile, got err=%v stderr=%s", err, stderr.String())
	}

	// 4. Negative --max-violations must exit 2
	cmdNegMax := exec.Command(binPath, "--max-violations", "-5", docPath)
	stderr.Reset()
	cmdNegMax.Stderr = &stderr
	err = cmdNegMax.Run()
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
		t.Fatalf("Expected exit code 2 for negative --max-violations, got err=%v stderr=%s", err, stderr.String())
	}
}

func TestCLIVerboseMixedStdinAndBatchIOExitCode(t *testing.T) {
	binPath := buildBinary(t)
	tmpDir := t.TempDir()
	docPath := filepath.Join(tmpDir, "clean.md")
	cleanText := "The leader writes entries to disk. This write guarantees durability."
	if err := os.WriteFile(docPath, []byte(cleanText), 0644); err != nil {
		t.Fatalf("WriteFile err: %v", err)
	}

	// 1. --verbose must emit extended diagnostics and profile thresholds
	cmdDefault := exec.Command(binPath, "--profile", "rfc", "--cache=false", docPath)
	outDefault, err := cmdDefault.CombinedOutput()
	if err != nil {
		t.Fatalf("Default CLI run failed: %v\n%s", err, string(outDefault))
	}
	cmdVerbose := exec.Command(binPath, "--profile", "rfc", "--cache=false", "--verbose", docPath)
	outVerbose, err := cmdVerbose.CombinedOutput()
	if err != nil {
		t.Fatalf("Verbose CLI run failed: %v\n%s", err, string(outVerbose))
	}
	if string(outDefault) == string(outVerbose) {
		t.Errorf("Expected --verbose output to differ from default output")
	}
	if !strings.Contains(string(outVerbose), "Extended Diagnostics:") || !strings.Contains(string(outVerbose), "Profile Thresholds (rfc):") {
		t.Errorf("Expected Extended Diagnostics and Profile Thresholds in --verbose output, got:\n%s", string(outVerbose))
	}

	// 2. Mixing '-' (stdin) with file path must exit 2 cleanly
	cmdMix := exec.Command(binPath, "--profile", "rfc", "--cache=false", "-", docPath)
	var stderr bytes.Buffer
	cmdMix.Stderr = &stderr
	err = cmdMix.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 || !strings.Contains(stderr.String(), "cannot be combined") {
		t.Fatalf("Expected exit code 2 for mixed stdin + file, got err=%v stderr=%s", err, stderr.String())
	}

	// 3. Batch mode file read I/O error must exit 2 (matching single-file mode)
	unreadablePath := filepath.Join(tmpDir, "unreadable.md")
	if err := os.WriteFile(unreadablePath, []byte("secret"), 0000); err != nil {
		t.Fatalf("WriteFile unreadable err: %v", err)
	}
	defer func() { _ = os.Chmod(unreadablePath, 0644) }()

	// Only assert permission error when not running as root (uid 0 can read mode 0000)
	if os.Geteuid() != 0 {
		cmdBatchErr := exec.Command(binPath, "--profile", "rfc", "--cache=false", docPath, unreadablePath)
		stderr.Reset()
		cmdBatchErr.Stderr = &stderr
		err = cmdBatchErr.Run()
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
			t.Fatalf("Expected exit code 2 for batch I/O error, got err=%v stderr=%s", err, stderr.String())
		}
	}
}
