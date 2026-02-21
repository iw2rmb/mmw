package sanitize

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

var markdownEscaper = strings.NewReplacer(
	`\\`, `\\\\`,
	"`", "\\`",
	"*", "\\*",
	"[", "\\[",
	"]", "\\]",
	"<", "\\<",
	">", "\\>",
	"|", "\\|",
)

// EscapeMarkdownText escapes plain markdown text contexts.
func EscapeMarkdownText(s string) string {
	if s == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(s))
	last := 0

	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r != '_' {
			i += size
			continue
		}

		runStart := i
		runEnd := i
		runLen := 0
		for runEnd < len(s) {
			nextRune, nextSize := utf8.DecodeRuneInString(s[runEnd:])
			if nextRune != '_' {
				break
			}
			runEnd += nextSize
			runLen++
		}

		b.WriteString(markdownEscaper.Replace(s[last:runStart]))

		hasPrev := runStart > 0
		hasNext := runEnd < len(s)

		var prev rune
		var next rune
		if hasPrev {
			prev, _ = utf8.DecodeLastRuneInString(s[:runStart])
		}
		if hasNext {
			next, _ = utf8.DecodeRuneInString(s[runEnd:])
		}

		if shouldEscapeUnderscoreRun(hasPrev, prev, hasNext, next) {
			for j := 0; j < runLen; j++ {
				b.WriteString(`\_`)
			}
		} else {
			for j := 0; j < runLen; j++ {
				b.WriteByte('_')
			}
		}

		last = runEnd
		i = runEnd
	}

	b.WriteString(markdownEscaper.Replace(s[last:]))
	return b.String()
}

// EscapeCodeFenceText escapes fenced code terminator sequences.
func EscapeCodeFenceText(s string) string {
	if s == "" {
		return ""
	}

	return strings.ReplaceAll(s, "```", "\\`\\`\\`")
}

// NormalizeWhitespace trims outer whitespace and normalizes newlines.
func NormalizeWhitespace(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimSpace(s)
}

// EscapeMarkdownTableText escapes plain text in markdown table cells.
func EscapeMarkdownTableText(s string) string {
	return EscapeMarkdownText(s)
}

// NormalizeTableCellBreaks keeps markdown table rows single-line while preserving readability.
func NormalizeTableCellBreaks(s string) string {
	if s == "" {
		return ""
	}

	return strings.ReplaceAll(s, "\n", "<br />")
}

func shouldEscapeUnderscoreRun(hasPrev bool, prev rune, hasNext bool, next rune) bool {
	leftFlanking := isLeftFlankingDelimiterRun(hasPrev, prev, hasNext, next)
	rightFlanking := isRightFlankingDelimiterRun(hasPrev, prev, hasNext, next)

	canOpen := leftFlanking && (!rightFlanking || (hasPrev && isPunctuationRune(prev)))
	canClose := rightFlanking && (!leftFlanking || (hasNext && isPunctuationRune(next)))

	return canOpen || canClose
}

func isLeftFlankingDelimiterRun(hasPrev bool, prev rune, hasNext bool, next rune) bool {
	if !hasNext || unicode.IsSpace(next) {
		return false
	}
	if !isPunctuationRune(next) {
		return true
	}
	return !hasPrev || unicode.IsSpace(prev) || isPunctuationRune(prev)
}

func isRightFlankingDelimiterRun(hasPrev bool, prev rune, hasNext bool, next rune) bool {
	if !hasPrev || unicode.IsSpace(prev) {
		return false
	}
	if !isPunctuationRune(prev) {
		return true
	}
	return !hasNext || unicode.IsSpace(next) || isPunctuationRune(next)
}

func isPunctuationRune(r rune) bool {
	return unicode.IsPunct(r)
}
