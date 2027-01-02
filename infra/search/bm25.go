package search

import (
	"html"
	"math"
	"strings"
	"unicode"
)

// BM25 tuning parameters and field boost weights.
// Field weights enforce strict ranking dominance: Title > Tags > Body.
const (
	bm25K1 = 1.2
	bm25B  = 0.75

	weightTitle = 5.0
	weightTags  = 2.5
	weightBody  = 1.0

	matchQualityExact  = 1.0
	matchQualityPrefix = 0.80
	matchQualityFuzzy  = 0.65

	defaultSnippetMaxRunes = 180
)

// foldRune strips PT-BR and Latin diacritics from a single rune and lowercases it,
// using only the Go standard library (zero external dependencies).
func foldRune(r rune) rune {
	r = unicode.ToLower(r)
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä', 'å', 'ā', 'ă', 'ą':
		return 'a'
	case 'é', 'è', 'ê', 'ë', 'ē', 'ĕ', 'ė', 'ę', 'ě':
		return 'e'
	case 'í', 'ì', 'î', 'ï', 'ĩ', 'ī', 'ĭ', 'į', 'ı':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö', 'ø', 'ō', 'ŏ', 'ő':
		return 'o'
	case 'ú', 'ù', 'û', 'ü', 'ũ', 'ū', 'ŭ', 'ů', 'ű', 'ų':
		return 'u'
	case 'ç', 'ć', 'ĉ', 'ċ', 'č':
		return 'c'
	case 'ñ', 'ń', 'ņ', 'ň':
		return 'n'
	case 'ý', 'ÿ', 'ŷ':
		return 'y'
	case 'ś', 'ŝ', 'ş', 'š':
		return 's'
	case 'ź', 'ż', 'ž':
		return 'z'
	case 'ď', 'đ':
		return 'd'
	case 'ğ', 'ĝ', 'ġ', 'ģ':
		return 'g'
	case 'ĥ', 'ħ':
		return 'h'
	case 'ĵ':
		return 'j'
	case 'ķ':
		return 'k'
	case 'ĺ', 'ļ', 'ľ', 'ŀ', 'ł':
		return 'l'
	case 'ŕ', 'ŗ', 'ř':
		return 'r'
	case 'ť', 'ţ', 'ŧ':
		return 't'
	case 'ŵ':
		return 'w'
	default:
		return r
	}
}

func isTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

// NormalizeText lowercases and strips PT-BR/Latin accents while collapsing
// non-alphanumeric separators into single spaces.
func NormalizeText(s string) string {
	tokens := Tokenize(s)
	return strings.Join(tokens, " ")
}

// Tokenize splits text into normalized PT-BR lowercase accent-free tokens.
func Tokenize(s string) []string {
	if s == "" {
		return nil
	}
	var (
		tokens []string
		buf    strings.Builder
	)
	flush := func() {
		if buf.Len() > 0 {
			tokens = append(tokens, buf.String())
			buf.Reset()
		}
	}
	for _, r := range s {
		if unicode.IsMark(r) {
			// Skip Unicode combining diacritical marks (NFD decomposed accents).
			continue
		}
		if isTokenRune(r) {
			buf.WriteRune(foldRune(r))
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

// textSpan records a single token occurrence in the original string by byte offsets.
type textSpan struct {
	start int
	end   int
	norm  string
}

// scanSpans extracts original byte spans alongside their normalized token form
// so HTML highlighting preserves original casing and accents while escaping XSS payloads.
func scanSpans(s string) []textSpan {
	if s == "" {
		return nil
	}
	var (
		spans   []textSpan
		buf     strings.Builder
		inToken bool
		start   int
	)
	for idx, r := range s {
		if unicode.IsMark(r) {
			if inToken {
				continue
			}
			continue
		}
		if isTokenRune(r) {
			if !inToken {
				inToken = true
				start = idx
			}
			buf.WriteRune(foldRune(r))
		} else if inToken {
			spans = append(spans, textSpan{
				start: start,
				end:   idx,
				norm:  buf.String(),
			})
			buf.Reset()
			inToken = false
		}
	}
	if inToken {
		spans = append(spans, textSpan{
			start: start,
			end:   len(s),
			norm:  buf.String(),
		})
	}
	return spans
}

// levenshteinAtMostOne reports whether strings a and b have Levenshtein edit
// distance <= 1 (insertion, deletion, or single substitution) in O(N) time.
func levenshteinAtMostOne(a, b string) bool {
	if a == b {
		return true
	}
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	diff := la - lb
	if diff < -1 || diff > 1 {
		return false
	}

	if la == lb {
		edits := 0
		for i := range ra {
			if ra[i] != rb[i] {
				edits++
				if edits > 1 {
					return false
				}
			}
		}
		return true
	}

	// Ensure ra is the shorter slice (len(rb) == len(ra)+1).
	if la > lb {
		ra, rb = rb, ra
		la, lb = lb, la
	}
	i, j := 0, 0
	edits := 0
	for i < la && j < lb {
		if ra[i] == rb[j] {
			i++
			j++
		} else {
			edits++
			if edits > 1 {
				return false
			}
			j++
		}
	}
	return true
}

// tokenMatchQuality evaluates whether a document token matches a query token:
//   - 1.00 for exact normalized match
//   - 0.80 for prefix autocomplete match
//   - 0.65 for fuzzy typo match (Levenshtein <= 1 when fuzzy is true and query token >= 5 runes)
//   - 0.00 otherwise
func tokenMatchQuality(queryTok, docTok string, fuzzy bool) float64 {
	if queryTok == "" || docTok == "" {
		return 0
	}
	if docTok == queryTok {
		return matchQualityExact
	}
	if strings.HasPrefix(docTok, queryTok) {
		return matchQualityPrefix
	}
	if fuzzy && len([]rune(queryTok)) >= 5 && len([]rune(docTok)) >= 4 {
		if levenshteinAtMostOne(queryTok, docTok) {
			return matchQualityFuzzy
		}
	}
	return 0
}

type indexedDoc struct {
	doc         Document
	titleTokens []string
	tagsTokens  []string
	bodyTokens  []string
	titleFreq   map[string]int
	tagsFreq    map[string]int
	bodyFreq    map[string]int
	uniqueTerms map[string]struct{}
}

func buildIndexedDoc(doc Document) indexedDoc {
	titleToks := Tokenize(doc.Title)
	tagsToks := Tokenize(strings.Join(doc.Tags, " "))
	bodyToks := Tokenize(doc.Body)

	titleFreq := make(map[string]int, len(titleToks))
	tagsFreq := make(map[string]int, len(tagsToks))
	bodyFreq := make(map[string]int, len(bodyToks))
	uniq := make(map[string]struct{}, len(titleToks)+len(tagsToks)+len(bodyToks))

	for _, t := range titleToks {
		titleFreq[t]++
		uniq[t] = struct{}{}
	}
	for _, t := range tagsToks {
		tagsFreq[t]++
		uniq[t] = struct{}{}
	}
	for _, t := range bodyToks {
		bodyFreq[t]++
		uniq[t] = struct{}{}
	}

	return indexedDoc{
		doc:         doc.Clone(),
		titleTokens: titleToks,
		tagsTokens:  tagsToks,
		bodyTokens:  bodyToks,
		titleFreq:   titleFreq,
		tagsFreq:    tagsFreq,
		bodyFreq:    bodyFreq,
		uniqueTerms: uniq,
	}
}

type corpusStats struct {
	totalDocs   int
	avgTitleLen float64
	avgTagsLen  float64
	avgBodyLen  float64
}

func computeCorpusStats(docs []indexedDoc) corpusStats {
	n := len(docs)
	if n == 0 {
		return corpusStats{
			avgTitleLen: 1,
			avgTagsLen:  1,
			avgBodyLen:  1,
		}
	}
	var sumTitle, sumTags, sumBody int
	for _, d := range docs {
		sumTitle += len(d.titleTokens)
		sumTags += len(d.tagsTokens)
		sumBody += len(d.bodyTokens)
	}
	stats := corpusStats{
		totalDocs:   n,
		avgTitleLen: float64(sumTitle) / float64(n),
		avgTagsLen:  float64(sumTags) / float64(n),
		avgBodyLen:  float64(sumBody) / float64(n),
	}
	if stats.avgTitleLen <= 0 {
		stats.avgTitleLen = 1
	}
	if stats.avgTagsLen <= 0 {
		stats.avgTagsLen = 1
	}
	if stats.avgBodyLen <= 0 {
		stats.avgBodyLen = 1
	}
	return stats
}

func bm25FieldTF(tf float64, fieldLen int, avgLen float64) float64 {
	if tf <= 0 {
		return 0
	}
	dl := float64(fieldLen)
	if avgLen <= 0 {
		avgLen = 1
	}
	norm := 1.0 - bm25B + bm25B*(dl/avgLen)
	return (tf * (bm25K1 + 1.0)) / (tf + bm25K1*norm)
}

func effectiveFieldTF(freq map[string]int, qTok string, fuzzy bool) float64 {
	var tf float64
	for docTok, count := range freq {
		if q := tokenMatchQuality(qTok, docTok, fuzzy); q > 0 {
			tf += float64(count) * q
		}
	}
	return tf
}

func docMatchesQueryToken(d indexedDoc, qTok string, fuzzy bool) bool {
	for docTok := range d.uniqueTerms {
		if tokenMatchQuality(qTok, docTok, fuzzy) > 0 {
			return true
		}
	}
	return false
}

// scoreBM25 scores a single indexedDoc against queryTokens using BM25F-style
// field weighting (Title > Tags > Body). Every distinct query token must match
// at least one term in the document (conjunctive multi-term search for precision).
func scoreBM25(d indexedDoc, queryTokens []string, df map[string]int, stats corpusStats, fuzzy bool) (float64, bool) {
	if len(queryTokens) == 0 {
		return 1.0, true
	}

	var totalScore float64
	n := float64(stats.totalDocs)

	for _, qTok := range queryTokens {
		titleTF := effectiveFieldTF(d.titleFreq, qTok, fuzzy)
		tagsTF := effectiveFieldTF(d.tagsFreq, qTok, fuzzy)
		bodyTF := effectiveFieldTF(d.bodyFreq, qTok, fuzzy)

		if titleTF == 0 && tagsTF == 0 && bodyTF == 0 {
			return 0, false
		}

		docFreq := float64(df[qTok])
		idf := math.Log(1.0 + (n-docFreq+0.5)/(docFreq+0.5))
		if idf < 0.05 {
			idf = 0.05
		}

		fieldScore := weightTitle*bm25FieldTF(titleTF, len(d.titleTokens), stats.avgTitleLen) +
			weightTags*bm25FieldTF(tagsTF, len(d.tagsTokens), stats.avgTagsLen) +
			weightBody*bm25FieldTF(bodyTF, len(d.bodyTokens), stats.avgBodyLen)

		totalScore += idf * fieldScore
	}

	return totalScore, totalScore > 0
}

// HighlightText safely escapes all raw HTML in text via html.EscapeString and wraps
// tokens matching queryTokens in <mark>...</mark>, preventing XSS injection.
func HighlightText(text string, queryTokens []string, fuzzy bool) string {
	if text == "" {
		return ""
	}
	if len(queryTokens) == 0 {
		return html.EscapeString(text)
	}

	spans := scanSpans(text)
	if len(spans) == 0 {
		return html.EscapeString(text)
	}

	var out strings.Builder
	out.Grow(len(text) + 32)
	cursor := 0

	for _, sp := range spans {
		matched := false
		for _, qTok := range queryTokens {
			if tokenMatchQuality(qTok, sp.norm, fuzzy) > 0 {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		if sp.start > cursor {
			out.WriteString(html.EscapeString(text[cursor:sp.start]))
		}
		out.WriteString("<mark>")
		out.WriteString(html.EscapeString(text[sp.start:sp.end]))
		out.WriteString("</mark>")
		cursor = sp.end
	}

	if cursor < len(text) {
		out.WriteString(html.EscapeString(text[cursor:]))
	}
	return out.String()
}

// HighlightSnippet extracts a relevant excerpt around the first matched query
// token in body, escapes all HTML, and wraps matches in <mark>...</mark>.
func HighlightSnippet(body string, queryTokens []string, fuzzy bool, maxRunes int) string {
	if body == "" {
		return ""
	}
	if maxRunes <= 0 {
		maxRunes = defaultSnippetMaxRunes
	}

	runes := []rune(body)
	if len(runes) <= maxRunes {
		return HighlightText(body, queryTokens, fuzzy)
	}

	// Find byte offset of first matched token to center the snippet window.
	firstMatchByte := -1
	if len(queryTokens) > 0 {
		for _, sp := range scanSpans(body) {
			for _, qTok := range queryTokens {
				if tokenMatchQuality(qTok, sp.norm, fuzzy) > 0 {
					firstMatchByte = sp.start
					break
				}
			}
			if firstMatchByte >= 0 {
				break
			}
		}
	}

	if firstMatchByte < 0 {
		excerpt := strings.TrimSpace(string(runes[:maxRunes])) + "..."
		return HighlightText(excerpt, queryTokens, fuzzy)
	}

	matchRuneIdx := len([]rune(body[:firstMatchByte]))
	half := maxRunes / 3
	startRune := matchRuneIdx - half
	if startRune < 0 {
		startRune = 0
	}
	// Snap startRune forward to word boundary when possible.
	if startRune > 0 {
		for startRune < matchRuneIdx && isTokenRune(runes[startRune]) {
			startRune++
		}
		for startRune < matchRuneIdx && unicode.IsSpace(runes[startRune]) {
			startRune++
		}
	}

	endRune := startRune + maxRunes
	if endRune > len(runes) {
		endRune = len(runes)
	} else {
		// Snap endRune backward to avoid splitting a word in half.
		origEnd := endRune
		for endRune > matchRuneIdx+1 && isTokenRune(runes[endRune-1]) {
			endRune--
		}
		if endRune <= matchRuneIdx+1 {
			endRune = origEnd
		}
	}

	excerpt := strings.TrimSpace(string(runes[startRune:endRune]))
	prefix := ""
	suffix := ""
	if startRune > 0 {
		prefix = "..."
	}
	if endRune < len(runes) {
		suffix = "..."
	}
	return prefix + HighlightText(excerpt, queryTokens, fuzzy) + suffix
}
