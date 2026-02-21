package sanitize

import "strings"

var markdownEscaper = strings.NewReplacer(
	`\\`, `\\\\`,
	"`", "\\`",
	"*", "\\*",
	"_", "\\_",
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

	return markdownEscaper.Replace(s)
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
