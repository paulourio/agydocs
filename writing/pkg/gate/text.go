package gate

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	reFence            = regexp.MustCompile("^(`{3,}|~{3,})")
	reMathBegin        = regexp.MustCompile(`^\\begin\{(?:equation|align|gather|multline|displaymath)\*?\}`)
	reMathEnd          = regexp.MustCompile(`^\\end\{(?:equation|align|gather|multline|displaymath)\*?\}`)
	reHead             = regexp.MustCompile(`^(#{1,6})\s+(.*)`)
	reHeadPassed       = regexp.MustCompile(`(?i)\b(?:After|PASSED|Master|Authentic|Positive|Canonical)\b`)
	reHeadNeg          = regexp.MustCompile(`(?i)(?:\b(?:REJECTED(?:_[A-Z_]+)?|Slop|Infantilized)\b|\b(?:Bad|Before|Negative|Banned|Prohibited|Anti-Patterns?|Defect|Strawman)\s+(?:Examples?|Variants?|Samples?|Formulations?|Responses?|Drafts?|Quotes?|Openings?|Closings?|Pairings?)\b|^(?:Before|Bad|Anti-Pattern|Banned|Prohibited)\s*:?$)`)
	reBannedList       = regexp.MustCompile(`(?i)^[-*+]?\s*\*\*(?:Prohibited|Banned|Anti-Patterns?|Violation(?:\s+Example)?)[^*:]*[:*]+`)
	reNegBlockquote    = regexp.MustCompile("(?i)^\\s*(?:>\\s*)+(?:[\\*\\\"`])*(?:(?:Bad|Defect|Before|Avoid|Strawman|Infantilized|Banned|REJECTED)\\s*[:*]|(?:Bad|Negative|Banned|Strawman)\\s+Example\\b|Anti-Pattern\\b)")
	reNegBullet        = regexp.MustCompile(`(?i)^\s*[-*+]\s+\**\s*(?:Bad|Defect|Negative(?:\s+Example)?|Anti-Pattern|Banned|Strawman[^*:]*|Infantilized|Avoid|Trivial\s+Reframe|Claudisms?\s+Detected|Violations?|Fatal\s+Defect|AI\s+Tells|Tailing\s+Clauses|Quality\s+Gate|Shannon\s+Information\s+Loss|Zombie\s+Nominals?|Human\s+Voice\s+Index|Technical\s+Precision\s+Index|Linguistic\s+Virtues|Dependency\s+Locality|Burstiness|Demonstrative\s+Anchoring)\s*[:*]+\s*`)
	reGitHubAlert      = regexp.MustCompile(`(?i)^\s*(?:>\s*)+\[!(?:NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*`)
	reGitHubAlertTag   = regexp.MustCompile(`(?i)\[!(?:NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*`)
	reBannedListItem   = regexp.MustCompile(`^\s*[-*+]?\s*(?:\*["']|["'])`)
	reParenNeg         = regexp.MustCompile(`\(\*(?:\s*(?:e\.g\.\s*)?["'“\x60].*?["'”\x60]\s*|(?:\s*[-a-zA-Z]{3,}(?:\s+[-a-zA-Z]{3,})*\s*,\s*)+(?:and\s+|or\s+)?[-a-zA-Z]{3,}(?:\s+[-a-zA-Z]{3,})*\s*|\s*[-a-zA-Z]{4,}\s*|\s*(?:-[a-z]+,\s*)+-[a-z]+\s*)\*\)`)
	reBlockquotePrefix = regexp.MustCompile(`^(?:\s*>\s*)+`)
	reBulletPrefix     = regexp.MustCompile(`^\s*[-*+]\s+`)
	reNumberPrefix     = regexp.MustCompile(`^\s*\d+\.\s+`)
	reURL              = regexp.MustCompile(`(?:https?|file)://\S+`)
	reMarkdownLink     = regexp.MustCompile(`\[([^\]]+)\]\([^)\s]+\)`)
	reParenMath        = regexp.MustCompile(`\\\([^\)\n]+\\\)`)
	reCurrencyAfterDol = regexp.MustCompile(`^\d[\d,]*(?:\.\d+)?(?:\s+[A-Za-z]{1,}|\s*[();,?!—–/-]|\.(?:\s|$)|$)`)
	reDoubleQuotes     = regexp.MustCompile(`"[^"]+"|“[^”]+”`)
	reCurlySingle      = regexp.MustCompile(`‘[^’]+’`)
	reGateOff          = regexp.MustCompile(`(?i)<!--\s*gate:off\s*-->`)
	reGateOn           = regexp.MustCompile(`(?i)<!--\s*gate:on\s*-->`)

	rePandocSplitComma       = regexp.MustCompile("([`\\d\\)]|\\b[a-zA-Z0-9_-]+\\b)\\s*\\$,\\$\\s*([`\\d\\(]|\\b[a-zA-Z0-9_-]+\\b)")
	reMathSpan               = regexp.MustCompile(`\$[^\$]+\$`)
	reHTMLTag                = regexp.MustCompile(`<!--.*?-->|<[^>]+>`)
	reProseWords             = regexp.MustCompile(`\b[a-zA-Z]{2,}\b`)
	reCatalogLine            = regexp.MustCompile(`(?i)\b(?:Library of Congress|Cataloging-in-Publication|ISBN\s+[\d\-X]+|All rights reserved|Printed in\s+the|First printing|Text printed on|acid-free paper)\b|(?i)\bCopyright\s+©`)
	rePublisherCity          = regexp.MustCompile(`(?i)\b(?:Addison[–\-]Wesley|Longman|Pearson|trademark\s+of|About This eBook|THIRD EDITION|Second Edition|Reading,\s+Massachusetts|Menlo Park|Wokingham|Amsterdam|Sydney|Tokyo|Singapore|Madrid|Paris|San Juan|Milan|Bonn|Capetown|Upper Saddle River|informit\.com|corpsales@|pearsoned|camera-ready|retrieval system|photocopying|recording|QA\d+|dc\d+|CIP\b|Includes\s+bibliographical|Includes\s+index|Bibliography:|Computer\s+science--Mathematics|Mathematics\.)\b`)
	reCatalogCard            = regexp.MustCompile(`(?i)^\s*(?:[A-Z][a-z]+,\s+[A-Z][a-z]+|--\s*\d+[a-z]*\s+ed\.|[0-9IVXLCDM]+\.\s+[A-Za-z]|[IVXLCDM]+\.|\d+\s+p\.|\d+\s+cm\.|Title\.|[\d\s{MABCDEFGH\-}]+$)`)
	reIndexLine              = regexp.MustCompile(`(?i)(?:[,;\s]\s*(?:[ivxlcdm]+|\d+)(?:[–—\-{]\d+)?(?:\s*[.,•*]+)*\s*$|(?:\b|[\$\*])see(?:\s+also)?\b|,\s*$|[^\n:]+:\s*[^\n,]+,\s*\d+|(?:\bTable\s+\d+|\b[A-Za-z0-9_\/\\^°—\s\(\)]+=\s*[\d.]+[+\-]?)|^\s*[√=<γΓδ∆ϵλµπσϕ∑∏\$\x60\\_\-+~#&@\/\d]|\b\d+\.\d+(?:\.\d+)?\.?\s*$)`)
	reAllUpperHeader         = regexp.MustCompile(`^[A-Z0-9\s\(\)\-–—,.:]{4,}$`)
	reTrailingConnect        = regexp.MustCompile(`(?i)(?:\b(?:and|or|to|for|in|of|on|by|at|as|with|between|analogous\s+to|due)\b|[(\[{])\s*$`)
	reIndexAuthor            = regexp.MustCompile(`(?i)^\s*[A-Z][a-z]+(?:,\s+[A-Z][a-z]+|\s+\(=|\s+son\s+of|\s+\([^)]+\))`)
	reNotationRow            = regexp.MustCompile(`(?i)\b(?:arithmetic expression|set or multiset|string of symbols|value of expression|nth element of|element in row|group of variables|cot\b|sin\b|cos\b)\b`)
	reTOCLine                = regexp.MustCompile(`^(?:(?:\d+(?:\.\d+)*\s+[^0-9\n]+|\bExercises\b)\s*\d*|\.{3,}\s*\d+|\d+)$`)
	reIndexHeading           = regexp.MustCompile(`(?i)^(?:(?:(?:Appendix\s+[A-Z0-9]+|\d+)\s*[:.]?\s*)?(?:Index|General Index|Symbol Index|Subject Index|Author Index|Index to Notations|Index and Glossary|Appendices\s*(?:&|and)\s*Index|Index to Algorithms and Theorems|Appendices and Index|Tables?\s+of\s+Numerical\s+Quantities)|Index)$`)
	reTOCHeading             = regexp.MustCompile(`(?i)^(?:Table\s+of\s+Contents|Brief\s+Contents|Contents)$`)
	reFrontmatterHeading     = regexp.MustCompile(`(?i)^(?:Cover\s*(&|and)?\s*Front\s*Matter|Front\s*Matter|About\s+This\s+eBook)$`)
	reCreditHeading          = regexp.MustCompile(`(?i)^(?:(?:Appendix\s+[A-Z0-9]+|\d+)\s*[:.]?\s*)?Credits\s+for\s+Exercises$`)
	reEBookHeading           = regexp.MustCompile(`(?i)^About\s+This\s+(?:eBook|Edition|EPUB)$`)
	reSubstantiveHeading     = regexp.MustCompile(`(?i)\b(?:Preface|Foreword|Introduction|Prologue|Contents|Chapter|Section|Appendix|Index)\b`)
	reCIPLine                = regexp.MustCompile(`(?i)(?:^\s*(?:Library of Congress|Cataloging-in-Publication|\d+\s+cm\.|ISBN\b|p\.\s+\d+|Includes\s+index|Bibliography:|CIP\b|QA\d+|\d+--dc\d+|\d+-\d+|[IVXLCDM]+\.|\d+\.\s+[A-Za-z]|Dedicated to\b|[A-Z][a-z]+,\s+[A-Z]|\b(?:Second|Third|First|Fourth)\s+Edition\b|--\s*\d+[a-z]*\s+ed\.|Contents:\s*v\.)|--\s*v\.\s*\d|\b[ivx]+,\s*\d+\s*p\b|I\.\s+Title|\bcm\b|\.html\b|Mathematical Sciences Publishers|Internet page\b.*contains|Electronic version by|For sales\b)`)
	rePublisherDisclaimer    = regexp.MustCompile(`(?i)\b(?:expressed or implied warranty|errors or omissions|consequential damages|special sales|bulk purposes|camera-ready|retrieval system|photocopying|recording|prior (?:written )?permission|United States of America|All rights reserved|Printed in\s+the|reproduced|warranty of any kind|marketing focus|corporate and government sales|(?:affectionately\s+)?dedicated\s+to\b)\b`)
	reSpacedLetters          = regexp.MustCompile(`^(?:[A-Za-z]\s+){3,}[A-Za-z]$`)
	reCreditLine             = regexp.MustCompile(`(?i)(?:^\s*\d+\.\d+|^\s*#?\s*\d{4}|^\s*\[\d+\]|\b(?:midterm|final\s+exam|homework|class\s+notes|guest\s+lecture|personal\s+communication)\b|\.\*\s*$)`)
	reRosterLine             = regexp.MustCompile(`^\s*[A-Z][a-z]+(?:\s+[A-Z][a-z]+)+(?:,\s*[A-Z][a-z]+(?:\s+[A-Z][a-z]+)+)*\s*$`)
	reShortFragment          = regexp.MustCompile(`^\s*(?:Year|Instructor|Teaching Assistant\(s\)|Credits for Exercises|[A-Z])\s*$`)
	rePageNumberHeading      = regexp.MustCompile(`^\d+$`)
	reSmallConnectors        = regexp.MustCompile(`(?i)\b(?:and|or|where|with|for|to|if)\b`)
	reAssignArrow            = regexp.MustCompile(`[←:=≡]`)
	reSpacedEllipsis         = regexp.MustCompile(`(?:\.\s+){2,}\.`)
	rePandocSplitDollarComma = regexp.MustCompile(`\$\s*\$,\s*`)
	reImageRef               = regexp.MustCompile(`\[Eq/Symbol:\s*[^\]]+\]|!\[.*?\]\(.*?\)`)
	reGlossaryDef            = regexp.MustCompile(`(?i)^\*?[A-Za-z0-9\s` + "`" + `\-/_$,.]+\*?:\s+["“'A-Za-z$]`)
	reIndexCont              = regexp.MustCompile(`(?i)\(continued\)`)
	reExerciseCitationStart  = regexp.MustCompile(`^\s*\d+\.\d+\s*$`)
	reEpigraphAttribution    = regexp.MustCompile(`(?i)^\s*(?:—\s*[A-Z]|[A-Z\s]{4,},\s+[A-Za-z\s]+\(\d{4}\))`)
	reTerminalPunct          = regexp.MustCompile(`[.!?]["”'’]?$`)
)

// truncateRunes truncates s to cutTo Unicode code points and appends "..." when
// s exceeds maxLen runes, guaranteeing valid UTF-8 output.
func truncateRunes(s string, maxLen int, cutTo int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	if cutTo > len(runes) {
		cutTo = len(runes)
	}
	return string(runes[:cutTo]) + "..."
}

func maskSpacesKeepNewline(m string) string {
	var b strings.Builder
	b.Grow(len(m))
	for i := 0; i < len(m); i++ {
		if m[i] == '\n' {
			b.WriteByte('\n')
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func isPureDisplayOrEquation(s string) bool {
	sClean := StripMarkdownLinksKeepLabel(s)
	sClean = MaskInlineCode(sClean)
	sClean = reMathSpan.ReplaceAllString(sClean, "")
	sClean = reHTMLTag.ReplaceAllString(sClean, "")
	sClean = reImageRef.ReplaceAllString(sClean, "")
	if reAssignArrow.MatchString(s) {
		sClean = reSmallConnectors.ReplaceAllString(sClean, "")
	}
	return !reProseWords.MatchString(sClean)
}

// replaceInlineCodeSpans masks CommonMark inline code spans (`...`, “ `...` “, etc.)
// with fill bytes while preserving newlines and byte offsets. An opening backtick run of
// length k closes only at the next backtick run of exact length k within a bounded span;
// unmatched backtick runs are skipped intact so they never invert parity across subsequent
// single-backtick spans.
func replaceInlineCodeSpans(s string, fill byte) string {
	if !strings.ContainsRune(s, '`') {
		return s
	}
	buf := []byte(s)
	n := len(buf)
	i := 0
	for i < n {
		if buf[i] != '`' {
			i++
			continue
		}
		openEnd := i
		for openEnd < n && buf[openEnd] == '`' {
			openEnd++
		}
		runLen := openEnd - i

		limit := n
		if openEnd+1000 < limit {
			limit = openEnd + 1000
		}
		closeEnd := -1
		j := openEnd
		for j < limit {
			if buf[j] == '\n' && j+1 < n && buf[j+1] == '\n' {
				break
			}
			if buf[j] != '`' {
				j++
				continue
			}
			m := j
			for m < n && buf[m] == '`' {
				m++
			}
			if m-j == runLen {
				closeEnd = m
				break
			}
			j = m
		}

		if closeEnd != -1 {
			for k := i; k < closeEnd; k++ {
				if buf[k] != '\n' {
					buf[k] = fill
				}
			}
			i = closeEnd
			continue
		}
		i = openEnd
	}
	return string(buf)
}

// leadingInlineCodeSpan extracts a CommonMark inline code span at the start of s when followed
// by whitespace or end-of-string, or returns "" if s does not begin with a standalone code token.
func leadingInlineCodeSpan(s string) string {
	if s == "" || s[0] != '`' {
		return ""
	}
	n := len(s)
	openEnd := 0
	for openEnd < n && s[openEnd] == '`' {
		openEnd++
	}
	runLen := openEnd
	if openEnd >= n {
		return ""
	}
	j := openEnd
	for j < n {
		if s[j] != '`' {
			j++
			continue
		}
		m := j
		for m < n && s[m] == '`' {
			m++
		}
		if m-j == runLen {
			if m == n {
				return s[:m]
			}
			rAfter, _ := utf8.DecodeRuneInString(s[m:])
			if unicode.IsSpace(rAfter) {
				return s[:m]
			}
			return ""
		}
		j = m
	}
	return ""
}

// MaskInlineCode replaces inline code spans with equivalent spaces to preserve byte offsets.
func MaskInlineCode(s string) string {
	return replaceInlineCodeSpans(s, ' ')
}

// MaskURLs replaces bare HTTP, HTTPS, and file URLs with equivalent spaces to preserve byte offsets.
func MaskURLs(s string) string {
	return reURL.ReplaceAllStringFunc(s, maskSpacesKeepNewline)
}

// StripMarkdownLinksKeepLabel converts Markdown links [label](url) into their visible label text.
func StripMarkdownLinksKeepLabel(s string) string {
	cleaned := reImageRef.ReplaceAllString(s, " ")
	return reMarkdownLink.ReplaceAllString(cleaned, "$1")
}

// replaceInlineMathSpans replaces inline math ($...$ and \(...\)) using repl(match) while
// ignoring escaped dollars (\$), display math ($$), and US currency amounts ($10,000 deposit).
func replaceInlineMathSpans(s string, fill byte) string {
	s = reParenMath.ReplaceAllStringFunc(s, func(m string) string {
		if fill == ' ' {
			return maskSpacesKeepNewline(m)
		}
		return strings.Repeat(string(fill), len(m))
	})
	if !strings.ContainsRune(s, '$') {
		return s
	}
	buf := []byte(s)
	n := len(buf)
	i := 0
	for i < n {
		if buf[i] != '$' {
			i++
			continue
		}
		// Skip escaped \$
		if i > 0 && buf[i-1] == '\\' {
			i++
			continue
		}
		// Skip $$
		if i+1 < n && buf[i+1] == '$' {
			i += 2
			continue
		}
		// GFM / Pandoc tex_math_dollars: opening '$' cannot be followed by whitespace
		if i+1 >= n || buf[i+1] == ' ' || buf[i+1] == '\t' || buf[i+1] == '\n' {
			i++
			continue
		}
		// Skip currency amounts such as "$10,000 deposit", "$5 a month", or "$5,000)"
		if i+1 < n {
			curEnd := n
			if i+64 < curEnd {
				curEnd = i + 64
			}
			if reCurrencyAfterDol.Match(buf[i+1 : curEnd]) {
				i++
				continue
			}
		}
		// Scan for matching closing '$' on the same line within reasonable inline formula bound
		closeIdx := -1
		limit := n
		if i+300 < limit {
			limit = i + 300
		}
		for j := i + 1; j < limit; j++ {
			if buf[j] == '\n' {
				break
			}
			if buf[j] == '$' && buf[j-1] != '\\' {
				// GFM / Pandoc tex_math_dollars: closing '$' cannot be preceded by whitespace
				// or immediately followed by an ASCII digit (e.g., "... to $10").
				if buf[j-1] == ' ' || buf[j-1] == '\t' {
					continue
				}
				if j+1 < n && buf[j+1] >= '0' && buf[j+1] <= '9' {
					continue
				}
				closeIdx = j
				break
			}
		}
		if closeIdx > i+1 {
			for k := i; k <= closeIdx; k++ {
				if buf[k] != '\n' {
					buf[k] = fill
				}
			}
			i = closeIdx + 1
			continue
		}
		i++
	}
	return string(buf)
}

// MaskInlineMath replaces inline math formulas ($...$ and \(...\)) with equivalent spaces.
func MaskInlineMath(s string) string {
	return replaceInlineMathSpans(s, ' ')
}

func isShortMetaMention(inner string) bool {
	if strings.ContainsAny(inner, ".?!") {
		return false
	}
	w := TokenizeWords(inner)
	return len(w) >= 1 && len(w) <= 5
}

// MaskQuotedMentions masks short (<= 5-word) meta-linguistic mentions in quotes while keeping
// full quoted sentences auditable and never matching possessive apostrophes after backticks/words.
func MaskQuotedMentions(s string) string {
	s = reDoubleQuotes.ReplaceAllStringFunc(s, func(m string) string {
		_, firstLen := utf8.DecodeRuneInString(m)
		_, lastLen := utf8.DecodeLastRuneInString(m)
		if len(m) <= firstLen+lastLen {
			return m
		}
		inner := m[firstLen : len(m)-lastLen]
		if isShortMetaMention(inner) {
			return maskSpacesKeepNewline(m)
		}
		return m
	})
	s = reCurlySingle.ReplaceAllStringFunc(s, func(m string) string {
		_, firstLen := utf8.DecodeRuneInString(m)
		_, lastLen := utf8.DecodeLastRuneInString(m)
		if len(m) <= firstLen+lastLen {
			return m
		}
		inner := m[firstLen : len(m)-lastLen]
		if isShortMetaMention(inner) {
			return maskSpacesKeepNewline(m)
		}
		return m
	})
	if !strings.ContainsRune(s, '\'') {
		return s
	}
	buf := []byte(s)
	n := len(buf)
	for i := 0; i < n; i++ {
		if buf[i] != '\'' {
			continue
		}
		// Valid opening single quote must follow start-of-string, whitespace, or open punctuation
		// (never a letter, digit, or backtick such as `nodes`').
		if i > 0 {
			rPrev, _ := utf8.DecodeLastRuneInString(s[:i])
			if unicode.IsLetter(rPrev) || unicode.IsDigit(rPrev) || rPrev == '`' || rPrev == '\'' {
				continue
			}
			if !unicode.IsSpace(rPrev) && !strings.ContainsRune("([{—–-", rPrev) {
				continue
			}
		}
		if i+1 >= n {
			continue
		}
		rFirst, _ := utf8.DecodeRuneInString(s[i+1:])
		if unicode.IsSpace(rFirst) || rFirst == '\'' {
			continue
		}
		limit := n
		if i+100 < limit {
			limit = i + 100
		}
		for j := i + 1; j < limit; j++ {
			if buf[j] == '.' || buf[j] == '?' || buf[j] == '!' {
				break
			}
			if buf[j] != '\'' {
				continue
			}
			rBeforeClose, _ := utf8.DecodeLastRuneInString(s[:j])
			if unicode.IsSpace(rBeforeClose) {
				break
			}
			if j+1 < n {
				rAfter, _ := utf8.DecodeRuneInString(s[j+1:])
				if unicode.IsLetter(rAfter) || unicode.IsDigit(rAfter) || rAfter == '`' {
					// Word-internal contraction apostrophe (e.g., 'let's'); keep scanning for closing quote
					continue
				}
			}
			inner := s[i+1 : j]
			if isShortMetaMention(inner) {
				for k := i; k <= j; k++ {
					if buf[k] != '\n' {
						buf[k] = ' '
					}
				}
				i = j
			}
			break
		}
	}
	return string(buf)
}

// LineInfo pairs a 1-based source line index with its cleaned narrative prose text.
type LineInfo struct {
	Line            int
	Content         string
	StartsListItem  bool
	BlockquoteDepth int
}

// SplitLines splits a string into lines matching Python's str.splitlines() semantics.
func SplitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSuffix(s, "\n")
	if len(s) == 0 {
		return []string{}
	}
	return strings.Split(s, "\n")
}

func countBlockquoteDepth(line string) int {
	prefix := reBlockquotePrefix.FindString(line)
	return strings.Count(prefix, ">")
}

// SplitIntoLinesAndProse separates raw text into lines and prose blocks, removing code fences,
// math blocks, frontmatter, and tables. Excludes educational negative example quotes,
// rejected variants, and list headers from narrative prose evaluation.
func SplitIntoLinesAndProse(text string) ([]string, string, []LineInfo) {
	lines := SplitLines(text)
	proseLines := make([]LineInfo, 0, len(lines))
	bodyLines := make([]string, 0, len(lines))

	inMathBlock := false
	inFrontmatter := false
	inGateOff := false
	codeFenceLen := 0
	var fenceChar byte
	inNegativeContext := false
	inBannedList := false
	inGitHubAlert := false
	prevLineEmpty := true
	inIndentedCode := false
	inIndex := false
	inTOC := false
	inFrontmatterSection := false
	inCreditSection := false
	inEBookSection := false
	inCitationList := false
	inGlossaryDef := false

	for idx1, line := range lines {
		idx := idx1 + 1
		stripped := strings.TrimSpace(line)

		// Handle gate:off and gate:on comments (ignoring mentions inside inline code backticks)
		strippedNoCode := MaskInlineCode(stripped)
		if locOff := reGateOff.FindStringIndex(strippedNoCode); locOff != nil {
			if locOn := reGateOn.FindStringIndex(strippedNoCode[locOff[1]:]); locOn == nil {
				inGateOff = true
			}
			continue
		}
		if reGateOn.MatchString(strippedNoCode) {
			inGateOff = false
			continue
		}
		if inGateOff {
			continue
		}

		// Handle YAML frontmatter at start of file
		if idx == 1 && stripped == "---" {
			inFrontmatter = true
			continue
		}
		if inFrontmatter {
			if stripped == "---" {
				inFrontmatter = false
			}
			continue
		}

		// CommonMark code fences with backtick or tilde counts (including nested inside blockquotes)
		strippedWithoutQuotes := strings.TrimLeft(stripped, "> ")
		mFence := reFence.FindStringSubmatch(strippedWithoutQuotes)
		if len(mFence) > 1 {
			fStr := mFence[1]
			fl := len(fStr)
			fChar := fStr[0]
			if codeFenceLen == 0 {
				codeFenceLen = fl
				fenceChar = fChar
				continue
			} else if fChar == fenceChar && fl >= codeFenceLen {
				codeFenceLen = 0
				fenceChar = 0
				continue
			}
		}
		if codeFenceLen > 0 {
			continue
		}

		// Handle LaTeX display math blocks ($$ ... $$, \[ ... \], and \begin{equation} ... \end{equation})
		if strings.HasPrefix(stripped, "$$") {
			if strings.HasSuffix(stripped, "$$") && len(stripped) > 2 {
				continue
			}
			inMathBlock = !inMathBlock
			continue
		}
		if stripped == `\[` || (strings.HasPrefix(stripped, `\[`) && strings.HasSuffix(stripped, `\]`)) {
			if strings.HasSuffix(stripped, `\]`) && len(stripped) > 2 {
				continue
			}
			inMathBlock = true
			continue
		}
		if stripped == `\]` {
			inMathBlock = false
			continue
		}
		if reMathBegin.MatchString(stripped) {
			inMathBlock = true
			continue
		}
		if reMathEnd.MatchString(stripped) {
			inMathBlock = false
			continue
		}
		if inMathBlock {
			continue
		}

		// Handle indented code blocks (4 spaces or 1 tab)
		if stripped == "" {
			prevLineEmpty = true
			inIndentedCode = false
			inGitHubAlert = false
			continue
		}
		if (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) && (prevLineEmpty || inIndentedCode) {
			if !strings.HasPrefix(stripped, "- ") && !strings.HasPrefix(stripped, "* ") && !strings.HasPrefix(stripped, "+ ") && !strings.HasPrefix(stripped, ">") && !reNumberPrefix.MatchString(stripped) {
				inIndentedCode = true
				continue
			}
		}
		prevLineEmpty = false
		inIndentedCode = false

		// Skip horizontal rules
		if stripped == "---" || stripped == "___" || stripped == "***" {
			inNegativeContext = false
			inBannedList = false
			continue
		}

		// Skip markdown table rows
		if strings.HasPrefix(stripped, "|") && strings.HasSuffix(stripped, "|") {
			continue
		}

		// Heading detection
		mHead := reHead.FindStringSubmatch(line)
		if len(mHead) > 2 {
			headText := strings.TrimSpace(mHead[2])
			if reHeadPassed.MatchString(headText) {
				inNegativeContext = false
			} else if reHeadNeg.MatchString(headText) {
				inNegativeContext = true
			} else {
				inNegativeContext = false
			}
			inBannedList = false
			cleanHead := strings.TrimSpace(reNumberPrefix.ReplaceAllString(headText, ""))
			if rePageNumberHeading.MatchString(cleanHead) {
				continue
			}
			if reEBookHeading.MatchString(cleanHead) {
				inEBookSection = true
				inFrontmatterSection = true
				inIndex = false
				inTOC = false
				inCreditSection = false
				continue
			} else {
				inEBookSection = false
			}
			if reIndexHeading.MatchString(cleanHead) {
				inIndex = true
				inFrontmatterSection = false
				inTOC = false
				inCreditSection = false
			} else if reTOCHeading.MatchString(cleanHead) {
				inTOC = true
				inIndex = false
				inFrontmatterSection = false
				inCreditSection = false
			} else if reFrontmatterHeading.MatchString(cleanHead) {
				inFrontmatterSection = true
				inIndex = false
				inTOC = false
				inCreditSection = false
			} else if reCreditHeading.MatchString(cleanHead) {
				inCreditSection = true
				inCitationList = false
				inIndex = false
				inTOC = false
				inFrontmatterSection = false
			} else if inFrontmatterSection && !reSubstantiveHeading.MatchString(cleanHead) && !reNumberPrefix.MatchString(headText) {
				// Keep inFrontmatterSection if inside book front matter (e.g. title page heading)
			} else {
				inIndex = false
				inTOC = false
				inFrontmatterSection = false
				inCreditSection = false
				inCitationList = false
				inGlossaryDef = false
			}
			continue
		}

		if inEBookSection {
			continue
		}

		// Skip structural cataloging, index, credit, and table-of-contents lines
		if inIndex {
			if reGlossaryDef.MatchString(stripped) {
				inGlossaryDef = true
			}
			if inGlossaryDef {
				if strings.HasSuffix(stripped, ".") || strings.HasSuffix(stripped, ";") {
					inGlossaryDef = false
				}
				continue
			}
			if len(strings.Fields(stripped)) <= 4 ||
				reIndexLine.MatchString(stripped) ||
				reIndexCont.MatchString(stripped) ||
				reEpigraphAttribution.MatchString(stripped) ||
				reTOCLine.MatchString(stripped) ||
				reCatalogLine.MatchString(stripped) ||
				reAllUpperHeader.MatchString(stripped) ||
				reTrailingConnect.MatchString(stripped) ||
				reIndexAuthor.MatchString(stripped) ||
				reNotationRow.MatchString(stripped) ||
				strings.HasSuffix(stripped, ":") ||
				!reTerminalPunct.MatchString(stripped) {
				continue
			}
		}
		if inCreditSection {
			if reExerciseCitationStart.MatchString(stripped) {
				inCitationList = true
			}
			if inCitationList {
				continue
			}
			if reCreditLine.MatchString(stripped) || reRosterLine.MatchString(stripped) || reShortFragment.MatchString(stripped) || reIndexLine.MatchString(stripped) || reCatalogLine.MatchString(stripped) || (len(strings.Fields(stripped)) <= 4 && !strings.ContainsAny(stripped, ".!?")) {
				continue
			}
		}
		if inFrontmatterSection {
			if reCatalogLine.MatchString(stripped) || reCatalogCard.MatchString(stripped) || rePublisherCity.MatchString(stripped) || reCIPLine.MatchString(stripped) || rePublisherDisclaimer.MatchString(stripped) || reSpacedLetters.MatchString(stripped) || (len(strings.Fields(stripped)) <= 5 && !strings.ContainsAny(stripped, ".!?")) {
				continue
			}
		}
		if inTOC {
			if reTOCLine.MatchString(stripped) || reIndexLine.MatchString(stripped) || reCatalogLine.MatchString(stripped) {
				continue
			}
		}
		if reCatalogLine.MatchString(stripped) && len(ExtractSentences(stripped)) <= 1 {
			continue
		}

		// Track GitHub Alerts (> [!NOTE], > [!WARNING], etc.) as authored callout prose
		if reGitHubAlert.MatchString(line) {
			inGitHubAlert = true
		} else if !strings.HasPrefix(stripped, ">") {
			inGitHubAlert = false
		}

		// Check for list heading introducing banned / negative items
		if reBannedList.MatchString(stripped) {
			inBannedList = true
			continue
		} else if (strings.HasPrefix(stripped, "- **") && !reBannedList.MatchString(stripped)) ||
			(!strings.HasPrefix(stripped, "-") && !strings.HasPrefix(stripped, "*") && !strings.HasPrefix(stripped, "+") && !strings.HasPrefix(stripped, " ")) {
			inBannedList = false
		}

		// Educational quote / Negative example detection
		isNegExample := false

		// 1. Blockquotes demonstrating negative examples under negative context or explicit markers (never GitHub alerts)
		if strings.HasPrefix(stripped, ">") && !inGitHubAlert && (inNegativeContext || reNegBlockquote.MatchString(line)) {
			isNegExample = true
		}

		// 2. Bullet lines explicitly marked as Bad / Defect / Negative Example / Avoid / Strawman or diagnostic metadata
		if reNegBullet.MatchString(line) {
			isNegExample = true
		}

		// 3. Sub-items under banned/prohibited lists quoting bad phrases
		if inBannedList && reBannedListItem.MatchString(line) {
			isNegExample = true
		}

		if isNegExample {
			continue
		}

		bqDepth := countBlockquoteDepth(line)
		lineWithoutQuotes := reBlockquotePrefix.ReplaceAllString(line, "")
		startsList := reBulletPrefix.MatchString(lineWithoutQuotes) || reNumberPrefix.MatchString(lineWithoutQuotes)

		// Clean line of parenthetical negative quotes and annotations like (*"..."*) or (*e.g. "..."*)
		cleaned := reParenNeg.ReplaceAllString(line, " ")

		// Strip blockquote prefix (including multi-level nested blockquotes) and GitHub alert markers
		cleaned = reBlockquotePrefix.ReplaceAllString(cleaned, "")
		cleaned = reGitHubAlertTag.ReplaceAllString(cleaned, "")

		// Remove list markers
		cleaned = reBulletPrefix.ReplaceAllString(cleaned, "")
		cleaned = reNumberPrefix.ReplaceAllString(cleaned, "")

		cleaned = reSpacedEllipsis.ReplaceAllString(cleaned, "...")
		cleaned = strings.ReplaceAll(cleaned, "$$,", ",")
		cleaned = strings.ReplaceAll(cleaned, "$$ ,", ",")
		cleaned = strings.ReplaceAll(cleaned, "$,$", ",")
		cleaned = rePandocSplitComma.ReplaceAllString(cleaned, "$1, $2")
		cleaned = rePandocSplitDollarComma.ReplaceAllString(cleaned, ", $")
		cleaned = reImageRef.ReplaceAllString(cleaned, "")
		if isPureDisplayOrEquation(cleaned) || !reProseWords.MatchString(cleaned) {
			continue
		}

		if strings.TrimSpace(cleaned) != "" {
			proseLines = append(proseLines, LineInfo{
				Line:            idx,
				Content:         cleaned,
				StartsListItem:  startsList,
				BlockquoteDepth: bqDepth,
			})
			bodyLines = append(bodyLines, cleaned)
		}
	}

	fullProse := strings.Join(bodyLines, " ")
	return lines, fullProse, proseLines
}

const (
	punctChars  = "\"'”’*_.)"
	termChars   = ".!?"
	followChars = "\"'‘“`$*[(-"
)

var unconditionalAbbreviations = map[string]bool{
	"fig": true, "figs": true,
	"eq": true, "eqs": true,
	"sec": true, "secs": true, "sects": true,
	"cf": true, "vs": true, "v": true, "viz": true,
	"vol": true, "vols": true,
	"ch": true, "chs": true,
	"dr": true, "prof": true, "mr": true, "mrs": true, "ms": true,
	"inc": true, "ltd": true, "corp": true, "co": true,
	"jr": true, "sr": true,
	"nos": true, "approx": true, "ca": true, "dept": true, "univ": true,
}

func maskSpansForSentenceSplit(s string) string {
	masked := replaceInlineCodeSpans(s, 'x')
	return replaceInlineMathSpans(masked, 'x')
}

func hasNonLetterBoundaryBefore(s string, suffixLen int) bool {
	idx := len(s) - suffixLen
	if idx <= 0 {
		return true
	}
	rPrev, _ := utf8.DecodeLastRuneInString(s[:idx])
	return !unicode.IsLetter(rPrev)
}

func isProtectedAbbreviation(trimmedBefore string, afterSpace string) bool {
	if !strings.HasSuffix(trimmedBefore, ".") {
		return false
	}
	stem := trimmedBefore[:len(trimmedBefore)-1]
	if stem == "" {
		return false
	}
	stemLower := strings.ToLower(stem)

	// Multi-token / multi-period scholarly abbreviations
	for _, multi := range []string{"e.g", "i.e", "et al", "op. cit", "loc. cit"} {
		if strings.HasSuffix(stemLower, multi) && hasNonLetterBoundaryBefore(stemLower, len(multi)) {
			return true
		}
	}

	// Extract trailing alphabetic token before '.'
	end := len(stem)
	start := end
	for start > 0 {
		r, sz := utf8.DecodeLastRuneInString(stem[:start])
		if !unicode.IsLetter(r) {
			break
		}
		start -= sz
	}
	if start == end {
		return false
	}
	word := stem[start:end]
	wordLower := strings.ToLower(word)
	if start > 0 {
		rBefore, _ := utf8.DecodeLastRuneInString(stem[:start])
		if rBefore == '.' && (len(word) == 1 || (word == "D" && strings.HasSuffix(stem[:start], "Ph."))) {
			// Initialisms such as U.S., U.K., S.D.N.Y., Ph.D. (without matching filenames like pool.py. or doc.md.)
			return true
		}
	}
	if unconditionalAbbreviations[wordLower] {
		return true
	}

	// "No." (numero): protect when followed by a digit/# or when preceded by a noun on the same clause
	// (e.g., "Issue No. 4", "Contract No. B"), while preserving standalone "No. We reject..." sentence splits.
	if wordLower == "no" {
		if afterSpace != "" {
			rNext, _ := utf8.DecodeRuneInString(afterSpace)
			if unicode.IsDigit(rNext) || rNext == '#' {
				return true
			}
		}
		if word == "No" && start > 0 {
			prefix := strings.TrimSpace(stem[:start])
			if prefix != "" {
				rLast, _ := utf8.DecodeLastRuneInString(prefix)
				if !strings.ContainsRune(".!?;:", rLast) {
					return true
				}
			}
		}
	}

	return false
}

// ExtractSentences splits prose into distinct sentences, respecting scholarly abbreviations,
// inline math, and inline code spans.
func ExtractSentences(prose string) []string {
	shadow := maskSpansForSentenceSplit(prose)
	splits := make([][2]int, 0, 32)
	n := len(shadow)
	i := 0

	for i < n {
		r, size := utf8.DecodeRuneInString(shadow[i:])
		if unicode.IsSpace(r) {
			start := i
			for i < n {
				rNext, sNext := utf8.DecodeRuneInString(shadow[i:])
				if !unicode.IsSpace(rNext) {
					break
				}
				i += sNext
			}
			end := i

			leftOk := false
			var r1 rune
			if start > 0 {
				r1, _ = utf8.DecodeLastRuneInString(shadow[:start])
				if strings.ContainsRune(termChars, r1) {
					leftOk = true
				} else if strings.ContainsRune(punctChars, r1) {
					prefix1 := shadow[:start-utf8.RuneLen(r1)]
					if len(prefix1) > 0 {
						r2, _ := utf8.DecodeLastRuneInString(prefix1)
						if strings.ContainsRune(termChars, r2) {
							leftOk = true
						} else if strings.ContainsRune(punctChars, r2) {
							prefix2 := prefix1[:len(prefix1)-utf8.RuneLen(r2)]
							if len(prefix2) > 0 {
								r3, _ := utf8.DecodeLastRuneInString(prefix2)
								if strings.ContainsRune(termChars, r3) {
									leftOk = true
								}
							}
						}
					}
				}
			}

			if leftOk {
				winStart := 0
				if start > 40 {
					winStart = start - 40
					for winStart < start && !utf8.RuneStart(prose[winStart]) {
						winStart++
					}
				}
				tailWindow := prose[winStart:start]
				afterEnd := n
				if end+16 < afterEnd {
					afterEnd = end + 16
				}
				trimmedBefore := strings.TrimRight(tailWindow, " \"'”’*_)[]{}")
				if strings.HasSuffix(trimmedBefore, "..") || strings.HasSuffix(trimmedBefore, "…") {
					leftOk = false
				} else if r1 == '!' && len(tailWindow) > 1 && strings.HasSuffix(strings.TrimSpace(tailWindow[:len(tailWindow)-1]), "$") {
					leftOk = false
				} else if isProtectedAbbreviation(trimmedBefore, prose[end:afterEnd]) {
					leftOk = false
				}
			}

			rightOk := false
			if end < n {
				rf, _ := utf8.DecodeRuneInString(prose[end:])
				if unicode.IsLetter(rf) || unicode.IsDigit(rf) || strings.ContainsRune(followChars, rf) {
					rightOk = true
				}
			}

			if leftOk && rightOk {
				splits = append(splits, [2]int{start, end})
			}
		} else {
			i += size
		}
	}

	parts := make([]string, 0, len(splits)+1)
	lastEnd := 0
	for _, sp := range splits {
		parts = append(parts, prose[lastEnd:sp[0]])
		lastEnd = sp[1]
	}
	parts = append(parts, prose[lastEnd:])

	cleaned := make([]string, 0, len(parts))
	for _, s := range parts {
		st := strings.TrimSpace(s)
		if len(st) > 2 {
			cleaned = append(cleaned, st)
		}
	}
	return cleaned
}

var reWordCandidate = regexp.MustCompile(`[A-Za-z0-9_](?:[A-Za-z0-9_-]*[A-Za-z0-9_])?`)

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// TokenizeWords extracts words from text, preserving alphanumeric tokens matching Python's \b[A-Za-z0-9_-]+\b.
func TokenizeWords(text string) []string {
	matches := reWordCandidate.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return []string{}
	}
	words := make([]string, 0, len(matches))
	for _, m := range matches {
		start, end := m[0], m[1]
		if start > 0 {
			rBefore, _ := utf8.DecodeLastRuneInString(text[:start])
			if isWordRune(rBefore) {
				continue
			}
		}
		if end < len(text) {
			rAfter, _ := utf8.DecodeRuneInString(text[end:])
			if isWordRune(rAfter) {
				continue
			}
		}
		words = append(words, text[start:end])
	}
	return words
}

var reAlgoAnchor = regexp.MustCompile(`(?i)(?:^|\s)(?:\*\*)?(?:Algorithm\s+[A-Z0-9]+|[A-Z][0-9]+\.\s*\[)`)

// ComputeAnchorLag computes words from start of document or first header until first code block,
// table, display equation, or formal algorithm environment, skipping frontmatter and gate:off blocks.
// Returns nil if no anchor is found.
func ComputeAnchorLag(lines []string) *int {
	wordCount := 0
	inFrontmatter := false
	inGateOff := false
	prevLineEmpty := true

	for idx1, line := range lines {
		idx := idx1 + 1
		stripped := strings.TrimSpace(line)

		strippedNoCode := MaskInlineCode(stripped)
		if locOff := reGateOff.FindStringIndex(strippedNoCode); locOff != nil {
			if locOn := reGateOn.FindStringIndex(strippedNoCode[locOff[1]:]); locOn == nil {
				inGateOff = true
			}
			continue
		}
		if reGateOn.MatchString(strippedNoCode) {
			inGateOff = false
			continue
		}
		if inGateOff {
			continue
		}

		if idx == 1 && stripped == "---" {
			inFrontmatter = true
			continue
		}
		if inFrontmatter {
			if stripped == "---" {
				inFrontmatter = false
				prevLineEmpty = true
			}
			continue
		}
		if stripped == "" {
			prevLineEmpty = true
			continue
		}
		if strings.HasPrefix(stripped, "#") {
			prevLineEmpty = true
			continue
		}
		if (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) && prevLineEmpty {
			if !strings.HasPrefix(stripped, "- ") && !strings.HasPrefix(stripped, "* ") && !strings.HasPrefix(stripped, "+ ") && !strings.HasPrefix(stripped, ">") && !reNumberPrefix.MatchString(stripped) {
				return &wordCount
			}
		}
		strippedWithoutQuotes := strings.TrimLeft(stripped, "> ")
		if reFence.MatchString(strippedWithoutQuotes) {
			return &wordCount
		}
		if strings.HasPrefix(stripped, "|") && strings.HasSuffix(stripped, "|") {
			if strings.Contains(stripped, "-") {
				return &wordCount
			}
			if idx1+1 < len(lines) {
				nextStripped := strings.TrimSpace(lines[idx1+1])
				if strings.HasPrefix(nextStripped, "|") && strings.HasSuffix(nextStripped, "|") && strings.Contains(nextStripped, "-") {
					return &wordCount
				}
			}
		}
		if strings.HasPrefix(stripped, "$$") || stripped == `\[` || (strings.HasPrefix(stripped, `\[`) && strings.HasSuffix(stripped, `\]`)) || reMathBegin.MatchString(stripped) || reAlgoAnchor.MatchString(stripped) {
			return &wordCount
		}

		prevLineEmpty = false
		words := TokenizeWords(line)
		wordCount += len(words)
	}

	return nil
}

var reMarkdownHeading = regexp.MustCompile(`(?m)^#{1,6}\s+`)

// DetectRawStructuredData checks whether the input text appears to be raw JSON, XML, or HTML
// rather than a Markdown document.
func DetectRawStructuredData(text string) (bool, string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false, ""
	}
	// Markdown headings explicitly signal markdown documentation
	if reMarkdownHeading.MatchString(trimmed) {
		return false, ""
	}

	// Raw JSON object or array
	if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
		var js json.RawMessage
		if json.Unmarshal([]byte(trimmed), &js) == nil {
			return true, "JSON"
		}
	}

	// Raw XML or HTML document (excluding markdown HTML comments like <!-- gate:off -->)
	if strings.HasPrefix(trimmed, "<") && !strings.HasPrefix(trimmed, "<!--") {
		if strings.HasPrefix(trimmed, "<?xml") ||
			strings.HasPrefix(trimmed, "<!DOCTYPE") ||
			strings.HasPrefix(trimmed, "<!doctype") ||
			strings.HasPrefix(trimmed, "<html") {
			return true, "XML/HTML"
		}
		if strings.HasSuffix(trimmed, ">") && strings.Contains(trimmed, "</") {
			return true, "XML/HTML"
		}
	}

	return false, ""
}
