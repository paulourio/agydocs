package gate

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestAll9MarkdownFilesPassWithParity(t *testing.T) {
	docs := []struct {
		relPath string
		profile string
		words   int
		sents   int
		cv      float64
		ovh     float64
		zmCount int
		zmPct   float64
		em      int
		pbr     float64
		lag     *int
	}{
		{
			relPath: "references/scientific_papers.md",
			profile: "paper",
			words:   1061,
			sents:   57,
			cv:      0.568,
			ovh:     3.09,
			zmCount: 13,
			zmPct:   1.23,
			em:      0,
			pbr:     41.00,
			lag:     nil,
		},
		{
			relPath: "references/technical_systems.md",
			profile: "rfc",
			words:   672,
			sents:   34,
			cv:      0.449,
			ovh:     3.04,
			zmCount: 3,
			zmPct:   0.45,
			em:      0,
			pbr:     29.00,
			lag:     intPtr(53),
		},
		{
			relPath: "references/guides_tutorials.md",
			profile: "tutorial",
			words:   381,
			sents:   22,
			cv:      0.600,
			ovh:     2.94,
			zmCount: 3,
			zmPct:   0.79,
			em:      0,
			pbr:     13.00,
			lag:     intPtr(49),
		},
		{
			relPath: "references/conversational_pairing.md",
			profile: "chat",
			words:   502,
			sents:   34,
			cv:      0.468,
			ovh:     3.06,
			zmCount: 3,
			zmPct:   0.60,
			em:      0,
			pbr:     18.00,
			lag:     nil,
		},
		{
			relPath: "references/briefing_format.md",
			profile: "briefing",
			words:   238,
			sents:   17,
			cv:      0.480,
			ovh:     2.87,
			zmCount: 1,
			zmPct:   0.42,
			em:      0,
			pbr:     8.00,
			lag:     nil,
		},
		{
			relPath: "SKILL.md",
			profile: "essay",
			words:   802,
			sents:   45,
			cv:      0.652,
			ovh:     2.76,
			zmCount: 2,
			zmPct:   0.25,
			em:      0,
			pbr:     30.00,
			lag:     intPtr(131),
		},
		{
			relPath: "references/global_guidance.md",
			profile: "essay",
			words:   1523,
			sents:   77,
			cv:      0.611,
			ovh:     2.92,
			zmCount: 13,
			zmPct:   0.85,
			em:      3,
			pbr:     18.00,
			lag:     intPtr(184),
		},
		{
			relPath: "resources/anti_patterns_catalog.md",
			profile: "essay",
			words:   299,
			sents:   25,
			cv:      0.411,
			ovh:     3.12,
			zmCount: 1,
			zmPct:   0.33,
			em:      0,
			pbr:     7.00,
			lag:     intPtr(63),
		},
		{
			relPath: "resources/metric_cheat_sheet.md",
			profile: "rfc",
			words:   758,
			sents:   42,
			cv:      0.579,
			ovh:     2.90,
			zmCount: 6,
			zmPct:   0.79,
			em:      0,
			pbr:     43.00,
			lag:     intPtr(73),
		},
		{
			relPath: "examples/before_after_transformations.md",
			profile: "essay",
			words:   656,
			sents:   47,
			cv:      0.466,
			ovh:     2.80,
			zmCount: 4,
			zmPct:   0.61,
			em:      0,
			pbr:     23.00,
			lag:     intPtr(24),
		},
	}

	for _, d := range docs {
		t.Run(d.relPath, func(t *testing.T) {
			path := filepath.Join("../..", d.relPath)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("Failed to read %s: %v", path, err)
			}
			rep, err := AuditDocumentWithLevel(string(content), d.profile, LevelStrict)
			if err != nil {
				t.Fatalf("AuditDocumentWithLevel failed for %s: %v", d.relPath, err)
			}

			if !rep.Passed {
				for _, v := range rep.Violations {
					t.Errorf("Unexpected violation in %s: %s - %s", d.relPath, v.Rule, v.Message)
				}
			}

			m := rep.Metrics
			if m.TotalWords != d.words {
				t.Errorf("%s: words = %d, want %d", d.relPath, m.TotalWords, d.words)
			}
			if m.TotalSentences != d.sents {
				t.Errorf("%s: sentences = %d, want %d", d.relPath, m.TotalSentences, d.sents)
			}
			if math.Abs(m.BurstinessCV-d.cv) > 0.005 {
				t.Errorf("%s: burstiness CV = %.3f, want %.3f", d.relPath, m.BurstinessCV, d.cv)
			}
			if math.Abs(m.SyntacticOverhead-d.ovh) > 0.01 {
				t.Errorf("%s: syntactic overhead = %.2f, want %.2f", d.relPath, m.SyntacticOverhead, d.ovh)
			}
			if m.ZombieNominalsCount != d.zmCount {
				t.Errorf("%s: zombie nominals count = %d, want %d", d.relPath, m.ZombieNominalsCount, d.zmCount)
			}
			if math.Abs(m.ZombieNominalsPct-d.zmPct) > 0.01 {
				t.Errorf("%s: zombie nominals pct = %.2f, want %.2f", d.relPath, m.ZombieNominalsPct, d.zmPct)
			}
			if m.EmDashesCount != d.em {
				t.Errorf("%s: em dashes = %d, want %d", d.relPath, m.EmDashesCount, d.em)
			}
			if math.Abs(m.PunctuationBalanceRatio-d.pbr) > 0.01 {
				t.Errorf("%s: punctuation balance ratio = %.2f, want %.2f", d.relPath, m.PunctuationBalanceRatio, d.pbr)
			}
			if d.lag != nil {
				if m.ConcreteAnchorLagWords == nil || *m.ConcreteAnchorLagWords != *d.lag {
					val := "<nil>"
					if m.ConcreteAnchorLagWords != nil {
						val = fmt.Sprintf("%d", *m.ConcreteAnchorLagWords)
					}
					t.Errorf("%s: lag = %s, want %d", d.relPath, val, *d.lag)
				}
			} else {
				if m.ConcreteAnchorLagWords != nil {
					t.Errorf("%s: lag = %v, want nil", d.relPath, *m.ConcreteAnchorLagWords)
				}
			}

			if m.HumanVoiceIndex != 100.0 {
				t.Errorf("%s: HVI = %.1f, want 100.0", d.relPath, m.HumanVoiceIndex)
			}
			if m.TechnicalPrecisionIndex != 100.0 {
				t.Errorf("%s: TPI = %.1f, want 100.0", d.relPath, m.TechnicalPrecisionIndex)
			}
		})
	}
}

func TestAllBenchmarksAndNewReferencesPassQualityGate(t *testing.T) {
	docs := []struct {
		relPath string
		profile string
	}{
		{relPath: "README.md", profile: "rfc"},
		{relPath: "README.md", profile: "essay"},
		{relPath: "references/briefing_format.md", profile: "briefing"},
		{relPath: "references/conversational_pairing.md", profile: "chat"},
		{relPath: "benchmarks/rfc_kernel_bypass.md", profile: "rfc"},
		{relPath: "benchmarks/paper_async_fixed_point.md", profile: "paper"},
		{relPath: "benchmarks/tutorial_lockfree_spsc.md", profile: "tutorial"},
		{relPath: "benchmarks/essay_leaky_abstractions.md", profile: "essay"},
		{relPath: "benchmarks/chat_socket_starvation.md", profile: "chat"},
		{relPath: "benchmarks/briefing_incident_summary.md", profile: "briefing"},
	}

	for _, d := range docs {
		t.Run(d.relPath+"_"+d.profile, func(t *testing.T) {
			path := filepath.Join("../..", d.relPath)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("Failed to read %s: %v", path, err)
			}
			rep, err := AuditDocumentWithLevel(string(content), d.profile, LevelStrict)
			if err != nil {
				t.Fatalf("AuditDocumentWithLevel failed for %s: %v", d.relPath, err)
			}
			if !rep.Passed {
				for _, v := range rep.Violations {
					t.Errorf("Unexpected violation in %s (%s): %s - %s", d.relPath, d.profile, v.Rule, v.Message)
				}
			}
		})
	}
}
