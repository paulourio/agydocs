package gate

import (
	"fmt"
	"math"
	"strings"
)

// AuditStage3CompositeScoring audits Stage 3: Composite Index (HVI & TPI) and overall pass/fail determination.
func AuditStage3CompositeScoring(profile ProfileConfig, level Level, metrics *QualityMetrics, violations *[]Violation) {
	hvi := 100.0
	tpi := 100.0

	addViolation := func(rule string, message string, line *int, snippet string, rec string) {
		sev := GetRuleSeverity(rule, 3, level)
		if sev == SeverityOff {
			return
		}
		*violations = append(*violations, Violation{
			Stage:          3,
			Severity:       sev,
			Rule:           rule,
			Message:        message,
			Line:           line,
			Snippet:        snippet,
			Recommendation: rec,
		})
	}

	// 1. Stage 1 lexical/structural penalty (across all strictness tiers, excluding Knuth typesetting rules)
	stage1Count := 0
	for _, v := range *violations {
		if v.Stage == 1 && !strings.HasPrefix(v.Rule, "Knuth Micro-Syntax") {
			stage1Count++
		}
	}
	if stage1Count > 0 {
		hvi -= float64(stage1Count) * 15.0
	}

	// 2. Burstiness penalty (evaluated when N_sents >= 8, matching Stage 2)
	if metrics.TotalSentences >= 8 {
		if metrics.BurstinessCV < profile.TargetBurstinessMin {
			delta := profile.TargetBurstinessMin - metrics.BurstinessCV
			hvi -= math.Min(25.0, delta*80.0)
		} else if metrics.BurstinessCV > profile.TargetBurstinessMax {
			delta := metrics.BurstinessCV - profile.TargetBurstinessMax
			hvi -= math.Min(20.0, delta*40.0)
		}
	}

	// 3. Zombie nominal penalty (evaluated when N_znom >= 2, matching Stage 2)
	if metrics.ZombieNominalsCount >= 2 && metrics.ZombieNominalsPct > profile.MaxZombieNominalsPct {
		deltaNom := metrics.ZombieNominalsPct - profile.MaxZombieNominalsPct
		hvi -= math.Min(20.0, deltaNom*10.0)
		tpi -= math.Min(30.0, deltaNom*8.0)
	}

	// 4. Em-dash saturation & punctuation balance penalties (matching Stage 2 guards)
	if metrics.EmDashesCount >= 2 && metrics.EmDashesPer100w > profile.MaxEmDashesPer100w {
		hvi -= 10.0
	}
	if metrics.EmDashesCount >= 3 && metrics.PunctuationBalanceRatio < profile.MinPunctuationBalance {
		deltaPBR := profile.MinPunctuationBalance - metrics.PunctuationBalanceRatio
		hvi -= math.Min(10.0, deltaPBR*10.0)
		tpi -= math.Min(15.0, deltaPBR*8.0)
	}

	// 5. Demonstrative anchoring penalty (evaluated when N_this >= 2, matching Stage 2)
	if metrics.SentenceInitialThisTotal >= 2 && metrics.DemonstrativeAnchoringIndex < profile.MinDemonstrativeAnchoring {
		deltaDAI := profile.MinDemonstrativeAnchoring - metrics.DemonstrativeAnchoringIndex
		hvi -= math.Min(25.0, deltaDAI*30.0)
	}

	// 6. Low-information contrastive strawman penalty
	if metrics.ContrastiveStrawmenCount > 0 {
		hvi -= math.Min(30.0, float64(metrics.ContrastiveStrawmenCount)*15.0)
	}

	// 7. Syntactic overhead penalty (evaluated when N_sents >= 3, matching Stage 2)
	if metrics.TotalSentences >= 3 && metrics.SyntacticOverhead > profile.MaxSyntacticOverhead {
		deltaOvh := metrics.SyntacticOverhead - profile.MaxSyntacticOverhead
		tpi -= math.Min(30.0, 10.0+deltaOvh*8.0)
	}

	// 8. Delayed concrete anchor penalty (evaluated when MaxConcreteAnchorLagWords != nil and TotalWords >= 150)
	if profile.MaxConcreteAnchorLagWords != nil && metrics.TotalWords >= 150 {
		limit := float64(*profile.MaxConcreteAnchorLagWords)
		effLag := -1.0
		if metrics.ConcreteAnchorLagWords != nil && *metrics.ConcreteAnchorLagWords > *profile.MaxConcreteAnchorLagWords {
			effLag = float64(*metrics.ConcreteAnchorLagWords)
		} else if metrics.ConcreteAnchorLagWords == nil && metrics.TotalWords > *profile.MaxConcreteAnchorLagWords {
			effLag = float64(metrics.TotalWords)
		}
		if effLag > limit && limit > 0 {
			ratio := (effLag - limit) / limit
			hvi -= math.Min(15.0, 5.0+10.0*ratio)
			tpi -= math.Min(25.0, 10.0+15.0*ratio)
		}
	}

	metrics.HumanVoiceIndex = math.Max(0.0, round1(hvi))
	metrics.TechnicalPrecisionIndex = math.Max(0.0, round1(tpi))

	if metrics.HumanVoiceIndex < profile.MinHVI {
		addViolation(
			"Low Human Voice Index",
			fmt.Sprintf("Human Voice Index (%.1f) is below minimum %.1f.", metrics.HumanVoiceIndex, profile.MinHVI),
			nil,
			"Composite voice score failed",
			"Address Stage 1 and Stage 2 violations to recover authentic human cadence.",
		)
	}

	if metrics.TechnicalPrecisionIndex < profile.MinTPI {
		addViolation(
			"Low Technical Precision Index",
			fmt.Sprintf("Technical Precision Index (%.1f) is below minimum %.1f.", metrics.TechnicalPrecisionIndex, profile.MinTPI),
			nil,
			"Composite precision score failed",
			"Ground assertions in exact domain primitives and concrete physical referents.",
		)
	}
}
