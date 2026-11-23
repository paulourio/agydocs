---
inclusion: always
---

# Zero-Debt Quality Gate Specification

This document establishes the mandatory pre-completion quality gate for code authored or modified within Kiro workspaces.

| Gate Stage | Validation Scope | Target Standard |
| :--- | :--- | :--- |
| **Stage 1: Formatting** | Whitespace, layout, syntax formatting | Zero formatting debt across changed files |
| **Stage 2: Linting** | Static analysis, dead code, style | Zero unresolved linter warnings or errors |
| **Stage 3: Typing** | Type inference, type checking | 100% clean static type check |
| **Stage 4: Tests** | Unit tests, contract tests | 100% passing test assertions |
| **Stage 5: Text Quality** | Technical docs and schemas | Stylometric quality gate pass with zero debt |

---

## 1. Quality Gate Invariants

Zero technical debt is permitted. Before completing any task, delivering artifacts, or proposing git commits, the agent must guarantee compliance across five distinct validation stages:
1. **Formatting**: All modified files must conform strictly to the project's formatting standard (`cargo fmt`, `gofmt`, `prettier`, `ruff format`).
2. **Linting**: Resolve all compiler warnings and static linter findings (`ruff`, `eslint`, `golangci-lint`).
3. **Static Typing**: Static type checking must pass cleanly with zero detected type errors across modified packages.
4. **Test Suite**: Run all relevant unit, integration, and contract test suites. Every test assertion must pass cleanly. Prioritize integration tests at subsystem and stage boundaries over trivial getter coverage. Verify full-stack template variable bindings, DOM element IDs, and API payloads through automated assertions.
5. **Technical Writing**: Run the automated stylometric quality gate script on documentation files before delivery. Zero quality gate violations are permitted.

---

## 2. Git Commit Conventions

All git commit messages must activate and adhere strictly to the `conventional-commits` skill (`skills/conventional-commits/SKILL.md`, Conventional Commits v1.0.0-beta.2):
1. **Atomic Commits**: Restrict each commit to one logical concern (isolating bug fixes, features, and formatting refactors) so `git revert` and `git bisect` operate without side effects.
2. **Header Format and Length**: Format subjects as `<type>[optional scope]: <description>` within 50 characters (72-character hard ceiling), using types such as `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, and `chore`, with no trailing period.
3. **Imperative Mood and Specificity**: Write `<description>` in lowercase imperative tense (*"add feature"*, not *"added"* or *"adding"*) and state the concrete behavioral change rather than vague labels (*"fix stuff"*, *"wip"*).
4. **Body Wrapping and Motivation**: Separate header, body, and footers with one blank line, wrap prose lines at 72 characters, and explain *what* and *why* rather than restating `git diff` mechanics.
5. **Hook Integrity Policy**: Never bypass pre-commit or commit-msg validation hooks using the command flags `--no-verify` or `-n`.

---

## 3. Specialized Domain Quality Standards

Code modifying documentation or analytics schemas must meet domain standards:
1. **Canonical Single Source**: When data appears across multiple formats, every representation must derive deterministically from one frozen source.
2. **GoogleSQL & BigQuery**: Format queries via `bqfmt`. Datasets must follow `<domain>_<subdomain>_<layer>`. Tables must declare structural suffixes (`_dim`, `_fact`, `_met`, `_pred`, `_feat`, `_jnl`). Columns must terminate with ISO 11179 class words (`_id`, `_bk`, `_nm`, `_dt`, `_ts`, `_amt`, `_qty`, `_val`, `_rt`, `_p`, `_ind`, `_cd`).
3. **Google Cloud CLI (gcloud)**: Declare `--project=PROJECT_ID` and `--quiet` (or `CLOUDSDK_CORE_DISABLE_PROMPTS=1`) on automated API outcalls, authenticate via service account impersonation or Workload Identity Federation rather than static JSON keys, standardize storage operations on `gcloud storage` snake_case metadata keys, and verify empty `error.errors` when polling `DONE` asynchronous operations.
