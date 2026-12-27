package app

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/pack"
	"github.com/jiayx/prep9/internal/scoring"
)

var keywordStopWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "of": true, "to": true,
	"in": true, "on": true, "at": true, "for": true, "by": true, "with": true, "from": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "it": true, "as": true,
	"true": true, "false": true, "yes": true, "no": true, "not": true, "given": true,
}

func normalizeKeywordToken(s string) string {
	s = strings.ToLower(strings.Trim(s, ".,;:!?\"'()[]{}—–-"))
	return s
}

func collectAnswerKeywords(details []scoring.QuestionResult, startQ, endQ int) map[string]bool {
	kw := map[string]bool{}
	for _, d := range details {
		if d.Number < startQ || d.Number > endQ {
			continue
		}
		for _, ans := range d.CorrectAnswers {
			// Skip bare option letters like "A", "B", "C", "i", "ii"
			trimmed := strings.TrimSpace(ans)
			if len(trimmed) <= 2 && !isDigits(trimmed) {
				continue
			}
			for _, tok := range strings.Fields(trimmed) {
				n := normalizeKeywordToken(tok)
				if len(n) >= 2 && !keywordStopWords[n] {
					kw[n] = true
				}
			}
		}
	}
	return kw
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

var (
	quoteEllipsisRe     = regexp.MustCompile(`(?:\.{3,}|…+)`)
	inlineQuoteRe       = regexp.MustCompile(`[“"]([^”"\n]{6,420})[”"]|‘([^’\n]{6,420})’`)
	parenEnglishQuoteRe = regexp.MustCompile(`[（(]([A-Za-z][A-Za-z0-9 ,.;:'’\-–—$%]{10,160})[）)]`)
	paraLetterRefRe     = regexp.MustCompile(`(?i)(?:Paragraph\s+([A-Z])\b|\b([A-Z])\s*段)`)
	paraNumRefRe        = regexp.MustCompile(`(?i)(?:Paragraph|Para\.?)\s+(\d+)\b|第\s*([0-9一二三四五六七八九十]+)\s*段`)
)

type evidenceQuote struct {
	QNum       int
	Text       string
	ParaHint   int // 0-based preferred paragraph index, or -1 if unspecified
	IsShortRef bool
}

type evidenceMatch struct {
	QNum  int
	Start int // rune offset in paragraph text
	End   int // rune offset in paragraph text
}

type reviewHitRange struct {
	QNum       int
	UTF16Start int
	UTF16End   int
}

func chineseNumToInt(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	digits := map[rune]int{'一': 1, '二': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
	runes := []rune(s)
	if len(runes) == 1 {
		if runes[0] == '十' {
			return 10
		}
		return digits[runes[0]]
	}
	if len(runes) == 2 && runes[0] == '十' {
		return 10 + digits[runes[1]]
	}
	if len(runes) == 2 && runes[1] == '十' {
		return digits[runes[0]] * 10
	}
	if len(runes) == 3 && runes[1] == '十' {
		return digits[runes[0]]*10 + digits[runes[2]]
	}
	return 0
}

// resolveParagraphHint infers a 0-based paragraph index from text like "Paragraph B", "E 段", or "第6段"/"第三段".
func resolveParagraphHint(text string, paragraphs []pack.Paragraph) int {
	if len(paragraphs) == 0 || text == "" {
		return -1
	}
	if m := paraLetterRefRe.FindStringSubmatch(text); m != nil {
		lbl := m[1]
		if lbl == "" {
			lbl = m[2]
		}
		lbl = strings.ToUpper(strings.TrimSpace(lbl))
		for i, p := range paragraphs {
			if strings.EqualFold(strings.TrimSpace(p.Label), lbl) {
				return i
			}
		}
		// Fallback: A -> 0, B -> 1, ... if paragraph labels aren't explicitly set
		if len(lbl) == 1 && lbl[0] >= 'A' && lbl[0] <= 'Z' {
			idx := int(lbl[0] - 'A')
			if idx < len(paragraphs) {
				return idx
			}
		}
	}
	if m := paraNumRefRe.FindStringSubmatch(text); m != nil {
		numStr := m[1]
		if numStr == "" {
			numStr = m[2]
		}
		n := chineseNumToInt(numStr)
		if n >= 1 && n <= len(paragraphs) {
			return n - 1
		}
	}
	return -1
}

func isEnglishSegment(s string) bool {
	letters := 0
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			letters++
		}
	}
	return letters >= 6
}

func collectEvidenceQuotes(details []scoring.QuestionResult, startQ, endQ int, paragraphs []pack.Paragraph) ([]evidenceQuote, map[int]int) {
	var quotes []evidenceQuote
	qParaHint := map[int]int{}

	for _, d := range details {
		if d.Number < startQ || d.Number > endQ {
			continue
		}
		hint := resolveParagraphHint(d.Prompt, paragraphs)
		if hint < 0 && strings.TrimSpace(d.Explanation) != "" {
			hint = resolveParagraphHint(d.Explanation, paragraphs)
		}
		if hint >= 0 {
			qParaHint[d.Number] = hint
		}
		if strings.TrimSpace(d.Explanation) == "" {
			continue
		}

		sections := parseExplanationSections(d.Explanation)
		foundExplicit := false

		// Tier 1: Explicit 原文 / Evidence sections
		for _, sec := range sections {
			if sec.Kind != "quote" {
				continue
			}
			for _, seg := range quoteEllipsisRe.Split(sec.Content, -1) {
				seg = strings.TrimSpace(seg)
				if isEnglishSegment(seg) && len(seg) >= 12 {
					quotes = append(quotes, evidenceQuote{QNum: d.Number, Text: seg, ParaHint: hint})
					foundExplicit = true
				}
			}
		}

		// Tier 2: Inline quoted English phrases/sentences inside 解析 / Explanation / plain text
		if !foundExplicit {
			seen := map[string]bool{}
			addInline := func(rawSeg string, isShort bool) {
				for _, seg := range quoteEllipsisRe.Split(rawSeg, -1) {
					seg = strings.TrimSpace(seg)
					if !isEnglishSegment(seg) || len(seg) < 6 {
						continue
					}
					// Skip bare option labels or short 1-word non-specific tokens unless scoped to a paragraph
					words := strings.Fields(seg)
					if len(words) < 2 && hint < 0 {
						continue
					}
					key := strings.ToLower(seg)
					if seen[key] {
						continue
					}
					seen[key] = true
					quotes = append(quotes, evidenceQuote{
						QNum:       d.Number,
						Text:       seg,
						ParaHint:   hint,
						IsShortRef: isShort || len(words) <= 2,
					})
				}
			}
			for _, sec := range sections {
				if sec.Kind != "analysis" && sec.Kind != "plain" {
					continue
				}
				for _, m := range inlineQuoteRe.FindAllStringSubmatch(sec.Content, -1) {
					seg := m[1]
					if seg == "" {
						seg = m[2]
					}
					addInline(seg, false)
				}
				for _, m := range parenEnglishQuoteRe.FindAllStringSubmatch(sec.Content, -1) {
					if len(strings.Fields(m[1])) >= 2 {
						addInline(m[1], true)
					}
				}
			}
		}
	}
	return quotes, qParaHint
}

// normalizeForMatch lowercases text, collapses punctuation/whitespace to single spaces,
// and returns the normalized string alongside a rune-index map back to the original runes.
func normalizeForMatch(runes []rune) (string, []int) {
	var b strings.Builder
	idxMap := make([]int, 0, len(runes))
	lastSpace := true
	for i, r := range runes {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			idxMap = append(idxMap, i)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			idxMap = append(idxMap, i)
			lastSpace = true
		}
	}
	s := b.String()
	if strings.HasSuffix(s, " ") {
		s = s[:len(s)-1]
		idxMap = idxMap[:len(idxMap)-1]
	}
	return s, idxMap
}

func findParagraphEvidenceMatches(paraIdx int, text string, quotes []evidenceQuote) ([]evidenceMatch, []int) {
	if len(quotes) == 0 || text == "" {
		return nil, nil
	}
	runes := []rune(text)
	normText, idxMap := normalizeForMatch(runes)
	if len(normText) == 0 {
		return nil, nil
	}
	var matches []evidenceMatch
	qSet := map[int]bool{}
	for _, q := range quotes {
		// Respect paragraph hint for short inline quotes so e.g. "appeared in" only highlights in the referenced paragraph
		if q.ParaHint >= 0 && q.IsShortRef && q.ParaHint != paraIdx {
			continue
		}
		normQ, _ := normalizeForMatch([]rune(q.Text))
		minLen := 10
		if q.ParaHint == paraIdx {
			minLen = 6
		}
		if len(normQ) < minLen {
			continue
		}
		searchFrom := 0
		for searchFrom < len(normText) {
			pos := strings.Index(normText[searchFrom:], normQ)
			if pos < 0 {
				break
			}
			byteStart := searchFrom + pos
			byteEnd := byteStart + len(normQ)
			rStartIdx := len([]rune(normText[:byteStart]))
			rEndIdx := len([]rune(normText[:byteEnd]))
			if rStartIdx < len(idxMap) && rEndIdx > rStartIdx && rEndIdx-1 < len(idxMap) {
				origS := idxMap[rStartIdx]
				origE := idxMap[rEndIdx-1] + 1
				matches = append(matches, evidenceMatch{QNum: q.QNum, Start: origS, End: origE})
				qSet[q.QNum] = true
			}
			searchFrom = byteEnd
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Start != matches[j].Start {
			return matches[i].Start < matches[j].Start
		}
		return matches[i].QNum < matches[j].QNum
	})
	qNums := make([]int, 0, len(qSet))
	for qn := range qSet {
		qNums = append(qNums, qn)
	}
	sort.Ints(qNums)
	return matches, qNums
}

type sentenceSpan struct {
	Start int // rune offset
	End   int // rune offset (exclusive)
}

// splitParagraphSentences splits a paragraph into sentence rune ranges for lexical fallback matching.
func splitParagraphSentences(text string) []sentenceSpan {
	runes := []rune(text)
	n := len(runes)
	if n == 0 {
		return nil
	}
	var out []sentenceSpan
	start := 0
	for start < n && unicode.IsSpace(runes[start]) {
		start++
	}
	for i := start; i < n; i++ {
		r := runes[i]
		isEnd := false
		if r == '.' || r == '!' || r == '?' {
			// Skip closing quotes/brackets immediately after punctuation
			end := i + 1
			for end < n && (runes[end] == '"' || runes[end] == '\'' || runes[end] == '”' || runes[end] == '’' || runes[end] == ')') {
				end++
			}
			// Sentence boundary if end of paragraph or followed by whitespace (avoiding abbreviations like "e.g." / "Dr.")
			if end == n || unicode.IsSpace(runes[end]) {
				if i-start >= 15 {
					out = append(out, sentenceSpan{Start: start, End: end})
					i = end
					for i < n && unicode.IsSpace(runes[i]) {
						i++
					}
					start = i
					i--
					isEnd = true
				}
			}
		} else if r == '\n' {
			if i > start {
				out = append(out, sentenceSpan{Start: start, End: i})
			}
			for i < n && unicode.IsSpace(runes[i]) {
				i++
			}
			start = i
			i--
			isEnd = true
		}
		_ = isEnd
	}
	if start < n {
		end := n
		for end > start && unicode.IsSpace(runes[end-1]) {
			end--
		}
		if end > start {
			out = append(out, sentenceSpan{Start: start, End: end})
		}
	}
	return out
}

func extractWeightedContentTokens(text string, weight float64, out map[string]float64) []string {
	var seq []string
	for _, raw := range strings.Fields(text) {
		tok := normalizeKeywordToken(raw)
		if len(tok) < 3 || keywordStopWords[tok] {
			continue
		}
		seq = append(seq, tok)
		if weight > out[tok] {
			out[tok] = weight
		}
	}
	return seq
}

func tokenStemMatch(a, b string) bool {
	if a == b {
		return true
	}
	if len(a) >= 5 && len(b) >= 5 {
		minL := len(a)
		if len(b) < minL {
			minL = len(b)
		}
		if minL >= 5 && a[:minL-1] == b[:minL-1] {
			return true
		}
		if strings.HasPrefix(a, b) && len(b) >= 5 {
			return true
		}
		if strings.HasPrefix(b, a) && len(a) >= 5 {
			return true
		}
	}
	return false
}

// locateFallbackSentenceInPassage finds the best-matching sentence in the passage for a question
// whose explanation is a plain paraphrase without verbatim quotes.
func locateFallbackSentenceInPassage(d scoring.QuestionResult, paragraphs []pack.Paragraph, paraHint int) (paraIdx int, span sentenceSpan, ok bool) {
	weights := map[string]float64{}
	expSeq := extractWeightedContentTokens(d.Explanation, 2.0, weights)
	promptSeq := extractWeightedContentTokens(d.Prompt, 1.0, weights)
	for _, ans := range d.CorrectAnswers {
		extractWeightedContentTokens(ans, 2.5, weights)
	}
	if len(weights) == 0 {
		return -1, sentenceSpan{}, false
	}

	// Build content-token bigrams from explanation & prompt for phrase precision
	bigrams := map[string]bool{}
	for _, seq := range [][]string{expSeq, promptSeq} {
		for i := 0; i+1 < len(seq); i++ {
			bigrams[seq[i]+" "+seq[i+1]] = true
		}
	}

	bestScore := 0.0
	bestMatches := 0
	bestPara := -1
	var bestSpan sentenceSpan

	for pi, para := range paragraphs {
		if paraHint >= 0 && pi != paraHint {
			continue
		}
		runes := []rune(para.Text)
		sents := splitParagraphSentences(para.Text)
		for _, sp := range sents {
			sentText := string(runes[sp.Start:sp.End])
			sentToks := make([]string, 0, 24)
			for _, raw := range strings.Fields(sentText) {
				tok := normalizeKeywordToken(raw)
				if len(tok) >= 3 && !keywordStopWords[tok] {
					sentToks = append(sentToks, tok)
				}
			}
			if len(sentToks) == 0 {
				continue
			}

			score := 0.0
			matched := map[string]bool{}
			for qTok, w := range weights {
				for _, sTok := range sentToks {
					if tokenStemMatch(qTok, sTok) {
						if !matched[qTok] {
							matched[qTok] = true
							if qTok == sTok {
								score += w
							} else {
								score += w * 0.8
							}
						}
						break
					}
				}
			}
			for i := 0; i+1 < len(sentToks); i++ {
				if bigrams[sentToks[i]+" "+sentToks[i+1]] {
					score += 1.5
				}
			}
			if score > bestScore {
				bestScore = score
				bestMatches = len(matched)
				bestPara = pi
				bestSpan = sp
			}
		}
	}

	if bestPara < 0 {
		return -1, sentenceSpan{}, false
	}
	if paraHint >= 0 {
		if bestMatches < 1 {
			return -1, sentenceSpan{}, false
		}
		return bestPara, bestSpan, true
	}
	if bestMatches < 2 || bestScore < 3.0 {
		return -1, sentenceSpan{}, false
	}
	return bestPara, bestSpan, true
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func buildReviewHighlightedSpans(text string, fs float32, fg style.Color, kw map[string]bool, matches []evidenceMatch, focusQ int) ([]ui.Span, []reviewHitRange) {
	return buildReviewHighlightedSpansWithPalette(text, fs, fg, kw, matches, focusQ, WorkspacePalette{
		EvBg:      style.Hex("#fef08a"),
		EvFg:      style.Hex("#713f12"),
		EvFocusBg: style.Hex("#dbeafe"),
		EvFocusFg: style.Hex("#1e3a8a"),
		EvBadgeBg: style.Hex("#fde68a"),
		EvBadgeFg: style.Hex("#92400e"),
	})
}

func buildReviewHighlightedSpansWithPalette(text string, fs float32, fg style.Color, kw map[string]bool, matches []evidenceMatch, focusQ int, wp WorkspacePalette) ([]ui.Span, []reviewHitRange) {
	if len(kw) == 0 && len(matches) == 0 {
		return []ui.Span{{Text: text, Style: style.Of(style.FontSize(fs), style.TextColor(fg))}}, nil
	}
	runes := []rune(text)
	if len(runes) == 0 {
		return []ui.Span{{Text: text, Style: style.Of(style.FontSize(fs), style.TextColor(fg))}}, nil
	}

	// Track per-rune question ownership (focused question wins overlaps) and keyword mask.
	qOwner := make([]int, len(runes))
	kwMask := make([]bool, len(runes))
	// Record inline [Q#] badge insertion points at the first match of each question in this paragraph.
	badgeAt := map[int][]int{}
	seenBadgeQ := map[int]bool{}
	for _, m := range matches {
		if !seenBadgeQ[m.QNum] && m.Start >= 0 && m.Start < len(runes) {
			seenBadgeQ[m.QNum] = true
			badgeAt[m.Start] = append(badgeAt[m.Start], m.QNum)
		}
		for k := m.Start; k < m.End && k < len(runes); k++ {
			if qOwner[k] == 0 || m.QNum == focusQ {
				qOwner[k] = m.QNum
			}
		}
	}

	if len(kw) > 0 {
		i := 0
		for i < len(runes) {
			for i < len(runes) && unicode.IsSpace(runes[i]) {
				i++
			}
			ws := i
			for i < len(runes) && !unicode.IsSpace(runes[i]) {
				i++
			}
			we := i
			if we > ws && kw[normalizeKeywordToken(string(runes[ws:we]))] {
				for k := ws; k < we; k++ {
					kwMask[k] = true
				}
			}
		}
	}

	spans := make([]ui.Span, 0, 24)
	var hits []reviewHitRange
	uPos := 0

	emitBadges := func(idx int) {
		qs := badgeAt[idx]
		if len(qs) == 0 {
			return
		}
		for _, qn := range qs {
			tag := fmt.Sprintf(" Q%d ", qn)
			sp := ui.Span{
				Text:  tag,
				Style: style.Of(style.FontSize(fs-2.5), style.FontWeight(700), style.Background(wp.EvBadgeBg), style.TextColor(wp.EvBadgeFg), style.Radius(3), style.Padding(0.5, 0)),
			}
			if qn == focusQ {
				sp.Style = style.Of(sp.Style, style.Background(style.Hex("#2563eb")), style.TextColor(style.Hex("#ffffff")))
			}
			uLen := utf16Len(tag)
			hits = append(hits, reviewHitRange{QNum: qn, UTF16Start: uPos, UTF16End: uPos + uLen})
			spans = append(spans, sp)
			uPos += uLen

			// Tiny separator space after badge
			sep := " "
			spans = append(spans, ui.Span{Text: sep, Style: style.Of(style.FontSize(fs), style.TextColor(fg))})
			uPos += 1
		}
	}

	segStart := 0
	emitBadges(0)
	for i := 1; i <= len(runes); i++ {
		splitHere := i == len(runes) ||
			qOwner[i] != qOwner[segStart] ||
			kwMask[i] != kwMask[segStart] ||
			len(badgeAt[i]) > 0
		if splitHere {
			if i > segStart {
				segText := string(runes[segStart:i])
				sp := ui.Span{Text: segText, Style: style.Of(style.FontSize(fs), style.TextColor(fg))}
				qn := qOwner[segStart]
				if qn > 0 || kwMask[segStart] {
					bg, fg := wp.EvBg, wp.EvFg
					if qn > 0 && qn == focusQ {
						bg, fg = wp.EvFocusBg, wp.EvFocusFg
					}
					sp.Style = style.Of(sp.Style, style.Background(bg), style.TextColor(fg), style.Radius(2), style.Padding(.5, 0))
				}
				uLen := utf16Len(segText)
				if qn > 0 {
					hits = append(hits, reviewHitRange{QNum: qn, UTF16Start: uPos, UTF16End: uPos + uLen})
				}
				spans = append(spans, sp)
				uPos += uLen
			}
			if i < len(runes) {
				emitBadges(i)
			}
			segStart = i
		}
	}
	return spans, hits
}

func buildKeywordHighlightedSpans(text string, fs float32, fg style.Color, kw map[string]bool) []ui.Span {
	spans, _ := buildReviewHighlightedSpans(text, fs, fg, kw, nil, 0)
	return spans
}

type speakerStyle struct {
	bg style.Color
	fg style.Color
}

var speakerPalette = []speakerStyle{
	{bg: style.Hex("#eef2ff"), fg: style.Hex("#3730a3")}, // Indigo
	{bg: style.Hex("#ecfdf5"), fg: style.Hex("#047857")}, // Emerald
	{bg: style.Hex("#fffbeb"), fg: style.Hex("#b45309")}, // Amber
	{bg: style.Hex("#faf5ff"), fg: style.Hex("#7e22ce")}, // Purple
	{bg: style.Hex("#fff1f2"), fg: style.Hex("#be123c")}, // Rose
	{bg: style.Hex("#ecfeff"), fg: style.Hex("#0e7490")}, // Cyan
}

var speakerPaletteDark = []speakerStyle{
	{bg: style.Hex("#1e2a4a"), fg: style.Hex("#a5b4fc")}, // Indigo
	{bg: style.Hex("#0f2e24"), fg: style.Hex("#6ee7b7")}, // Emerald
	{bg: style.Hex("#33250b"), fg: style.Hex("#fcd34d")}, // Amber
	{bg: style.Hex("#2e1a47"), fg: style.Hex("#d8b4fe")}, // Purple
	{bg: style.Hex("#3b1520"), fg: style.Hex("#fda4af")}, // Rose
	{bg: style.Hex("#0f2d38"), fg: style.Hex("#67e8f9")}, // Cyan
}

func speakerColorMap(lines []pack.TranscriptLine, isDark bool) map[string]speakerStyle {
	pal := speakerPalette
	if isDark {
		pal = speakerPaletteDark
	}
	m := make(map[string]speakerStyle)
	idx := 0
	for _, l := range lines {
		if l.IsPrompt() {
			continue
		}
		key := strings.TrimSpace(l.Speaker)
		if key == "" {
			continue
		}
		if _, exists := m[key]; !exists {
			m[key] = pal[idx%len(pal)]
			idx++
		}
	}
	return m
}

func (a *App) viewResults() {
	c := ui.Current()
	if a.ActiveTest == nil {
		a.Screen = ScreenHome
		return
	}

	wp := workspacePalette()
	bar := c.TitleBar()
	att := a.activeAttempt()
	lScore := scoring.ScoreListening(a.ActiveTest, att.ListeningAnswers)
	rScore := scoring.ScoreReading(a.ActiveTest, att.ReadingAnswers)

	hasListening := len(a.ActiveTest.Listening.Parts) > 0
	hasWriting := a.ActiveTest.Writing.Task1.Instruction != "" || a.ActiveTest.Writing.Task2.Prompt != ""
	if !hasListening && a.ResultsTab == "listening" {
		a.ResultsTab = "reading"
	}

	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		// Modern Native Review Header
		ui.Row().Style(style.Width(style.Fill), style.Dynamic(func() style.Attr {
			b := bar.Get()
			return style.Of(style.Height(max(b.Height+12, 56)), style.Padding(0, max(b.Right+12, 20), 0, max(b.Left+12, 20)))
		}), style.NoShrink(true), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.Justify(style.SpaceBetween), style.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(12)).Children(func() {
				viewBackIconButton("res-back", style.Palette.Surface, wp.RowHover, style.Palette.Border, style.Palette.TextMuted).OnClick(func() {
					a.Audio.Close()
					a.syncPlayback()
					a.Screen = ScreenHome
					a.page.Notify()
				})
				ui.Text(a.ActiveTest.Title+" — Review").Style(style.FontSize(15.5), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
			})

			ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
				if hasListening {
					ui.Box().Style(style.Padding(4, 11), style.Radius(999), style.Background(wp.BlueBg), style.BorderWidth(1), style.BorderColor(wp.BlueBdr)).Children(func() {
						ui.Textf("Listening %.1f (%d/%d)", lScore.Band, lScore.RawScore, lScore.Total).Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(wp.BlueFg))
					})
				}
				ui.Box().Style(style.Padding(4, 11), style.Radius(999), style.Background(wp.GreenBg), style.BorderWidth(1), style.BorderColor(wp.GreenBdr)).Children(func() {
					ui.Textf("Reading %d/%d", rScore.RawScore, rScore.Total).Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(wp.GreenFg))
				})
				if a.ResultsTab == "reading" || a.ResultsTab == "listening" {
					ui.Button("Export MD").Key("res-exp-md").OnClick(func() {
						if a.ResultsTab == "reading" {
							a.ExportReviewMarkdown(a.ActiveTest.Title, "reading", rScore)
						} else {
							a.ExportReviewMarkdown(a.ActiveTest.Title, "listening", lScore)
						}
					})
				}
				if a.ConfirmResetPackID == a.ActiveTest.ID {
					ui.Button("Cancel").Key("res-rst-cancel").OnClick(func() {
						a.ConfirmResetPackID = ""
						a.page.Notify()
					})
					ui.Button("Confirm Restart").Key("res-rst-ok").Style(style.TextColor(style.Palette.Danger)).OnClick(func() {
						if !hasListening {
							_ = a.State.ResetAttempt(a.ActiveTest.ID)
							a.ConfirmResetPackID = ""
							a.OpenTest(a.ActiveTest.ID, "reading", "single")
						} else {
							a.RestartTest(a.ActiveTest.ID)
						}
					})
				} else {
					ui.Button("Restart Test").Key("res-rst").OnClick(func() {
						a.ConfirmResetPackID = a.ActiveTest.ID
						a.page.Notify()
					})
				}
			})
		})

		// Prominent Score & Band Conversion Banner
		ui.Row().Style(style.Width(style.Fill), style.Padding(14, 24), style.Background(style.Palette.Background), style.Gap(14)).Children(func() {
			lPct := 0.0
			if lScore.Total > 0 {
				lPct = float64(lScore.RawScore) / float64(lScore.Total)
			}
			rPct := 0.0
			if rScore.Total > 0 {
				rPct = float64(rScore.RawScore) / float64(rScore.Total)
			}
			w1Words := scoring.CountWords(att.WritingTask1)
			w2Words := scoring.CountWords(att.WritingTask2)

			if hasListening {
				// Listening Score Card
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(12, 16), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Gap(6)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
						ui.Text("LISTENING").Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
						ui.Textf("Band %.1f", lScore.Band).Style(style.FontSize(20), style.FontWeight(style.Bold), style.TextColor(wp.BlueFg))
					})
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
						ui.Textf("%d / %d Correct", lScore.RawScore, lScore.Total).Style(style.FontSize(13), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
						ui.Textf("%.0f%%", lPct*100).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					})
					ui.ProgressBar(lPct).Style(style.Width(style.Fill))
				})
			}

			// Reading Score Card
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(12, 16), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Gap(6)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					ui.Text("READING").Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
					if rScore.Total >= 35 {
						ui.Textf("Band %.1f", rScore.Band).Style(style.FontSize(20), style.FontWeight(style.Bold), style.TextColor(wp.GreenFg))
					} else {
						ui.Textf("%.0f%% Accuracy", rPct*100).Style(style.FontSize(18), style.FontWeight(style.Bold), style.TextColor(wp.GreenFg))
					}
				})
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					ui.Textf("%d / %d Correct", rScore.RawScore, rScore.Total).Style(style.FontSize(13), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
					ui.Textf("%.0f%%", rPct*100).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				})
				ui.ProgressBar(rPct).Style(style.Width(style.Fill))
			})

			if hasWriting {
				// Writing Summary Card
				writingAccent := style.Hex("#7e22ce")
				if wp.IsDark {
					writingAccent = style.Hex("#c084fc")
				}
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(12, 16), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Gap(6)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
						ui.Text("WRITING").Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
						if w1Words+w2Words == 0 {
							ui.Text("Not Attempted").Style(style.FontSize(15), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
						} else {
							ui.Text("Self-Review").Style(style.FontSize(15), style.FontWeight(style.Bold), style.TextColor(writingAccent))
						}
					})
					ui.Textf("Task 1: %d words  ·  Task 2: %d words", w1Words, w2Words).Style(style.FontSize(12.5), style.TextColor(style.Palette.Text), style.Width(style.Fill))
					ui.Text("Compare your essays with Band 8.5 samples").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Width(style.Fill))
				})
			}
		})

		// Modern Segmented Section Tabs (only show sections present in this pack)
		var sectionTabs []segmentedTab
		if hasListening {
			sectionTabs = append(sectionTabs, segmentedTab{ID: "listening", Label: "Listening Intensive"})
		}
		sectionTabs = append(sectionTabs, segmentedTab{ID: "reading", Label: "Reading Breakdown"})
		if hasWriting {
			sectionTabs = append(sectionTabs, segmentedTab{ID: "writing", Label: "Writing & Samples"})
		}
		if len(sectionTabs) > 1 {
			ui.Row().KeepFocus().Style(style.Width(style.Fill), style.Padding(10, 24), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				viewSegmentedTabs("rtab", a.ResultsTab, sectionTabs, 13, func(picked string) {
					a.ResultsTab = picked
					a.resetReviewScroll()
					a.ReviewFocusQ.Set(0)
					if picked == "listening" {
						a.loadPartAudio(a.ReviewPart)
					} else {
						a.Audio.Pause()
						a.syncPlayback()
					}
					a.page.Notify()
				})
			})
		}

		// Content
		switch a.ResultsTab {
		case "listening":
			a.viewResultsListening(lScore)
		case "reading":
			// Reading highlights change how the passage is split into spans.
			ui.Dynamic(func() { a.viewResultsReading(rScore, a.HighlightKeywords.Get()) })
		default:
			a.viewResultsWriting()
		}
	})
}

type listeningQAnchor struct {
	LineIdx   int
	WordStart int // inclusive word index in strings.Fields(line.Text); -1 if whole line
	WordEnd   int // exclusive word index
}

var inlineQuotedSpanRe = regexp.MustCompile(`["“]([^"”]{6,})["”]`)

func extractListeningQuoteSegments(exp string) []string {
	var segs []string
	for _, m := range inlineQuotedSpanRe.FindAllStringSubmatch(exp, -1) {
		if len(m) >= 2 {
			s := strings.TrimSpace(m[1])
			if s != "" {
				segs = append(segs, s)
			}
		}
	}
	return segs
}

func tokenizeNormalized(s string) []string {
	raw := strings.Fields(s)
	out := make([]string, 0, len(raw))
	for _, w := range raw {
		n := normalizeKeywordToken(w)
		if n != "" {
			out = append(out, n)
		}
	}
	return out
}

// Match a part once. A shared word normally belongs to the first matching
// question. Selecting a different question can also reveal an exact reply
// outside the primary quote, without moving either question's jump target.
type listeningEvidence struct {
	primary    int
	additional []int
}

func (e listeningEvidence) question(focus int) int {
	if slices.Contains(e.additional, focus) {
		return focus
	}
	return e.primary
}

// locateListeningQuestions locates each listening question in startQ..endQ to its best-matching
// transcript line and word span, using quote matching, answer phrase matching, and keyword fallback.
func locateListeningQuestions(lines []pack.TranscriptLine, details []scoring.QuestionResult, startQ, endQ int) (map[int]listeningQAnchor, [][]int, [][]listeningEvidence, map[int]map[int][]int) {
	nLines := len(lines)
	qToAnchor := make(map[int]listeningQAnchor)
	lineQNums := make([][]int, nLines)
	lineWordQ := make([][]listeningEvidence, nLines)
	// lineWordBadges[li][wi] = sorted Q# badges to display right before word wi
	lineWordBadges := make(map[int]map[int][]int)

	lineNorm := make([][]string, nLines)
	for li, l := range lines {
		// Keep original row indices for seeking, even when prompts are hidden.
		if l.IsPrompt() {
			continue
		}
		ws := strings.Fields(l.Text)
		lineWordQ[li] = make([]listeningEvidence, len(ws))
		norms := make([]string, len(ws))
		for wi, w := range ws {
			norms[wi] = normalizeKeywordToken(w)
		}
		lineNorm[li] = norms
	}

	// Sort relevant details by question number to preserve IELTS listening chronological order
	var partDetails []scoring.QuestionResult
	for _, d := range details {
		if d.Number >= startQ && d.Number <= endQ {
			partDetails = append(partDetails, d)
		}
	}
	sort.Slice(partDetails, func(i, j int) bool { return partDetails[i].Number < partDetails[j].Number })

	prevLine, prevWord := 0, 0

	findTokenSpan := func(qToks []string, minFrac float64) (int, int, int, float64) {
		if len(qToks) == 0 {
			return -1, -1, -1, 0
		}
		bestLine, bestStart, bestEnd := -1, -1, -1
		bestScore := 0.0

		qSet := make(map[string]bool, len(qToks))
		for _, tok := range qToks {
			qSet[tok] = true
		}
		winLen := len(qToks)

		for li, norms := range lineNorm {
			if len(norms) == 0 {
				continue
			}
			// 1. Exact contiguous match (highest priority)
			if len(norms) >= winLen {
				for wi := 0; wi <= len(norms)-winLen; wi++ {
					matched := 0
					for k := 0; k < winLen; k++ {
						if norms[wi+k] == qToks[k] {
							matched++
						}
					}
					if matched == winLen {
						score := float64(winLen)*3.0 + 10.0
						if li > prevLine || (li == prevLine && wi >= prevWord) {
							score += 1.5
						}
						if score > bestScore {
							bestScore = score
							bestLine = li
							bestStart = wi
							bestEnd = wi + winLen
						}
					}
				}
			}
			// 2. Fuzzy window overlap (handles minor punctuation/contraction/dash differences)
			if winLen >= 3 {
				wSize := winLen + 2
				if wSize > len(norms) {
					wSize = len(norms)
				}
				for wi := 0; wi <= len(norms)-wSize; wi++ {
					hit := 0
					seen := make(map[string]bool, len(qSet))
					firstHit, lastHit := -1, -1
					for k := 0; k < wSize; k++ {
						tok := norms[wi+k]
						if qSet[tok] && !seen[tok] {
							seen[tok] = true
							hit++
							if firstHit < 0 {
								firstHit = wi + k
							}
							lastHit = wi + k + 1
						}
					}
					frac := float64(hit) / float64(len(qSet))
					if hit >= 2 && frac >= minFrac {
						score := float64(hit)*2.0 + frac*5.0
						if li > prevLine || (li == prevLine && firstHit >= prevWord) {
							score += 1.5
						}
						if score > bestScore {
							bestScore = score
							bestLine = li
							bestStart = firstHit
							bestEnd = lastHit
						}
					}
				}
			}
		}
		return bestLine, bestStart, bestEnd, bestScore
	}

	listeningMetaStopWords := map[string]bool{
		"both": true, "either": true, "order": true, "accepted": true, "choose": true,
		"first": true, "second": true, "third": true, "correct": true, "letter": true,
		"letters": true, "question": true, "questions": true, "answer": true, "answers": true,
		"says": true, "states": true, "mentions": true, "explains": true, "adds": true,
		"which": true, "what": true, "where": true, "when": true, "that": true, "this": true,
		"with": true, "from": true, "have": true, "about": true, "their": true, "they": true,
	}

	// Track extra quoted anchors from the previous question when a shared multi-select pair
	// (e.g. Q21/22 or Q23/24) puts both evidence quotes in Q21/Q23's explanation and a boilerplate
	// "Both B and C are accepted in either order" note in Q22/Q24.
	var prevExtraAnchors []listeningQAnchor
	var prevAnchor *listeningQAnchor
	var prevAnswersKey string
	quotes := make(map[int][]listeningQAnchor)

	answersKey := func(ans []string) string {
		norm := make([]string, 0, len(ans))
		for _, a := range ans {
			if s := normalizeKeywordToken(a); s != "" {
				norm = append(norm, s)
			}
		}
		sort.Strings(norm)
		return strings.Join(norm, ",")
	}

	for i, d := range partDetails {
		anchor := listeningQAnchor{LineIdx: -1, WordStart: -1, WordEnd: -1}
		curAnsKey := answersKey(d.CorrectAnswers)
		sameGroupAsPrev := i > 0 && prevAnchor != nil && len(d.CorrectAnswers) >= 2 &&
			curAnsKey != "" && curAnsKey == prevAnswersKey &&
			partDetails[i-1].Number+1 == d.Number && slices.Equal(partDetails[i-1].Options, d.Options)

		// Tier 1: Quoted evidence in explanation
		segs := extractListeningQuoteSegments(d.Explanation)
		var matchedSegAnchors []listeningQAnchor
		bestScore := 0.0
		for _, seg := range segs {
			qToks := tokenizeNormalized(seg)
			if len(qToks) == 0 {
				continue
			}
			li, ws, we, sc := findTokenSpan(qToks, 0.55)
			if li >= 0 {
				anc := listeningQAnchor{LineIdx: li, WordStart: ws, WordEnd: we}
				matchedSegAnchors = append(matchedSegAnchors, anc)
				if len(d.CorrectAnswers) == 1 && len(segs) > 1 &&
					slices.Equal(lineNorm[li][ws:we], qToks) {
					quotes[d.Number] = append(quotes[d.Number], anc)
				}
				if sc > bestScore {
					bestScore = sc
					anchor = anc
				}
			}
		}
		// If this question has multiple quotes (e.g. Q23 has quote1 for Line 10 + quote2 for Line 11),
		// anchor this question to the earliest quote and save the remaining quotes for the paired question (Q24).
		var nextExtraAnchors []listeningQAnchor
		if len(matchedSegAnchors) >= 2 {
			sort.Slice(matchedSegAnchors, func(i, j int) bool {
				if matchedSegAnchors[i].LineIdx != matchedSegAnchors[j].LineIdx {
					return matchedSegAnchors[i].LineIdx < matchedSegAnchors[j].LineIdx
				}
				return matchedSegAnchors[i].WordStart < matchedSegAnchors[j].WordStart
			})
			matchedSegAnchors = slices.CompactFunc(matchedSegAnchors, func(a, b listeningQAnchor) bool {
				return a.LineIdx == b.LineIdx && a.WordStart == b.WordStart
			})
			anchor = matchedSegAnchors[0]
			nextExtraAnchors = matchedSegAnchors[1:]
		}

		// Some packs repeat both quotes on each question. Consume the next
		// piece of evidence even when we found the first one a second time.
		if sameGroupAsPrev && (anchor.LineIdx < prevAnchor.LineIdx ||
			anchor.LineIdx == prevAnchor.LineIdx && anchor.WordStart <= prevAnchor.WordStart) {
			if len(prevExtraAnchors) > 0 {
				anchor = prevExtraAnchors[0]
				nextExtraAnchors = prevExtraAnchors[1:]
			} else if anchor.LineIdx < 0 {
				anchor = *prevAnchor
			}
		}

		// Tier 2: Correct answer phrase match (skip single-letter MCQ keys & TRUE/FALSE/YES/NO)
		if anchor.LineIdx < 0 {
			for _, ans := range d.CorrectAnswers {
				aToks := tokenizeNormalized(ans)
				if len(aToks) == 0 {
					continue
				}
				if len(aToks) == 1 && (len(aToks[0]) <= 2 || aToks[0] == "true" || aToks[0] == "false" || aToks[0] == "yes" || aToks[0] == "no") {
					continue
				}
				li, ws, we, sc := findTokenSpan(aToks, 0.8)
				if li >= 0 && sc > bestScore {
					bestScore = sc
					anchor = listeningQAnchor{LineIdx: li, WordStart: ws, WordEnd: we}
				}
			}
		}

		// Tier 3: Keyword overlap from explanation / prompt (strictly respects chronological order >= prevLine)
		if anchor.LineIdx < 0 {
			kw := collectAnswerKeywords([]scoring.QuestionResult{d}, d.Number, d.Number)
			if len(kw) == 0 {
				for _, tok := range tokenizeNormalized(d.Explanation + " " + d.Prompt) {
					if len(tok) >= 4 && !keywordStopWords[tok] && !listeningMetaStopWords[tok] {
						kw[tok] = true
					}
				}
			}
			if len(kw) > 0 {
				bestLine, bestW := -1, -1
				bestHits := 0.0
				for li, norms := range lineNorm {
					// Never jump backward before prevLine on a loose Tier-3 keyword fallback
					if li < prevLine {
						continue
					}
					hits := 0
					firstW := -1
					seen := map[string]bool{}
					for wi, tok := range norms {
						if kw[tok] && !seen[tok] {
							seen[tok] = true
							hits++
							if firstW < 0 {
								firstW = wi
							}
						}
					}
					if hits > 0 {
						sc := float64(hits)
						if sc > bestHits {
							bestHits = sc
							bestLine = li
							bestW = firstW
						}
					}
				}
				if bestLine >= 0 {
					we := bestW + 1
					if bestW < 0 {
						we = -1
					}
					anchor = listeningQAnchor{LineIdx: bestLine, WordStart: bestW, WordEnd: we}
				}
			}
		}

		if anchor.LineIdx >= 0 {
			qToAnchor[d.Number] = anchor
			lineQNums[anchor.LineIdx] = append(lineQNums[anchor.LineIdx], d.Number)
			prevLine = anchor.LineIdx
			if anchor.WordStart >= 0 {
				prevWord = anchor.WordStart
				for wi := anchor.WordStart; wi < anchor.WordEnd && wi < len(lineWordQ[anchor.LineIdx]); wi++ {
					word := &lineWordQ[anchor.LineIdx][wi]
					if word.primary == 0 {
						word.primary = d.Number
					} else {
						word.additional = append(word.additional, d.Number)
					}
				}
				if lineWordBadges[anchor.LineIdx] == nil {
					lineWordBadges[anchor.LineIdx] = map[int][]int{}
				}
				lineWordBadges[anchor.LineIdx][anchor.WordStart] = append(lineWordBadges[anchor.LineIdx][anchor.WordStart], d.Number)
			}
			ancCopy := anchor
			prevAnchor = &ancCopy
			prevExtraAnchors = nextExtraAnchors
			prevAnswersKey = curAnsKey
		} else {
			prevAnchor = nil
		}
	}

	// A question and the reply that explains its answer can be separate
	// quotes. Show both on focus, with one badge and one playback target.
	// Leave shared multi-select quotes to their individual questions.
	for q, spans := range quotes {
		next, hasNext := qToAnchor[q+1]
		for _, span := range spans {
			if hasNext && (span.LineIdx > next.LineIdx ||
				span.LineIdx == next.LineIdx && span.WordEnd > next.WordStart) {
				continue
			}
			for wi := span.WordStart; wi < span.WordEnd; wi++ {
				word := &lineWordQ[span.LineIdx][wi]
				if word.primary == 0 {
					word.additional = append(word.additional, q)
				}
			}
		}
	}
	return qToAnchor, lineQNums, lineWordQ, lineWordBadges
}

func (a *App) viewResultsListening(lScore scoring.SectionScore) {
	wp := workspacePalette()
	var part *pack.ListeningPart
	for i := range a.ActiveTest.Listening.Parts {
		if a.ActiveTest.Listening.Parts[i].PartNumber == a.ReviewPart {
			part = &a.ActiveTest.Listening.Parts[i]
			break
		}
	}
	if part == nil && len(a.ActiveTest.Listening.Parts) > 0 {
		part = &a.ActiveTest.Listening.Parts[0]
	}
	if part == nil {
		return
	}

	timings := a.ActiveTimings[strconv.Itoa(part.PartNumber)]
	spkColors := speakerColorMap(part.Transcript, wp.IsDark)
	var hasInstructions, hasExamples bool
	for _, l := range part.Transcript {
		hasInstructions = hasInstructions || l.Kind == pack.TranscriptInstruction
		hasExamples = hasExamples || l.Kind == pack.TranscriptExample
	}
	startQ := (part.PartNumber-1)*10 + 1
	endQ := part.PartNumber * 10
	partKeywords := collectAnswerKeywords(lScore.Details, startQ, endQ)
	qToAnchor, lineQNums, lineWordQ, lineWordBadges := locateListeningQuestions(part.Transcript, lScore.Details, startQ, endQ)

	seekToAnchor := func(anchor listeningQAnchor) {
		if anchor.LineIdx < 0 || anchor.LineIdx >= len(timings) {
			return
		}
		seekSec := timings[anchor.LineIdx].Start
		if anchor.WordStart >= 0 && anchor.WordStart < len(timings[anchor.LineIdx].Words) {
			seekSec = timings[anchor.LineIdx].Words[anchor.WordStart][0]
		}
		if seekSec > 0.25 {
			seekSec -= 0.25
		} else {
			seekSec = 0
		}
		a.playFrom(seekSec)
	}

	transcript := transcriptView{
		app: a, part: part.PartNumber, palette: wp,
		owners: lineWordQ, badges: lineWordBadges, keywords: partKeywords,
		targets: make([][]ui.Element, len(part.Transcript)), cards: make(map[int]ui.Element),
	}
	locateAnswer := func(q int) {
		if anchor, ok := qToAnchor[q]; ok {
			seekToAnchor(anchor)
		}
		transcript.focusAnswer(q)
	}
	transcript.locateAnswer = locateAnswer

	if a.LightboxImageURL == "" {
		a.audioShortcuts()
	}

	// A pointer click on a part, checkbox or answer must not redirect Space
	// and the arrow keys away from playback. Tab still focuses each control.
	ui.Box().KeepFocus().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(16, 0, 16, 24)).Children(func() {
		ui.SplitPercent(a.ReviewSplitPct, func() {
			// Left: Native Audio Studio + Click-Any-Word Karaoke Transcript
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(12), style.Padding(16), style.Gap(12)).Children(func() {
				// Part Selector Pill Bar
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					partTabs := make([]segmentedTab, 0, len(a.ActiveTest.Listening.Parts))
					for _, p := range a.ActiveTest.Listening.Parts {
						partTabs = append(partTabs, segmentedTab{
							ID:    strconv.Itoa(p.PartNumber),
							Label: fmt.Sprintf("Part %d", p.PartNumber),
						})
					}
					viewSegmentedTabs("rev-p", strconv.Itoa(a.ReviewPart), partTabs, 12.5, func(picked string) {
						if num, err := strconv.Atoi(picked); err == nil {
							a.ReviewPart = num
							a.ReviewFocusQ.Set(0)
							a.resetReviewScroll()
							a.loadPartAudio(num)
						}
						a.page.Notify()
					})

					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(10)).Children(func() {
						if hasInstructions {
							ui.Checkbox(a.ShowInstructions, "Instructions").Key("rev-instructions").Style(style.FontSize(12), style.TextColor(style.Palette.Text), style.NoShrink(true))
						}
						if hasExamples {
							ui.Checkbox(a.ShowExamples, "Example").Key("rev-examples").Style(style.FontSize(12), style.TextColor(style.Palette.Text), style.NoShrink(true))
						}
						if len(timings) > 0 {
							ui.Checkbox(a.FollowTranscript, "Follow").Key("rev-follow").Style(style.FontSize(12), style.TextColor(style.Palette.Text), style.NoShrink(true)).Tooltip("Keep the spoken word in view. Scroll to read ahead.")
						}
						a.viewKeywordsToggle("rev-l-kw")
					})
				})

				// Sleek Audio Studio Transport Bar
				ui.Row().Style(style.Width(style.Fill), style.Padding(10, 12), style.Radius(10), style.Background(wp.SubtleBg), style.BorderWidth(1), style.BorderColor(wp.SubtleBdr), style.Align(style.Center), style.Gap(8)).Children(func() {
					a.viewPlayPauseButton("rev-play", style.Palette.Accent, style.Palette.AccentHover)
					ui.Button("-5s").Key("rev-b5").KeepFocus().Tooltip("Back 5s (←)").OnClick(func() {
						a.seekBy(-5 * time.Second)
					})
					a.viewAudioScrubSlider("rev-seek", 0, style.Palette.Text, style.Palette.TextMuted, true)
					ui.Button("+5s").Key("rev-f5").KeepFocus().Tooltip("Forward 5s (→)").OnClick(func() {
						a.seekBy(5 * time.Second)
					})
					a.viewSpeedButton("rev-spd")
				})

				// Transcript List: Colored Speaker Pills + Click-Any-Word Audio Seeking + 60fps Karaoke
				viewport := ui.ScrollView().Key("rev-tr-"+strconv.Itoa(part.PartNumber)).TrackScroll(a.reviewTextScroll).Style(style.Width(style.Fill), style.Grow(1))
				transcript.viewport = viewport
				viewport.OnScroll(func(ev ui.ScrollEvent) bool {
					if ev.DY != 0 && a.playback.Peek().playing {
						a.FollowTranscript.Set(false)
					}
					return false
				}).Children(func() {
					body := ui.Column().Selectable().CopyData(copyTranscript).Style(style.Width(style.Fill), style.Gap(8), style.Padding(2, 14, 16, 4))
					body.Children(func() {
						transcript.cursor = ui.NewMemo(func() transcriptCursor {
							return a.reviewCursor(part, timings)
						})
						for li, line := range part.Transcript {
							render := func() {
								hasTS := li < len(timings)
								var lineStart float64
								if hasTS {
									lineStart = timings[li].Start
								}
								active := ui.NewMemo(func() int {
									cur := transcript.cursor.Get()
									if cur.line == li {
										return cur.highlightedWord()
									}
									return -1
								})
								isCurrentLine := ui.NewMemo(func() bool { return transcript.cursor.Get().line == li })
								spk := strings.TrimSpace(line.Speaker)
								st, ok := spkColors[spk]
								if line.IsPrompt() {
									st = speakerStyle{bg: wp.ChipBg, fg: wp.ChipFg}
									if line.Kind == pack.TranscriptInstruction {
										spk = "Instructions"
									} else if spk == "" || spk == "Narrator" {
										spk = "Example"
									} else {
										spk = "Example · " + spk
									}
								} else if !ok {
									if wp.IsDark {
										st = speakerPaletteDark[0]
									} else {
										st = speakerPalette[0]
									}
								}

								lineCard := ui.Column().Key(fmt.Sprintf("trl-%d-%d", part.PartNumber, li)).Style(style.Width(style.Fill), style.Padding(10, 12), style.Radius(10), style.Dynamic(func() style.Attr {
									focus, located := qToAnchor[a.ReviewFocusQ.Get()]
									return transcriptCardStyle(wp, isCurrentLine.Get(), located && focus.LineIdx == li)
								}), style.Gap(6))
								lineCard.Children(func() {
									// Compact single-line header row: Speaker pill (auto-width, never wraps) + Timestamp + Q# jump chips
									ui.Row().Unselectable().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
										if spk != "" {
											ui.Box().Style(style.Padding(2, 9), style.Radius(999), style.Background(st.bg), style.NoShrink(true)).Children(func() {
												ui.Text(spk).Style(style.FontSize(11.5), style.FontWeight(style.Bold), style.TextColor(st.fg), style.SingleLine(true))
											})
										}
										if hasTS {
											tsEl := ui.Box().Key(fmt.Sprintf("trts-%d-%d", part.PartNumber, li)).Style(style.Padding(2, 6), style.Radius(5), style.Cursor(style.CursorPointer), style.NoShrink(true))
											tsEl.Style(style.Hover(style.Background(wp.ChipBg)))
											tsEl.Children(func() {
												ui.Text(formatDuration(time.Duration(lineStart*float64(time.Second)))).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
											})
											tsEl.OnClick(func() {
												a.playFrom(lineStart)
											})
										}
										for _, qNum := range lineQNums[li] {
											focused := func() bool { return a.ReviewFocusQ.Get() == qNum }
											chip := ui.ButtonBase().Key(fmt.Sprintf("trl-qchip-%d-%d-%d", part.PartNumber, li, qNum)).
												Style(style.Padding(2, 8), style.Radius(999), style.Background(wp.EvBadgeBg), style.BorderWidth(1), style.BorderColor(wp.AmberBdr), style.Cursor(style.CursorPointer), style.NoShrink(true),
													style.When(focused, style.Background(style.Palette.Accent), style.BorderColor(style.Palette.Accent)))
											chip.Children(func() {
												ui.Textf("Q%d", qNum).Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(wp.EvBadgeFg), style.SingleLine(true),
													style.When(focused, style.TextColor(style.Palette.AccentText)))
											})
											chip.OnClick(func() { locateAnswer(qNum) })
										}
									})

									var row *pack.AlignedLineTiming
									if hasTS {
										row = &timings[li]
									}
									transcript.words(li, line, row, active)
								})
							}
							switch line.Kind {
							case pack.TranscriptInstruction:
								ui.Show(a.ShowInstructions, render)
							case pack.TranscriptExample:
								ui.Show(a.ShowExamples, render)
							default:
								render()
							}
						}
						if len(timings) > 0 {
							transcript.follow(body)
						}
					})
				})
			})
		}, func() {
			// Right: Answer Breakdown for this Part
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(8)).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Padding(0, 24, 0, 0)).Children(func() {
					a.viewWrongOnlyBar("rev-l-wo")
				})
				ui.ScrollView().Key("rev-ans-"+strconv.Itoa(part.PartNumber)).TrackScroll(a.reviewCardsScroll).Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(10), style.Padding(0, 24, 20, 2)).Children(func() {
						startQ := (part.PartNumber-1)*10 + 1
						endQ := part.PartNumber * 10
						shown := 0
						for _, d := range lScore.Details {
							if d.Number < startQ || d.Number > endQ {
								continue
							}
							if a.ReviewWrongOnly && d.IsCorrect {
								continue
							}
							shown++
							qNum := d.Number
							var onLocate func()
							if anc, ok := qToAnchor[qNum]; ok {
								onLocate = func() {
									seekToAnchor(anc)
									a.ReviewFocusQ.Set(qNum)
									a.HighlightKeywords.Set(true)
									// An explicit jump should reveal the evidence even with Follow off.
									transcript.reveal(anc)
								}
							}
							transcript.cards[qNum] = a.viewAnswerCard(d, "定位音频 ↗", onLocate)
						}
						if shown == 0 && a.ReviewWrongOnly {
							ui.Text("No wrong answers in this part — great job!").Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Padding(12, 4))
						}
					})
				})
			})
		}).Gap(16).Reset(60).Limits(ui.SplitLimits{FirstMin: 360, SecondMin: 320}).Key("rev-l-split").Style(style.Width(style.Fill), style.Height(style.Fill))
	})
}

func (a *App) viewResultsReading(rScore scoring.SectionScore, highlight bool) {
	wp := workspacePalette()
	var passage *pack.ReadingPassage
	for i := range a.ActiveTest.Reading.Passages {
		if a.ActiveTest.Reading.Passages[i].PartNumber == a.ReviewReadingPart {
			passage = &a.ActiveTest.Reading.Passages[i]
			break
		}
	}
	if passage == nil && len(a.ActiveTest.Reading.Passages) > 0 {
		passage = &a.ActiveTest.Reading.Passages[0]
	}
	if passage == nil {
		return
	}

	// Find question number range for this passage
	minQ, maxQ := 999, 0
	for _, g := range passage.Groups {
		for _, q := range g.Questions {
			if q.Number < minQ {
				minQ = q.Number
			}
			if q.Number > maxQ {
				maxQ = q.Number
			}
		}
	}
	var kw map[string]bool
	if highlight {
		kw = collectAnswerKeywords(rScore.Details, minQ, maxQ)
	}
	// Precompute per-paragraph evidence matches & which questions can be located in the passage.
	allQuotes, qParaHint := collectEvidenceQuotes(rScore.Details, minQ, maxQ, passage.Paragraphs)
	paraMatches := make([][]evidenceMatch, len(passage.Paragraphs))
	paraQNums := make([][]int, len(passage.Paragraphs))
	qToParaIdx := map[int]int{}
	for idx, para := range passage.Paragraphs {
		ms, qns := findParagraphEvidenceMatches(idx, para.Text, allQuotes)
		if highlight {
			paraMatches[idx] = ms
			paraQNums[idx] = qns
		}
		for _, qn := range qns {
			if _, exists := qToParaIdx[qn]; !exists {
				qToParaIdx[qn] = idx
			}
		}
	}
	// Tier 3c: Generic sentence-level lexical overlap fallback for paraphrase explanations
	// (also highlights the exact evidence sentence inside explicit Paragraph-hint paragraphs).
	hasSpanQ := map[int]bool{}
	for _, ms := range paraMatches {
		for _, m := range ms {
			hasSpanQ[m.QNum] = true
		}
	}
	appendParaQNum := func(pIdx, qn int) {
		for _, existing := range paraQNums[pIdx] {
			if existing == qn {
				return
			}
		}
		paraQNums[pIdx] = append(paraQNums[pIdx], qn)
		sort.Ints(paraQNums[pIdx])
	}
	for _, d := range rScore.Details {
		if d.Number < minQ || d.Number > maxQ || hasSpanQ[d.Number] {
			continue
		}
		hint := -1
		if h, ok := qParaHint[d.Number]; ok {
			hint = h
		}
		pIdx, sp, ok := locateFallbackSentenceInPassage(d, passage.Paragraphs, hint)
		if !ok {
			continue
		}
		if _, exists := qToParaIdx[d.Number]; !exists {
			qToParaIdx[d.Number] = pIdx
		}
		if highlight {
			paraMatches[pIdx] = append(paraMatches[pIdx], evidenceMatch{QNum: d.Number, Start: sp.Start, End: sp.End})
			sort.Slice(paraMatches[pIdx], func(i, j int) bool {
				if paraMatches[pIdx][i].Start != paraMatches[pIdx][j].Start {
					return paraMatches[pIdx][i].Start < paraMatches[pIdx][j].Start
				}
				return paraMatches[pIdx][i].QNum < paraMatches[pIdx][j].QNum
			})
			appendParaQNum(pIdx, d.Number)
		}
		hasSpanQ[d.Number] = true
	}

	// Tier 3a: For questions that have an explicit paragraph hint (e.g. "Paragraph B", "第三段")
	// even without a verbatim quote match, attach their Q# badge and locate target to that paragraph.
	for qn, pIdx := range qParaHint {
		if _, exists := qToParaIdx[qn]; !exists && pIdx >= 0 && pIdx < len(passage.Paragraphs) {
			qToParaIdx[qn] = pIdx
			if highlight {
				appendParaQNum(pIdx, qn)
			}
		}
	}
	// Tier 3b: Fallback for fill-in-the-blank questions without quotes or paragraph hints: locate by answer keyword
	for _, d := range rScore.Details {
		if d.Number < minQ || d.Number > maxQ {
			continue
		}
		if _, exists := qToParaIdx[d.Number]; exists {
			continue
		}
		qkw := collectAnswerKeywords([]scoring.QuestionResult{d}, d.Number, d.Number)
		if len(qkw) == 0 {
			continue
		}
		for idx, para := range passage.Paragraphs {
			found := false
			for _, w := range strings.Fields(para.Text) {
				if qkw[normalizeKeywordToken(w)] {
					found = true
					break
				}
			}
			if found {
				qToParaIdx[d.Number] = idx
				if highlight {
					paraQNums[idx] = append(paraQNums[idx], d.Number)
					sort.Ints(paraQNums[idx])
				}
				break
			}
		}
	}

	ui.Box().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(16, 0, 16, 24)).Children(func() {
		ui.SplitPercent(a.ReviewSplitPct, func() {
			// Left: Reading Passage with Evidence Quote Badges & Bidirectional Locate
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(12), style.Padding(16), style.Gap(12)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
					passTabs := make([]segmentedTab, 0, len(a.ActiveTest.Reading.Passages))
					for _, p := range a.ActiveTest.Reading.Passages {
						passTabs = append(passTabs, segmentedTab{
							ID:    strconv.Itoa(p.PartNumber),
							Label: fmt.Sprintf("Passage %d", p.PartNumber),
						})
					}
					viewSegmentedTabs("rev-rp", strconv.Itoa(passage.PartNumber), passTabs, 12.5, func(picked string) {
						if num, err := strconv.Atoi(picked); err == nil {
							a.ReviewReadingPart = num
							a.resetReviewScroll()
							a.ReviewFocusQ.Set(0)
						}
						a.page.Notify()
					})
					a.viewKeywordsToggle("rev-r-kw")
				})

				ui.ScrollView().Key("rev-r-pass-"+strconv.Itoa(passage.PartNumber)).TrackScroll(a.reviewTextScroll).Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(16), style.Padding(2, 14, 16, 4)).Children(func() {
						ui.Text(passage.Title).Style(style.FontSize(20), style.FontWeight(style.Bold), style.LineHeight(1.35), style.TextColor(style.Palette.Text), style.Width(style.Fill)).Selectable()
						if passage.Subtitle != "" {
							ui.Text(passage.Subtitle).Style(style.FontSize(14.5), style.LineHeight(1.6), style.TextColor(style.Palette.TextMuted), style.Width(style.Fill)).Selectable()
						}
						for idx, para := range passage.Paragraphs {
							pBox := ui.Column().Key(fmt.Sprintf("rev-rpara-%d-%d", passage.PartNumber, idx)).Style(style.Width(style.Fill), style.Gap(5))
							if a.ReviewScrollPassageQ > 0 {
								if targetIdx, ok := qToParaIdx[a.ReviewScrollPassageQ]; ok && targetIdx == idx {
									pBox.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center, Animation: &ui.Smooth})
									a.ReviewScrollPassageQ = 0
								}
							}
							pBox.Children(func() {
								// Quick-jump Q# badges for this paragraph
								if len(paraQNums[idx]) > 0 {
									ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
										if para.Label != "" {
											ui.Box().Style(style.Width(22), style.NoShrink(true))
										}
										for _, qn := range paraQNums[idx] {
											qNum := qn
											isFocus := a.ReviewFocusQ.Peek() == qNum
											bg := wp.EvBadgeBg
											fg := wp.EvBadgeFg
											bdr := wp.AmberBdr
											if isFocus {
												bg = style.Palette.Accent
												fg = style.Palette.AccentText
												bdr = style.Palette.Accent
											}
											chip := ui.ButtonBase().Key(fmt.Sprintf("rev-qchip-%d-%d-%d", passage.PartNumber, idx, qNum)).
												Style(style.Padding(2, 8), style.Radius(999), style.Background(bg), style.BorderWidth(1), style.BorderColor(bdr), style.Cursor(style.CursorPointer))
											chip.Children(func() {
												ui.Textf("Q%d", qNum).Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(fg))
											})
											chip.OnClick(func() {
												a.ReviewFocusQ.Set(qNum)
												a.ReviewScrollCardQ = qNum
												a.page.Notify()
											})
										}
									})
								}

								ui.Row().Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Start)).Children(func() {
									if para.Label != "" {
										ui.Text(para.Label).Style(style.FontSize(15.5), style.FontWeight(style.Bold), style.LineHeight(1.85), style.TextColor(style.Palette.Text), style.Width(22), style.NoShrink(true))
									}
									spans, hits := buildReviewHighlightedSpansWithPalette(para.Text, 15.5, style.Palette.Text, kw, paraMatches[idx], a.ReviewFocusQ.Peek(), wp)
									// Native inline links keep selection and wrapping in the same layout.
									byStart := make(map[int]int, len(hits))
									for _, hit := range hits {
										byStart[hit.UTF16Start] = hit.QNum
									}
									ui.RichText(func() {
										offset := 0
										for _, sp := range spans {
											run := ui.Text(sp.Text).Style(sp.Style)
											if question := byStart[offset]; question > 0 {
												run.Style(style.Hover(style.Underline(false))).OnClick(func() {
													a.ReviewFocusQ.Set(question)
													a.ReviewScrollCardQ = question
													a.page.Notify()
												})
											}
											offset += utf16Len(sp.Text)
										}
									}).Key(fmt.Sprintf("rev-rrt-%d-%d", passage.PartNumber, idx)).Style(style.FontSize(15.5), style.Grow(1), style.MinWidth(0), style.LineHeight(1.85)).Selectable()
								})
							})
						}
					})
				})
			})
		}, func() {
			// Right: Answer Breakdown for this Passage
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(8)).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Padding(0, 24, 0, 0)).Children(func() {
					a.viewWrongOnlyBar("rev-r-wo")
				})
				ui.ScrollView().Key("rev-reading-"+strconv.Itoa(passage.PartNumber)).TrackScroll(a.reviewCardsScroll).Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(10), style.Padding(0, 24, 20, 2)).Children(func() {
						shown := 0
						for _, d := range rScore.Details {
							if d.Number < minQ || d.Number > maxQ {
								continue
							}
							if a.ReviewWrongOnly && d.IsCorrect {
								continue
							}
							shown++
							qNum := d.Number
							var onLocate func()
							if _, canLocate := qToParaIdx[qNum]; canLocate {
								onLocate = func() {
									a.ReviewFocusQ.Set(qNum)
									a.HighlightKeywords.Set(true)
									a.ReviewScrollPassageQ = qNum
									a.page.Notify()
								}
							}
							a.viewAnswerCard(d, "定位原文 ↗", onLocate)
						}
						if shown == 0 && a.ReviewWrongOnly {
							ui.Text("No wrong answers in this passage — great job!").Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Padding(12, 4))
						}
					})
				})
			})
		}).Gap(16).Reset(60).Limits(ui.SplitLimits{FirstMin: 360, SecondMin: 320}).Key("rev-r-split").Style(style.Width(style.Fill), style.Height(style.Fill))
	})
}

func (a *App) viewResultsWriting() {
	wp := workspacePalette()
	att := a.activeAttempt()
	ui.ScrollView().Key("rev-writing").Style(style.Width(style.Fill), style.Grow(1), style.Padding(18, 28)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(1080), style.Gap(20)).Children(func() {
				for _, item := range []struct {
					title  string
					user   string
					sample string
				}{
					{"Task 1 — " + a.ActiveTest.Writing.Task1.Title, att.WritingTask1, a.ActiveTest.Writing.Task1.SampleAnswer},
					{"Task 2 — " + a.ActiveTest.Writing.Task2.Title, att.WritingTask2, a.ActiveTest.Writing.Task2.SampleAnswer},
				} {
					ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(12), style.Padding(18, 20), style.Gap(12)).Children(func() {
						ui.Textf("%s  ·  Your words: %d", item.title, scoring.CountWords(item.user)).Style(style.FontSize(15.5), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text), style.Width(style.Fill))
						ui.Row().Style(style.Width(style.Fill), style.Gap(18), style.Align(style.Start)).Children(func() {
							ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(12, 14), style.Radius(8), style.Background(wp.SubtleBg), style.BorderWidth(1), style.BorderColor(wp.SubtleBdr), style.Gap(6)).Children(func() {
								ui.Text("Your Response").Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
								txt := item.user
								if strings.TrimSpace(txt) == "" {
									txt = "(No response written)"
								}
								ui.Text(txt).Style(style.FontSize(13.5), style.LineHeight(1.6), style.TextColor(style.Palette.Text), style.Width(style.Fill)).Selectable()
							})
							ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Padding(12, 14), style.Radius(8), style.Background(wp.GreenBg), style.BorderWidth(1), style.BorderColor(wp.GreenBdr), style.Gap(6)).Children(func() {
								ui.Text("Band 8.5 Model Sample").Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(wp.GreenFg))
								ui.Text(item.sample).Style(style.FontSize(13.5), style.LineHeight(1.6), style.TextColor(style.Palette.Text), style.Width(style.Fill)).Selectable()
							})
						})
					})
				}
			})
		})
	})
}

func formatOptionLabel(val string, opts []pack.QuestionOption) string {
	v := strings.TrimSpace(val)
	if v == "" || len(opts) == 0 {
		return v
	}
	for _, o := range opts {
		if strings.EqualFold(strings.TrimSpace(o.Value), v) {
			clean := stripOptionPrefix(o.Value, o.Label)
			if clean != "" && !strings.EqualFold(clean, v) {
				return fmt.Sprintf("%s (%s)", o.Value, clean)
			}
			return o.Value
		}
	}
	return v
}

func (a *App) viewWrongOnlyBar(key string) {
	mode := "all"
	if a.ReviewWrongOnly {
		mode = "wrong"
	}
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Padding(0, 14, 0, 2)).Children(func() {
		ui.Text("Answers & Explanations").Style(style.FontSize(12.5), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		viewSegmentedTabs(key, mode, []segmentedTab{
			{ID: "all", Label: "All"},
			{ID: "wrong", Label: "Wrong Only"},
		}, 11.5, func(picked string) {
			a.ReviewWrongOnly = picked == "wrong"
			a.page.Notify()
		})
	})
}

func (a *App) viewAnswerCard(d scoring.QuestionResult, locateLabel string, onLocate func()) ui.Element {
	wp := workspacePalette()
	canLocate := onLocate != nil
	pillBg := wp.RedBg
	pillFg := wp.RedFg
	badge := "Wrong"
	if d.IsCorrect {
		pillBg = wp.GreenBg
		pillFg = wp.GreenFg
		badge = "Correct"
	} else if strings.TrimSpace(d.UserAnswer) == "" {
		pillBg = wp.ChipBg
		pillFg = wp.ChipFg
		badge = "Blank"
	}

	// Keep the border width fixed. Changing it can rewrap the answer and
	// move subsequent cards under the pointer while switching questions.
	focused := func() bool { return canLocate && a.ReviewFocusQ.Get() == d.Number }
	card := ui.Column().Key(fmt.Sprintf("ac-%d", d.Number)).Style(style.Width(style.Fill), style.Padding(12, 14), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Gap(8),
		style.When(focused, style.Background(wp.FocusCardBg), style.BorderColor(wp.FocusCardBdr)))
	if a.ReviewScrollCardQ == d.Number {
		card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center, Animation: &ui.Smooth})
		a.ReviewScrollCardQ = 0
	}
	// Merge explanation's `定位` text into the header locate button to avoid showing two separate blue locate pills
	expSections := parseExplanationSections(d.Explanation)
	headerLocateLabel := locateLabel
	hideInlineLocate := false
	if canLocate {
		for _, sec := range expSections {
			if sec.Kind == "locate" && strings.TrimSpace(sec.Content) != "" {
				locTxt := strings.TrimSpace(sec.Content)
				if len([]rune(locTxt)) <= 24 {
					headerLocateLabel = locTxt + " ↗"
					hideInlineLocate = true
				}
				break
			}
		}
	}

	card.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(7), style.Grow(1), style.MinWidth(0), style.Wrap(true)).Children(func() {
				ui.Box().Style(style.Padding(2, 7), style.Radius(6), style.Background(wp.ChipBg), style.NoShrink(true)).Children(func() {
					ui.Textf("Q%d", d.Number).Style(style.FontSize(11.5), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
				})
				if canLocate {
					locBtn := ui.ButtonBase().Key(fmt.Sprintf("ac-loc-%d", d.Number)).Style(style.Padding(2, 8), style.Radius(999), style.Background(wp.BlueBg), style.Cursor(style.CursorPointer),
						style.When(focused, style.Background(style.Palette.Accent)))
					locBtn.Children(func() {
						ui.Text(headerLocateLabel).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.BlueFg), style.When(focused, style.TextColor(style.Palette.AccentText)))
					})
					locBtn.OnClick(func() {
						onLocate()
					})
				}
			})
			ui.Box().Style(style.Padding(2, 8), style.Radius(999), style.Background(pillBg), style.NoShrink(true)).Children(func() {
				ui.Text(badge).Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(pillFg))
			})
		})
		if d.Prompt != "" {
			pEl := ui.Text(d.Prompt).Style(style.FontSize(14), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text), style.LineHeight(1.5), style.Padding(2, 0, 2, 0), style.Width(style.Fill)).Selectable()
			if canLocate {
				pEl.OnClick(onLocate)
			}
		}

		// Structured Answer Comparison Box
		ua := formatOptionLabel(d.UserAnswer, d.Options)
		uaFg := wp.RedFg
		if d.IsCorrect {
			uaFg = wp.GreenFg
		} else if strings.TrimSpace(ua) == "" {
			ua = "—"
			uaFg = style.Palette.TextMuted
		}
		keyParts := make([]string, 0, len(d.CorrectAnswers))
		for _, ans := range d.CorrectAnswers {
			keyParts = append(keyParts, formatOptionLabel(ans, d.Options))
		}
		keyStr := strings.Join(keyParts, " / ")
		if strings.TrimSpace(keyStr) == "" {
			keyStr = "—"
		}

		ui.Row().Style(style.Width(style.Fill), style.Padding(8, 10), style.Radius(8), style.Background(wp.SubtleBg), style.BorderWidth(1), style.BorderColor(wp.SubtleBdr), style.Gap(10), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text("YOUR ANSWER").Style(style.FontSize(10), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
				ui.Text(ua).Style(style.FontSize(12.5), style.FontWeight(style.Bold), style.TextColor(uaFg), style.LineHeight(1.35), style.Width(style.Fill)).Selectable()
			})
			ui.Box().Style(style.Width(1), style.Background(wp.Divider))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text("CORRECT ANSWER").Style(style.FontSize(10), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
				ui.Text(keyStr).Style(style.FontSize(12.5), style.FontWeight(style.Bold), style.TextColor(wp.GreenFg), style.LineHeight(1.35), style.Width(style.Fill)).Selectable()
			})
		})

		if len(expSections) > 0 {
			viewFormattedExplanationSections(d.Number, expSections, hideInlineLocate)
		}
	})
	if canLocate {
		card.OnClick(onLocate)
	}
	return card
}

type explanationSection struct {
	Kind    string // "locate", "quote", "trans", "prompt_trans", "analysis", "plain"
	Label   string
	Content string
}

var explanationLabelRe = regexp.MustCompile(`(?:^|[\n\r]|\s+)((?:（\d+）|\(\d+\))?\s*题目(?:\s*\d+)?|题目翻译|题干翻译|正确答案|答案解析|考点解析|答案|原文定位|定位句|定位|原文依据|原文翻译|原文|参考译文|译文|同义替换|干扰项|解析|Evidence|Explanation)\s*[：:]\s*`)

func classifyExplanationLabel(rawLabel string) (kind string, display string, skip bool) {
	lbl := strings.TrimSpace(rawLabel)
	switch {
	case strings.Contains(lbl, "题目") && !strings.Contains(lbl, "翻译"):
		return "", "", true
	case lbl == "答案" || lbl == "正确答案":
		return "", "", true
	case lbl == "定位" || lbl == "原文定位" || lbl == "定位句":
		return "locate", "定位", false
	case lbl == "原文" || lbl == "原文依据" || strings.EqualFold(lbl, "Evidence"):
		return "quote", "原文", false
	case lbl == "译文" || lbl == "参考译文" || lbl == "原文翻译":
		return "trans", "译文", false
	case lbl == "题目翻译" || lbl == "题干翻译":
		return "prompt_trans", "题干译文", false
	case lbl == "解析" || lbl == "答案解析" || lbl == "考点解析" || strings.EqualFold(lbl, "Explanation"):
		return "analysis", "解析", false
	case lbl == "同义替换" || lbl == "干扰项":
		return "analysis", lbl, false
	default:
		return "plain", lbl, false
	}
}

func parseExplanationSections(raw string) []explanationSection {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	locs := explanationLabelRe.FindAllStringSubmatchIndex(raw, -1)
	if len(locs) == 0 {
		// Structure inline quoted evidence (e.g. Listening explanations: `William advises: "..."`)
		if qm := inlineQuotedSpanRe.FindStringSubmatchIndex(raw); qm != nil && qm[3]-qm[2] >= 8 {
			lead := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(raw[:qm[0]]), ":：—-"))
			quote := strings.TrimSpace(raw[qm[2]:qm[3]])
			tail := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(raw[qm[1]:]), ".,;。，；—-"))
			var out []explanationSection
			quoteLabel := "原文依据"
			if lead != "" {
				if len([]rune(lead)) <= 45 {
					quoteLabel = "原文依据 · " + lead
				} else {
					out = append(out, explanationSection{Kind: "analysis", Label: "解析", Content: lead})
				}
			}
			out = append(out, explanationSection{Kind: "quote", Label: quoteLabel, Content: quote})
			if tail != "" && len([]rune(tail)) >= 4 {
				out = append(out, explanationSection{Kind: "analysis", Label: "解析", Content: tail})
			}
			return out
		}
		return []explanationSection{{Kind: "plain", Content: raw}}
	}

	var sections []explanationSection
	// Keep any leading text before the first marker if it's meaningful
	if locs[0][0] > 0 {
		lead := strings.TrimSpace(raw[:locs[0][0]])
		if lead != "" {
			sections = append(sections, explanationSection{Kind: "plain", Content: lead})
		}
	}

	for i, loc := range locs {
		label := raw[loc[2]:loc[3]]
		bodyStart := loc[1]
		bodyEnd := len(raw)
		if i+1 < len(locs) {
			bodyEnd = locs[i+1][0]
		}
		body := strings.TrimSpace(raw[bodyStart:bodyEnd])
		if body == "" {
			continue
		}
		kind, display, skip := classifyExplanationLabel(label)
		if skip {
			continue
		}
		sections = append(sections, explanationSection{
			Kind:    kind,
			Label:   display,
			Content: body,
		})
	}
	if len(sections) == 0 {
		return []explanationSection{{Kind: "plain", Content: raw}}
	}
	return sections
}

func viewFormattedExplanationSections(qNum int, sections []explanationSection, skipLocate bool) {
	wp := workspacePalette()
	if len(sections) == 1 && sections[0].Kind == "plain" {
		ui.Column().Key(fmt.Sprintf("exp-%d", qNum)).Style(style.Width(style.Fill), style.Padding(8, 10), style.Radius(6), style.Background(wp.AmberBg), style.BorderWidth(1), style.BorderColor(wp.AmberBdr), style.Gap(3)).Children(func() {
			ui.Text("解析").Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.AmberFg))
			ui.Text(sections[0].Content).Style(style.FontSize(12), style.TextColor(wp.BodyText), style.LineHeight(1.5), style.Width(style.Fill)).Selectable()
		})
		return
	}

	ui.Column().Key(fmt.Sprintf("exp-%d", qNum)).Style(style.Width(style.Fill), style.Gap(6), style.Padding(4, 0, 0, 0)).Children(func() {
		for idx, sec := range sections {
			switch sec.Kind {
			case "locate":
				if skipLocate {
					continue
				}
				ui.Row().Key(fmt.Sprintf("exp-loc-%d-%d", qNum, idx)).Style(style.Width(style.Fill)).Children(func() {
					ui.Row().Style(style.Padding(3, 8), style.Radius(6), style.Background(wp.BlueBg), style.BorderWidth(1), style.BorderColor(wp.BlueBdr), style.Gap(5), style.Align(style.Center)).Children(func() {
						ui.Text(sec.Label).Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(wp.BlueFg), style.NoShrink(true))
						ui.Text("·").Style(style.FontSize(11), style.TextColor(wp.BlueFg), style.NoShrink(true))
						ui.Text(sec.Content).Style(style.FontSize(11.5), style.TextColor(wp.BlueFg)).Selectable()
					})
				})

			case "quote":
				ui.Column().Key(fmt.Sprintf("exp-q-%d-%d", qNum, idx)).Style(style.Width(style.Fill), style.Padding(8, 10, 8, 12), style.Radius(6), style.Background(wp.SubtleBg), style.BorderColor(style.Palette.Accent), style.Gap(3), style.BorderWidth(0, 0, 0, 3)).Children(func() {
					ui.Text(sec.Label).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.BlueFg))
					ui.Text(sec.Content).Style(style.FontSize(12), style.TextColor(wp.BodyText), style.LineHeight(1.5), style.Width(style.Fill)).Selectable()
				})

			case "trans", "prompt_trans":
				ui.Row().Key(fmt.Sprintf("exp-tr-%d-%d", qNum, idx)).Style(style.Width(style.Fill), style.Gap(6), style.Align(style.Start)).Children(func() {
					ui.Box().Style(style.Padding(1, 5), style.Radius(4), style.Background(wp.ChipBg), style.NoShrink(true)).Children(func() {
						ui.Text(sec.Label).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.ChipFg))
					})
					ui.Text(sec.Content).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.45), style.Grow(1), style.MinWidth(0)).Selectable()
				})

			case "analysis":
				ui.Column().Key(fmt.Sprintf("exp-an-%d-%d", qNum, idx)).Style(style.Width(style.Fill), style.Padding(8, 10), style.Radius(6), style.Background(wp.AmberBg), style.BorderWidth(1), style.BorderColor(wp.AmberBdr), style.Gap(3)).Children(func() {
					ui.Text(sec.Label).Style(style.FontSize(10.5), style.FontWeight(style.Bold), style.TextColor(wp.AmberFg))
					ui.Text(sec.Content).Style(style.FontSize(12), style.TextColor(wp.BodyText), style.LineHeight(1.5), style.Width(style.Fill)).Selectable()
				})

			default:
				ui.Text(sec.Content).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5), style.Width(style.Fill)).Selectable()
			}
		}
	})
}
