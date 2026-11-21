package gate

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	reZombieSuffix = regexp.MustCompile(`(?i)(?:tions?|ments?|ances?|ences?|ities|ity|olog(?:y|ies))$`)

	rePrep           = regexp.MustCompile(`(?i)\b(?:(?:of|in|for|with|on|at|by|from)\s+(?:(?:the|a|an|this|that|these|those|our|their|its)\s+)?[a-z0-9_-]+|to\s+(?:the|a|an|this|that|these|those|our|their|its|each|every|all)\s+[a-z0-9_-]+)`)
	reIntroSubClause = regexp.MustCompile(`^(?:Although|Though|Even\s+though|When|Whenever|While|Whereas|Because|Since|If|Unless|Until|After|Before|Once|Provided(?:\s+that)?|Assuming(?:\s+that)?|Given(?:\s+that)?|In|On|At|During|Under|With|Without|Despite|Through|Across|For|By)\b[^,\n]{2,160},\s+(.+)$`)
	reSubPrepVerb    = regexp.MustCompile(`^[A-Z][A-Za-z0-9_-]*(?:\s+[A-Za-z0-9_-]+){1,2}(?:\s+(?:that|which|who)(?:\s+[A-Za-z0-9_-]+){1,3})?(?:,?\s+(?:of|in|to|for|with|on|at|by|from|across|through|between|within|into|under|over)(?:\s+(?:the|a|an|this|that|these|those|each|every|all|our|their|its))?(?:\s+[A-Za-z0-9_-]+){1,2},?){2,}\s+(?:is|are|was|were|has|have|had|do|does|did|can|could|will|would|shall|should|may|might|must|[a-z]+s|write|read|run|send|receive|handle|process|execute|perform|require|preserve|maintain|guarantee|ensure|prevent|cause|produce|induce|trigger|drop|fail|halt|hold|remain|occur|depend|scale|pass|return|yield|spike)\b|^(?:The|These|Those|All|Both|Many|Several|Most|Some|Few|Our|Their)\s+[A-Za-z0-9_-]+\s+[A-Za-z0-9_-]+s(?:,?\s+(?:of|in|to|for|with|on|at|by|from|across|through|between|within|into|under|over)(?:\s+(?:the|a|an|this|that|these|those|each|every|all|our|their|its))?(?:\s+[A-Za-z0-9_-]+){1,2},?)+\s+(?:are|were|have|had|do|can|could|will|would|shall|should|may|might|must|write|read|run|send|receive|handle|process|execute|perform|require|preserve|maintain|guarantee|ensure|prevent|cause|produce|induce|trigger|drop|fail|halt|hold|remain|occur|depend|scale|pass|return|yield|spike)\b`)
	reSubVerb        = regexp.MustCompile(`^[A-Z][A-Za-z0-9_-]*\s+(?:(?:of|in|for|with)\s+[A-Za-z0-9_-]+\s+)*([A-Za-z0-9_-]+)\s+(?:is|are|was|were|has|have|had|[a-z]+s)\b`)

	reThisPrefix         = regexp.MustCompile("^\\s*[`*_~\"“‘']*([Tt]his|[Tt]hese)\\b(.*)$")
	reUnanchPunct        = regexp.MustCompile(`^(?:[,.;:?!—–-]|\s+(?:—|–|--))`)
	reDAIToken           = regexp.MustCompile(`[\p{L}\p{N}](?:[\p{L}\p{N}_()-]*[\p{L}\p{N})])?`)
	reContrastiveReframe = regexp.MustCompile(`(?i)\b(?:(?:it(?:['’]s|\s+is)?\s+not|it\s+isn['’]t|isn['’]t|aren['’]t|wasn['’]t|weren['’]t|are\s+not|is\s+not|was\s+not|were\s+not)(?:\s+(?:just|merely|simply|only|about))?|not\s+(?:just|merely|simply|only|about)|does\s+not\s+guarantee|doesn['’]t\s+guarantee)\s+([^.?!;—\n]{1,80}?)\s*(?:(?:\b(?:but\s+(?:also|rather|instead)?|rather|instead|it(?:['’]s|\s+is)\s+about|it\s+guarantees)\b)|(?:[;,]|—|--)\s*(?:they(?:['’]re|\s+are)|it(?:['’]s|\s+is)(?:\s+about)?|rather|instead))\s+([^.?!;\n]{1,80}?)(?:[.;\n]|$)`)

	trivialPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\btyping\b`),
		regexp.MustCompile(`(?i)\bstaring\b`),
		regexp.MustCompile(`(?i)\bsimple\s+(?:matter|task|detail|trick|magic|syntax(?:\s+parsing)?)\b`),
		regexp.MustCompile(`(?i)\bjust\s+(?:about|a\s+matter|an?\s+exercise|a\s+tool|magic|a\s+buzzword)\b`),
		regexp.MustCompile(`(?i)\braw speed\b`),
		regexp.MustCompile(`(?i)\bluck\b`),
		regexp.MustCompile(`(?i)\bmagic\b`),
		regexp.MustCompile(`(?i)\bdrawing boxes\b`),
		regexp.MustCompile(`(?i)\bmemorizing\b`),
		regexp.MustCompile(`(?i)\bwriting lines of code\b`),
		regexp.MustCompile(`(?i)\bdecorative\b`),
		regexp.MustCompile(`(?i)\bornament(?:ation)?\b`),
		regexp.MustCompile(`(?i)\bdecoration\b`),
		regexp.MustCompile(`(?i)\bcosmetic\b`),
		regexp.MustCompile(`(?i)\bwindow\s+dressing\b`),
		regexp.MustCompile(`(?i)\bfancy\b`),
		regexp.MustCompile(`(?i)\bfluff\b`),
	}
)

func round2(val float64) float64 {
	return math.Round(val*100.0) / 100.0
}

func round1(val float64) float64 {
	return math.Round(val*10.0) / 10.0
}

func capitalizeFirstRune(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	r, sz := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[sz:]
}

func estimateMainClauseSVD(s string) float64 {
	if subVerb := reSubPrepVerb.FindString(s); subVerb != "" {
		return float64(len(strings.Fields(subVerb)))
	}
	if subVerb := reSubVerb.FindString(s); subVerb != "" {
		return float64(len(strings.Fields(subVerb)))
	}
	return 2.0
}

// estimateSentenceSVD estimates subject-verb distance while accounting for introductory
// subordinate or prepositional clauses so prepending a dependent clause never lowers SVD.
func estimateSentenceSVD(s string) float64 {
	st := strings.TrimSpace(s)
	if m := reIntroSubClause.FindStringSubmatch(st); len(m) > 1 {
		commaIdx := strings.Index(st, ",")
		prefixWords := 0
		if commaIdx > 0 {
			prefixWords = len(strings.Fields(st[:commaIdx]))
		}
		mainClause := capitalizeFirstRune(m[1])
		mainSVD := estimateMainClauseSVD(mainClause)
		return mainSVD + 0.5*float64(prefixWords)
	}
	return estimateMainClauseSVD(st)
}

func isInStemMap(wLower string, m map[string]bool) bool {
	if m[wLower] {
		return true
	}
	if strings.HasSuffix(wLower, "ities") && m[wLower[:len(wLower)-5]+"ity"] {
		return true
	}
	if strings.HasSuffix(wLower, "ies") && len(wLower) > 3 && m[wLower[:len(wLower)-3]+"y"] {
		return true
	}
	if strings.HasSuffix(wLower, "s") && m[wLower[:len(wLower)-1]] {
		return true
	}
	return strings.HasSuffix(wLower, "es") && m[wLower[:len(wLower)-2]]
}

// IsValidDomainNoun checks if a word or its singular form is an accepted domain technical primitive
// or non-zombie verb/common stem.
func IsValidDomainNoun(word string) bool {
	wLower := strings.ToLower(word)
	return isInStemMap(wLower, ValidDomainTechnicalNouns) || isInStemMap(wLower, NonZombieVerbAndCommonStems)
}

// IsZombieNominal detects bureaucratic action-obscuring nominalizations in singular and plural forms.
func IsZombieNominal(word string) bool {
	wLower := strings.ToLower(word)
	if strings.Contains(wLower, "_") {
		return false
	}
	if strings.Contains(wLower, "-") {
		parts := strings.Split(wLower, "-")
		return IsZombieNominal(parts[len(parts)-1])
	}
	if len(wLower) < 6 || IsValidDomainNoun(wLower) {
		return false
	}
	return reZombieSuffix.MatchString(wLower)
}

func countColons(cleanedProse string) int {
	count := 0
	n := len(cleanedProse)
	for i := 0; i < n; i++ {
		if cleanedProse[i] == ':' {
			prevIsColon := (i > 0 && cleanedProse[i-1] == ':')
			nextIsColon := (i+1 < n && cleanedProse[i+1] == ':')
			if !prevIsColon && !nextIsColon {
				count++
			}
		}
	}
	return count
}

// reMathDash strips genuine mathematical/OCR subtraction and structural section-header dashes
// while preserving spaced and unspaced prose em-dashes ("word — word", "word—word", "it—and").
var reMathDash = regexp.MustCompile(`(?mi)(?:\b(?:Chapter|Appendix|Section|Part)\s+[A-Za-z0-9.]+\s*—|—\s*(?:\d+[a-z]*\s+ed\.|dc\d+)|—\s*>|[|«]\s*—|—\s*[|»]|—\s*—|\b\d+\s*—\s*\d+\b|\b\d+\s*—|(?:^|[\s=<>(+\-*/\[\],])—\s*(?:\d+|\\[a-zA-Z]+)|[=+\-*/<>≤≥≠]\s*—|—\s*[=+\-*/<>≤≥≠]|[\[\(]\s*—|—\s*[\]\)]|\)\s*—|—\s*[\(\[]|(?:^|[\s(\[{,=])(?:[A-Za-z]|\\[a-zA-Z]+)'?\s*—\s*(?:[A-Za-z](?:[\s)\]},.;:?!]|$)|\\[a-zA-Z]+))`)

func countEmDashes(prose string) (int, int) {
	cleanForEm := reMathDash.ReplaceAllString(prose, " - ")
	unicodeEm := strings.Count(cleanForEm, "—")
	asciiEm := 0
	n := len(prose)
	for i := 0; i < n; {
		if prose[i] != '-' {
			i++
			continue
		}
		end := i
		for end < n && prose[end] == '-' {
			end++
		}
		runLen := end - i
		if runLen == 2 || runLen == 3 {
			hasLeftSpace := false
			var leftRune rune
			if i > 0 {
				leftRune, _ = utf8.DecodeLastRuneInString(prose[:i])
				hasLeftSpace = unicode.IsSpace(leftRune)
			}

			hasRightSpace := false
			var rightRune rune
			if end < n {
				rightRune, _ = utf8.DecodeRuneInString(prose[end:])
				hasRightSpace = unicode.IsSpace(rightRune)
			}

			if hasLeftSpace && hasRightSpace {
				asciiEm++
			} else if !hasLeftSpace && !hasRightSpace && i > 0 && end < n {
				// Numeric ranges like "10--20" are TeX en-dashes, not em-dashes.
				if runLen == 2 && unicode.IsDigit(leftRune) && unicode.IsDigit(rightRune) {
					i = end
					continue
				}
				leftOk := unicode.IsLetter(leftRune) || unicode.IsDigit(leftRune) || strings.ContainsRune(",;\"'”’", leftRune)
				rightOk := unicode.IsLetter(rightRune) || unicode.IsDigit(rightRune) || strings.ContainsRune("\"'“‘", rightRune)
				if leftOk && rightOk {
					asciiEm++
				}
			}
		}
		i = end
	}
	return unicodeEm, asciiEm
}

var nonNounFollowers = map[string]bool{
	"a": true, "an": true, "the": true, "this": true, "that": true, "these": true, "those": true,
	"in": true, "on": true, "at": true, "to": true, "for": true, "of": true, "with": true, "by": true, "from": true,
	"into": true, "onto": true, "upon": true, "as": true, "if": true, "when": true, "while": true, "because": true,
	"and": true, "or": true, "during": true, "across": true, "through": true, "under": true, "over": true,
}

func evaluateSentenceInitialDemonstrative(s string) (isDem bool, isAnchored bool) {
	sClean := StripMarkdownLinksKeepLabel(s)
	m := reThisPrefix.FindStringSubmatch(sClean)
	if len(m) < 3 || m[1] == "" {
		return false, false
	}
	demLower := strings.ToLower(m[1])
	rest := strings.TrimLeft(m[2], "`*_~\"”’'")
	if rest == "" || reUnanchPunct.MatchString(rest) {
		return true, false
	}

	// Skip inline math modifiers such as "This $O(N)$ algorithm" so the head noun is inspected
	rest = MaskInlineMath(rest)
	restTrimmed := strings.TrimSpace(rest)
	if restTrimmed == "" || reUnanchPunct.MatchString(restTrimmed) {
		return true, false
	}

	tokMatches := reDAIToken.FindAllString(restTrimmed, 3)
	if len(tokMatches) == 0 {
		return true, false
	}

	rawFollower := tokMatches[0]
	follower := strings.ToLower(rawFollower)
	secondWord := ""
	if len(tokMatches) > 1 {
		secondWord = strings.ToLower(tokMatches[1])
	}
	thirdWord := ""
	if len(tokMatches) > 2 {
		thirdWord = strings.ToLower(tokMatches[2])
	}

	firstRune, _ := utf8.DecodeRuneInString(rawFollower)
	isCapitalizedFollower := unicode.IsUpper(firstRune)
	if isCapitalizedFollower || !UnanchoredThisFollowers[follower] {
		return true, true
	}
	if demLower == "this" && follower == "result" && secondWord != "in" && secondWord != "from" {
		return true, true
	}
	if demLower == "these" && follower == "results" {
		return true, true
	}
	if strings.HasSuffix(follower, "ly") && secondWord != "" && thirdWord != "" &&
		!UnanchoredThisFollowers[secondWord] && !UnanchoredThisFollowers[thirdWord] &&
		(demLower != "this" || !strings.HasSuffix(secondWord, "s")) &&
		!nonNounFollowers[thirdWord] {
		return true, true
	}
	return true, false
}

// AuditStage2ToleranceBands audits Stage 2: Multi-metric tolerance bands (burstiness, overhead, nominals, anchoring).
func AuditStage2ToleranceBands(
	lines []string,
	prose string,
	sentences []string,
	words []string,
	profile ProfileConfig,
	level Level,
	metrics *QualityMetrics,
	violations *[]Violation,
) {
	addViolation := func(rule string, message string, line *int, snippet string, rec string) {
		sev := GetRuleSeverity(rule, 2, level)
		if sev == SeverityOff {
			return
		}
		*violations = append(*violations, Violation{
			Stage:          2,
			Severity:       sev,
			Rule:           rule,
			Message:        message,
			Line:           line,
			Snippet:        snippet,
			Recommendation: rec,
		})
	}
	metrics.TotalWords = len(words)
	metrics.TotalSentences = len(sentences)

	if metrics.TotalWords == 0 || metrics.TotalSentences == 0 {
		return
	}

	// 1. Burstiness (Sentence Length Coefficient of Variation)
	sentenceLens := make([]int, 0, len(sentences))
	for _, s := range sentences {
		wCount := len(TokenizeWords(CleanProseForWordCount(s)))
		if wCount > 0 {
			sentenceLens = append(sentenceLens, wCount)
		}
	}
	metrics.TotalSentences = len(sentenceLens)
	if metrics.TotalSentences == 0 {
		return
	}

	if len(sentenceLens) > 0 {
		var sum float64
		for _, l := range sentenceLens {
			sum += float64(l)
		}
		metrics.MeanSentenceLength = sum / float64(len(sentenceLens))

		if len(sentenceLens) > 1 {
			var variance float64
			for _, l := range sentenceLens {
				diff := float64(l) - metrics.MeanSentenceLength
				variance += diff * diff
			}
			metrics.SentenceLengthStd = math.Sqrt(variance / float64(len(sentenceLens)-1))
		} else {
			metrics.SentenceLengthStd = 0.0
		}

		if metrics.MeanSentenceLength > 0 {
			metrics.BurstinessCV = metrics.SentenceLengthStd / metrics.MeanSentenceLength
		}
	}

	if len(sentenceLens) >= 8 {
		if metrics.BurstinessCV < profile.TargetBurstinessMin {
			addViolation(
				"Low Burstiness (Metronomic Uniformity)",
				fmt.Sprintf("Sentence length CV (%.3f) is below minimum %.2f.", metrics.BurstinessCV, profile.TargetBurstinessMin),
				nil,
				fmt.Sprintf("Mean sentence length: %.1f words (std: %.1f)", metrics.MeanSentenceLength, metrics.SentenceLengthStd),
				"Vary sentence length aggressively. Mix short punchy statements (3-6 words) with compound sentences.",
			)
		} else if metrics.BurstinessCV > profile.TargetBurstinessMax {
			addViolation(
				"Excessive Burstiness (Fragmented / Run-On)",
				fmt.Sprintf("Sentence length CV (%.3f) exceeds maximum %.2f.", metrics.BurstinessCV, profile.TargetBurstinessMax),
				nil,
				fmt.Sprintf("Mean sentence length: %.1f words (std: %.1f)", metrics.MeanSentenceLength, metrics.SentenceLengthStd),
				"Rebalance sentences; break run-on sentences and unify fragmented dependent clauses.",
			)
		}
	}

	// 2. Syntactic Overhead (Subject-Verb Distance & Prepositional Depth)
	svdEstimates := make([]float64, 0, len(sentences))
	ppdMax := 0
	ppdSum := 0
	for _, s := range sentences {
		prepMatches := rePrep.FindAllString(s, -1)
		ppdSum += len(prepMatches)
		if len(prepMatches) > ppdMax {
			ppdMax = len(prepMatches)
		}
		svdEstimates = append(svdEstimates, estimateSentenceSVD(s))
	}

	meanSVD := 2.0
	if len(svdEstimates) > 0 {
		var sum float64
		for _, v := range svdEstimates {
			sum += v
		}
		meanSVD = sum / float64(len(svdEstimates))
	}
	meanPPD := 0.0
	if len(sentences) > 0 {
		meanPPD = float64(ppdSum) / float64(len(sentences))
	}
	metrics.SyntacticOverhead = round2(0.6*meanSVD + 0.8*meanPPD + 1.0)

	if len(sentences) >= 3 && metrics.SyntacticOverhead > profile.MaxSyntacticOverhead {
		addViolation(
			"Syntactic Memory Overhead (DLT Violation)",
			fmt.Sprintf("Syntactic overhead (%.2f) exceeds profile limit (%.1f).", metrics.SyntacticOverhead, profile.MaxSyntacticOverhead),
			nil,
			fmt.Sprintf("Mean SVD: %.1f, Mean PPD: %.1f (Max PPD: %d)", meanSVD, meanPPD, ppdMax),
			"Shorten distance between grammatical subject and finite verb. Eliminate prepositional chains.",
		)
	}

	// 3. Zombie Nominalizations (excluding valid domain nouns, inline code, math, and URLs)
	proseForNominals := StripMarkdownLinksKeepLabel(prose)
	proseForNominals = MaskURLs(proseForNominals)
	proseForNominals = MaskInlineCode(proseForNominals)
	proseForNominals = MaskInlineMath(proseForNominals)
	nominalCandidates := TokenizeWords(proseForNominals)

	nominals := make([]string, 0)
	for _, w := range nominalCandidates {
		if IsZombieNominal(w) {
			nominals = append(nominals, w)
		}
	}

	metrics.ZombieNominalsCount = len(nominals)
	metrics.ZombieNominalsPct = round2((float64(len(nominals)) / float64(metrics.TotalWords)) * 100.0)

	if metrics.ZombieNominalsCount >= 2 && metrics.ZombieNominalsPct > profile.MaxZombieNominalsPct {
		seen := make(map[string]bool)
		sampleNoms := make([]string, 0, 5)
		for _, w := range nominals {
			if !seen[w] {
				seen[w] = true
				sampleNoms = append(sampleNoms, w)
				if len(sampleNoms) == 5 {
					break
				}
			}
		}
		addViolation(
			"Excessive Zombie Nominals",
			fmt.Sprintf("Zombie nominal density (%.2f%%) exceeds profile limit (%.1f%%). Found: %v", metrics.ZombieNominalsPct, profile.MaxZombieNominalsPct, sampleNoms),
			nil,
			fmt.Sprintf("%d nominals across %d words", len(nominals), metrics.TotalWords),
			"Convert bureaucratic nouns into active verbs and concrete actors.",
		)
	}

	// 4. Em-Dash Overuse & Punctuation Balance
	cleanedProse := MaskURLs(StripMarkdownLinksKeepLabel(prose))
	cleanedProse = MaskInlineCode(cleanedProse)
	cleanedProse = MaskInlineMath(cleanedProse)
	unicodeEm, asciiEm := countEmDashes(cleanedProse)
	emDashes := unicodeEm + asciiEm
	colons := countColons(cleanedProse)
	semicolons := strings.Count(cleanedProse, ";")

	metrics.EmDashesCount = emDashes
	metrics.ColonsCount = colons
	metrics.SemicolonsCount = semicolons
	metrics.EmDashesPer100w = round2((float64(emDashes) / float64(metrics.TotalWords)) * 100.0)
	metrics.PunctuationBalanceRatio = round2(float64(colons+semicolons) / float64(emDashes+1))

	if emDashes >= 2 && metrics.EmDashesPer100w > profile.MaxEmDashesPer100w {
		addViolation(
			"Em-Dash Saturation",
			fmt.Sprintf("Em-dash rate (%.2f/100w) exceeds limit (%.2f/100w).", metrics.EmDashesPer100w, profile.MaxEmDashesPer100w),
			nil,
			fmt.Sprintf("%d em-dashes found", emDashes),
			"Replace em-dashes with semicolons, parentheses, or periods.",
		)
	}

	if emDashes >= 3 && metrics.PunctuationBalanceRatio < profile.MinPunctuationBalance {
		addViolation(
			"Punctuation Imbalance",
			fmt.Sprintf("Punctuation balance ratio (%.2f) is below minimum (%.1f).", metrics.PunctuationBalanceRatio, profile.MinPunctuationBalance),
			nil,
			fmt.Sprintf("%d colons, %d semicolons vs %d em-dashes", colons, semicolons, emDashes),
			"Meter complex clauses with colons and semicolons rather than breathy em-dashes.",
		)
	}

	// 5. Demonstrative Anchoring Index (DAI)
	thisTotal := 0
	thisAnchored := 0
	for _, s := range sentences {
		isDem, anchored := evaluateSentenceInitialDemonstrative(s)
		if isDem {
			thisTotal++
			if anchored {
				thisAnchored++
			}
		}
	}

	metrics.SentenceInitialThisTotal = thisTotal
	metrics.SentenceInitialThisAnchored = thisAnchored
	if thisTotal > 0 {
		metrics.DemonstrativeAnchoringIndex = round2(float64(thisAnchored) / float64(thisTotal))
	} else {
		metrics.DemonstrativeAnchoringIndex = 1.0
	}

	if thisTotal >= 2 && metrics.DemonstrativeAnchoringIndex < profile.MinDemonstrativeAnchoring {
		addViolation(
			"Unanchored Demonstrative Pronouns",
			fmt.Sprintf("Demonstrative Anchoring Index (%.2f) is below target (%.2f).", metrics.DemonstrativeAnchoringIndex, profile.MinDemonstrativeAnchoring),
			nil,
			fmt.Sprintf("%d/%d sentence-initial 'This/These' are anchored to explicit nouns.", thisAnchored, thisTotal),
			"Always attach a concrete governing noun: 'This invariant...', 'This latency...', 'This result...'",
		)
	}

	// 6. Contrastive Reframes Analysis (Information Gain)
	totalReframes := 0
	totalStrawmen := 0
	for _, s := range sentences {
		sClean := MaskInlineCode(s)
		reframeMatches := reContrastiveReframe.FindAllStringSubmatch(sClean, -1)
		totalReframes += len(reframeMatches)
		for _, m := range reframeMatches {
			if len(m) > 2 {
				// Correlative conjunction check: "not only ... but also ..." is additive, not a contrastive strawman
				lowerM := strings.ToLower(m[0])
				if strings.Contains(lowerM, "not only") && strings.Contains(lowerM, "but also") {
					continue
				}
				xClause := m[1]
				yClause := m[2]
				isTrivial := false
				for _, pat := range trivialPatterns {
					if pat.MatchString(xClause) {
						isTrivial = true
						break
					}
				}
				if isTrivial {
					totalStrawmen++
					addViolation(
						"Low-Information Contrastive Strawman",
						"Detected trivial contrastive reframe ('Not X, but Y') with zero information gain.",
						nil,
						fmt.Sprintf("Clause X: '%s' -> Clause Y: '%s'", strings.TrimSpace(xClause), strings.TrimSpace(yClause)),
						"Cut the 'Not X' strawman and state assertion Y directly.",
					)
				}
			}
		}
	}
	metrics.ContrastiveReframesCount = totalReframes
	metrics.ContrastiveStrawmenCount = totalStrawmen

	// 7. Concrete Anchor Lag
	if profile.MaxConcreteAnchorLagWords != nil {
		metrics.ConcreteAnchorLagWords = ComputeAnchorLag(lines)
		if metrics.TotalWords >= 150 {
			if metrics.ConcreteAnchorLagWords != nil && *metrics.ConcreteAnchorLagWords > *profile.MaxConcreteAnchorLagWords {
				addViolation(
					"Delayed Concrete Anchor",
					fmt.Sprintf("Concrete anchor lag (%d words) exceeds profile limit (%d words).", *metrics.ConcreteAnchorLagWords, *profile.MaxConcreteAnchorLagWords),
					nil,
					"Preamble length before first code fence or table",
					fmt.Sprintf("Introduce a concrete code example or data schema within the first %d words.", *profile.MaxConcreteAnchorLagWords),
				)
			} else if metrics.ConcreteAnchorLagWords == nil && metrics.TotalWords > *profile.MaxConcreteAnchorLagWords {
				addViolation(
					"Delayed Concrete Anchor",
					fmt.Sprintf("No concrete anchor found in %d-word document (profile limit: %d words).", metrics.TotalWords, *profile.MaxConcreteAnchorLagWords),
					nil,
					"Document lacks code fences, tables, or display equations",
					fmt.Sprintf("Introduce a concrete code example, table, or equation within the first %d words.", *profile.MaxConcreteAnchorLagWords),
				)
			}
		}
	}
}
