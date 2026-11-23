# Developer Documentation & Engineering Skills (`agydocs`)

This repository curates production-grade skills, quality gates, and architectural reference suites for autonomous AI agents and software engineers.

---

## Core Engineering Skills & Agent Suites

| Module | Directory | Description | Verification Suite |
| :--- | :--- | :--- | :--- |
| **`writing`** | [`writing/`](writing/) | Stylometric quality gate (`quality_gate`) and guidelines for technical systems specifications, RFCs, and research papers. Eliminates AI clichés, formulaic strawmen, and bureaucratic nominalizations. | Calibrated against **19 canonical human masterworks** (`1,486,051` unique narrative words across `20` volume files / `1,752,585` total audited words) and **18 Gen-AI negative controls**, verified by `writing/scripts/verify.sh`. Full scorecards in [`writing/README.md`](writing/README.md). |
| **`bigquery-googlesql`** | [`bigquery-googlesql/`](bigquery-googlesql/) | Production engineering patterns, pipe syntax (`\|>`), graph queries (GQL), multi-statement transactions, and procedural routines formatted with `bqfmt`. | Machine-verified formatting against `.bqfmt.toml`, mocked `dry_run.sh` billing checks, SQLite/64-bit metric harnesses, and dialect rules (`32/32` checks). Details in [`bigquery-googlesql/README.md`](bigquery-googlesql/README.md). |
| **`gcloud`** | [`gcloud/`](gcloud/) | Standardized operational patterns for the Google Cloud SDK (`gcloud`), infrastructure automation, IAM governance, and service management. | Offline Calliope CLI validation (`594.0.0`), `784`-page CommonMark mirror audit, per-command adversarial `eval_runner.py`, and Go/Python SDK checks (`21/21` checks). Details in [`gcloud/README.md`](gcloud/README.md). |
| **`tool-skill-engineering`** | [`tool-skill-engineering/`](tool-skill-engineering/) | Seven-stage lifecycle methodology for designing, auditing, scaffolding, and maintaining production tool skills across CLI and SDK ecosystems. | End-to-end scaffolding verification, ISO 11179 `eval_runner.py` tests, and Go/Python SDK parity checks (`16/16` checks). Details in [`tool-skill-engineering/README.md`](tool-skill-engineering/README.md). |
| **`conventional-commits`** | [`conventional-commits/`](conventional-commits/) | Offline Conventional Commits `v1.0.0-beta.2` specification and atomic commit-craft invariants (`<= 50`/`72`-char bounds, imperative mood, *what*/*why* bodies, SemVer). | RFC 2119 specification completeness, inline example hygiene lint, and grammar/craft controls (`10/10` checks). Details in [`conventional-commits/README.md`](conventional-commits/README.md). |
| **`kiro-agent`** | [`kiro-agent/`](kiro-agent/) | Native custom agent configuration, steering policies, and multi-stage verification workflows for Kiro IDE and CLI. | Single-source-of-truth compiler (`build.py --check`), fnmatch permission tests, and strict NLP quality gate checks (`23/23` tests). Details in [`kiro-agent/README.md`](kiro-agent/README.md). |

---

## Technical Writing Verification Benchmarks

The writing quality gate engine (`writing/scripts/quality_gate.sh` / `writing/bin/quality_gate`) enforces a zero-debt quality policy calibrated against two empirical benchmark suites:

1. **Canonical Human Masterworks (Ground Truth Positives)**:
   - Evaluated across 19 distinct canonical works (`20` volume extractions) spanning Claude Shannon, Donald Knuth, G. H. Hardy, P. A. M. Dirac, George Pólya, Randolph Quirk, Leslie Lamport, Richard Feynman, Linus Torvalds, and IETF RFC standards.
   - **Passing Status**: **19 of 20 full volumes achieve 100% clean passes under strict enforcement mode (`0` errors, `HVI = 100.0`, `TPI = 100.0`)**; *The Feynman Lectures Vol. II* passes **42 of 42 numbered chapters** (and the full volume) under standard mode.
2. **Gen-AI Benchmark Corpus (Ground Truth Negatives)**:
   - Evaluated across 18 negative-control documents combining verbatim real-world AI failure excerpts and synthetic failure archetypes (retracted Elsevier/Frontiers papers, prompt leakages, *Mata v. Avianca* hallucinated legal briefs, CNET math errors, and Claude-ese slop).
   - **Rejection Status**: Achieves **44.4% (`8/18`) rejection under standard mode** and **88.9% (`16/18`) rejection under strict mode**, with immediate Stage 1 fatal failures on prompt leakage, LLM cutoff disclaimers, and formulaic AI tells.

*Note: Raw benchmark texts, PDFs, and chapter extractions remain local and untracked via `.gitignore` in compliance with licensing and distribution constraints. Full methodology, test runs, and metric distributions are tracked in [`writing/README.md`](writing/README.md).*
