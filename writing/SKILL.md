---
name: writing
description: >-
  Audits and refines technical prose for systems specifications, RFCs, ADRs, research
  papers, developer guides, and incident briefings. Eliminates AI clichés, formulaic
  contrastive strawmen, and decorative filler while preserving formal technical precision.
  Use when authoring or reviewing persisted technical documents or performing adversarial
  writing critiques. Not for live conversational chat turns, Git commit messages, or
  inline code comments.
compatibility: Requires Go 1.22+ (or prebuilt bin/quality_gate) and bash.
---

# Technical Writing and Review

This skill provides an operational workflow, stylometric quality gate, and modular reference library for authoring and auditing technical prose. It enforces varied sentence lengths, concrete technical anchoring, single-source-of-truth parity, and concise reasoning across engineering documents.

## Scope and Activation Boundaries

Run the automated quality gate (`scripts/quality_gate.sh`) on persisted technical prose:
- Systems RFCs, Architecture Decision Records (ADRs), and protocol specifications.
- Scientific preprints, research papers, and benchmark reports.
- Technical architecture essays, developer guides, operational manuals, and project README files.
- Incident postmortems, executive briefings, and persisted code-review or diagnostic documents.

Do NOT run the CLI quality gate on:
- Live conversational assistant turns and transient scratch notes (consult [conversational_pairing.md](references/conversational_pairing.md) as a behavioral style reference during pairing, and run `--profile chat` only on persisted diagnostic logs or review write-ups).
- Git commit messages (governed separately by `conventional-commits`).
- Inline code comments, unit tests, or raw CLI command outputs.

## Workflow

### Quick Invocation
Execute the portable on-demand wrapper script ([`scripts/quality_gate.sh`](scripts/quality_gate.sh), resolved relative to this skill directory; it compiles `bin/quality_gate` atomically if missing or stale) with compact formatting for agent loops:
```bash
scripts/quality_gate.sh --profile rfc --level standard --format compact path/to/doc.md
```

### 1. Lazy Reference Loading
To minimize context token consumption, load only the single reference matching your target `--profile`:

| Profile (`--profile`) | Document Scope | Canonical Reference File | Stylistic Touchstones |
| :--- | :--- | :--- | :--- |
| **`rfc`** | Systems RFCs, ADRs, protocol specs, runbooks | [technical_systems.md](references/technical_systems.md) | Lamport, Ongaro |
| **`paper`** | Scientific papers, preprints, formal proofs | [scientific_papers.md](references/scientific_papers.md) | Shannon, Knuth, Aaronson |
| **`tutorial`** | Developer guides, onboarding walkthroughs | [guides_tutorials.md](references/guides_tutorials.md) | Feynman, Pike |
| **`essay`** | Technical architecture essays, READMEs, deep dives | [global_guidance.md](references/global_guidance.md) | Brooks, Ritchie, Hayakawa |
| **`chat`** | Persisted code reviews, CLI diagnostics, pairing reference | [conversational_pairing.md](references/conversational_pairing.md) | Torvalds |
| **`briefing`** | Executive summaries, incident postmortems | [briefing_format.md](references/briefing_format.md) | Feynman (Rogers Report) |

Do not load [anti_patterns_catalog.md](resources/anti_patterns_catalog.md) or [metric_cheat_sheet.md](resources/metric_cheat_sheet.md) during initial drafting. Open them only if the quality gate flags a specific Stage 1 lexical violation or unexplained metric failure.

### 2. Draft the Technical Core
State concrete invariants, numbers, and decisions first:
- Ground abstract statements in physical referents (such as file paths, system calls, or benchmark metrics) within two sentences.
- Anchor demonstrative pronouns to explicit nouns (*"this trade-off"*, not *"this is"*).
- Syntactically integrate inline code and formulas so sentences remain grammatical if symbols are replaced with standard nouns.
- Derive quantitative tables, configuration matrices, and benchmark scorecards from one canonical source (code constants or automated verification scripts) rather than hand-copying numbers across files.
- Wrap third-party quotes or non-standard legacy excerpts in `<!-- gate:off -->` and `<!-- gate:on -->` comments to skip validation.

### 3. Review with Bounded Remediation
Execute the automated quality gate via [`scripts/quality_gate.sh`](scripts/quality_gate.sh) (from the skill root, or `<skill-dir>/scripts/quality_gate.sh` from another working directory):
```bash
# Recommended agent loop invocation (compact output, standard tier)
scripts/quality_gate.sh --profile rfc --level standard --format compact path/to/doc.md

# Explanatory full report with extended diagnostics
scripts/quality_gate.sh --profile paper --level standard --verbose path/to/paper.md

# Rapid advisory check during early drafting
scripts/quality_gate.sh --profile tutorial --level draft --format compact path/to/guide.md

# Strict verification for publication preprints and external releases
scripts/quality_gate.sh --profile essay --level strict path/to/doc.md

# Concurrent batch audit across a directory (supports ., .., and .agents)
scripts/quality_gate.sh references/ --profile essay --workers 8

# Structured JSON output for automated CI pipelines
scripts/quality_gate.sh --profile rfc --json path/to/doc.md
```

#### Remediation Protocol
1. **Target errors only**: Remediate fatal `[ERROR]` findings (Stage 1 lexical/structural hits at `standard`, or all prose findings under `--level strict`). Do not alter working technical sentences solely to optimize advisory `[WARN]` or `[INFO]` scores.
2. **Cap iteration loops**: Enforce a strict bound of **at most two remediation passes**. If errors persist after two targeted edits, inspect the specific lines manually. Never enter recursive rewrite loops.

### 4. Apply Adversarial Critique Posture
When reviewing existing prose:
- **Audit adversarially**: Search for domain laundry lists, unearned contrastive strawmen, vague ghost-attribution, and pseudo-intellectual buzzwords. Do not defend text simply because it exists in the repository.
- **Look beyond automated scores**: Automated scripts verify syntactic baselines. They cannot judge technical clarity, epistemic honesty, or conversational tone. Evaluate whether the text explains ideas clearly or merely uses jargon to simulate depth.

---

## Universal Invariants

All technical prose produced or audited under this skill must uphold five structural invariants:

1. **Syntactic variation (profile target $0.30 \le CV \le 1.35$):** Vary sentence lengths. Avoid metronomic blocks where every sentence spans 20–25 words. Follow complex technical statements with short, direct sentences.
2. **Demonstrative anchoring (profile target $DAI \ge 0.30 - 0.70$):** Anchor demonstratives ("this", "these") to an explicit governing noun (*"this invariant"*, *"this race condition"*).
3. **Grammatical symbol integration:** Inline identifiers, formulas, and code tokens must flow naturally within normal grammatical sentence structure.
4. **Zero meta-commentary:** Remove self-referential commentary, conversational cheerleading, and theatrical preamble.
5. **Concrete grounding:** Connect theoretical claims to empirical referents (such as source locations or system metrics) within two sentences.

---

## Quality Gate Thresholds and Enforcement Tiers

The quality gate runner ([`scripts/quality_gate.sh`](scripts/quality_gate.sh)) enforces three validation stages (verified end-to-end by [`scripts/verify.sh`](scripts/verify.sh)):
- **Stage 1 (Lexical & Structural Invariants):** Fast-fails on AI clichés, copular/significance inflation, performative winks, sycophancy, LLM cutoff disclaimers, domain laundry lists, participial tailing clauses, and smothered light-verb nominals. Also evaluates Knuth micro-syntax (sentence-initial math/code symbols, adjacent formula clumping, and logic symbols inside prose or inline math), which emits warnings under `standard` and errors under `strict`.
- **Stage 2 (Stylometric Bands):** Verifies burstiness ($CV$), syntactic overhead ($M_{\text{ov}}$), zombie nominalizations ($Z_{\text{nom}}$), demonstrative anchoring ($DAI$), em-dash frequency, punctuation balance ($PBR$), concrete anchor lag, and low-information contrastive reframes.
- **Stage 3 (Composite Indices):** Reports Human Voice Index ($HVI$) and Technical Precision Index ($TPI$).

### Strictness Tiers (`--level`)
- **`draft`**: Stage 1 lexical hits (clichés, winks, sycophancy, AI tells) remain errors. Structural Stage 1 rules (tailing clauses, light verbs, laundry lists) drop to warnings, and Stage 2 stylometric bands plus Knuth micro-syntax checks are switched off.
- **`standard` (default)**: Stage 1 lexical and structural invariants are errors. Knuth micro-syntax rules and Stage 2 band breaches are warnings, and Stage 3 composite scores are informational.
- **`strict`**: All Stage 1 (including Knuth micro-syntax), Stage 2, and Stage 3 prose findings become blocking errors. Non-prose input advisories (`Zero Prose Content`, `Raw Non-Prose Content`, `Non-Markdown File Extension`) remain warnings across all tiers. Use `strict` for preprints and published specifications.

| Metric | `rfc` (Specs / ADRs) | `paper` (Research) | `essay` (Architecture) | `tutorial` (Guides) | `chat` (Pairing) | `briefing` (Summaries) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Burstiness ($CV$)** | $0.32 - 1.00$ | $0.40 - 1.35$ | $0.38 - 0.85$ | $0.30 - 0.65$ | $0.30 - 1.05$ | $0.35 - 0.65$ |
| **Max Syntactic Overhead ($M_{\text{ov}}$)** | $\le 6.5$ | $\le 6.5$ | $\le 5.5$ | $\le 4.5$ | $\le 4.0$ | $\le 4.5$ |
| **Max Zombie Nominals ($Z_{\text{nom}}$)** | $\le 1.8\%$ | $\le 2.0\%$ | $\le 1.2\%$ | $\le 1.0\%$ | $\le 1.0\%$ | $\le 1.5\%$ |
| **Demonstrative Anchoring ($DAI$)** | $\ge 0.50$ | $\ge 0.30$ | $\ge 0.40$ | $\ge 0.70$ | $0.00$ (un-gated) | $\ge 0.30$ |
| **Max Em-Dashes per 100w** | $\le 0.20$ | $\le 0.25$ | $\le 0.30$ | $\le 0.25$ | $\le 0.10$ | $\le 0.10$ |
| **Min Punctuation Balance ($PBR$)** | $\ge 1.5$ | $\ge 2.0$ | $\ge 1.3$ | $\ge 1.0$ | $\ge 1.0$ | $\ge 1.5$ |
| **Max Concrete Anchor Lag** | $\le 4000$w | N/A | $\le 250$w | $\le 550$w | N/A | N/A |
| **Min Human Voice Index ($HVI$)** | $80.0$ | $85.0$ | $85.0$ | $80.0$ | $85.0$ | $80.0$ |
| **Min Precision Index ($TPI$)** | $85.0$ | $85.0$ | $80.0$ | $75.0$ | $80.0$ | $80.0$ |

---

## Benchmark Corpus Verification

The quality gate is continuously verified against empirical ground-truth corpora:
- **Canonical Human Masterworks (19 Works Across 20 Volume Files)**: Shannon, Knuth (both EPUB and PDF extracts of *TAOCP Vol. 1*), Hardy, Dirac, Pólya, Feynman, Vaswani, Quirk, Lamport, Torvalds, and IETF RFCs (`1,486,051` unique narrative words; `1,752,585` total audited words). Nineteen of twenty volume files pass `--level strict` with `0` errors, `HVI = 100.0`, and `TPI = 100.0`; *Feynman Vol. II* passes all `42/42` numbered chapters under the `standard` tutorial tier.
- **Gen-AI Benchmark Corpus (18 Negative Controls)**: Documented real-world incidents and synthetic archetypes spanning retracted papers, hallucinated legal briefs (*Mata v. Avianca*), CNET arithmetic errors, and Claude-ese slop (`8/18` or `44.4%` rejected at `standard`; `16/18` or `88.9%` rejected at `strict`).

For full benchmark inventories, strict scorecards, verification suites (`scripts/verify.sh`), and per-document diagnostics, consult [writing/README.md](README.md).
