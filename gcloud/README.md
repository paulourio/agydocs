# Google Cloud CLI (gcloud) Skill Setup and Deployment Guide

This guide specifies prerequisite developer tools, installation paths, rule elevation directives, and automated verification checks for the Google Cloud CLI (`gcloud`) skill.

```
Skill Deployment Sequence:
1. Tools ──► 2. Doc Mirror ──► 3. Skill Placement ──► 4. Rule Elevation ──► 5. Smoke Tests
```

---

## 1. Toolchain Prerequisites

Executing and verifying this skill requires six developer utilities:

- **Google Cloud CLI:** Version 594.0.0 (or 554.0.0+ with bundled Python 3.14; external Python requires 3.10+) provides the core binary (`gcloud`) and Calliope specification tree.
- **Python Runtime:** Python 3.11 or higher executes the documentation ingestion pipeline, SDK client tests, and invariant evaluator.
- **Go Toolchain:** Go 1.22 or higher compiles and tests the Go reference client wrapper.
- **Shell & Python Quality Tools:** `shfmt`, `ruff`, and `pyright` enforce deterministic formatting, linting, and static type checking.
- **Stylometric Quality Gate:** The Go binary `writing/bin/quality_gate` audits persisted Markdown specifications.

```bash
# Verify Google Cloud CLI installation and version
gcloud version

# Verify Go, Python, static typing, and formatting utilities
go version
python3 --version
shfmt -version
ruff --version
pyright --version
```

---

## 2. Skill Setup Paths

Engineers install the skill across workspace or global scopes depending on repository workflows.

### 2.1 Workspace Project Setup
To version-control the skill alongside project infrastructure scripts, place the directory under `.agents/skills`:

```bash
# Target repository root directory
mkdir -p .agents/skills

# Copy or symlink the gcloud skill directory into the workspace
cp -r /path/to/gcloud .agents/skills/gcloud
```

Antigravity discovers workspace skills automatically by walking up from the working directory to the Git root.

### 2.2 Global User-Level Setup
To expose the skill across every workspace on a developer workstation:

```bash
# Establish global configuration directory
mkdir -p ~/.gemini/config/skills

# Link the gcloud skill into the global discovery path
ln -s /path/to/gcloud ~/.gemini/config/skills/gcloud
```

The runtime injects the skill metadata into every agent session launched by the user.

---

## 3. Elevating Invariants to Direct Agents

Progressive disclosure keeps specialized skills dormant until matching domain keywords appear in user turns. Until activated, the agent inspects only the frontmatter name and description.

### 3.1 Unconstrained Prompt Fallbacks
When a prompt uses terse phrasing (such as *"snapshot that staging disk"* or *"sync assets to the bucket"*), an unconstrained model may bypass skill activation and fall back to pre-trained weights.

Default model weights exhibit recurring operational defects when generating cloud commands:
- Piping unfiltered resource listings into client-side `grep` or `awk`, exhausting API read quotas.
- Freezing headless continuous integration runners on interactive confirmation prompts.
- Generating or activating static JSON service account private keys on disk.
- Emitting deprecated standalone tools such as `gsutil` or obsolete `gcloud docker` wrappers.
- Concatenating raw shell strings inside subprocess calls, introducing command injection hazards.

### 3.2 Precedence Hierarchy and Layer 2 Rules
Antigravity resolves behavioral directives across four strict precedence layers:

```
┌────────────────────────────────────────────────────────┐
│ Layer 1: Active User Directives (Turn Prompts)         │
├────────────────────────────────────────────────────────┤
│ Layer 2: Global & Workspace Rules (GEMINI.md, AGENTS)  │
├────────────────────────────────────────────────────────┤
│ Layer 3: Activated Specialized Skills (references/)    │
├────────────────────────────────────────────────────────┤
│ Layer 4: Pre-Trained Model Weights (Default Baselines) │
└────────────────────────────────────────────────────────┘
```

Elevating core invariants from Layer 3 into Layer 2 forces autonomous agents to activate the `gcloud` skill before emitting any Google Cloud command, regardless of prompt brevity.

---

## 4. Mandatory Agent Rule Block

Copy the following directive block into your workspace rule file (`GEMINI.md` or `.agents/rules/gcloud.md`) or global configuration:

```markdown
### Google Cloud Platform & gcloud Engineering Integrity (Mandatory Skill Directives)
Whenever authoring, revising, optimizing, executing, or reviewing gcloud commands, shell deployment scripts, or GCP programmatic client wrappers:
- You MUST activate and strictly adhere to the `gcloud` skill (`skills/gcloud/SKILL.md`) and its specialized references.
- Mandatory Project Parameter: Always declare `--project=PROJECT_ID` on every command initiating project-scoped API requests.
- Headless Automation: Append `--quiet` (`-q`) or set `export CLOUDSDK_CORE_DISABLE_PROMPTS=1` to suppress interactive prompts.
- Server-Side Filter Discipline: Prune supported APIs using `--filter="EXPRESSION"`, pass positional `LOG_FILTER` to `gcloud logging read`, and use `gs://` prefixes for Cloud Storage; piping unfiltered output into `grep` or `awk` is prohibited.
- Keyless Identity Assumption: Use service account impersonation (`--impersonate-service-account`) or Workload Identity Federation; static JSON private keys are prohibited.
- Toolchain Hygiene: Standardize storage operations on `gcloud storage` using snake_case metadata keys (`default_storage_class`, `creation_time`); invoking deprecated `gsutil` commands is prohibited.
- Structured Machine Projections: Extract output fields using `--format="value(...)"` or `--format="json"`, and verify empty `error.errors` when polling asynchronous `DONE` operations.
```

---

## 5. Verification and Test Suite Execution

Run the consolidated verification runner to validate shell scripts, documentation ingestion, link integrity, Go and Python SDK clients, static type annotations, and adversarial invariant checks:

```bash
# Execute all 21 automated verification checks
bash gcloud/scripts/verify.sh
```

All 21 automated checks must pass with zero warnings or errors before merging changes.
