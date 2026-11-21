# Stylometric Metric Reference & Authoring Guide

This reference details the metrics computed by the Go quality gate (`scripts/quality_gate.sh` / `bin/quality_gate`) alongside qualitative heuristics used during editorial review.

> [!NOTE]
> Automated metrics catch syntactic uniformity, passive nominal density, and specific word patterns. They are **necessary but not sufficient** for good technical writing. Text can achieve high scores while still sounding pompous if it employs preachy strawmen, domain laundry lists, or pseudo-intellectual jargon.

---

## Part 1: Automated Metrics Computed by the Quality Gate

### 1. Rhythmic Cadence & Burstiness

#### Coefficient of Variation ($CV$)
Measures sentence length variation across the document (excluding invisible Markdown link target URLs and bare URLs so hyperlinks do not inflate word counts):
$$CV = \frac{\sigma}{\mu} = \frac{\sqrt{\frac{1}{N-1}\sum_{i=1}^N (L_i - \mu)^2}}{\mu}$$
- **$L_i$:** Prose word count of sentence $i$ (after stripping Markdown link targets and bare URLs).
- **$\mu$:** Mean sentence length across the document.
- **Diagnostic Bands:**
  - **$CV < 0.30$:** Metronomic pacing (sentences march mechanically at roughly the same length).
  - **$0.30 \le CV \le 1.35$:** Target human range across profiles, spanning RFCs (0.32–1.00), papers (0.40–1.35), and pairing chat (0.30–1.05).
  - **$CV > 1.35$:** Run-on sprawling or fragmented stream of consciousness.

---

### 2. Sentence Structure & Overhead

#### Syntactic Memory Overhead ($M_{\text{overhead}}$)
Approximates the cognitive load imposed by sentence structure:
$$M_{\text{overhead}} = 0.6 \times \overline{\text{SVD}} + 0.8 \times \overline{\text{PPD}} + 1.0$$
- **$\overline{\text{SVD}}$:** Mean subject-verb distance across sentences. Main clauses measure token distance from the grammatical subject (including proper nouns and uppercase acronyms) through intervening prepositional or relative modifiers to the finite verb (defaulting to $2.0$ for compact clauses); introductory subordinate or prepositional clauses add $0.5 \times N_{\text{prefix}}$ to the main-clause distance.
- **$\overline{\text{PPD}}$:** Mean count of prepositional phrases per sentence across the document.
- **$+1.0$:** Baseline syntactic intercept representing root clause processing cost.
- **Guideline:** Keep $M_{\text{overhead}} \le 6.5$ for technical specs; $\le 4.5$ for guides.

---

### 3. Action Clarity & Nominalizations

#### Zombie Nominalization Ratio ($Z_{\text{nom}}$)
Measures bureaucratic nouns (*-tion, -ment, -ance, -ence, -ity, -ology*) that obscure actors and actions:
The ratio is defined as $Z_{\text{nom}} = (\text{Count of Non-Domain Zombie Nominals} / \text{Total Word Count}) \times 100\%$.
- **Target:** $\le 1.0\%$ in tutorials and chat; $\le 1.2\%$ in essays; $\le 1.5\%$ in briefings; $\le 1.8\%$ in systems specs; $\le 2.0\%$ in scientific papers.
- **Exclusion Policy:** Canonical technical terms (*idempotence, linearizability, authentication, partition, configuration*), non-zombie active verbs and core engineering stems (*implement, enhance, security, option, dependence*), as well as inline code, inline math, and link URLs are excluded.

---

### 4. Demonstrative & Punctuation Anchoring

#### Demonstrative Anchoring Index ($DAI$)
Evaluates whether sentence-initial demonstratives ("This", "These") attach to a concrete governing noun:
The index is defined as $\text{DAI} = \text{Sentence-Initial } (\text{"This/These"} + [\text{Noun}]) / \text{Total Sentence-Initial } \text{"This/These"}$.
- **Unanchored:** *"This means latency spikes."* (Floating subject).
- **Anchored:** *"This timeout causes latency spikes."* (Bound to head noun, including across inline math, links, or quotes such as *"This $O(N)$ algorithm"*).
- **Target:** $\text{DAI} \ge 0.30 - 0.70$ across gated profiles (un-gated in `chat`).

#### Punctuation Balance Ratio ($PBR$)
Compares deliberate structural punctuation (colons and semicolons) against breathy em-dashes (counting spaced and unspaced Unicode `—`, spaced `--`, letter-flanked `--`, and TeX `---`, while excluding numeric ranges like `10--20` and mathematical minus signs):
The ratio is defined as $PBR = (\text{Count of Colons} + \text{Count of Semicolons}) / (\text{Count of Em-Dashes} + 1)$.
- **Target:** $PBR \ge 1.3$ in essays; $PBR \ge 1.5$ in systems RFCs and briefings; $PBR \ge 2.0$ in academic research papers; $PBR \ge 1.0$ in tutorials and chat.
- **Enforcement:** Punctuation balance violations trigger only when a document contains 3 or more em-dashes, avoiding false alarms on documents that use em-dashes sparingly.

#### Concrete Anchor Lag
Measures word count from the document start to the first concrete code fence, Markdown table, display equation, or formal algorithm block (ignoring frontmatter and `<!-- gate:off -->` regions).
- **Target in Guides (`--profile tutorial`):** $\le 550$ words ($\le 250$ words in `--profile essay`; $\le 4000$ words in `--profile rfc`).

---

### 5. Stage 3 Composite Indices ($HVI$ & $TPI$)

Stage 3 aggregates lexical and stylometric deviations into two bounded $[0.0, 100.0]$ scores using the identical sample-size guards as Stage 2. Clean prose with zero Stage 1/2 violations achieves $\text{HVI} = 100.0$ and $\text{TPI} = 100.0$.

#### Human Voice Index ($HVI$)
$$\text{HVI} = \max\!\Big(0.0,\; \text{round}_1\big(100.0 - P_{\text{S1}} - P_{\text{CV}} - P_{\text{znom,HVI}} - P_{\text{em}} - P_{\text{pbr,HVI}} - P_{\text{dai}} - P_{\text{straw}} - P_{\text{lag,HVI}}\big)\Big)$$
- **$P_{\text{S1}} = 15.0 \times N_{\text{S1}}$:** Stage 1 lexical/structural hits (excluding Knuth typesetting warnings).
- **$P_{\text{CV}}$ ($N_{\text{sents}} \ge 8$):** $\min(25.0,\, 80.0(CV_{\min} - CV))$ when $CV < CV_{\min}$; $\min(20.0,\, 40.0(CV - CV_{\max}))$ when $CV > CV_{\max}$.
- **$P_{\text{znom,HVI}}$ ($N_{\text{znom}} \ge 2, Z_{\text{nom}} > Z_{\max}$):** $\min(20.0,\, 10.0(Z_{\text{nom}} - Z_{\max}))$.
- **$P_{\text{em}}$ ($N_{\text{em}} \ge 2, E_{100} > E_{\max}$):** $10.0$.
- **$P_{\text{pbr,HVI}}$ ($N_{\text{em}} \ge 3, PBR < PBR_{\min}$):** $\min(10.0,\, 10.0(PBR_{\min} - PBR))$.
- **$P_{\text{dai}}$ ($N_{\text{this}} \ge 2, DAI < DAI_{\min}$):** $\min(25.0,\, 30.0(DAI_{\min} - DAI))$.
- **$P_{\text{straw}}$ ($N_{\text{straw}} \ge 1$):** $\min(30.0,\, 15.0 \times N_{\text{straw}})$.
- **$P_{\text{lag,HVI}}$ ($N_{\text{words}} \ge 150, L_{\text{eff}} > L_{\max}$):** $\min(15.0,\, 5.0 + 10.0(L_{\text{eff}} - L_{\max})/L_{\max})$, where $L_{\text{eff}}$ is the observed anchor lag (or $N_{\text{words}}$ if no anchor exists).

#### Technical Precision Index ($TPI$)
$$\text{TPI} = \max\!\Big(0.0,\; \text{round}_1\big(100.0 - P_{\text{znom,TPI}} - P_{\text{ovh,TPI}} - P_{\text{lag,TPI}} - P_{\text{pbr,TPI}}\big)\Big)$$
- **$P_{\text{znom,TPI}}$ ($N_{\text{znom}} \ge 2, Z_{\text{nom}} > Z_{\max}$):** $\min(30.0,\, 8.0(Z_{\text{nom}} - Z_{\max}))$.
- **$P_{\text{ovh,TPI}}$ ($N_{\text{sents}} \ge 3, M_{\text{ov}} > M_{\max}$):** $\min(30.0,\, 10.0 + 8.0(M_{\text{ov}} - M_{\max}))$.
- **$P_{\text{lag,TPI}}$ ($N_{\text{words}} \ge 150, L_{\text{eff}} > L_{\max}$):** $\min(25.0,\, 10.0 + 15.0(L_{\text{eff}} - L_{\max})/L_{\max})$.
- **$P_{\text{pbr,TPI}}$ ($N_{\text{em}} \ge 3, PBR < PBR_{\min}$):** $\min(15.0,\, 8.0(PBR_{\min} - PBR))$.

---

## Part 2: Qualitative Heuristics for Authors and Reviewers

These properties require human semantic evaluation and cannot be verified by regex counters alone:

### 1. Contrastive Reframe Verification
When using *"Not X, but Y"* or *"X is not Y; it is Z"*:
- **The Pruning Test:** Cut the negative clause. Does the sentence retain its technical meaning? If yes, cut the negative clause and state the point directly.
- **The Strawman Test:** Would any competent engineer argue or believe $X$?
  - *Strawman:* *"Programming is not about typing speed; it is about problem solving."* *(The negated premise is self-evident; cut the negation and state the technical role directly).*
  - *Valid Misconception:* *"Raft does not guarantee zero data loss during disk corruption; it guarantees consensus across surviving honest replicas."* (Corrects a dangerous false assumption).

### 2. Propositional Density
Avoid padding explanations with generic meta-commentary:
- State what the system does, what breaks when it fails, and the exact trade-offs accepted.
- Avoid throat-clearing domain lists (*"In computing, architecture, mathematics, and engineering..."*).
- Avoid grandiose renaming (*"formal axiomatic compression operators"* instead of *"precise technical terms"*).

---

## Part 3: Target Profile Matrix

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
