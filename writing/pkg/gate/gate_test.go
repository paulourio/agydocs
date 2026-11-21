package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// --- TestTextProcessing ---

func TestSplitIntoLinesAndProseStripsCode(t *testing.T) {
	sample := "# Header\n" +
		"This is a prose sentence.\n" +
		"```python\n" +
		"def foo():\n" +
		"    # not prose\n" +
		"    return True\n" +
		"```\n" +
		"This is another prose sentence.\n"

	lines, prose, _ := SplitIntoLinesAndProse(sample)
	if len(lines) != 8 {
		t.Errorf("len(lines) = %d, want 8", len(lines))
	}
	if !strings.Contains(prose, "This is a prose sentence.") {
		t.Errorf("missing first prose sentence in %q", prose)
	}
	if !strings.Contains(prose, "This is another prose sentence.") {
		t.Errorf("missing second prose sentence in %q", prose)
	}
	if strings.Contains(prose, "def foo():") {
		t.Errorf("code fence content was not stripped: %q", prose)
	}
}

func TestExtractSentences(t *testing.T) {
	prose := "Raft guarantees linearizability. The leader writes to disk. Does it survive?"
	sentences := ExtractSentences(prose)
	if len(sentences) != 3 {
		t.Fatalf("len(sentences) = %d, want 3", len(sentences))
	}
	if sentences[0] != "Raft guarantees linearizability." {
		t.Errorf("s[0] = %q", sentences[0])
	}
	if sentences[1] != "The leader writes to disk." {
		t.Errorf("s[1] = %q", sentences[1])
	}
	if sentences[2] != "Does it survive?" {
		t.Errorf("s[2] = %q", sentences[2])
	}
}

func TestComputeAnchorLag(t *testing.T) {
	textLines := []string{
		"# Title",
		"This is introductory text.",
		"It has ten words in total here.",
		"```python",
		"x = 1",
		"```",
	}
	lag := ComputeAnchorLag(textLines)
	if lag == nil {
		t.Fatalf("lag is nil, expected integer")
	}
	if *lag <= 0 || *lag >= 20 {
		t.Errorf("lag = %d, expected between 0 and 20", *lag)
	}
}

// --- TestStage1Invariants ---

func TestDetectsClaudisms(t *testing.T) {
	badTexts := []string{
		"We must sit with this realization before proceeding.",
		"The physics of software dictates that latency increases.",
		"That assumption is doing real work in our thesis.",
		"Here is the honest take on this architecture.",
		"We must analyze the exact grain of the data.",
		"Technical debt compounds over time in this module.",
	}
	for _, text := range badTexts {
		rep, err := AuditDocument(text, "essay")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected failure for: %s", text)
		}
		found := false
		for _, v := range rep.Violations {
			if strings.Contains(v.Rule, "Claudism") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Missing Claudism rule in violations for %s: %v", text, rep.Violations)
		}
	}
}

func TestContextualLoadBearing(t *testing.T) {
	validLoadBearing := "The users table is a load-bearing table in our schema. " +
		"Partitioning this table requires careful migration. " +
		"We ran load tests yesterday."
	repValid, err := AuditDocument(validLoadBearing, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	for _, v := range repValid.Violations {
		if v.Rule == "Claudism (Contextual)" {
			t.Errorf("Valid 'load-bearing table' was falsely rejected: %v", v)
		}
	}

	invalidLoadBearing := "This is a load-bearing assumption in our cognitive model. " +
		"We must reconsider our premise."
	repInvalid, err := AuditDocument(invalidLoadBearing, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	found := false
	for _, v := range repInvalid.Violations {
		if v.Rule == "Claudism (Contextual)" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected contextual load-bearing violation for abstract usage")
	}
}

func TestDetectsAITells(t *testing.T) {
	tells := []struct {
		text string
		word string
	}{
		{"Let us delve into the compiler passes.", "delve"},
		{"A rich tapestry of microservices unfolds.", "tapestry"},
		{"The codebase stands as a testament to engineering excellence.", "testament"},
		{"Low latency remains paramount in financial trading.", "paramount"},
		{"We allocate heap buffers parsimoniously.", "parsimoniously"},
		{"The system operates seamlessly across regions.", "seamlessly"},
	}

	for _, tt := range tells {
		rep, err := AuditDocument(tt.text, "rfc")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected failure for AI tell %q", tt.word)
		}
		found := false
		for _, v := range rep.Violations {
			if v.Rule == "AI Tell" || strings.Contains(v.Rule, "Inflation") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Missing AI tell violation for %s: %v", tt.word, rep.Violations)
		}
	}
}

func TestDetectsPerformativeWinksAndSycophancy(t *testing.T) {
	samples := []string{
		"See what I did there?",
		"Here's the kicker: the database crashed.",
		"Let's dive in and inspect the code.",
		"Buckle up, because things get wild.",
		"You're completely right about this race condition.",
		"That's a great question regarding Raft.",
		"I'd be delighted to help you refactor.",
		"I hope this helps! Happy coding!",
	}

	for _, sample := range samples {
		rep, err := AuditDocument(sample, "chat")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected failure for: %s", sample)
		}
		found := false
		for _, v := range rep.Violations {
			if v.Rule == "Performative Wink" || v.Rule == "Sycophancy" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("No wink or sycophancy violation in %v for %s", rep.Violations, sample)
		}
	}
}

func TestDetectsTailingClauses(t *testing.T) {
	text := "We added index caching, highlighting our focus on operational latency."
	rep, err := AuditDocument(text, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Passed {
		t.Errorf("Expected failure for tailing clause")
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Tailing") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing tailing clause violation in %v", rep.Violations)
	}
}

func TestDetectsKnuthMicrosyntaxViolations(t *testing.T) {
	// Sentence initial symbol
	textInitial := "$x$ is the primary key in the relation."
	repInitial, err := AuditDocument(textInitial, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundInitial := false
	for _, v := range repInitial.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundInitial = true
			break
		}
	}
	if !foundInitial {
		t.Errorf("Missing Initial Symbol violation in %v", repInitial.Violations)
	}

	// Adjacent formulas
	textAdjacent := "Consider $S_q$, $q < p$ as defined previously."
	repAdjacent, err := AuditDocument(textAdjacent, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundAdj := false
	for _, v := range repAdjacent.Violations {
		if strings.Contains(v.Rule, "Formula Clumping") {
			foundAdj = true
			break
		}
	}
	if !foundAdj {
		t.Errorf("Missing Formula Clumping violation in %v", repAdjacent.Violations)
	}

	// Logic symbols in prose
	textLogic := "The algorithm terminates ∀ n > 0."
	repLogic, err := AuditDocument(textLogic, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundLogic := false
	for _, v := range repLogic.Violations {
		if strings.Contains(v.Rule, "Logic Symbol") {
			foundLogic = true
			break
		}
	}
	if !foundLogic {
		t.Errorf("Missing Logic Symbol violation in %v", repLogic.Violations)
	}
}

func TestInlineCodeSpansIgnoredByStage1(t *testing.T) {
	codeProse := "The function `delve()` is defined in the parser module. " +
		"We inspect the generated syntax tree. " +
		"This tree preserves node hierarchy."
	rep, err := AuditDocument(codeProse, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Expected code span `delve()` to be ignored, got violations: %v", rep.Violations)
	}
}

// --- TestStage2ToleranceBands ---

func TestBurstinessEvaluation(t *testing.T) {
	// Metronomic uniformity: all sentences exactly 10 words
	uniformProse := "The primary server receives every single incoming request from clients. " +
		"The secondary server replicates every single state change across network. " +
		"The tertiary server monitors every single heartbeat signal for failures. " +
		"The quaternary server records every single telemetry metric to disk. " +
		"The quinary server verifies every single cryptographic signature across nodes. " +
		"The senary server distributes every single configuration parameter across hosts. " +
		"The septenary server coordinates every single transaction boundary across shards. " +
		"The octonary server aggregates every single performance counter into memory."
	repUniform, err := AuditDocument(uniformProse, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if repUniform.Metrics.BurstinessCV >= 0.20 {
		t.Errorf("Expected burstiness CV < 0.20, got %.3f", repUniform.Metrics.BurstinessCV)
	}
	foundBurst := false
	for _, v := range repUniform.Violations {
		if strings.Contains(v.Rule, "Burstiness") {
			foundBurst = true
			break
		}
	}
	if !foundBurst {
		t.Errorf("Expected Low Burstiness violation in %v", repUniform.Violations)
	}

	// Human dynamic burstiness: mixture of short (4w) and long (25w)
	burstyProse := "Raft preserves state machine safety. " +
		"When the leader receives a client mutation, it appends the entry to the write-ahead log " +
		"and dispatches append RPCs to all surviving followers across the cluster. " +
		"Progress halts during network partitions. " +
		"Safety remains intact."
	repBursty, err := AuditDocument(burstyProse, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if repBursty.Metrics.BurstinessCV <= 0.35 {
		t.Errorf("Expected burstiness CV > 0.35, got %.3f", repBursty.Metrics.BurstinessCV)
	}
}

func TestZombieNominalFiltering(t *testing.T) {
	// Technical domain nouns should NOT be counted as zombie nominals
	domainProse := "The configuration file specifies initialization parameters for database replication. " +
		"The transaction manager executes the algorithm for encryption and partition management."
	repDomain, err := AuditDocument(domainProse, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if repDomain.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals, got %d", repDomain.Metrics.ZombieNominalsCount)
	}
	if repDomain.Metrics.ZombieNominalsPct != 0.0 {
		t.Errorf("Expected 0.0%% zombie nominals, got %.2f%%", repDomain.Metrics.ZombieNominalsPct)
	}

	// Corporate zombie nouns should be flagged
	bureaucraticProse := "The orchestration of operational resilience across cloud topologies " +
		"facilitates the mitigation of architectural vulnerabilities through " +
		"contextualization of governance mechanisms and institutional alignment."
	repBureaucracy, err := AuditDocument(bureaucraticProse, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if repBureaucracy.Metrics.ZombieNominalsPct <= 2.0 {
		t.Errorf("Expected zombie nominals pct > 2.0%%, got %.2f%%", repBureaucracy.Metrics.ZombieNominalsPct)
	}
}

func TestDemonstrativeAnchoringIndex(t *testing.T) {
	// Unanchored "This"
	unanchoredProse := "This is because the cache expired prematurely. " +
		"This means the query planner selected a sequential scan. " +
		"We fixed the index definition."
	repUnanchored, err := AuditDocument(unanchoredProse, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if repUnanchored.Metrics.SentenceInitialThisAnchored != 0 {
		t.Errorf("Expected 0 anchored, got %d", repUnanchored.Metrics.SentenceInitialThisAnchored)
	}
	foundDai := false
	for _, v := range repUnanchored.Violations {
		if strings.Contains(v.Rule, "Demonstrative") {
			foundDai = true
			break
		}
	}
	if !foundDai {
		t.Errorf("Expected Demonstrative violation in %v", repUnanchored.Violations)
	}

	// Anchored "This"
	anchoredProse := "This expiration occurs because the TTL was misconfigured. " +
		"This sequential scan degraded throughput under peak load. " +
		"We fixed the index definition."
	repAnchored, err := AuditDocument(anchoredProse, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if repAnchored.Metrics.SentenceInitialThisAnchored != 2 {
		t.Errorf("Expected 2 anchored, got %d", repAnchored.Metrics.SentenceInitialThisAnchored)
	}
	for _, v := range repAnchored.Violations {
		if strings.Contains(v.Rule, "Demonstrative") {
			t.Errorf("Unexpected Demonstrative violation in %v", v)
		}
	}
}

func TestEmDashSaturation(t *testing.T) {
	emDashHeavy := "Distributed consensus requires coordination—and that changes everything in our design. " +
		"The write-ahead log—which persists entries to non-volatile storage—must flush synchronously. " +
		"The secondary replicas—which receive messages over the network—acknowledge each commit. " +
		"This architecture—tested extensively under simulated partitions—survives leader failure."
	rep, err := AuditDocument(emDashHeavy, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.EmDashesPer100w <= 0.20 {
		t.Errorf("Expected em-dashes per 100w > 0.20, got %.2f", rep.Metrics.EmDashesPer100w)
	}
	foundEm := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Em-Dash") {
			foundEm = true
			break
		}
	}
	if !foundEm {
		t.Errorf("Expected Em-Dash violation in %v", rep.Violations)
	}
}

// --- TestGoldenTransformations ---

func TestDistributedConsensusMasterPasses(t *testing.T) {
	masterText := "State machine replication requires an immutable sequence of state transitions across all operational nodes. " +
		"In an asynchronous network with crash-recovery failures, consensus requires a majority quorum. " +
		"Raft does not guarantee zero latency; it guarantees linearizability across surviving honest replicas. " +
		"The leader serializes client mutations to an append-only log, persisting entries to non-volatile disk before dispatching RPC acknowledgments. " +
		"If the network partitions, progress halts on the minority partition. " +
		"This invariant preserves safety. " +
		"Liveness resumes once a quorum reconnects."
	rep, err := AuditDocument(masterText, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Golden master failed with violations: %v", rep.Violations)
	}
	if rep.Metrics.HumanVoiceIndex < 80.0 {
		t.Errorf("HVI = %.1f, want >= 80.0", rep.Metrics.HumanVoiceIndex)
	}
	if rep.Metrics.TechnicalPrecisionIndex < 80.0 {
		t.Errorf("TPI = %.1f, want >= 80.0", rep.Metrics.TechnicalPrecisionIndex)
	}
}

func TestKernelMemoryMasterPasses(t *testing.T) {
	masterText := "The Linux memory management subsystem handles virtual memory allocation through multi-level page tables and buddy allocator algorithms. " +
		"When physical RAM is exhausted, the kernel invokes the out-of-memory killer to terminate rogue processes. " +
		"Slab allocators cache frequently requested kernel objects, pre-allocating struct instances to eliminate heap fragmentation and reduce lock contention on multiprocessor systems. " +
		"TLB shootdowns incur significant cross-core interrupt overhead. " +
		"Minimizing page table remapping directly preserves CPU cache locality. " +
		"This design bounds lock acquisition latency."
	rep, err := AuditDocument(masterText, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Kernel master failed with violations: %v", rep.Violations)
	}
}

func TestClaudeEseSlopFailsDecisively(t *testing.T) {
	slopText := "The intentional orchestration of distributed consensus across cloud topologies serves as a crucial foundation for resilience. " +
		"It is not about raw speed; it is about fostering architectural alignment across failure boundaries. " +
		"The deliberate contextualization of quorum protocols facilitates the mitigation of state divergence, highlighting the ongoing need for systemic visibility. " +
		"This load-bearing paradigm compounds over time—ensuring that the physics of the cluster remains robust. " +
		"Let's sit with this as we unpack the nuanced landscape of replication."
	rep, err := AuditDocument(slopText, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Passed {
		t.Errorf("Expected slop text to fail")
	}
	if len(rep.Violations) < 4 {
		t.Errorf("Expected >= 4 violations, got %d", len(rep.Violations))
	}
	if rep.Metrics.HumanVoiceIndex >= 50.0 {
		t.Errorf("Expected HVI < 50.0, got %.1f", rep.Metrics.HumanVoiceIndex)
	}
}

// --- TestEdgeCasesAndRegression ---

func TestDisplayMathEnvironmentsIgnoredAsProse(t *testing.T) {
	sample := "# Complexity Analysis\n" +
		"We establish the lower bound for adversary games.\n" +
		"$$\n" +
		"\\forall x \\in S, \\quad f(x) \\ge 0\n" +
		"$$\n" +
		"\\begin{equation}\n" +
		"E = mc^2 \\implies \\Delta m > 0\n" +
		"\\end{equation}\n" +
		"This bound holds under all unitary transformations.\n"

	rep, err := AuditDocument(sample, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	stage1Count := 0
	for _, v := range rep.Violations {
		if v.Stage == 1 {
			stage1Count++
		}
	}
	if stage1Count != 0 {
		t.Errorf("Unexpected Stage 1 violations in display math: %v", rep.Violations)
	}
}

func TestDetectsAsciiLatexLogicSymbolsInProse(t *testing.T) {
	badProse := "The theorem implies that \\forall x \\in S, the result holds."
	rep, err := AuditDocument(badProse, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	found := false
	for _, v := range rep.Violations {
		if v.Rule == "Knuth Micro-Syntax (Logic Symbol in Prose)" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing Knuth logic symbol violation in %v", rep.Violations)
	}
}

func TestDetectsKnuthInitialFormulasWithExponentsAndSubscripts(t *testing.T) {
	badPower := "$x^n - a$ has n distinct zeroes in the complex plane."
	repPower, err := AuditDocument(badPower, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundPower := false
	for _, v := range repPower.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundPower = true
			break
		}
	}
	if !foundPower {
		t.Errorf("Missing Initial Symbol in %v", repPower.Violations)
	}

	badAsymptotic := "$O(N \\log N)$ is the upper bound on comparison sorts."
	repAsymp, err := AuditDocument(badAsymptotic, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundAsymp := false
	for _, v := range repAsymp.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundAsymp = true
			break
		}
	}
	if !foundAsymp {
		t.Errorf("Missing Initial Symbol in %v", repAsymp.Violations)
	}
}

func TestDetectsKnuthInitialCodeTokensWithCamelCaseAndScopes(t *testing.T) {
	badCamel := "`CachePool` handles all active database connections."
	repCamel, err := AuditDocument(badCamel, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundCamel := false
	for _, v := range repCamel.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundCamel = true
			break
		}
	}
	if !foundCamel {
		t.Errorf("Missing Initial Symbol in %v", repCamel.Violations)
	}

	badScope := "`ThreadPool::init()` starts background worker threads."
	repScope, err := AuditDocument(badScope, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundScope := false
	for _, v := range repScope.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundScope = true
			break
		}
	}
	if !foundScope {
		t.Errorf("Missing Initial Symbol in %v", repScope.Violations)
	}
}

func TestDetectsKnuthInitialSymbolMidParagraph(t *testing.T) {
	badMid := "We establish the bound. $x$ denotes the parameter vector."
	repMid, err := AuditDocument(badMid, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundMid := false
	for _, v := range repMid.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundMid = true
			break
		}
	}
	if !foundMid {
		t.Errorf("Missing Initial Symbol mid-paragraph in %v", repMid.Violations)
	}
}

func TestDetectsSpaceSeparatedAdjacentFormulas(t *testing.T) {
	badAdj := "We multiply $f(x)$ $g(x)$ together to obtain the product."
	repAdj, err := AuditDocument(badAdj, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	foundAdj := false
	for _, v := range repAdj.Violations {
		if strings.Contains(v.Rule, "Formula Clumping") {
			foundAdj = true
			break
		}
	}
	if !foundAdj {
		t.Errorf("Missing Formula Clumping in %v", repAdj.Violations)
	}
}

func TestDetectsPluralZombieNominals(t *testing.T) {
	badNominals := "The orchestrations and operationalizations of these contextualizations " +
		"facilitate institutional alignments across departments."
	rep, err := AuditDocument(badNominals, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount <= 1 {
		t.Errorf("Expected zombie nominals count > 1, got %d", rep.Metrics.ZombieNominalsCount)
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Zombie Nominals") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected Zombie Nominals violation in %v", rep.Violations)
	}
}

func TestRecognizesPluralDomainNounsAsValid(t *testing.T) {
	validDomain := "The configurations specify transactions and allocations across partitions. " +
		"These specifications ensure deterministic mutations."
	rep, err := AuditDocument(validDomain, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals, got %d", rep.Metrics.ZombieNominalsCount)
	}
}

func TestRecognizesMathematicalAndSystemsPrimitives(t *testing.T) {
	mathText := "We establish the inequality for compact sets. " +
		"This continuity preserves convexity and ensures reliability."
	rep, err := AuditDocument(mathText, "paper")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals, got %d", rep.Metrics.ZombieNominalsCount)
	}
}

func TestDemonstrativeAnchoringUnanchoredVerbs(t *testing.T) {
	unanchored := "This does not guarantee linearizability. " +
		"This ensures the system deadlocks under partition. " +
		"This provides zero benefit to the caller."
	rep, err := AuditDocument(unanchored, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.SentenceInitialThisAnchored != 0 {
		t.Errorf("Expected 0 anchored, got %d", rep.Metrics.SentenceInitialThisAnchored)
	}
	if rep.Metrics.DemonstrativeAnchoringIndex != 0.0 {
		t.Errorf("Expected DAI 0.0, got %.2f", rep.Metrics.DemonstrativeAnchoringIndex)
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Demonstrative") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing Demonstrative violation in %v", rep.Violations)
	}
}

func TestContrastiveReframesWithContractionsAndConnectors(t *testing.T) {
	reframeText := "Writing code is not about typing fast; it's about solving problems."
	rep, err := AuditDocument(reframeText, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ContrastiveReframesCount < 1 {
		t.Errorf("Expected >= 1 contrastive reframes, got %d", rep.Metrics.ContrastiveReframesCount)
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Contrastive Strawman") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing Contrastive Strawman violation in %v", rep.Violations)
	}
}

func TestContrastiveReframeSemicolonAndOrnamentation(t *testing.T) {
	sample := "These terms are not decorative ornamentation; they are compression tools."
	rep, err := AuditDocument(sample, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ContrastiveReframesCount < 1 {
		t.Errorf("Expected >= 1 contrastive reframes, got %d", rep.Metrics.ContrastiveReframesCount)
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Contrastive Strawman") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing Contrastive Strawman in %v", rep.Violations)
	}
}

func TestDomainLaundryListDetected(t *testing.T) {
	sample := "In computing, systems architecture, mathematics, and engineering, counters prevent replay."
	rep, err := AuditDocument(sample, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Passed {
		t.Errorf("Expected failure for domain laundry list")
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Domain Laundry List") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing Domain Laundry List violation in %v", rep.Violations)
	}
}

func TestPseudoIntellectualTellDetected(t *testing.T) {
	sample := "These primitives act as formal axiomatic compression operators in our system."
	rep, err := AuditDocument(sample, "essay")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Passed {
		t.Errorf("Expected failure for pseudo-intellectual tell")
	}
	found := false
	for _, v := range rep.Violations {
		if strings.Contains(v.Message, "Pseudo-Intellectual") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Missing Pseudo-Intellectual in %v", rep.Violations)
	}
}

func TestComputeAnchorLagWithoutHeader(t *testing.T) {
	lines := []string{
		"This introductory text explains the client setup in detail.",
		"It has twelve words in total before the code block.",
		"```python",
		"x = 1",
		"```",
	}
	lag := ComputeAnchorLag(lines)
	if lag == nil {
		t.Fatalf("Expected non-nil lag")
	}
	if *lag <= 0 {
		t.Errorf("Expected lag > 0, got %d", *lag)
	}
}

func TestAITellInflections(t *testing.T) {
	inflections := []struct {
		text string
		word string
	}{
		{"We are delving into the kernel sources.", "delve"},
		{"The system provides seamless integration.", "seamless"},
		{"This architecture is a testament to disciplined design.", "testament"},
	}
	for _, item := range inflections {
		rep, err := AuditDocument(item.text, "rfc")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected failure for inflected tell: %s", item.word)
		}
	}
}

func TestStandaloneSycophancy(t *testing.T) {
	sycophancies := []string{
		"Great question! We need to inspect the mutex.",
		"Good catch! The socket timeout was omitted.",
		"Certainly, here is the corrected implementation.",
	}
	for _, text := range sycophancies {
		rep, err := AuditDocument(text, "chat")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected failure for sycophancy: %s", text)
		}
		found := false
		for _, v := range rep.Violations {
			if v.Rule == "Sycophancy" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected Sycophancy rule violation for %s", text)
		}
	}
}

func TestSycophancyLegitimateInquiryNotFlagged(t *testing.T) {
	legitimate := []string{
		"That's a good question, but we won't worry about it right now.",
		"This raises a good question regarding cache invalidation boundaries.",
		"Whether the cluster scales linearly is a good question for benchmark profiling.",
	}
	for _, text := range legitimate {
		rep, err := AuditDocument(text, "paper")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		for _, v := range rep.Violations {
			if v.Rule == "Sycophancy" {
				t.Errorf("Unexpected Sycophancy violation for legitimate inquiry '%s': %v", text, v.Message)
			}
		}
	}
}

func TestMachineLearningDomainNounsPass(t *testing.T) {
	mlNouns := []string{
		"attention", "attentions",
		"transduction", "transductions",
		"dimensionality",
		"regularization", "regularizations",
		"parallelization", "parallelizations",
		"summarization", "summarizations",
		"perplexity", "perplexities",
		"entailment", "entailments",
		"multiplication", "multiplications",
		"factorization", "factorizations",
	}
	for _, w := range mlNouns {
		if IsZombieNominal(w) {
			t.Errorf("Machine learning technical term '%s' should not be flagged as zombie nominal", w)
		}
	}
}

func TestCommonmarkNestedCodeFencesExcludedFromProse(t *testing.T) {
	nested := "# Guide\n" +
		"This is prose introducing a nested code example.\n" +
		"````markdown\n" +
		"### Example\n" +
		"```python\n" +
		"def run_cache():\n" +
		"    return True\n" +
		"```\n" +
		"````\n" +
		"This is following prose after the nested code block.\n"

	_, prose, _ := SplitIntoLinesAndProse(nested)
	if strings.Contains(prose, "def run_cache():") {
		t.Errorf("Nested code fence was not stripped: %s", prose)
	}
	if !strings.Contains(prose, "This is prose introducing a nested code example.") {
		t.Errorf("Missing preceding prose: %s", prose)
	}
	if !strings.Contains(prose, "This is following prose after the nested code block.") {
		t.Errorf("Missing following prose: %s", prose)
	}
}

func TestEducationalNegativeQuotesExcludedFromProse(t *testing.T) {
	doc := "# Anti-Patterns\n" +
		"### Banned Examples (Slop)\n" +
		"> *\"We must sit with this realization as we unpack the nuanced landscape.\"*\n" +
		"- *Bad:* \"Delve into the rich tapestry of services.\"\n" +
		"- **Prohibited Openings:**\n" +
		"  - *\"Certainly! I'd be glad to help!\"*\n" +
		"### Authentic Human Master (PASSED)\n" +
		"State machine replication preserves linearizability across surviving honest replicas.\n" +
		"The leader serializes client mutations to an append-only log.\n" +
		"This invariant bounds lock contention."

	rep, err := AuditDocument(doc, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Expected clean pass, got violations: %v", rep.Violations)
	}
}

func TestHyphenatedCompoundDomainNounsNotFlagged(t *testing.T) {
	sample := "We maintain high-density telemetry across all nodes. " +
		"This single-sentence assertion establishes system safety."
	rep, err := AuditDocument(sample, "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals, got %d", rep.Metrics.ZombieNominalsCount)
	}
}

func TestUnanchoredActionVerbsDetectedInDemonstratives(t *testing.T) {
	unanchoredSamples := []string{
		"This triggers the thread starvation under heavy load.",
		"This initiates a cascade failure across the cluster.",
		"This forces the connection to terminate abruptly.",
	}
	for _, s := range unanchoredSamples {
		rep, err := AuditDocument(s+" This invariant preserves safety.", "essay")
		if err != nil {
			t.Fatalf("AuditDocument err: %v", err)
		}
		if rep.Metrics.SentenceInitialThisAnchored != 1 {
			t.Errorf("Failed to detect unanchored verb follower in %q, got anchored = %d", s, rep.Metrics.SentenceInitialThisAnchored)
		}
	}
}

func TestPositiveBlockquotesRetainedInProse(t *testing.T) {
	doc := "# RFC Walkthrough\n" +
		"### Variant A: AI Slop (REJECTED)\n" +
		"> *\"We must sit with this realization as we unpack the nuanced landscape.\"*\n" +
		"### Variant B: Authentic Human Master (PASSED)\n" +
		"> *\"The leader serializes client mutations to an append-only log. " +
		"This invariant preserves safety across partitions.\"*\n"

	_, prose, _ := SplitIntoLinesAndProse(doc)
	if !strings.Contains(prose, "The leader serializes client mutations") {
		t.Errorf("Expected master blockquote in prose: %s", prose)
	}
	if strings.Contains(prose, "We must sit with this realization") {
		t.Errorf("Expected rejected quote to be excluded: %s", prose)
	}
}

func TestNestedBlockquotesPositiveAndNegative(t *testing.T) {
	nestedDoc := "# RFC Comparison\n" +
		"### Analysis Section\n" +
		">> *Bad:* \"We must delve into this rich tapestry of cloud services.\"\n" +
		">> *Good:* \"The leader serializes client mutations to an append-only log.\"\n"

	_, prose, _ := SplitIntoLinesAndProse(nestedDoc)
	if strings.Contains(prose, "delve") {
		t.Errorf("delve should not be in prose: %s", prose)
	}
	if strings.Contains(prose, "tapestry") {
		t.Errorf("tapestry should not be in prose: %s", prose)
	}
	if !strings.Contains(prose, "The leader serializes client mutations") {
		t.Errorf("Good quote should be retained: %s", prose)
	}
	if strings.Contains(prose, ">>") {
		t.Errorf("Blockquote angle brackets should be stripped: %s", prose)
	}
}

func TestMotionRecognizedAsValidDomainNoun(t *testing.T) {
	text := "Loop-invariant code motion hoists invariant expressions outside loop headers."
	rep, err := AuditDocument(text+" This optimization improves throughput.", "rfc")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals, got %d", rep.Metrics.ZombieNominalsCount)
	}
}

func TestAllRepositoryDocumentsPassAssignedProfiles(t *testing.T) {
	docConfigs := []struct {
		relPath string
		profile string
	}{
		{"README.md", "rfc"},
		{"README.md", "essay"},
		{"references/scientific_papers.md", "paper"},
		{"references/technical_systems.md", "rfc"},
		{"references/guides_tutorials.md", "tutorial"},
		{"references/conversational_pairing.md", "chat"},
		{"references/briefing_format.md", "briefing"},
		{"SKILL.md", "essay"},
		{"references/global_guidance.md", "essay"},
		{"resources/anti_patterns_catalog.md", "essay"},
		{"resources/metric_cheat_sheet.md", "rfc"},
		{"examples/before_after_transformations.md", "essay"},
		{"benchmarks/rfc_kernel_bypass.md", "rfc"},
		{"benchmarks/paper_async_fixed_point.md", "paper"},
		{"benchmarks/tutorial_lockfree_spsc.md", "tutorial"},
		{"benchmarks/essay_leaky_abstractions.md", "essay"},
		{"benchmarks/chat_socket_starvation.md", "chat"},
		{"benchmarks/briefing_incident_summary.md", "briefing"},
	}

	for _, cfg := range docConfigs {
		path := filepath.Join("../..", cfg.relPath)
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", path, err)
		}
		rep, err := AuditDocumentWithLevel(string(content), cfg.profile, LevelStrict)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel failed for %s: %v", cfg.relPath, err)
		}
		if !rep.Passed || rep.WarningCount != 0 {
			t.Errorf("Document failed strict quality gate: %s under profile %s. Violations: %v", cfg.relPath, cfg.profile, rep.Violations)
		}
	}

	// Verify scientific_papers.md also passes under default essay profile
	pathPaper := filepath.Join("../..", "references/scientific_papers.md")
	contentPaper, err := os.ReadFile(pathPaper)
	if err != nil {
		t.Fatalf("Failed to read %s: %v", pathPaper, err)
	}
	repEssay, err := AuditDocument(string(contentPaper), "essay")
	if err != nil {
		t.Fatalf("AuditDocument failed: %v", err)
	}
	if !repEssay.Passed {
		t.Errorf("scientific_papers.md failed under default essay profile: %v", repEssay.Violations)
	}
}

func TestBriefingProfileValidation(t *testing.T) {
	sample := "We migrated cache servers to NVMe drives across three regions to eliminate cross-rack round trips. " +
		"This change dropped read latency to 12 microseconds. " +
		"CPU load decreased by 18 percent during peak traffic. " +
		"Failover tests verified zero data loss."

	rep, err := AuditDocument(sample, "briefing")
	if err != nil {
		t.Fatalf("AuditDocument err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Briefing failed with violations: %v", rep.Violations)
	}
}

func TestShortDocPassesWithoutFalsePositives(t *testing.T) {
	sample := "The cache is warm."
	rep, err := AuditDocumentWithLevel(sample, "chat", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Short document failed quality gate: %v", rep.Violations)
	}
	if rep.ErrorCount != 0 {
		t.Errorf("Expected 0 errors, got %d", rep.ErrorCount)
	}
}

func TestGateOffOnCommentBlocksSkipped(t *testing.T) {
	doc := "The leader writes to disk.\n\n" +
		"<!-- gate:off -->\n" +
		"We must delve into this rich tapestry and utilize holistic paradigms.\n" +
		"<!-- gate:on -->\n\n" +
		"This write guarantees persistence."

	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Document with gate:off failed: %v", rep.Violations)
	}
	for _, v := range rep.Violations {
		if strings.Contains(v.Message, "delve") || strings.Contains(v.Message, "tapestry") {
			t.Errorf("Violation detected inside gate:off block: %v", v)
		}
	}
}

func TestIndentedCodeBlocksSkipped(t *testing.T) {
	doc := "The leader writes to disk.\n\n" +
		"    // delve into this tapestry\n" +
		"    func handleRequest() {}\n\n" +
		"This write guarantees persistence."

	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Document with indented code failed: %v", rep.Violations)
	}
}

func TestQuotedMentionsAndInlineCodeIgnoredInStage1(t *testing.T) {
	doc := "Do not use the word \"delve\" or `tapestry` when describing system architecture. " +
		"This rule prevents stylistic drift across engineering documentation. " +
		"The compiler flags unanchored terms immediately. " +
		"Engineers must adhere to these lexical standards."

	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	for _, v := range rep.Violations {
		if v.Severity == SeverityError && (strings.Contains(v.Message, "delve") || strings.Contains(v.Message, "tapestry")) {
			t.Errorf("Quoted mention or inline code flagged as error: %v", v)
		}
	}
}

func TestStrictnessLevelsTiering(t *testing.T) {
	// A document with borderline CV or demonstrative that would be a warning in standard but error in strict
	doc := "The leader writes to disk. " +
		"This write ensures persistence across node failures. " +
		"Network packets route through secondary proxies. " +
		"Disk writes sync synchronously before returning acknowledgement."

	repStd, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel standard err: %v", err)
	}
	if !repStd.Passed {
		t.Errorf("Standard level should pass clean text: %v", repStd.Violations)
	}

	repDraft, err := AuditDocumentWithLevel(doc, "rfc", LevelDraft)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel draft err: %v", err)
	}
	if !repDraft.Passed {
		t.Errorf("Draft level should pass clean text: %v", repDraft.Violations)
	}
}

func TestDetectsZeroProseContent(t *testing.T) {
	doc := "```python\nx = 1\ny = 2\n```\n\n$$\na^2 + b^2 = c^2\n$$"

	repStd, err := AuditDocumentWithLevel(doc, "paper", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	found := false
	for _, v := range repStd.Violations {
		if v.Rule == "Zero Prose Content" {
			found = true
			if v.Severity != SeverityWarn {
				t.Errorf("Expected SeverityWarn in standard level, got %v", v.Severity)
			}
		}
	}
	if !found {
		t.Errorf("Expected Zero Prose Content violation, got %v", repStd.Violations)
	}
	if !repStd.Passed {
		t.Errorf("Standard mode should still pass with warning on zero prose, got errors: %d", repStd.ErrorCount)
	}

	repStrict, err := AuditDocumentWithLevel(doc, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	foundStrict := false
	for _, v := range repStrict.Violations {
		if v.Rule == "Zero Prose Content" && v.Severity == SeverityWarn {
			foundStrict = true
		}
	}
	if !foundStrict {
		t.Errorf("Expected Zero Prose Content with SeverityWarn in strict mode, got: %v", repStrict.Violations)
	}
}

func TestDetectsRawJSONStructuredData(t *testing.T) {
	doc := `{"service": "raft", "replicas": 3, "heartbeat_ms": 150}`

	repStd, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	found := false
	for _, v := range repStd.Violations {
		if v.Rule == "Raw Non-Prose Content" {
			found = true
			if !strings.Contains(v.Message, "JSON") {
				t.Errorf("Expected JSON in message, got %q", v.Message)
			}
			if v.Severity != SeverityWarn {
				t.Errorf("Expected SeverityWarn in standard mode, got %v", v.Severity)
			}
		}
	}
	if !found {
		t.Errorf("Expected Raw Non-Prose Content for JSON, got: %v", repStd.Violations)
	}

	repStrict, err := AuditDocumentWithLevel(doc, "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel strict err: %v", err)
	}
	foundStrict := false
	for _, v := range repStrict.Violations {
		if v.Rule == "Raw Non-Prose Content" && v.Severity == SeverityWarn {
			foundStrict = true
		}
	}
	if !foundStrict {
		t.Errorf("Expected Raw Non-Prose Content with SeverityWarn in strict mode, got: %v", repStrict.Violations)
	}
}

func TestDetectsRawXMLStructuredData(t *testing.T) {
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<configuration>
    <property>
        <name>consensus.timeout</name>
        <value>500ms</value>
    </property>
</configuration>`

	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	found := false
	for _, v := range rep.Violations {
		if v.Rule == "Raw Non-Prose Content" {
			found = true
			if !strings.Contains(v.Message, "XML") {
				t.Errorf("Expected XML in message, got %q", v.Message)
			}
		}
	}
	if !found {
		t.Errorf("Expected Raw Non-Prose Content for XML, got: %v", rep.Violations)
	}
}

func TestDetectsNonMarkdownFileExtension(t *testing.T) {
	tmpDir := t.TempDir()
	jsonFile := filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(jsonFile, []byte(`{"enabled": true}`), 0644); err != nil {
		t.Fatalf("Failed to write temp json file: %v", err)
	}

	repStd, err := AuditFileWithLevel(jsonFile, "rfc", LevelStandard, nil)
	if err != nil {
		t.Fatalf("AuditFileWithLevel err: %v", err)
	}
	foundExt := false
	for _, v := range repStd.Violations {
		if v.Rule == "Non-Markdown File Extension" {
			foundExt = true
			if v.Severity != SeverityWarn {
				t.Errorf("Expected SeverityWarn, got %v", v.Severity)
			}
		}
	}
	if !foundExt {
		t.Errorf("Expected Non-Markdown File Extension violation, got: %v", repStd.Violations)
	}

	repStrict, err := AuditFileWithLevel(jsonFile, "rfc", LevelStrict, nil)
	if err != nil {
		t.Fatalf("AuditFileWithLevel strict err: %v", err)
	}
	foundStrict := false
	for _, v := range repStrict.Violations {
		if v.Rule == "Non-Markdown File Extension" && v.Severity == SeverityWarn {
			foundStrict = true
		}
	}
	if !foundStrict {
		t.Errorf("Expected Non-Markdown File Extension with SeverityWarn in strict mode, got: %v", repStrict.Violations)
	}
}

func TestCanonicalMultiProfileBenchmarksPassQualityGate(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping 1.75M-word canonical benchmark suite in -short mode")
	}
	benchDir := "../../../analysis/writing/benchmark"
	if _, err := os.Stat(benchDir); os.IsNotExist(err) {
		t.Skip("Benchmark directory not present, skipping canonical multi-profile test")
	}

	targets := []struct {
		relPath string
		profile string
		level   Level
	}{
		{"briefing/feynman_challenger_appendix_f.md", "briefing", LevelStrict},
		{"chat/linus_git_design.md", "chat", LevelStrict},
		{"chat/linus_locking.md", "chat", LevelStrict},
		{"essay/lamport_byzantine_generals.md", "essay", LevelStrict},
		{"essay/lamport_paxos_simple.md", "essay", LevelStrict},
		{"essay/lamport_time_clocks.md", "essay", LevelStrict},
		{"rfc/raft_consensus.md", "rfc", LevelStrict},
		{"rfc/rfc8446_tls13.md", "rfc", LevelStrict},
		{"rfc/rfc9293_tcp.md", "rfc", LevelStrict},
		{"tutorial/effective_go.md", "tutorial", LevelStrict},
		{"dirac1958.md", "paper", LevelStrict},
		{"hardy1940.md", "paper", LevelStrict},
		{"polya_vol2.md", "paper", LevelStrict},
		{"quirk1972.md", "paper", LevelStrict},
		{"shannon1948.md", "paper", LevelStrict},
		{"vaswani2017.md", "paper", LevelStrict},
		{"Concrete Mathematics.md", "paper", LevelStrict},
		{"Art of Computer Programming, Vo - Donald E. Knuth.md", "paper", LevelStrict},
		{"The_Art_of_Computer_Programming - Vol 1_text.md", "paper", LevelStrict},
	}

	for _, tc := range targets {
		tc := tc
		t.Run(tc.relPath, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(benchDir, tc.relPath)
			rep, err := AuditFileWithLevel(path, tc.profile, tc.level, nil)
			if err != nil {
				t.Fatalf("AuditFileWithLevel failed for %s: %v", tc.relPath, err)
			}
			if !rep.Passed {
				for _, v := range rep.Violations {
					if v.Severity == SeverityError {
						t.Errorf("Violation in %s (%s): %s - %s", tc.relPath, tc.level, v.Rule, v.Message)
					}
				}
			}
		})
	}
	// 20th canonical benchmark: feynman_vol2.md (spoken-lecture transcript outlier: 0 Stage 1 errors so LevelStandard passes, fails LevelStrict on spoken burstiness/em-dashes)
	t.Run("feynman_vol2.md", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(benchDir, "feynman_vol2.md")
		repStrict, err := AuditFileWithLevel(path, "tutorial", LevelStrict, nil)
		if err != nil {
			t.Fatalf("AuditFileWithLevel strict failed for feynman_vol2.md: %v", err)
		}
		for _, v := range repStrict.Violations {
			if v.Stage == 1 {
				t.Errorf("Expected 0 Stage 1 violations in feynman_vol2.md (so LevelStandard passes), got: %v", v)
			}
		}
		if repStrict.Passed || repStrict.ErrorCount != 8 {
			t.Errorf("Expected feynman_vol2.md spoken transcript outlier to fail LevelStrict with 8 errors, got passed=%v errors=%d", repStrict.Passed, repStrict.ErrorCount)
		}
		ch15Path := filepath.Join(benchDir, "feynman_vol2/chapters/chapter_15_the_vector_potential.md")
		if _, statErr := os.Stat(ch15Path); statErr == nil {
			repCh15, err := AuditFileWithLevel(ch15Path, "tutorial", LevelStandard, nil)
			if err != nil {
				t.Fatalf("AuditFileWithLevel failed for chapter_15: %v", err)
			}
			if !repCh15.Passed {
				t.Errorf("Expected chapter_15_the_vector_potential.md to pass LevelStandard cleanly, got: %v", repCh15.Violations)
			}
		}
	})
}

func TestGenAINegativeCorpusBenchmark(t *testing.T) {
	corpusDir := "../../../analysis/writing/corpus_genai"
	if _, err := os.Stat(corpusDir); os.IsNotExist(err) {
		t.Skip("Gen-AI corpus directory not present, skipping negative control test")
	}

	type expectedCase struct {
		profile      string
		stdPassed    bool
		stdErrors    int
		strictPassed bool
		strictErrors int
		s1Rules      []string
		s2Rules      []string
		s3Rules      []string
	}

	expected := map[string]expectedCase{
		"academic_publishing/01_surfaces_interfaces_lithium_battery.md": {
			profile: "paper", stdPassed: false, stdErrors: 1, strictPassed: false, strictErrors: 3,
			s1Rules: []string{"Sycophancy"},
			s2Rules: []string{"Excessive Zombie Nominals"},
			s3Rules: []string{"Low Human Voice Index"},
		},
		"academic_publishing/02_frontiers_cellular_spermatogonial_rat.md": {
			profile: "paper", stdPassed: false, stdErrors: 2, strictPassed: false, strictErrors: 6,
			s1Rules: []string{"AI Tell", "Tailing Participial Clause"},
			s2Rules: []string{"Excessive Zombie Nominals", "Em-Dash Saturation"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"academic_publishing/03_cureus_inguinal_hernia_preamble.md": {
			profile: "paper", stdPassed: false, stdErrors: 1, strictPassed: false, strictErrors: 5,
			s1Rules: []string{"Sycophancy"},
			s2Rules: []string{"Low Burstiness (Metronomic Uniformity)", "Excessive Zombie Nominals"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"academic_publishing/04_tortured_phrases_counterfeit_consciousness.md": {
			profile: "paper", stdPassed: false, stdErrors: 1, strictPassed: false, strictErrors: 4,
			s1Rules: []string{"Tailing Participial Clause"},
			s2Rules: []string{"Excessive Zombie Nominals", "Em-Dash Saturation"},
			s3Rules: []string{"Low Human Voice Index"},
		},
		"academic_publishing/05_knowledge_cutoff_september_2021.md": {
			profile: "paper", stdPassed: false, stdErrors: 2, strictPassed: false, strictErrors: 6,
			s1Rules: []string{"AI Tell", "AI Tell"},
			s2Rules: []string{"Low Burstiness (Metronomic Uniformity)", "Excessive Zombie Nominals"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"corporate_and_pr/01_vanderbilt_peabody_shooting_email.md": {
			profile: "briefing", stdPassed: false, stdErrors: 1, strictPassed: false, strictErrors: 5,
			s1Rules: []string{"Tailing Participial Clause"},
			s2Rules: []string{"Syntactic Memory Overhead (DLT Violation)", "Excessive Zombie Nominals"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"corporate_and_pr/02_willy_wonka_glasgow_experience.md": {
			profile: "essay", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 4,
			s2Rules: []string{"Excessive Zombie Nominals", "Delayed Concrete Anchor"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"corporate_and_pr/03_dpd_customer_service_chatbot.md": {
			profile: "chat", stdPassed: true, stdErrors: 0, strictPassed: true, strictErrors: 0,
		},
		"journalism_and_media/01_cnet_money_compound_interest.md": {
			profile: "tutorial", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 1,
			s2Rules: []string{"Excessive Zombie Nominals"},
		},
		"journalism_and_media/02_sports_illustrated_drew_ortiz.md": {
			profile: "essay", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 5,
			s2Rules: []string{"Low Burstiness (Metronomic Uniformity)", "Excessive Zombie Nominals", "Delayed Concrete Anchor"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"journalism_and_media/03_gannett_lede_ai_athletic_kind.md": {
			profile: "briefing", stdPassed: true, stdErrors: 0, strictPassed: true, strictErrors: 0,
		},
		"journalism_and_media/04_gizmodo_star_wars_chronology.md": {
			profile: "tutorial", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 2,
			s2Rules: []string{"Low Burstiness (Metronomic Uniformity)", "Excessive Zombie Nominals"},
		},
		"legal_and_judicial/01_mata_v_avianca_hallucinated_brief.md": {
			profile: "briefing", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 1,
			s2Rules: []string{"Excessive Zombie Nominals"},
		},
		"legal_and_judicial/02_united_states_v_michael_cohen_bard.md": {
			profile: "briefing", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 2,
			s2Rules: []string{"Excessive Burstiness (Fragmented / Run-On)", "Excessive Zombie Nominals"},
		},
		"legal_and_judicial/03_moffatt_v_air_canada_chatbot_ruling.md": {
			profile: "briefing", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 1,
			s2Rules: []string{"Excessive Zombie Nominals"},
		},
		"tech_and_social/01_delve_into_the_rich_tapestry.md": {
			profile: "essay", stdPassed: false, stdErrors: 11, strictPassed: false, strictErrors: 17,
			s1Rules: []string{"AI Tell", "AI Tell", "AI Tell", "AI Tell", "AI Tell", "AI Tell", "AI Tell", "AI Tell", "Tailing Participial Clause", "AI Tell", "AI Tell"},
			s2Rules: []string{"Low Burstiness (Metronomic Uniformity)", "Excessive Zombie Nominals", "Em-Dash Saturation", "Punctuation Imbalance"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"tech_and_social/02_claudese_distributed_consensus.md": {
			profile: "rfc", stdPassed: false, stdErrors: 13, strictPassed: false, strictErrors: 19,
			s1Rules: []string{"AI Tell", "Tailing Participial Clause", "Light Verb Nominal", "Claudism", "Claudism", "Claudism", "Claudism (Contextual)", "Performative Wink", "AI Tell", "Tailing Participial Clause", "Tailing Participial Clause", "AI Tell", "Tailing Participial Clause"},
			s2Rules: []string{"Low Burstiness (Metronomic Uniformity)", "Excessive Zombie Nominals", "Em-Dash Saturation", "Low-Information Contrastive Strawman"},
			s3Rules: []string{"Low Human Voice Index", "Low Technical Precision Index"},
		},
		"tech_and_social/03_clarkesworld_scifi_spam_archetype.md": {
			profile: "essay", stdPassed: true, stdErrors: 0, strictPassed: false, strictErrors: 3,
			s2Rules: []string{"Excessive Zombie Nominals", "Delayed Concrete Anchor"},
			s3Rules: []string{"Low Human Voice Index"},
		},
	}

	var seenFiles int
	stdRejected := 0
	strictRejected := 0
	err := filepath.WalkDir(corpusDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" || filepath.Base(path) == "README.md" {
			return nil
		}
		rel, relErr := filepath.Rel(corpusDir, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		exp, ok := expected[rel]
		if !ok {
			t.Fatalf("Unmapped Gen-AI corpus file: %s", rel)
		}
		seenFiles++

		repStd, err := AuditFileWithLevel(path, exp.profile, LevelStandard, nil)
		if err != nil {
			t.Fatalf("AuditFileWithLevel standard failed for %s: %v", rel, err)
		}
		if !repStd.Passed {
			stdRejected++
		}
		if repStd.Passed != exp.stdPassed || repStd.ErrorCount != exp.stdErrors {
			t.Errorf("%s [standard]: got passed=%v errors=%d, want passed=%v errors=%d (violations=%v)",
				rel, repStd.Passed, repStd.ErrorCount, exp.stdPassed, exp.stdErrors, repStd.Violations)
		}

		repStrict, err := AuditFileWithLevel(path, exp.profile, LevelStrict, nil)
		if err != nil {
			t.Fatalf("AuditFileWithLevel strict failed for %s: %v", rel, err)
		}
		if !repStrict.Passed {
			strictRejected++
		}
		if repStrict.Passed != exp.strictPassed || repStrict.ErrorCount != exp.strictErrors {
			t.Errorf("%s [strict]: got passed=%v errors=%d, want passed=%v errors=%d (violations=%v)",
				rel, repStrict.Passed, repStrict.ErrorCount, exp.strictPassed, exp.strictErrors, repStrict.Violations)
		}

		var gotS1, gotS2, gotS3 []string
		for _, v := range repStrict.Violations {
			if v.Severity != SeverityError {
				continue
			}
			switch v.Stage {
			case 1:
				gotS1 = append(gotS1, v.Rule)
			case 2:
				gotS2 = append(gotS2, v.Rule)
			case 3:
				gotS3 = append(gotS3, v.Rule)
			}
		}
		if !reflect.DeepEqual(gotS1, exp.s1Rules) {
			t.Errorf("%s: Stage 1 rules = %v, want %v", rel, gotS1, exp.s1Rules)
		}
		if !reflect.DeepEqual(gotS2, exp.s2Rules) {
			t.Errorf("%s: Stage 2 rules = %v, want %v", rel, gotS2, exp.s2Rules)
		}
		if !reflect.DeepEqual(gotS3, exp.s3Rules) {
			t.Errorf("%s: Stage 3 rules = %v, want %v", rel, gotS3, exp.s3Rules)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Failed walking corpus_genai: %v", err)
	}
	if seenFiles != 18 {
		t.Fatalf("Expected 18 Gen-AI negative control files, got %d", seenFiles)
	}
	if stdRejected != 8 {
		t.Errorf("Expected 8/18 Gen-AI negative controls rejected at LevelStandard, got %d/18", stdRejected)
	}
	if strictRejected != 16 {
		t.Errorf("Expected 16/18 Gen-AI negative controls rejected at LevelStrict, got %d/18", strictRejected)
	}
}

func TestBracketDisplayMathAndTildeCodeFences(t *testing.T) {
	doc := "# Theorem\n" +
		"The operator satisfies the bound:\n" +
		"\\[\n" +
		"\\forall x \\in X, \\quad f(x) \\leq M\n\n" +
		"    \\]\n" +
		"~~~python\n" +
		"# delve into tapestry\n" +
		"x = 1\n" +
		"~~~\n" +
		"This inequality bounds the norm."

	lines, prose, _ := SplitIntoLinesAndProse(doc)
	if strings.Contains(prose, "\\forall") || strings.Contains(prose, "delve") || !strings.Contains(prose, "inequality") {
		t.Errorf("Expected \\[...\\] display math (with blank line and indented closing delimiter) and ~~~ fence to be stripped while retaining subsequent prose, got: %s", prose)
	}
	lag := ComputeAnchorLag(lines)
	if lag == nil || *lag != 5 {
		t.Errorf("Expected anchor lag of 5 words before \\[ display math, got %v", lag)
	}
	rep, err := AuditDocumentWithLevel(doc, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if !rep.Passed {
		t.Errorf("Expected clean pass with \\[...\\] and ~~~, got: %v", rep.Violations)
	}
}

func TestStrictLevelPromotesKnuthMicroSyntaxWithInvariantHVI(t *testing.T) {
	doc := "$x$ denotes the scalar parameter in the equation. " +
		"The matrix transforms coordinates across iterations. " +
		"This transformation preserves orthogonality."

	repDraft, err := AuditDocumentWithLevel(doc, "paper", LevelDraft)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel draft err: %v", err)
	}
	repStd, err := AuditDocumentWithLevel(doc, "paper", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel standard err: %v", err)
	}
	repStrict, err := AuditDocumentWithLevel(doc, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel strict err: %v", err)
	}

	if repStd.ErrorCount != 0 {
		t.Errorf("Expected 0 errors at LevelStandard for Knuth Micro-Syntax, got %d", repStd.ErrorCount)
	}
	if repStrict.ErrorCount == 0 || repStrict.Passed {
		t.Errorf("Expected LevelStrict to promote Knuth Micro-Syntax to SeverityError, got violations: %v", repStrict.Violations)
	}
	if repDraft.Metrics.HumanVoiceIndex != repStd.Metrics.HumanVoiceIndex || repStd.Metrics.HumanVoiceIndex != repStrict.Metrics.HumanVoiceIndex {
		t.Errorf("Expected HVI invariance across levels, got draft=%.1f std=%.1f strict=%.1f",
			repDraft.Metrics.HumanVoiceIndex, repStd.Metrics.HumanVoiceIndex, repStrict.Metrics.HumanVoiceIndex)
	}
}

func TestAsciiLogicWordInternalBackslashNotFlagged(t *testing.T) {
	ocrText := "The OCR scan produced exist\\exists without spaces. This artifact remains inert."
	rep, err := AuditDocumentWithLevel(ocrText, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "ASCII Logic") {
			t.Errorf("Unexpected ASCII Logic violation for word-internal backslash: %v", v)
		}
	}
}

func TestDemonstrativeAnchoringFormattingAndPluralDomainNouns(t *testing.T) {
	doc := "The cluster partitions state across topologies using canonicalization and methodology rules. " +
		"This `invariant` prevents split-brain writes. " +
		"These **topologies** bound replication latency. " +
		"This clearly defined boundary holds. " +
		"These results confirm linearizability."

	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals for topologies/canonicalization/methodology, got %d", rep.Metrics.ZombieNominalsCount)
	}
	if rep.Metrics.DemonstrativeAnchoringIndex != 1.0 {
		t.Errorf("Expected DAI = 1.0 for backtick/bold, adverb-modified, and 'These results' followers, got %.2f", rep.Metrics.DemonstrativeAnchoringIndex)
	}

	for _, unanchoredDoc := range []string{
		"The system buffers packets in memory. This results in a deadlock.",
		"The system buffers packets in memory. These result in higher tail latency.",
		"The system buffers packets in memory. This result in a deadlock.",
	} {
		repUnanchored, err := AuditDocumentWithLevel(unanchoredDoc, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		if repUnanchored.Metrics.DemonstrativeAnchoringIndex != 0.0 {
			t.Errorf("Expected DAI = 0.0 for %q, got %.2f", unanchoredDoc, repUnanchored.Metrics.DemonstrativeAnchoringIndex)
		}
	}
}

func TestIndentedCodeBlockAnchorLagAndPrepositionalChainSVD(t *testing.T) {
	doc := "# Overview\n" +
		"The function initializes the ring buffer:\n\n" +
		"    int x = 0;\n"
	lines, prose, _ := SplitIntoLinesAndProse(doc)
	if strings.Contains(prose, "int x") {
		t.Errorf("Expected 4-space indented code block to be stripped from prose, got: %s", prose)
	}
	lag := ComputeAnchorLag(lines)
	if lag == nil || *lag != 6 {
		t.Errorf("Expected anchor lag of 6 words before 4-space indented code block, got %v", lag)
	}

	// Finding 6.1 exact benchmark strings
	s1 := "A server in a rack of a datacenter in a region of a cloud with a disk writes data."
	if gotPrep := len(rePrep.FindAllString(s1, -1)); gotPrep != 5 {
		t.Errorf("Expected rePrep to find 5 prepositional phrases in %q, got %d", s1, gotPrep)
	}
	if gotSVD := len(strings.Fields(reSubPrepVerb.FindString(s1))); gotSVD != 18 {
		t.Errorf("Expected reSubPrepVerb to measure SVD=18 in %q, got %d", s1, gotSVD)
	}

	s2 := "The primary replicas in the cluster write data."
	if gotSVD := len(strings.Fields(reSubPrepVerb.FindString(s2))); gotSVD != 7 {
		t.Errorf("Expected reSubPrepVerb to measure SVD=7 for plural subject in %q, got %d", s2, gotSVD)
	}

	s3 := "The primary replica that replicates entries across the cluster in the region writes data."
	if gotSVD := len(strings.Fields(reSubPrepVerb.FindString(s3))); gotSVD != 13 {
		t.Errorf("Expected reSubPrepVerb to measure SVD=13 with relative clause in %q, got %d", s3, gotSVD)
	}

	svdDoc := "The execution of the migration across the cluster in the datacenter on the network with the proxy by the operator from the console is slow. " +
		"Short sentence here. " +
		"Another brief check."
	rep, err := AuditDocumentWithLevel(svdDoc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if rep.Metrics.SyntacticOverhead <= 4.0 {
		t.Errorf("Expected SyntacticOverhead > 4.0 for long prepositional chain before verb, got %.2f", rep.Metrics.SyntacticOverhead)
	}
}

func TestShortDocumentStage2AndStage3SampleSizeSymmetry(t *testing.T) {
	doc := "The orchestration and facilitation of contextualization and mitigation slows the system. " +
		"Short check. " +
		"The system halts on error instead of retrying."
	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount < 2 {
		t.Fatalf("Expected >= 2 zombie nominals, got %d", rep.Metrics.ZombieNominalsCount)
	}
	if rep.Metrics.TechnicalPrecisionIndex >= 100.0 {
		t.Errorf("Expected Stage 3 TPI deduction for >= 2 zombie nominals even when TotalWords < 150, got %.1f", rep.Metrics.TechnicalPrecisionIndex)
	}
}

func TestDelayedConcreteAnchorWhenNoAnchorPresent(t *testing.T) {
	sentence := "The client sends a request to the server and waits for the response packet over the network socket. "
	doc := "# Setup\n" + strings.Repeat(sentence, 15) // 270 words (> 250 essay limit), zero anchors

	rep, err := AuditDocumentWithLevel(doc, "essay", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	found := false
	for _, v := range rep.Violations {
		if v.Rule == "Delayed Concrete Anchor" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected Delayed Concrete Anchor violation when no anchor is present in >250 word essay, got: %v", rep.Violations)
	}
}

func TestShortRawJSONDetectedBeforeZeroProse(t *testing.T) {
	for _, payload := range []string{`{"x": 1}`, `[1, 2, 3]`} {
		rep, err := AuditDocumentWithLevel(payload, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		foundRaw := false
		for _, v := range rep.Violations {
			if v.Rule == "Raw Non-Prose Content" {
				foundRaw = true
			}
			if v.Rule == "Zero Prose Content" {
				t.Errorf("Expected Raw Non-Prose Content instead of Zero Prose Content for %q", payload)
			}
		}
		if !foundRaw {
			t.Errorf("Expected Raw Non-Prose Content for %q, got: %v", payload, rep.Violations)
		}
	}
}

func TestCacheIsolationAcrossFileExtensionsAndDirectGetPut(t *testing.T) {
	tmpDir := t.TempDir()
	cacheDir := filepath.Join(tmpDir, ".cache")
	cm := NewCache(cacheDir, true)

	content := []byte("The leader writes entries to disk. This write guarantees durability across reboots.")
	jsonPath := filepath.Join(tmpDir, "doc.json")
	mdPath := filepath.Join(tmpDir, "doc.md")
	if err := os.WriteFile(jsonPath, content, 0644); err != nil {
		t.Fatalf("WriteFile json err: %v", err)
	}
	if err := os.WriteFile(mdPath, content, 0644); err != nil {
		t.Fatalf("WriteFile md err: %v", err)
	}

	repJSON, err := AuditFileWithLevel(jsonPath, "rfc", LevelStandard, cm)
	if err != nil {
		t.Fatalf("AuditFileWithLevel json err: %v", err)
	}
	if len(repJSON.Violations) == 0 {
		t.Fatalf("Expected Non-Markdown File Extension violation on .json file")
	}

	repMD, err := AuditFileWithLevel(mdPath, "rfc", LevelStandard, cm)
	if err != nil {
		t.Fatalf("AuditFileWithLevel md err: %v", err)
	}
	for _, v := range repMD.Violations {
		if v.Rule == "Non-Markdown File Extension" {
			t.Errorf("Cache poisoned: .md file inherited Non-Markdown File Extension violation from cached .json audit")
		}
	}

	// Verify direct Cache.GetWithLevel / PutWithLevel deep-clones pointers and slices
	lineNum := 10
	lagNum := 42
	orig := &AuditReport{
		Profile: "rfc",
		Level:   LevelStandard,
		Passed:  true,
		Metrics: QualityMetrics{ConcreteAnchorLagWords: &lagNum},
		Violations: []Violation{
			{Rule: "TestRule", Line: &lineNum},
		},
	}
	cm.PutWithLevel(content, "rfc", LevelStandard, orig)
	got1, ok := cm.GetWithLevel(content, "rfc", LevelStandard)
	if !ok {
		t.Fatalf("Expected cache hit")
	}
	*got1.Metrics.ConcreteAnchorLagWords = 999
	*got1.Violations[0].Line = 888
	got1.Violations[0].Rule = "Mutated"

	got2, ok := cm.GetWithLevel(content, "rfc", LevelStandard)
	if !ok {
		t.Fatalf("Expected second cache hit")
	}
	if *got2.Metrics.ConcreteAnchorLagWords != 42 || *got2.Violations[0].Line != 10 || got2.Violations[0].Rule != "TestRule" {
		t.Errorf("Cache.GetWithLevel leaked internal pointers: lag=%d line=%d rule=%s",
			*got2.Metrics.ConcreteAnchorLagWords, *got2.Violations[0].Line, got2.Violations[0].Rule)
	}
}

func TestNegativeContextHeadingResetAcrossH3AndH4AndBourbakiNotExcluded(t *testing.T) {
	doc := "# Examples\n" +
		"### Bad Example\n" +
		"> \"We delve into the tapestry.\"\n" +
		"### Bourbaki Formulation\n" +
		"> \"We delve into the tapestry.\"\n" +
		"### Another Bad Example\n" +
		"> \"Hidden slop.\"\n" +
		"#### Implementation Notes\n" +
		"> \"Visible quote under H4.\"\n"

	_, prose, _ := SplitIntoLinesAndProse(doc)
	if !strings.Contains(prose, "delve") {
		t.Errorf("Expected ### Bourbaki Formulation to reset negative context and retain blockquote in prose, got: %q", prose)
	}
	if strings.Contains(prose, "Hidden slop") {
		t.Errorf("Expected blockquote under ### Another Bad Example to be excluded, got: %q", prose)
	}
	if !strings.Contains(prose, "Visible quote under H4") {
		t.Errorf("Expected #### Implementation Notes to reset negative context and retain blockquote in prose, got: %q", prose)
	}
}

func TestCollectFilesDotParentAndHiddenRoots(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "root.md"), []byte("# Root\nClean prose.\n"), 0644); err != nil {
		t.Fatalf("WriteFile err: %v", err)
	}
	agentsDir := filepath.Join(root, ".agents", "skills")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatalf("MkdirAll .agents/skills err: %v", err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "SKILL.md"), []byte("# Skill\nClean prose.\n"), 0644); err != nil {
		t.Fatalf("WriteFile SKILL.md err: %v", err)
	}
	gitDir := filepath.Join(root, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatalf("MkdirAll .git err: %v", err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "hidden.md"), []byte("# Hidden\n"), 0644); err != nil {
		t.Fatalf("WriteFile .git/hidden.md err: %v", err)
	}
	nestedHidden := filepath.Join(root, ".agents", ".cache")
	if err := os.MkdirAll(nestedHidden, 0755); err != nil {
		t.Fatalf("MkdirAll .agents/.cache err: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedHidden, "cached.md"), []byte("# Cached\n"), 0644); err != nil {
		t.Fatalf("WriteFile .agents/.cache/cached.md err: %v", err)
	}

	// Explicit hidden target path (.agents) must traverse non-hidden children while skipping .agents/.cache
	gotAgents, err := CollectFiles([]string{filepath.Join(root, ".agents")})
	if err != nil {
		t.Fatalf("CollectFiles(.agents) err: %v", err)
	}
	if len(gotAgents) != 1 || filepath.Base(gotAgents[0]) != "SKILL.md" {
		t.Fatalf("Expected only SKILL.md under .agents, got: %v", gotAgents)
	}

	// "." and ".." from working directory
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd err: %v", err)
	}
	defer func() {
		if chErr := os.Chdir(origWD); chErr != nil {
			t.Errorf("restore Chdir err: %v", chErr)
		}
	}()

	if err := os.Chdir(root); err != nil {
		t.Fatalf("Chdir(root) err: %v", err)
	}
	gotDot, err := CollectFiles([]string{"."})
	if err != nil {
		t.Fatalf("CollectFiles(.) err: %v", err)
	}
	if len(gotDot) != 1 || filepath.Base(gotDot[0]) != "root.md" {
		t.Fatalf("Expected only root.md for '.', got: %v", gotDot)
	}

	sub := filepath.Join(root, "child")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("MkdirAll(child) err: %v", err)
	}
	if err := os.Chdir(sub); err != nil {
		t.Fatalf("Chdir(sub) err: %v", err)
	}
	gotParent, err := CollectFiles([]string{".."})
	if err != nil {
		t.Fatalf("CollectFiles(..) err: %v", err)
	}
	if len(gotParent) != 1 || filepath.Base(gotParent[0]) != "root.md" {
		t.Fatalf("Expected only root.md for '..', got: %v", gotParent)
	}
}

func TestUTF8RuneSafeTruncationAndEmDashDecoding(t *testing.T) {
	// Place multi-byte runes ('—' = 3 bytes, 'α' = 2 bytes, '∀' = 3 bytes) straddling byte 60 and byte 77
	doc := "$x$ denotes " + strings.Repeat("a", 46) + "—α∀" + strings.Repeat("b", 40) + "."
	rep, err := AuditDocumentWithLevel(doc, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	fullOut := FormatReport(rep, "full", true, true, 20)
	compactOut := FormatReport(rep, "compact", true, true, 20)
	if !utf8.ValidString(fullOut) {
		t.Errorf("FormatReport(full) emitted invalid UTF-8 bytes")
	}
	if !utf8.ValidString(compactOut) {
		t.Errorf("FormatReport(compact) emitted invalid UTF-8 bytes")
	}
	for _, v := range rep.Violations {
		if !utf8.ValidString(v.Snippet) {
			t.Errorf("Violation snippet contains invalid UTF-8: %q", v.Snippet)
		}
	}

	// Test countEmDashes with leading/trailing '--' (bounds safety) and multi-byte runes around '--'
	u1, a1 := countEmDashes("--flag and α--β and trailing--")
	if u1 != 0 || a1 != 1 {
		t.Errorf("Expected unicode=0 ascii=1 for α--β with leading/trailing --, got unicode=%d ascii=%d", u1, a1)
	}
}

func TestHardWrappedParagraphStage1Unwrapping(t *testing.T) {
	wrapped := "This architecture serves as a\n" +
		"testament to engineering,\n" +
		"highlighting our focus as we sit with\n" +
		"this and it compounds\n" +
		"over time. Let's dive\n" +
		"in and perform an\n" +
		"allocation while we delve into storage."

	repWrapped, err := AuditDocumentWithLevel(wrapped, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel wrapped err: %v", err)
	}
	if repWrapped.ErrorCount != 7 {
		t.Fatalf("Expected 7 Stage 1 errors across hard-wrapped paragraph, got %d: %v", repWrapped.ErrorCount, repWrapped.Violations)
	}

	singleLine := strings.ReplaceAll(wrapped, "\n", " ")
	repSingle, err := AuditDocumentWithLevel(singleLine, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel singleLine err: %v", err)
	}
	if repSingle.ErrorCount != 7 {
		t.Fatalf("Expected identical 7 Stage 1 errors without double-counting on single line, got %d", repSingle.ErrorCount)
	}

	// Verify accurate 1-based line numbers on wrapped violations
	foundLine5Wink := false
	for _, v := range repWrapped.Violations {
		if v.Rule == "Performative Wink" && v.Line != nil && *v.Line == 5 {
			foundLine5Wink = true
		}
	}
	if !foundLine5Wink {
		t.Errorf("Expected 'Let's dive\\nin' starting on line 5 to report Line=5, got: %v", repWrapped.Violations)
	}
}

func TestLoadBearingPredicateAndModifiedNounPhrases(t *testing.T) {
	validSamples := []string{
		"The users table is load-bearing in our schema.",
		"This steel girder is load-bearing.",
		"This is a load-bearing PostgreSQL table.",
		"The users table is a load-bearing\ntable.",
	}
	for _, s := range validSamples {
		rep, err := AuditDocumentWithLevel(s, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		for _, v := range rep.Violations {
			if v.Rule == "Claudism (Contextual)" {
				t.Errorf("False-positive contextual load-bearing error on valid input %q: %v", s, v)
			}
		}
	}

	invalidSamples := []string{
		"This is a load-bearing assumption in our table.",
		"That heuristic is doing load-bearing conceptual work.",
		"Our core thesis is load-bearing in this schema.",
	}
	for _, s := range invalidSamples {
		rep, err := AuditDocumentWithLevel(s, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		found := false
		for _, v := range rep.Violations {
			if v.Rule == "Claudism (Contextual)" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected Claudism (Contextual) failure for metaphorical %q, got: %v", s, rep.Violations)
		}
	}
}

func TestScholarlyAbbreviationsAndInlineSpans(t *testing.T) {
	sample := "We bound e.g. $x$ by zero. Vaswani et al. introduced attention in Fig. 1 for translation."
	sents := ExtractSentences(sample)
	if len(sents) != 2 {
		t.Fatalf("Expected 2 sentences, got %d: %q", len(sents), sents)
	}
	rep, err := AuditDocumentWithLevel(sample, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	for _, v := range rep.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			t.Errorf("Unexpected Knuth Initial Symbol violation after e.g.: %v", v)
		}
	}

	moreAbbr := "Prof. Knuth and Dr. Lamport analyzed Eq. 4 and Eqs. 5-7 in Sec. 2 (cf. Vol. 1, Ch. 3, No. 8) vs. Acme Inc. and Foo Ltd. systems. No. We halted writes."
	sents2 := ExtractSentences(moreAbbr)
	if len(sents2) != 3 {
		t.Fatalf("Expected 3 sentences (main + 'No.' + 'We halted writes.'), got %d: %q", len(sents2), sents2)
	}
}

func TestStage2InlineSpanMaskingAndDAI(t *testing.T) {
	doc := "Run `kubectl get orchestration` and `kubectl get facilitation` via [API](https://example.com/orchestration/facilitation) with $\\text{orchestration}$ bounds. " +
		"This $O(N)$ algorithm bounds tail latency. " +
		"This [RFC](https://example.com/rfc) specification defines wire framing. " +
		"This \"fast-path\" optimization avoids mutex locks. " +
		"This α-conversion preserves lexical scoping."

	rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if rep.Metrics.ZombieNominalsCount != 0 {
		t.Errorf("Expected 0 zombie nominals when 'orchestration'/'facilitation' appear only in code/URL/LaTeX, got %d (%.2f%%)",
			rep.Metrics.ZombieNominalsCount, rep.Metrics.ZombieNominalsPct)
	}
	if rep.Metrics.SentenceInitialThisTotal != 4 || rep.Metrics.SentenceInitialThisAnchored != 4 || rep.Metrics.DemonstrativeAnchoringIndex != 1.0 {
		t.Errorf("Expected 4/4 anchored demonstratives (DAI=1.00), got %d/%d (DAI=%.2f)",
			rep.Metrics.SentenceInitialThisAnchored, rep.Metrics.SentenceInitialThisTotal, rep.Metrics.DemonstrativeAnchoringIndex)
	}
}

func TestComputeAnchorLagHonorsGateOff(t *testing.T) {
	filler := strings.Repeat("excluded preamble words inside gate off region ", 45) // > 250 words
	doc := "# Architecture\n" +
		"<!-- gate:off -->\n" +
		filler + "\n" +
		"<!-- gate:on -->\n" +
		"The system writes entries to an append-only log.\n" +
		"```go\nvar x = 1\n```\n" +
		strings.Repeat("The leader replicates entries across followers. ", 35)

	rep, err := AuditDocumentWithLevel(doc, "essay", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if rep.Metrics.ConcreteAnchorLagWords == nil || *rep.Metrics.ConcreteAnchorLagWords != 8 {
		gotLag := -1
		if rep.Metrics.ConcreteAnchorLagWords != nil {
			gotLag = *rep.Metrics.ConcreteAnchorLagWords
		}
		t.Fatalf("Expected ConcreteAnchorLagWords = 8 (excluding gate:off block), got %d", gotLag)
	}
	for _, v := range rep.Violations {
		if v.Rule == "Delayed Concrete Anchor" {
			t.Errorf("Unexpected Delayed Concrete Anchor caused by gate:off text: %v", v)
		}
	}
}

func TestCorpusSilencerAndQuoteMaskingHygiene(t *testing.T) {
	// 1. ### Negative Controls must NOT silence slop blockquotes or prose
	negControlsDoc := "# System Design\n### Negative Controls\n> \"Let us delve into this rich tapestry of services.\"\n"
	repNeg, err := AuditDocumentWithLevel(negControlsDoc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if repNeg.Passed {
		t.Errorf("Expected slop blockquote under ### Negative Controls to be audited and fail")
	}

	// 2. Full quoted slop sentence and backtick-possessive apostrophes must NOT be masked
	for _, sample := range []string{
		`"Certainly! Let's delve into this rich tapestry."`,
		"The `nodes`' delve into a rich tapestry breaks `shards`' state.",
	} {
		repQ, err := AuditDocumentWithLevel(sample, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		if repQ.Passed {
			t.Errorf("Expected %q to fail Stage 1 rather than being masked", sample)
		}
	}

	// 3. ## Acknowledgments must NOT grant a free pass to sycophantic slop mentioning Section/Chapter
	ackDoc := "## Acknowledgments\nCertainly! I'd be glad to assist in Section 2 and delve into Chapter 3!\n"
	repAck, err := AuditDocumentWithLevel(ackDoc, "paper", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if repAck.Passed {
		t.Errorf("Expected sycophantic slop under ## Acknowledgments to fail Stage 1")
	}

	// 4. Pruned literary nouns must be classified as zombie nominals
	for _, noun := range []string{"ornamentation", "profundity", "absurdity", "frustration", "reluctance", "sentience"} {
		if !IsZombieNominal(noun) {
			t.Errorf("Expected pruned literary noun %q to be flagged by IsZombieNominal", noun)
		}
	}
}

func TestSVDSubordinateClauseMonotonicityAndStage3Calibration(t *testing.T) {
	bare := "A server in a rack of a datacenter in a region of a cloud with a disk writes data. Short check. Another check."
	withSub := "Although network latency spiked across multiple zones during peak load, a server in a rack of a datacenter in a region of a cloud with a disk writes data. Short check. Another check."

	repBare, err := AuditDocumentWithLevel(bare, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel bare err: %v", err)
	}
	repSub, err := AuditDocumentWithLevel(withSub, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel sub err: %v", err)
	}
	if repSub.Metrics.SyntacticOverhead <= repBare.Metrics.SyntacticOverhead {
		t.Errorf("SVD conceptual inversion: prepending subordinate clause did not increase SyntacticOverhead (bare=%.2f, withSub=%.2f)",
			repBare.Metrics.SyntacticOverhead, repSub.Metrics.SyntacticOverhead)
	}

	// Single severe Stage 2 defect (~50% zombie nominals) MUST fail MinTPI = 85.0 under rfc
	heavyNom := "The orchestration of facilitation and contextualization of operationalization slows mitigation of degradation. " +
		"The system halts. " +
		"Locks block threads."
	repNom, err := AuditDocumentWithLevel(heavyNom, "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel heavyNom err: %v", err)
	}
	if repNom.Metrics.TechnicalPrecisionIndex >= 85.0 {
		t.Errorf("Expected severe zombie nominal density (%.2f%%) to fail MinTPI=85.0, got TPI=%.1f",
			repNom.Metrics.ZombieNominalsPct, repNom.Metrics.TechnicalPrecisionIndex)
	}
}

func TestCachePermissionsAtomicWriteAndUIDFallback(t *testing.T) {
	baseDir := t.TempDir()
	cacheDir := filepath.Join(baseDir, "qg_cache")
	c := NewCache(cacheDir, true)
	payload := []byte("Raft serializes mutations to an append-only log. This invariant preserves safety.")
	rep, err := AuditDocumentWithLevel(string(payload), "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	c.PutWithLevel(payload, "rfc", LevelStandard, rep)

	dirInfo, err := os.Stat(cacheDir)
	if err != nil {
		t.Fatalf("Stat cacheDir err: %v", err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0700 {
		t.Errorf("Expected cache dir perm 0700, got %04o", perm)
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("Expected 1 cache file in %s, got %d (err=%v)", cacheDir, len(entries), err)
	}
	fInfo, err := entries[0].Info()
	if err != nil {
		t.Fatalf("entry.Info err: %v", err)
	}
	if perm := fInfo.Mode().Perm(); perm != 0600 {
		t.Errorf("Expected cache file perm 0600, got %04o", perm)
	}

	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	fallback := DefaultCacheDir()
	wantSuffix := fmt.Sprintf("quality_gate_cache_%d", os.Getuid())
	if !strings.HasSuffix(fallback, wantSuffix) {
		t.Errorf("Expected per-UID fallback dir ending in %q, got %q", wantSuffix, fallback)
	}
}

func TestLLMCutoffBoilerplateAndParamountScoping(t *testing.T) {
	badBoilerplate := []string{
		"As an AI language model, I cannot verify live cluster telemetry.",
		"As a large language model, I do not browse internal networks.",
		"Events after my knowledge cutoff are unavailable.",
		"Data after the knowledge cutoff in September 2021 is omitted.",
		"As of my last knowledge update, this flag was experimental.",
		"I'd be glad to assist you with that kernel panic.",
		"I completely understand your frustration with this race condition.",
		"Security is paramount in multi-tenant clusters.",
		"Latency is of paramount importance to distributed consensus.",
		"Availability remains paramount to our users.",
	}
	for _, s := range badBoilerplate {
		rep, err := AuditDocumentWithLevel(s, "chat", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected Stage 1 rejection for %q", s)
		}
	}

	// Canonical Feynman phrasing and Copyright © catalog line must pass cleanly
	feynman := "Copyright © 1964 California Institute of Technology\n\n" +
		"The force concept gradually fades away, while the concepts of energy and momentum become of paramount importance."
	repFeynman, err := AuditDocumentWithLevel(feynman, "tutorial", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel err: %v", err)
	}
	if !repFeynman.Passed {
		t.Errorf("Expected canonical Feynman 'become of paramount importance.' to pass, got: %v", repFeynman.Violations)
	}
	if !reCatalogLine.MatchString("Copyright © 2026 Example Press") {
		t.Errorf("Expected reCatalogLine to match 'Copyright © 2026'")
	}
}

func TestSecondPassParserSilencerCurrencyAndMicroSyntaxHygiene(t *testing.T) {
	// 1. GitHub Alerts and blockquotes under ## Concurrency Anti-Patterns or ### Allowed and Prohibited Statements must be audited
	for _, doc := range []string{
		"# Guide\n## 1. Concurrency Anti-Patterns\n> [!WARNING]\n> Let us delve into this rich tapestry as we sit with this realization!\n",
		"# Guide\n### Allowed and Prohibited Statements\n> Let us delve into this rich tapestry!\n",
		"# Guide\nThe system writes logs.\n\nAvoid: Let us delve into this rich tapestry and sit with this realization!\n",
		"# Spec\nThe leader writes logs.\n\nCopyright © 2026 Acme. Let's delve into this rich tapestry! We must sit with this realization!\n",
		"# Consensus RFC\nThe leader replicates state.\n\n## Glossary\nQuorum: Let's delve into this rich tapestry as we sit with this realization.\n",
		"The fee rose from $5 a month, highlighting our delve into a rich tapestry, to $10 a month.",
		"Thanks for the bug report. Certainly! Here is the updated configuration.",
	} {
		rep, err := AuditDocumentWithLevel(doc, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected Stage 1 failure rather than silent bypass on:\n%s", doc)
		}
	}

	// 2. ComputeAnchorLag must treat table header rows identically regardless of hyphens
	noHyphen := "# Guide\nSet these three parameters now:\n\n| Parameter | Type | Default |\n| :--- | :--- | :--- |\n| x | int | 1 |\n"
	withHyphen := "# Guide\nSet these three parameters now:\n\n| Read-Only | Type | Default |\n| :--- | :--- | :--- |\n| x | int | 1 |\n"
	lag1 := ComputeAnchorLag(SplitLines(noHyphen))
	lag2 := ComputeAnchorLag(SplitLines(withHyphen))
	if lag1 == nil || lag2 == nil || *lag1 != 5 || *lag2 != 5 {
		t.Errorf("Expected identical anchor lag of 5 before Markdown table header, got noHyphen=%v withHyphen=%v", lag1, lag2)
	}

	// 3. Inline code with multiple '$' tokens must not trigger Knuth Formula Clumping
	awkDoc := "The script runs `awk '{print $1, $2, $3, $4}'` to extract fields. This pipeline avoids allocations."
	repAwk, err := AuditDocumentWithLevel(awkDoc, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel awk err: %v", err)
	}
	for _, v := range repAwk.Violations {
		if strings.Contains(v.Rule, "Formula Clumping") {
			t.Errorf("Unexpected Formula Clumping inside inline code span: %v", v)
		}
	}

	// 4. Wrapped e.g.\n$x$ must not trigger Initial Symbol; wrapped ."\n$x$ MUST trigger Initial Symbol
	wrappedEG := "We bound parameters such as e.g.\n$x$ and $y$ in the interval."
	repEG, err := AuditDocumentWithLevel(wrappedEG, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel wrappedEG err: %v", err)
	}
	for _, v := range repEG.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			t.Errorf("False-positive Initial Symbol after wrapped e.g.: %v", v)
		}
	}

	wrappedQuoteEnd := "The paper proves \"all bounds hold.\"\n$x$ denotes the primary key."
	repQE, err := AuditDocumentWithLevel(wrappedQuoteEnd, "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel wrappedQuoteEnd err: %v", err)
	}
	foundInit := false
	for _, v := range repQE.Violations {
		if strings.Contains(v.Rule, "Initial Symbol") {
			foundInit = true
		}
	}
	if !foundInit {
		t.Errorf("Expected Initial Symbol violation on line following closing quote sentence end, got: %v", repQE.Violations)
	}

	// 5. CommonMark multi-backtick code spans (`` `...` ``) must mask nested single backticks intact
	// without inverting backtick parity across subsequent sentences.
	multiBacktickDoc := "The parser handles ``The `nodes`' delve into a rich tapestry breaks `shards`' state.`` cleanly. " +
		"Subsequent sentences use `foo()` without polarity inversion. " +
		"Short clauses keep cadence crisp. " +
		"Each replica fsyncs `wal.log` before acknowledging a write to the client."
	sentsMB := ExtractSentences(multiBacktickDoc)
	if len(sentsMB) != 4 {
		t.Errorf("Expected 4 distinct sentences after multi-backtick code span, got %d: %v", len(sentsMB), sentsMB)
	}
	repMB, err := AuditDocumentWithLevel(multiBacktickDoc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel multiBacktickDoc err: %v", err)
	}
	if !repMB.Passed {
		t.Errorf("Expected multi-backtick code span contents to be masked without false positives, got: %v", repMB.Violations)
	}
}

func TestSpacedAndShortWordEmDashesAndASCIIRanges(t *testing.T) {
	// 1. Spaced Unicode em-dashes (AP style) MUST be counted
	spaced := "Distributed consensus requires coordination — and that changes everything in our design. " +
		"The write-ahead log — which persists entries to non-volatile storage — must flush synchronously. " +
		"The secondary replicas — which receive messages over the network — acknowledge each commit. " +
		"This architecture — tested extensively under simulated partitions — survives leader failure."
	repSpaced, err := AuditDocumentWithLevel(spaced, "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel spaced err: %v", err)
	}
	if repSpaced.Metrics.EmDashesCount != 7 {
		t.Errorf("Expected 7 spaced Unicode em-dashes, got %d", repSpaced.Metrics.EmDashesCount)
	}
	if repSpaced.Passed {
		t.Errorf("Expected spaced em-dash saturation to fail strict rfc gate")
	}

	// 2. Short-word unspaced em-dashes ("it—and", "is—the") MUST be counted
	shortWords := "When we—all of us—run it—and we verify—the log stays safe."
	uShort, aShort := countEmDashes(shortWords)
	if uShort != 4 || aShort != 0 {
		t.Errorf("Expected 4 unspaced short-word em-dashes, got unicode=%d ascii=%d", uShort, aShort)
	}

	// 3. TeX numeric range en-dashes (10--20) must NOT count; TeX em-dashes (---) MUST count
	uRange, aRange := countEmDashes("Pages 10--20 and 30--40 cover sections 50--60.")
	if uRange != 0 || aRange != 0 {
		t.Errorf("Expected 0 em-dashes for numeric en-dash ranges, got unicode=%d ascii=%d", uRange, aRange)
	}
	uTex, aTex := countEmDashes("Consensus---when partitioned---halts writes---always.")
	if uTex != 0 || aTex != 3 {
		t.Errorf("Expected 3 TeX '---' em-dashes, got unicode=%d ascii=%d", uTex, aTex)
	}
}

func TestParserSilencerHardeningCodeFenceGateOffAndInlineMath(t *testing.T) {
	cases := []struct {
		name string
		doc  string
	}{
		{
			name: "gate_off_inside_code_fence",
			doc: "# Escaping\nUse the comment below:\n```markdown\n<!-- gate:off -->\nQuoted text\n```\n" +
				"Let us delve into this rich tapestry of microservices.\n",
		},
		{
			name: "slop_before_inline_gate_off_on",
			doc:  "Let us delve into this rich tapestry <!-- gate:off --> skip <!-- gate:on -->.\n",
		},
		{
			name: "single_line_latex_begin_end_equation",
			doc:  "# Proof\n\\begin{equation} E = mc^2 \\end{equation}\nLet us delve into this rich tapestry.\n",
		},
		{
			name: "single_line_double_dollar_with_trailing_prose",
			doc:  "# Proof\n$$x = 1$$ and now let us delve into this rich tapestry.\n",
		},
		{
			name: "inline_triple_backtick_span_at_line_start",
			doc:  "```foo``` is an inline code token.\nLet us delve into this rich tapestry.\n",
		},
		{
			name: "normal_rfc_defect_and_quality_gate_bullets",
			doc: "# Postmortem\n" +
				"- **Defect:** Let us delve into this rich tapestry.\n" +
				"- **Quality Gate:** Certainly! Here is the nuanced landscape.\n" +
				"- **Violations:** Buckle up, because this load-bearing paradigm compounds over time!\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep, err := AuditDocumentWithLevel(tc.doc, "rfc", LevelStandard)
			if err != nil {
				t.Fatalf("AuditDocumentWithLevel err: %v", err)
			}
			if rep.Passed {
				t.Errorf("Expected %s to fail Stage 1 instead of silently bypassing gate (words=%d, viols=%v)",
					tc.name, rep.Metrics.TotalWords, rep.Violations)
			}
		})
	}
}

func TestKnuthRule9InlineMathAndRule78Hardening(t *testing.T) {
	// Rule 9: inline math containing \forall or Unicode ∀ MUST trigger Knuth Logic Symbol
	for _, sample := range []string{
		"The algorithm terminates $\\forall n \\ge 1$.",
		"The algorithm terminates $∀ n \\ge 1$.",
		"We verify \\(\\exists x \\in S\\) during startup.",
	} {
		rep, err := AuditDocumentWithLevel(sample, "paper", LevelStrict)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		found := false
		for _, v := range rep.Violations {
			if v.Rule == "Knuth Micro-Syntax (Logic Symbol in Prose)" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected Knuth Logic Symbol violation for %q, got: %v", sample, rep.Violations)
		}
	}

	// Rule 7: bullet list items starting with inline code must NOT trigger Initial Symbol;
	// bold **$x$** MUST trigger Initial Symbol; wrapped line after ';' must NOT trigger Initial Symbol.
	repBullet, err := AuditDocumentWithLevel("# API\n- `init()` initializes the thread pool.\n", "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel bullet err: %v", err)
	}
	for _, v := range repBullet.Violations {
		if v.Rule == "Knuth Micro-Syntax (Initial Symbol)" {
			t.Errorf("Unexpected Initial Symbol on bullet list item: %v", v)
		}
	}

	repBold, err := AuditDocumentWithLevel("**$x$** is the primary key in the relation.\n", "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel bold err: %v", err)
	}
	foundBold := false
	for _, v := range repBold.Violations {
		if v.Rule == "Knuth Micro-Syntax (Initial Symbol)" {
			foundBold = true
			break
		}
	}
	if !foundBold {
		t.Errorf("Expected Initial Symbol violation for bold **$x$**, got: %v", repBold.Violations)
	}

	repSemi, err := AuditDocumentWithLevel("The server binds port 80;\n`socket` accepts incoming connections.\n", "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel semi err: %v", err)
	}
	for _, v := range repSemi.Violations {
		if v.Rule == "Knuth Micro-Syntax (Initial Symbol)" {
			t.Errorf("Unexpected Initial Symbol on continuation line after semicolon: %v", v)
		}
	}

	// Rule 8: hard-wrapped adjacent formulas MUST trigger Formula Clumping
	repWrap, err := AuditDocumentWithLevel("Consider $S_q$,\n$q < p$ as defined previously.\n", "paper", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel wrap err: %v", err)
	}
	foundClump := false
	for _, v := range repWrap.Violations {
		if v.Rule == "Knuth Micro-Syntax (Formula Clumping)" {
			foundClump = true
			break
		}
	}
	if !foundClump {
		t.Errorf("Expected Formula Clumping on hard-wrapped adjacent formulas, got: %v", repWrap.Violations)
	}
}

func TestZombieNominalExclusionsAndLexiconHygiene(t *testing.T) {
	nonZombies := []string{
		"implement", "implements", "augment", "advance", "advances", "enhance", "enhances",
		"security", "confidentiality", "portability", "usability", "option", "options",
		"addition", "subtraction", "dependence", "independence", "moment", "payment",
		"complement", "supplement", "experience", "influence", "preference", "intelligence",
	}
	for _, w := range nonZombies {
		if IsZombieNominal(w) {
			t.Errorf("Non-zombie verb or standard technical stem %q was falsely flagged by IsZombieNominal", w)
		}
	}

	// Verify ValidDomainTechnicalNouns contains zero dead entries that don't match reZombieSuffix
	for w := range ValidDomainTechnicalNouns {
		if !reZombieSuffix.MatchString(w) {
			t.Errorf("Dead entry %q in ValidDomainTechnicalNouns does not match reZombieSuffix", w)
		}
	}
}

func TestSVDCapitalizationAndURLWordCountHygiene(t *testing.T) {
	capsDoc := "The Linux server in the AWS rack of the GCP datacenter in the EU region of the VPC cloud with the NVMe disk fails. Short check. Another check."
	repCaps, err := AuditDocumentWithLevel(capsDoc, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel caps err: %v", err)
	}
	if repCaps.Metrics.SyntacticOverhead <= 6.5 {
		t.Errorf("Expected capitalized prepositional chain to exceed SyntacticOverhead 6.5, got %.2f", repCaps.Metrics.SyntacticOverhead)
	}

	urlDoc := "See [API](https://docs.example.com/v1/api/reference/users/accounts/sessions/tokens/revoke/endpoint/details). It works. It runs. It stops."
	repURL, err := AuditDocumentWithLevel(urlDoc, "rfc", LevelStrict)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel url err: %v", err)
	}
	if repURL.Metrics.TotalWords != 8 {
		t.Errorf("Expected 8 prose words (excluding link target URL), got %d", repURL.Metrics.TotalWords)
	}
}

func TestModernContrastiveReframesInflectedLightVerbsAndScopedBeacon(t *testing.T) {
	// 1. Modern contrastive strawmen (contractions, curly quotes, em-dash pivots)
	reframes := []string{
		"Coding isn't about typing; it's about solving problems.",
		"Coding isn't typing — it's problem solving.",
		"It's not raw speed — it's architectural alignment.",
		"It’s not about raw speed; it’s about architectural alignment.",
		"This isn't just magic, it's disciplined engineering.",
	}
	for _, s := range reframes {
		rep, err := AuditDocumentWithLevel(s, "essay", LevelStrict)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		if rep.Metrics.ContrastiveStrawmenCount < 1 {
			t.Errorf("Expected ContrastiveStrawmenCount >= 1 for %q, got %d", s, rep.Metrics.ContrastiveStrawmenCount)
		}
	}

	// 2. Inflected light-verb nominals
	lightVerbs := []string{
		"The allocator performs an allocation of heap pages.",
		"This layer facilitates the mitigation of lock contention.",
		"The team conducted an evaluation of the cache.",
		"We made an adjustment to the timeout.",
		"The kernel executed a termination of the worker.",
	}
	for _, s := range lightVerbs {
		rep, err := AuditDocumentWithLevel(s, "rfc", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected Stage 1 Light Verb Nominal failure for %q", s)
		}
	}

	// 3. Literal networking 'beacon' frame passes; figurative 'beacon of reliability' fails
	literalBeacon := "IEEE 802.11 access points transmit beacon frames every 100 milliseconds to advertise network capabilities."
	repLit, err := AuditDocumentWithLevel(literalBeacon, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel literalBeacon err: %v", err)
	}
	if !repLit.Passed {
		t.Errorf("Expected literal IEEE 802.11 beacon frame to pass, got: %v", repLit.Violations)
	}

	figBeacon := "The storage engine acts as a beacon of reliability across cloud regions."
	repFig, err := AuditDocumentWithLevel(figBeacon, "rfc", LevelStandard)
	if err != nil {
		t.Fatalf("AuditDocumentWithLevel figBeacon err: %v", err)
	}
	if repFig.Passed {
		t.Errorf("Expected figurative 'a beacon of reliability' to fail Stage 1")
	}

	// 4. Modern WP:AISIGNS tells
	modernTells := []string{
		"The WAL serves as a cornerstone of crash recovery.",
		"Connection pooling plays a pivotal role in cluster throughput.",
		"Unix pipes left an enduring legacy across operating systems.",
		"Zero-copy I/O is a game-changer for packet capture.",
		"In today's fast-paced software industry, latency matters.",
		"Let's break this down step by step.",
	}
	for _, s := range modernTells {
		rep, err := AuditDocumentWithLevel(s, "essay", LevelStandard)
		if err != nil {
			t.Fatalf("AuditDocumentWithLevel modernTell err: %v", err)
		}
		if rep.Passed {
			t.Errorf("Expected Stage 1 rejection for modern AI tell %q", s)
		}
	}
}
