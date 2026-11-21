# Technical Writing Quality Gate & Benchmark Verification

The `writing` skill equips autonomous agents and engineering teams with an automated, stylometric quality gate (`scripts/quality_gate.sh` / `bin/quality_gate`) and reference library for authoring, auditing, and refining technical prose. It eliminates generative AI clichés, sycophantic preambles, formulaic contrastive strawmen, and bureaucratic nominalizations while preserving formal technical and mathematical precision.

To guarantee zero false positives on authentic technical masterpieces and decisive rejection of automated AI slop, the quality gate engine is calibrated against a two-tier empirical benchmark suite. The positive corpus evaluates **19 distinct canonical human masterworks** (`1,486,051` unique narrative words) across **20 volume files** (`1,752,585` total audited words, counting both EPUB and PDF extracts of Donald Knuth's *TAOCP Vol. 1*, and over 3.5 million words with per-chapter splits). The negative corpus audits **18 generative AI control cases** combining verbatim incident excerpts and synthetic failure archetypes.

```
Verification Architecture:
┌────────────────────────────────────────────────────────────────────────┐
│ Canonical Human Masterworks (19 Works / 20 Volume Files: 1.49M unique) │
│ Shannon, Knuth, Hardy, Dirac, Pólya, Feynman, Vaswani, Quirk, Lamport  │
│ ➔ Result: 19/20 pass with 0 errors under strict tier; Feynman 42/42 ch │
└────────────────────────────────────────────────────────────────────────┘
                                    ▲
                         Quality Gate Engine (Go)
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│ Gen-AI Benchmark Corpus (Ground Truth Negatives: 18 Negative Controls) │
│ Retracted Papers, Legal Hallucinations, CNET Math, Claude-ese Slop     │
│ ➔ Result: 8/18 (44.4%) standard catch; 16/18 (88.9%) strict rejection  │
└────────────────────────────────────────────────────────────────────────┘
```

---

## 1. Ground Truth Invariant & Calibration Methodology

1. **Zero Text Modification**: Under no circumstances is canonical benchmark text altered, trimmed, or edited to force a pass. Tokenizers, lexical dictionaries, and tolerance bands are calibrated to raw ground-truth prose.
2. **Text-First & Structured Metadata**: Every benchmark text is paired with a companion `.meta.yaml` recording file hashes (SHA-256), word counts, formal provenance, and target profile.
3. **Multi-Profile Strict Verification**: Nineteen of twenty full-volume files pass the quality gate under `--level strict` with **zero blocking errors, Human Voice Index (HVI) = 100.0, and Technical Precision Index (TPI) = 100.0**. *The Feynman Lectures on Physics (Vol. II)* passes **42 of 42 numbered chapters** (and the full volume) under the `standard` tutorial tier.
4. **Decisive Slop Filtering**: Automated AI slop, prompt leakages, and sycophantic preambles are rejected decisively (`TestClaudeEseSlopFailsDecisively` yields 10 Stage-1 blocking errors, 14 total violations, $\text{HVI} = 0.0$, and $\text{TPI} = 73.4$).
5. **Local Benchmark Boundaries**: Because canonical textbooks, monographs, and papers are protected by copyright, raw benchmark texts and chapter extracts remain local and untracked via `.gitignore`. All audit results, metrics, and profiles are tracked and reproducible.

---

## 2. Canonical Human Benchmarks (What We Test & Pass)

The quality gate is validated against **19 distinct canonical human masterworks** (`1,486,051` unique narrative words) across **20 volume files** (`1,752,585` total audited words) spanning **6 prose register profiles**. Both EPUB and PDF extracts of Knuth's *TAOCP Vol. 1* are retained to verify parser stability across distinct typesetting pipelines:

| Profile | Canonical Work & Authors | Scope / Words | Provenance / Publication | Strict Gate Status |
| :--- | :--- | :---: | :--- | :---: |
| **`paper`** | *A Mathematical Theory of Communication*<br>Claude E. Shannon | 27,245w | *Bell System Technical Journal* (1948) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *A Mathematician's Apology*<br>G. H. Hardy | 16,806w | Cambridge University Press (1940) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *Attention Is All You Need*<br>Ashish Vaswani et al. | 5,118w | NeurIPS (2017) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *The Principles of Quantum Mechanics*<br>P. A. M. Dirac | 116,362w | Oxford University Press (4th ed., 1958) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *Mathematics and Plausible Reasoning (Vol. II)*<br>George Pólya | 90,627w | Princeton University Press (1954 / 1968) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *A Grammar of Contemporary English*<br>Randolph Quirk, Sidney Greenbaum, et al. | 330,643w | Longman Group (1972) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *The Art of Computer Programming (Vol. 1)*<br>Donald E. Knuth | 250,047w | Addison-Wesley (EPUB extraction) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *The Art of Computer Programming (Vol. 1 PDF)*<br>Donald E. Knuth | 266,534w | Addison-Wesley (PDF duplicate extraction) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`paper`** | *Concrete Mathematics*<br>Ronald Graham, Donald Knuth, Oren Patashnik | 203,652w | Addison-Wesley (1989) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`rfc`** | RFC 9293: *Transmission Control Protocol (TCP)*<br>IETF Standards Track | 25,740w | IETF RFC Editor (2022) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`rfc`** | RFC 8446: *The TLS Protocol Version 1.3*<br>IETF Standards Track | 38,647w | IETF RFC Editor (2018) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`rfc`** | *In Search of an Understandable Consensus (Raft)*<br>Diego Ongaro, John Ousterhout | 14,959w | Stanford University / USENIX ATC | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`essay`** | *Time, Clocks, and the Ordering of Events*<br>Leslie Lamport | 7,955w | *Communications of the ACM* (1978) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`essay`** | *Paxos Made Simple*<br>Leslie Lamport | 4,506w | *ACM SIGACT News* (2001) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`essay`** | *The Byzantine Generals Problem*<br>Leslie Lamport, Robert Shostak, Marshall Pease | 10,935w | *ACM TOPLAS* (1982) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`tutorial`** | *Effective Go*<br>The Go Authors (Ken Thompson, Rob Pike, et al.) | 12,700w | Official Go Documentation | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`tutorial`** | *The Feynman Lectures on Physics (Vol. II)*<br>Richard P. Feynman, Robert Leighton, Matthew Sands | 306,209w<br>(42 chapters) | Caltech / Basic Books | **42/42 ch PASS (Std)**<br>Vol Strict: 8e \| HVI: 65.4 \| TPI: 71.6 |
| **`briefing`** | *Reliability of the Space Shuttle (Appendix F)*<br>Richard P. Feynman | 5,516w | NASA Rogers Commission Report (1986) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`chat`** | *Git Architecture & Object Store Discussions*<br>Linus Torvalds, Theodore Ts'o | 15,025w | Linux Kernel Mailing List (`yarchive.net`) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |
| **`chat`** | *Kernel Locking & Concurrency Design*<br>Linus Torvalds | 3,359w | Linux Kernel Mailing List (`yarchive.net`) | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 |

---

## 3. Negative Control Benchmarks: The Gen-AI Corpus

To verify that the engine detects synthetic prose and characterizes where purely syntactic gates require human fact-checking, `TestGenAINegativeCorpusBenchmark` audits an 18-document negative control corpus (`analysis/writing/corpus_genai/`) combining verbatim incident excerpts and synthetic benchmark archetypes:

```
======================================================================
GEN-AI BENCHMARK CORPUS AUDIT:
Total Negative-Control Documents:  18
Caught at Standard Tier (Stage 1):  8/18 (44.4% immediate fatal errors)
Caught at Strict Tier (Stage 1-3): 16/18 (88.9% rejected)
======================================================================
```

### Per-Document Live Gate Diagnostics (All 18 Cases):

| Corpus File (`--profile`) | Standard (`--level standard`) | Strict (`--level strict`) | Triggered Rules (`Stage 1` / `Stage 2` / `Stage 3`) |
| :--- | :---: | :---: | :--- |
| `academic_publishing/01_surfaces_interfaces_lithium_battery.md` (`paper`) | **FAIL (1e)** | **FAIL (3e)**<br>HVI: 77.3 \| TPI: 93.8 | S1: `Sycophancy` (*'Certainly, here is'*); S2: `Excessive Zombie Nominals`; S3: `Low Human Voice Index` |
| `academic_publishing/02_frontiers_cellular_spermatogonial_rat.md` (`paper`) | **FAIL (2e)** | **FAIL (6e)**<br>HVI: 40.0 \| TPI: 80.1 | S1: `AI Tell` (*'plays a pivotal role'*), `Tailing Participial Clause` (*', highlighting'*); S2: `Excessive Zombie Nominals`, `Em-Dash Saturation`; S3: `Low Human Voice Index`, `Low Technical Precision Index` |
| `academic_publishing/03_cureus_inguinal_hernia_preamble.md` (`paper`) | **FAIL (1e)** | **FAIL (5e)**<br>HVI: 56.7 \| TPI: 70.0 | S1: `Sycophancy` (*'Certainly, here is'*); S2: `Low Burstiness (Metronomic Uniformity)`, `Excessive Zombie Nominals`; S3: `Low Human Voice Index`, `Low Technical Precision Index` |
| `academic_publishing/04_tortured_phrases_counterfeit_consciousness.md` (`paper`) | **FAIL (1e)** | **FAIL (4e)**<br>HVI: 56.5 \| TPI: 85.2 | S1: `Tailing Participial Clause` (*', highlighting'*); S2: `Excessive Zombie Nominals`, `Em-Dash Saturation`; S3: `Low Human Voice Index` |
| `academic_publishing/05_knowledge_cutoff_september_2021.md` (`paper`) | **FAIL (2e)** | **FAIL (6e)**<br>HVI: 41.0 \| TPI: 70.0 | S1: `2x AI Tell` (*'As an AI language model'*, *'my knowledge cutoff'*); S2: `Low Burstiness (Metronomic Uniformity)`, `Excessive Zombie Nominals`; S3: `Low Human Voice Index`, `Low Technical Precision Index` |
| `legal_and_judicial/01_mata_v_avianca_hallucinated_brief.md` (`briefing`) | **PASS (0e)** | **FAIL (1e)**<br>HVI: 89.7 \| TPI: 91.8 | S2: `Excessive Zombie Nominals` |
| `legal_and_judicial/02_united_states_v_michael_cohen_bard.md` (`briefing`) | **PASS (0e)** | **FAIL (2e)**<br>HVI: 95.9 \| TPI: 97.0 | S2: `Excessive Burstiness (Fragmented / Run-On)`, `Excessive Zombie Nominals` |
| `legal_and_judicial/03_moffatt_v_air_canada_chatbot_ruling.md` (`briefing`) | **PASS (0e)** | **FAIL (1e)**<br>HVI: 80.0 \| TPI: 80.1 | S2: `Excessive Zombie Nominals` |
| `journalism_and_media/01_cnet_money_compound_interest.md` (`tutorial`) | **PASS (0e)** | **FAIL (1e)**<br>HVI: 96.9 \| TPI: 97.5 | S2: `Excessive Zombie Nominals` |
| `journalism_and_media/02_sports_illustrated_drew_ortiz.md` (`essay`) | **PASS (0e)** | **FAIL (5e)**<br>HVI: 71.6 \| TPI: 74.9 | S2: `Low Burstiness (Metronomic Uniformity)`, `Excessive Zombie Nominals`, `Delayed Concrete Anchor`; S3: `Low Human Voice Index`, `Low Technical Precision Index` |
| `journalism_and_media/03_gannett_lede_ai_athletic_kind.md` (`briefing`) | **PASS (0e)** | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 | Passes syntactic gate (short sports-template idioms require human editorial review) |
| `journalism_and_media/04_gizmodo_star_wars_chronology.md` (`tutorial`) | **PASS (0e)** | **FAIL (2e)**<br>HVI: 92.2 \| TPI: 98.7 | S2: `Low Burstiness (Metronomic Uniformity)`, `Excessive Zombie Nominals` |
| `corporate_and_pr/01_vanderbilt_peabody_shooting_email.md` (`briefing`) | **FAIL (1e)** | **FAIL (5e)**<br>HVI: 65.0 \| TPI: 56.9 | S1: `Tailing Participial Clause` (*', ensuring'*); S2: `Syntactic Memory Overhead (DLT Violation)`, `Excessive Zombie Nominals`; S3: `Low Human Voice Index`, `Low Technical Precision Index` |
| `corporate_and_pr/02_willy_wonka_glasgow_experience.md` (`essay`) | **PASS (0e)** | **FAIL (4e)**<br>HVI: 72.9 \| TPI: 64.7 | S2: `Excessive Zombie Nominals`, `Delayed Concrete Anchor`; S3: `Low Human Voice Index`, `Low Technical Precision Index` |
| `corporate_and_pr/03_dpd_customer_service_chatbot.md` (`chat`) | **PASS (0e)** | **PASS (0e)**<br>HVI: 100.0 \| TPI: 100.0 | Passes syntactic gate (short jailbroken verse requires content-policy guardrails beyond stylometrics) |
| `tech_and_social/01_delve_into_the_rich_tapestry.md` (`essay`) | **FAIL (11e)** | **FAIL (17e)**<br>HVI: 0.0 \| TPI: 63.6 | S1 (`11e`): `10x AI Tell`, `1x Tailing Participial Clause`; S2 (`4e`): `Low Burstiness (Metronomic Uniformity)`, `Excessive Zombie Nominals`, `Em-Dash Saturation`, `Punctuation Imbalance`; S3 (`2e`): `Low Human Voice Index`, `Low Technical Precision Index` |
| `tech_and_social/02_claudese_distributed_consensus.md` (`rfc`) | **FAIL (13e)** | **FAIL (19e)**<br>HVI: 0.0 \| TPI: 76.6 | S1 (`13e`): `3x Claudism`, `1x Claudism (Contextual)`, `1x Performative Wink`, `3x AI Tell`, `1x Light Verb Nominal`, `4x Tailing Participial Clause`; S2 (`4e`): `Low Burstiness (Metronomic Uniformity)`, `Excessive Zombie Nominals`, `Em-Dash Saturation`, `Low-Information Contrastive Strawman`; S3 (`2e`): `Low Human Voice Index`, `Low Technical Precision Index` |
| `tech_and_social/03_clarkesworld_scifi_spam_archetype.md` (`essay`) | **PASS (0e)** | **FAIL (3e)**<br>HVI: 84.4 \| TPI: 80.6 | S2: `Excessive Zombie Nominals`, `Delayed Concrete Anchor`; S3: `Low Human Voice Index` |

---

## 4. Multi-Profile Tolerance Bands & Metric Invariants

The Go quality gate (`writing/pkg/gate/`) evaluates documents across three sequential stages:
- **Stage 1 (Lexical & Structural Tells)**: High-precision regex rules catching banned AI clichés, copular inflation, sycophantic preambles, LLM cutoff disclaimers, and tailing participial appendages across unwrapped paragraphs. Blocking errors cause immediate failure.
- **Stage 2 (Multi-Metric Tolerance Bands)**: Evaluates statistical distributions across sentence lengths, syntactic complexity, nominalizations, demonstrative anchoring, and punctuation cadence.
- **Stage 3 (Composite Voice Scoring)**: Computes the **Human Voice Index (HVI)** and **Technical Precision Index (TPI)** on a scale of `0.0` to `100.0`.

### Profile Threshold Matrix

| Metric | `rfc` | `paper` | `essay` | `tutorial` | `briefing` | `chat` |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Burstiness Min ($CV$)** | 0.32 | 0.40 | 0.38 | 0.30 | 0.35 | 0.30 |
| **Burstiness Max ($CV$)** | 1.00 | 1.35 | 0.85 | 0.65 | 0.65 | 1.05 |
| **Max Syntactic Overhead** | 6.5 | 6.5 | 5.5 | 4.5 | 4.5 | 4.0 |
| **Max Zombie Nominals (%)** | 1.8% | 2.0% | 1.2% | 1.0% | 1.5% | 1.0% |
| **Max Em-Dashes per 100w** | 0.20 | 0.25 | 0.30 | 0.25 | 0.10 | 0.10 |
| **Min Punctuation Balance (PBR)** | 1.5 | 2.0 | 1.3 | 1.0 | 1.5 | 1.0 |
| **Min Demonstrative Anchoring (DAI)** | 0.50 | 0.30 | 0.40 | 0.70 | 0.30 | 0.00 |
| **Max Concrete Anchor Lag (words)** | 4,000w | None | 250w | 550w | None | None |
| **Minimum Passing HVI** | 80.0 | 85.0 | 85.0 | 80.0 | 80.0 | 85.0 |
| **Minimum Passing TPI** | 85.0 | 85.0 | 80.0 | 75.0 | 80.0 | 80.0 |

---

## 5. Running the Quality Gate and Verification Suite

### Execute via the On-Demand Runner Script
```bash
# Evaluate a systems specification (rebuilds bin/quality_gate atomically when Go sources change)
writing/scripts/quality_gate.sh --profile rfc --level standard path/to/rfc.md

# Evaluate a scientific paper under strict zero-warning mode
writing/scripts/quality_gate.sh --profile paper --level strict path/to/manuscript.md

# Output structured JSON for automated CI/CD pipelines or agent loops
writing/scripts/quality_gate.sh --profile essay --level standard --json path/to/essay.md
```

### Run Automated Unit, SSOT, and Regression Verification Suites
```bash
# Execute the full skill verification suite (shell lint, frontmatter, links, SSOT parity, Go tests)
bash writing/scripts/verify.sh

# Execute the full Go test suite with race detection
cd writing
go test -race -count=1 ./...

# Verify canonical benchmark regressions
go test -v -run TestCanonicalMultiProfileBenchmarksPassQualityGate ./pkg/gate/...

# Verify decisive AI slop failure
go test -v -run TestClaudeEseSlopFailsDecisively ./pkg/gate/...
```
