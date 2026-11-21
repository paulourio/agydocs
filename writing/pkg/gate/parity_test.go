package gate

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// TestImmutableProfileFixtureMetricRegression verifies deterministic metric parity
// across frozen testdata/ fixtures covering all six register profiles. Live repository
// documents are checked separately for strict pass/fail compliance without brittle
// exact-word-count coupling.
func TestImmutableProfileFixtureMetricRegression(t *testing.T) {
	fixtures := []struct {
		file    string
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
			file:    "rfc.md",
			profile: "rfc",
			words:   91,
			sents:   7,
			cv:      0.395,
			ovh:     2.91,
			zmCount: 0,
			zmPct:   0.00,
			em:      0,
			pbr:     0.00,
			lag:     intPtr(30),
		},
		{
			file:    "paper.md",
			profile: "paper",
			words:   126,
			sents:   8,
			cv:      0.405,
			ovh:     2.68,
			zmCount: 0,
			zmPct:   0.00,
			em:      0,
			pbr:     1.00,
			lag:     nil,
		},
		{
			file:    "essay.md",
			profile: "essay",
			words:   105,
			sents:   8,
			cv:      0.424,
			ovh:     3.36,
			zmCount: 1,
			zmPct:   0.95,
			em:      0,
			pbr:     1.00,
			lag:     intPtr(42),
		},
		{
			file:    "tutorial.md",
			profile: "tutorial",
			words:   87,
			sents:   7,
			cv:      0.383,
			ovh:     3.44,
			zmCount: 0,
			zmPct:   0.00,
			em:      0,
			pbr:     0.00,
			lag:     intPtr(28),
		},
		{
			file:    "chat.md",
			profile: "chat",
			words:   69,
			sents:   6,
			cv:      0.360,
			ovh:     2.90,
			zmCount: 0,
			zmPct:   0.00,
			em:      0,
			pbr:     0.00,
			lag:     nil,
		},
		{
			file:    "briefing.md",
			profile: "briefing",
			words:   117,
			sents:   10,
			cv:      0.358,
			ovh:     2.89,
			zmCount: 0,
			zmPct:   0.00,
			em:      0,
			pbr:     8.00,
			lag:     nil,
		},
	}

	for _, fx := range fixtures {
		t.Run(fx.file, func(t *testing.T) {
			path := filepath.Join("testdata", fx.file)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("Failed to read %s: %v", path, err)
			}
			rep, err := AuditDocumentWithLevel(string(content), fx.profile, LevelStrict)
			if err != nil {
				t.Fatalf("AuditDocumentWithLevel failed for %s: %v", fx.file, err)
			}
			if !rep.Passed {
				for _, v := range rep.Violations {
					t.Errorf("Unexpected violation in %s: %s - %s", fx.file, v.Rule, v.Message)
				}
			}

			m := rep.Metrics
			if m.TotalWords != fx.words {
				t.Errorf("%s: words = %d, want %d", fx.file, m.TotalWords, fx.words)
			}
			if m.TotalSentences != fx.sents {
				t.Errorf("%s: sentences = %d, want %d", fx.file, m.TotalSentences, fx.sents)
			}
			if math.Abs(m.BurstinessCV-fx.cv) > 0.005 {
				t.Errorf("%s: burstiness CV = %.3f, want %.3f", fx.file, m.BurstinessCV, fx.cv)
			}
			if math.Abs(m.SyntacticOverhead-fx.ovh) > 0.01 {
				t.Errorf("%s: syntactic overhead = %.2f, want %.2f", fx.file, m.SyntacticOverhead, fx.ovh)
			}
			if m.ZombieNominalsCount != fx.zmCount {
				t.Errorf("%s: zombie nominals count = %d, want %d", fx.file, m.ZombieNominalsCount, fx.zmCount)
			}
			if math.Abs(m.ZombieNominalsPct-fx.zmPct) > 0.01 {
				t.Errorf("%s: zombie nominals pct = %.2f, want %.2f", fx.file, m.ZombieNominalsPct, fx.zmPct)
			}
			if m.EmDashesCount != fx.em {
				t.Errorf("%s: em dashes = %d, want %d", fx.file, m.EmDashesCount, fx.em)
			}
			if math.Abs(m.PunctuationBalanceRatio-fx.pbr) > 0.01 {
				t.Errorf("%s: punctuation balance ratio = %.2f, want %.2f", fx.file, m.PunctuationBalanceRatio, fx.pbr)
			}
			if fx.lag != nil {
				if m.ConcreteAnchorLagWords == nil || *m.ConcreteAnchorLagWords != *fx.lag {
					val := "<nil>"
					if m.ConcreteAnchorLagWords != nil {
						val = fmt.Sprintf("%d", *m.ConcreteAnchorLagWords)
					}
					t.Errorf("%s: lag = %s, want %d", fx.file, val, *fx.lag)
				}
			} else if m.ConcreteAnchorLagWords != nil {
				t.Errorf("%s: lag = %v, want nil", fx.file, *m.ConcreteAnchorLagWords)
			}
			if m.HumanVoiceIndex != 100.0 {
				t.Errorf("%s: HVI = %.1f, want 100.0", fx.file, m.HumanVoiceIndex)
			}
			if m.TechnicalPrecisionIndex != 100.0 {
				t.Errorf("%s: TPI = %.1f, want 100.0", fx.file, m.TechnicalPrecisionIndex)
			}
		})
	}
}
