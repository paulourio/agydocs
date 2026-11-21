package gate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	reDomainLaundry        = regexp.MustCompile(`(?i)(?:^|[.?!]\s+)In\s+([a-zA-Z\s]{3,25}),\s+([a-zA-Z\s]{3,25}),\s+(?:[a-zA-Z\s]{3,25},\s+)*and\s+([a-zA-Z\s]{3,25}),`)
	reKnuthMath            = regexp.MustCompile(`^(\$[^\$]+\$)(?:[*_~]*(?:\s+|$))`)
	reAdjacentCand         = regexp.MustCompile(`\$[^\$]+\$(?:,\s*|\s+)\$[^\$]+\$`)
	reAdjacentExcl         = regexp.MustCompile(`^(?:\s*,\s*(?:and|or|etc\.)\b|\s+(?:and|or|etc\.)\b|\s*[\)\]\}”"]|\s*,\s*(?:\$|\\dots|\.\.\.|[\x{0370}-\x{03FF}\x{2100}-\x{214F}])|\s+(?:times|in|be|agree)\b|\s*[=><≤≥≠≡∈∉⊆⊇⊂⊃~≈←→↔⇒⇐⇔])`)
	reAsciiLogicInProse    = regexp.MustCompile(`(?i)(?:\\forall|\\exists|\\Rightarrow|\\therefore|\\iff|\\implies)\b`)
	reUnicodeLogicInProse  = regexp.MustCompile(`(?i)(?:[a-z]{3,}\s+[∀∃⇒∴⇔]|[∀∃⇒∴⇔]\s+[a-z]{3,})`)
	reLogicTokenInMath     = regexp.MustCompile(`(?i)(?:\\(?:forall|exists|Rightarrow|therefore|iff|implies)\b|[∀∃⇒∴⇔])`)
	reStandaloneDerivation = regexp.MustCompile(`^[=\-<>:\s\p{P}\p{S}⇐⇒⇒∴⇔∀∃]+$`)
	reAlgAssign            = regexp.MustCompile(`(?i)(?:\b(?:set|sets|setting|exchange|exchanging|replace|replacing|put|putting|becomes|is\s+renamed)\b|[←:=])`)
	reExerciseOrStep       = regexp.MustCompile(`^(?:▶\s*)?(?:\*\*)?(?:(?:Law|Theorem|Lemma|Proposition|Corollary|Definition|Case|Rule|Property|Conjecture|Algorithm|Method|Step)\s+[A-Z0-9\.\-]+|[A-Z0-9]+|\d+)\.\s*(?:\*\*)?`)
	reIndexDef             = regexp.MustCompile(`^(?:(?:\$[^\$]+\$|` + "`[^`]+`" + `)\s*[=:]|.+?,\s*\d+(?:-\d+)?$)`)
	reMetaMention          = regexp.MustCompile(`(?i)\b(?:means|denotes?|stands for|symbol|macro|write|written)\s+(?:'[^']+'|"[^"]+"|\\[a-zA-Z]+|[∀∃⇒∴⇔])`)
	rePluralNounGovernor   = regexp.MustCompile(`(?i)\b(?:variables|integers|numbers|sets|elements|assertions|functions|values|powers|digits|letters|indices|constants|strings|symbols|pairs|coefficients|quantities|objects|words|terms|arguments|series|notation|ranges|arcs|vertices|nodes|trees|slots|terminals|inputs|relations|sequences|divisible\s+by|divides|for\s+(?:all|any|each|every|some)(?:\s+fixed)?|specifying|defining|setting|letting|listing|taking|denoting|between|among|connect|connecting|let)\b[^.;:?!)\n]*$`)
	reRelationalOp         = regexp.MustCompile(`[=><≤≥≠≡∈∉⊆⊇⊂⊃~≈←→↔⇒⇐⇔]`)
	reEnglishWordMath      = regexp.MustCompile(`^\$[a-zA-Z]{2,}\$$`)
	reNamedLabel           = regexp.MustCompile(`^\$[A-Z][0-9]+\$$`)
	reSingleFactor         = regexp.MustCompile(`^\$[a-zA-Z]{1,3}(?:_\{?[a-zA-Z0-9]+\}?|\^\{?[a-zA-Z0-9]+\}?)*\$$`)
	reMathOperatorToken    = regexp.MustCompile(`^\$[+\-*/=<>≤≥≠±×·÷/]\$$`)
	reClauseSplitBefore    = regexp.MustCompile(`[.;:?!—–(\[{]`)
	reClausePunctAfter     = regexp.MustCompile(`[.,;:?!—–()\[\]{}]`)
	rePredicateCopula      = regexp.MustCompile(`(?i)^(.*?)\b(?:is|isn't|are|aren't|was|wasn't|were|weren't|be|been|being|becomes?|became|remains?|remained|proves?|proved|seems?|seemed|appears?|appeared)\b(?:\s+(?:not|also|still|truly|purely|strictly|actually|effectively|genuinely|now|no|longer))*\s*$`)

	domainKeywords = []string{
		"computing",
		"software",
		"systems",
		"architecture",
		"engineering",
		"mathematics",
		"math",
		"computer science",
		"hardware",
		"networking",
		"data science",
		"machine learning",
		"distributed systems",
		"database systems",
	}

	loadBearingBoundaryTokens = map[string]bool{
		"in": true, "on": true, "at": true, "for": true, "of": true, "with": true, "by": true, "from": true,
		"to": true, "into": true, "onto": true, "across": true, "within": true, "under": true, "over": true,
		"through": true, "throughout": true, "during": true, "between": true, "among": true,
		"because": true, "since": true, "when": true, "while": true, "if": true, "unless": true, "until": true,
		"although": true, "though": true, "whereas": true, "and": true, "or": true, "but": true, "yet": true,
		"so": true, "as": true, "than": true, "that": true, "which": true, "who": true, "where": true,
	}

	loadBearingStopVerbs = map[string]bool{
		"is": true, "are": true, "was": true, "were": true, "has": true, "have": true, "had": true,
		"can": true, "could": true, "will": true, "would": true, "shall": true, "should": true,
		"may": true, "might": true, "must": true, "do": true, "does": true, "did": true,
		"compounds": true, "compound": true, "serves": true, "stands": true, "acts": true, "remains": true,
	}

	subjectDetSkip = map[string]bool{
		"the": true, "a": true, "an": true, "this": true, "that": true, "these": true, "those": true,
		"our": true, "their": true, "its": true, "my": true, "your": true, "each": true, "every": true, "all": true,
	}
)

// findInlineMathLogicSymbol inspects genuine inline math spans ($...$ and \(...\)) using
// GFM/Pandoc delimiter rules (never pairing across closing/opening boundaries or currency)
// and returns the first prohibited logic symbol or LaTeX logic macro found inside an inline span.
func findInlineMathLogicSymbol(s string) string {
	for _, m := range reParenMath.FindAllString(s, -1) {
		if tok := reLogicTokenInMath.FindString(m); tok != "" {
			return tok
		}
	}
	if !strings.ContainsRune(s, '$') {
		return ""
	}
	n := len(s)
	for i := 0; i < n; {
		if s[i] != '$' {
			i++
			continue
		}
		if i > 0 && s[i-1] == '\\' {
			i++
			continue
		}
		if i+1 < n && s[i+1] == '$' {
			i += 2
			continue
		}
		if i+1 >= n || s[i+1] == ' ' || s[i+1] == '\t' || s[i+1] == '\n' {
			i++
			continue
		}
		curEnd := n
		if i+64 < curEnd {
			curEnd = i + 64
		}
		if reCurrencyAfterDol.MatchString(s[i+1 : curEnd]) {
			i++
			continue
		}
		closeIdx := -1
		limit := n
		if i+300 < limit {
			limit = i + 300
		}
		for j := i + 1; j < limit; j++ {
			if s[j] == '\n' {
				break
			}
			if s[j] == '$' && s[j-1] != '\\' {
				if s[j-1] == ' ' || s[j-1] == '\t' {
					continue
				}
				if j+1 < n && s[j+1] >= '0' && s[j+1] <= '9' {
					continue
				}
				closeIdx = j
				break
			}
		}
		if closeIdx > i+1 {
			inner := s[i+1 : closeIdx]
			if tok := reLogicTokenInMath.FindString(inner); tok != "" {
				return tok
			}
			i = closeIdx + 1
			continue
		}
		i++
	}
	return ""
}

// stripLeadingEmphasis removes paired Markdown emphasis delimiters around a leading token
// (e.g., "**$x$** is..." -> "$x$ is...") so bold/italic wrapping cannot hide initial symbols.
func stripLeadingEmphasis(s string) string {
	trimmed := strings.TrimLeft(s, "*_~")
	if len(trimmed) == len(s) {
		return s
	}
	if strings.HasPrefix(trimmed, "`") {
		n := len(trimmed)
		openEnd := 0
		for openEnd < n && trimmed[openEnd] == '`' {
			openEnd++
		}
		runLen := openEnd
		for j := openEnd; j < n; {
			if trimmed[j] != '`' {
				j++
				continue
			}
			m := j
			for m < n && trimmed[m] == '`' {
				m++
			}
			if m-j == runLen {
				rest := strings.TrimLeft(trimmed[m:], "*_~")
				return trimmed[:m] + rest
			}
			j = m
		}
	}
	return trimmed
}

func isInsideParensOrBrackets(s string, start, end int) bool {
	openCount := 0
	inMath := false
	for i := 0; i < start; i++ {
		if s[i] == '$' {
			inMath = !inMath
			continue
		}
		if inMath {
			continue
		}
		switch s[i] {
		case '(', '[', '{':
			openCount++
		case ')', ']', '}':
			if openCount > 0 {
				openCount--
			}
		}
	}
	if openCount > 0 {
		inMath = false
		for i := end; i < len(s); i++ {
			if s[i] == '$' {
				inMath = !inMath
				continue
			}
			if inMath {
				continue
			}
			switch s[i] {
			case ')', ']', '}':
				return true
			}
		}
	}
	return false
}

func isAllCapsOpcode(tok string) bool {
	tok = strings.Trim(tok, "`")
	if len(tok) < 2 {
		return false
	}
	for _, r := range tok {
		if !unicode.IsUpper(r) && !unicode.IsDigit(r) && r != '_' && r != '\'' && r != '’' && r != ' ' && r != '-' && r != '(' && r != ')' {
			return false
		}
	}
	return true
}

func isAlgebraicProduct(cand string) bool {
	parts := strings.Fields(cand)
	if len(parts) != 2 {
		return false
	}
	if reMathOperatorToken.MatchString(parts[0]) || reMathOperatorToken.MatchString(parts[1]) {
		return true
	}
	return reSingleFactor.MatchString(parts[0]) && reSingleFactor.MatchString(parts[1])
}

type paraLineSpan struct {
	start int
	end   int
	info  LineInfo
}

func groupProseParagraphs(proseLines []LineInfo) [][]LineInfo {
	if len(proseLines) == 0 {
		return nil
	}
	var paragraphs [][]LineInfo
	curr := []LineInfo{proseLines[0]}
	for i := 1; i < len(proseLines); i++ {
		prev := proseLines[i-1]
		li := proseLines[i]
		if li.Line == prev.Line+1 && !li.StartsListItem && li.BlockquoteDepth == prev.BlockquoteDepth {
			curr = append(curr, li)
		} else {
			paragraphs = append(paragraphs, curr)
			curr = []LineInfo{li}
		}
	}
	paragraphs = append(paragraphs, curr)
	return paragraphs
}

func resolveParaMatchLocation(spans []paraLineSpan, paraClean string, mStart int, mEnd int) (*int, string) {
	effStart := mStart
	for effStart < mEnd {
		b := paraClean[effStart]
		if b == '.' || b == '?' || b == '!' || b == ' ' || b == '\t' {
			effStart++
		} else {
			break
		}
	}
	if effStart >= mEnd {
		effStart = mStart
	}
	effEnd := mEnd
	for effEnd > effStart && (paraClean[effEnd-1] == ' ' || paraClean[effEnd-1] == '\t') {
		effEnd--
	}

	startIdx := 0
	for i, sp := range spans {
		if effStart <= sp.end {
			startIdx = i
			break
		}
		startIdx = i
	}
	endIdx := startIdx
	for i := startIdx; i < len(spans); i++ {
		if effEnd <= spans[i].end+1 {
			endIdx = i
			break
		}
		endIdx = i
	}

	lineNum := spans[startIdx].info.Line
	if startIdx == endIdx {
		return intPtr(lineNum), strings.TrimSpace(spans[startIdx].info.Content)
	}
	parts := make([]string, 0, endIdx-startIdx+1)
	for i := startIdx; i <= endIdx; i++ {
		parts = append(parts, strings.TrimSpace(spans[i].info.Content))
	}
	return intPtr(lineNum), strings.Join(parts, " ")
}

// evaluateLoadBearing checks whether an occurrence of 'load-bearing' at [start, end] in paraClean
// modifies or predicates a concrete physical or systems noun. Returns (valid, offendingReferent).
func evaluateLoadBearing(paraClean string, start int, end int) (bool, string) {
	after := strings.TrimLeft(paraClean[end:], " \t")

	isPredicate := false
	if after == "" {
		isPredicate = true
	} else {
		firstRune, _ := utf8.DecodeRuneInString(after)
		if strings.ContainsRune(".,;:?!—–)]}", firstRune) {
			isPredicate = true
		} else {
			afterWords := TokenizeWords(after)
			if len(afterWords) > 0 && loadBearingBoundaryTokens[strings.ToLower(afterWords[0])] {
				isPredicate = true
			}
		}
	}

	if isPredicate {
		before := paraClean[:start]
		if locs := reClauseSplitBefore.FindAllStringIndex(before, -1); len(locs) > 0 {
			before = before[locs[len(locs)-1][1]:]
		}
		if commaIdx := strings.LastIndex(before, ","); commaIdx != -1 {
			if rePredicateCopula.MatchString(before[commaIdx+1:]) {
				before = before[commaIdx+1:]
			}
		}
		if m := rePredicateCopula.FindStringSubmatch(before); len(m) > 1 {
			subjTokens := TokenizeWords(m[1])
			lastNoun := ""
			for _, tok := range subjTokens {
				tl := strings.ToLower(tok)
				if loadBearingBoundaryTokens[tl] {
					break
				}
				if AllowedLoadBearingNouns[tl] {
					return true, ""
				}
				if !subjectDetSkip[tl] {
					lastNoun = tl
				}
			}
			return false, lastNoun
		}
		return false, ""
	}

	// Attributive noun-phrase position: inspect up to 3 tokens before punctuation, preposition, or verb
	npSlice := after
	if loc := reClausePunctAfter.FindStringIndex(npSlice); loc != nil {
		npSlice = npSlice[:loc[0]]
	}
	npWords := TokenizeWords(npSlice)
	firstNonAllowed := ""
	limit := len(npWords)
	if limit > 3 {
		limit = 3
	}
	for i := 0; i < limit; i++ {
		wl := strings.ToLower(npWords[i])
		if loadBearingBoundaryTokens[wl] || loadBearingStopVerbs[wl] {
			break
		}
		if AllowedLoadBearingNouns[wl] {
			return true, ""
		}
		if firstNonAllowed == "" {
			firstNonAllowed = wl
		}
	}
	return false, firstNonAllowed
}

func lineEndsSentence(prevContent string, nextContent string) bool {
	prevTrimmed := strings.TrimSpace(prevContent)
	if prevTrimmed == "" {
		return true
	}
	if strings.HasSuffix(prevTrimmed, ":") || strings.HasSuffix(prevTrimmed, "---") {
		return true
	}
	trimmedBefore := strings.TrimRight(prevTrimmed, " \"'”’*_)[]{}")
	if trimmedBefore == "" {
		return false
	}
	if strings.HasSuffix(trimmedBefore, "..") || strings.HasSuffix(trimmedBefore, "…") {
		return false
	}
	rLast, _ := utf8.DecodeLastRuneInString(trimmedBefore)
	if !strings.ContainsRune(termChars, rLast) {
		return false
	}
	if rLast == '.' && isProtectedAbbreviation(trimmedBefore, strings.TrimSpace(nextContent)) {
		return false
	}
	return true
}

// AuditStage1HardInvariants audits Stage 1: Fast-fail hard invariants (Claudisms, AI tells,
// performative winks, sycophancy, laundry lists, tailing clauses, light verbs, Knuth micro-syntax).
func AuditStage1HardInvariants(
	proseLines []LineInfo,
	level Level,
	profileName string,
	violations *[]Violation,
) {
	addViolation := func(rule string, message string, line *int, snippet string, rec string) {
		sev := GetRuleSeverity(rule, 1, level)
		if sev == SeverityOff {
			return
		}
		*violations = append(*violations, Violation{
			Stage:          1,
			Severity:       sev,
			Rule:           rule,
			Message:        message,
			Line:           line,
			Snippet:        snippet,
			Recommendation: rec,
		})
	}

	// Evaluate lexical and phrase-level Stage 1 rules over unwrapped paragraphs so hard-wrapped
	// Markdown lines cannot split multi-word patterns across line breaks.
	paragraphs := groupProseParagraphs(proseLines)
	for _, pLines := range paragraphs {
		var sb strings.Builder
		spans := make([]paraLineSpan, 0, len(pLines))
		for idx, li := range pLines {
			if idx > 0 {
				sb.WriteByte('\n')
			}
			trimmed := strings.TrimSpace(li.Content)
			sIdx := sb.Len()
			sb.WriteString(trimmed)
			eIdx := sb.Len()
			spans = append(spans, paraLineSpan{start: sIdx, end: eIdx, info: li})
		}
		rawJoined := sb.String()
		// Mask short meta-linguistic quotes BEFORE inline code so backtick possessives (`nodes`') retain backticks
		masked := MaskQuotedMentions(rawJoined)
		masked = MaskInlineCode(masked)
		masked = MaskInlineMath(masked)
		masked = MaskURLs(masked)
		paraClean := strings.ReplaceAll(masked, "\n", " ")

		applyRulePatterns := func(ruleName string, msgFmt string, patterns []RulePattern) {
			for _, rule := range patterns {
				locs := rule.Pattern.FindAllStringIndex(paraClean, -1)
				for _, loc := range locs {
					mText := strings.TrimSpace(paraClean[loc[0]:loc[1]])
					linePtr, snip := resolveParaMatchLocation(spans, paraClean, loc[0], loc[1])
					addViolation(
						ruleName,
						fmt.Sprintf(msgFmt, rule.Label, mText),
						linePtr,
						snip,
						rule.Recommendation,
					)
				}
			}
		}

		// 1. Claudisms
		applyRulePatterns("Claudism", "Detected %s: '%s'", Claudisms)

		// Contextual check for 'load-bearing' (attributive and predicate uses)
		lbLocs := LoadBearingPattern.FindAllStringIndex(paraClean, -1)
		for _, loc := range lbLocs {
			ok, badNoun := evaluateLoadBearing(paraClean, loc[0], loc[1])
			if !ok {
				linePtr, snip := resolveParaMatchLocation(spans, paraClean, loc[0], loc[1])
				msg := "Abstract usage of 'load-bearing' without a concrete physical or systems noun"
				if badNoun != "" {
					msg = fmt.Sprintf("Abstract usage of 'load-bearing' with non-physical referent '%s'", badNoun)
				}
				addViolation(
					"Claudism (Contextual)",
					msg,
					linePtr,
					snip,
					"Allow 'load-bearing' only with concrete physical or systems nouns (table, column, partition, girder, service, wire).",
				)
			}
		}

		// 2. Performative Winks
		applyRulePatterns("Performative Wink", "Detected %s: '%s'", PerformativeWinks)

		// 3. Sycophantic Flares
		applyRulePatterns("Sycophancy", "Detected %s: '%s'", SycophancyPatterns)

		// 4. AI Tells
		applyRulePatterns("AI Tell", "Detected %s: '%s'", AITells)

		// 4b. Domain Laundry List Throat-Clearing
		for _, loc := range reDomainLaundry.FindAllStringIndex(paraClean, -1) {
			mDomain := paraClean[loc[0]:loc[1]]
			matchedLower := strings.ToLower(mDomain)
			foundDomains := 0
			for _, kw := range domainKeywords {
				if strings.Contains(matchedLower, kw) {
					foundDomains++
				}
			}
			if foundDomains >= 2 {
				linePtr, snip := resolveParaMatchLocation(spans, paraClean, loc[0], loc[1])
				addViolation(
					"Domain Laundry List (Throat-Clearing)",
					fmt.Sprintf("Domain laundry list used to manufacture scope: '%s'", strings.TrimSpace(strings.TrimLeft(mDomain, ".?! \t"))),
					linePtr,
					snip,
					"Cut the domain list; state the technical fact directly in its relevant context.",
				)
			}
		}

		// 5. Tailing Clauses
		applyRulePatterns("Tailing Participial Clause", "Detected dangling %s: '%s'", TailingClauses)

		// 6. Light-Verb Nominals
		applyRulePatterns("Light Verb Nominal", "Smothered verb in %s: '%s'", LightVerbNominals)

		// 8. Knuth Micro-Syntax: Adjacent formulas without intervening words (unwrapped across paragraph lines)
		if profileName == "" || profileName == "paper" || profileName == "rfc" || profileName == "essay" {
			paraNoCode := strings.ReplaceAll(MaskInlineCode(MaskQuotedMentions(rawJoined)), "\n", " ")
			adjLocs := reAdjacentCand.FindAllStringIndex(paraNoCode, -1)
			reportedLines := make(map[int]bool)
			for _, loc := range adjLocs {
				cand := paraNoCode[loc[0]:loc[1]]
				if !strings.Contains(cand, ",") {
					if isAlgebraicProduct(cand) {
						continue
					}
					if reRelationalOp.MatchString(cand) {
						continue
					}
				}
				if strings.Contains(cand, "...") || strings.Contains(cand, "…") || strings.Contains(cand, `\dots`) {
					continue
				}
				if strings.ContainsAny(cand, "↔⊆∩∪≼") {
					continue
				}
				trailing := paraNoCode[loc[1]:]
				if reAdjacentExcl.MatchString(trailing) {
					continue
				}
				if isInsideParensOrBrackets(paraNoCode, loc[0], loc[1]) {
					continue
				}
				prefix := strings.TrimSpace(paraNoCode[:loc[0]])
				if prefix != "" {
					r := []rune(prefix)
					if reRelationalOp.MatchString(string(r[len(r)-1])) {
						continue
					}
				}
				if reAlgAssign.MatchString(paraNoCode[:loc[0]]) {
					continue
				}
				if rePluralNounGovernor.MatchString(paraNoCode[:loc[0]]) {
					continue
				}
				linePtr, snip := resolveParaMatchLocation(spans, paraNoCode, loc[0], loc[1])
				if linePtr != nil && reportedLines[*linePtr] {
					continue
				}
				if linePtr != nil {
					reportedLines[*linePtr] = true
				}
				addViolation(
					"Knuth Micro-Syntax (Formula Clumping)",
					fmt.Sprintf("Adjacent mathematical formulas without intervening words: '%s'", cand),
					linePtr,
					snip,
					"Separate with English words: 'where q < p', not '$S_q, q < p$'.",
				)
			}
		}
	}

	// Evaluate Knuth Micro-Syntax (Rules 7 and 9) across physical prose lines
	var prevLine *LineInfo
	for _, lineInfo := range proseLines {
		isContinuation := false
		if prevLine != nil && lineInfo.Line == prevLine.Line+1 {
			if !lineEndsSentence(prevLine.Content, lineInfo.Content) {
				isContinuation = true
			}
		}

		lineNoCode := MaskURLs(MaskInlineCode(MaskQuotedMentions(lineInfo.Content)))
		lineClean := MaskInlineMath(lineNoCode)

		// 7. Knuth Micro-Syntax: Sentence-initial math/variable/code symbols
		trimmedContent := strings.TrimSpace(lineInfo.Content)
		if (profileName == "" || profileName == "paper" || profileName == "rfc" || profileName == "essay") && !reExerciseOrStep.MatchString(trimmedContent) && !reIndexDef.MatchString(trimmedContent) {
			lineSentences := ExtractSentences(lineInfo.Content)
			for sIdx, s := range lineSentences {
				st := stripLeadingEmphasis(strings.TrimSpace(s))
				if sIdx == 0 {
					if lineInfo.StartsListItem || lineInfo.BlockquoteDepth > 0 {
						continue
					}
					if isContinuation {
						continue
					}
				}
				mMath := reKnuthMath.FindStringSubmatch(st)
				codeSym := leadingInlineCodeSpan(st)
				sym := ""
				if len(mMath) > 1 {
					if !reEnglishWordMath.MatchString(mMath[1]) && !reNamedLabel.MatchString(mMath[1]) {
						sym = mMath[1]
					}
				} else if codeSym != "" {
					if isAllCapsOpcode(codeSym) {
						continue
					}
					if isPureDisplayOrEquation(lineInfo.Content) {
						continue
					}
					sym = codeSym
				}
				if sym != "" {
					snippet := truncateRunes(strings.TrimSpace(s), 60, 60)
					addViolation(
						"Knuth Micro-Syntax (Initial Symbol)",
						fmt.Sprintf("Sentence begins with raw mathematical symbol or code token: '%s'.", sym),
						intPtr(lineInfo.Line),
						snippet,
						"Prefix with governing noun: 'The variable x...', 'The function `foo()`...'",
					)
				}
			}
		}

		// 9. Logic symbols in prose text (checks bare prose tokens AND inline math spans in prose)
		trimmedClean := strings.TrimSpace(lineClean)
		if (profileName == "" || profileName == "paper" || profileName == "rfc" || profileName == "essay") &&
			!reStandaloneDerivation.MatchString(trimmedClean) && !reIndexDef.MatchString(trimmedClean) && !reMetaMention.MatchString(lineNoCode) {
			mLogic := ""
			for _, loc := range reAsciiLogicInProse.FindAllStringIndex(lineClean, -1) {
				if loc[0] > 0 {
					rBefore, _ := utf8.DecodeLastRuneInString(lineClean[:loc[0]])
					if isWordRune(rBefore) {
						continue
					}
				}
				mLogic = lineClean[loc[0]:loc[1]]
				break
			}
			if mLogic == "" {
				if m := reUnicodeLogicInProse.FindString(lineClean); m != "" {
					mLogic = strings.TrimSpace(m)
				}
			}
			if mLogic == "" {
				mLogic = findInlineMathLogicSymbol(lineNoCode)
			}
			if mLogic != "" {
				addViolation(
					"Knuth Micro-Syntax (Logic Symbol in Prose)",
					fmt.Sprintf("Logic symbol '%s' used directly in running text.", mLogic),
					intPtr(lineInfo.Line),
					strings.TrimSpace(lineInfo.Content),
					"Use English words ('for all', 'there exists', 'implies', 'therefore').",
				)
			}
		}

		currentLine := lineInfo
		prevLine = &currentLine
	}
}
