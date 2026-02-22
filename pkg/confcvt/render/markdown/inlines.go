package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
	"github.com/iw2rmb/mmw/pkg/confcvt/sanitize"
)

type inlineRenderContext struct {
	escapeText func(string) string
	tableCell  bool
}

var (
	defaultInlineRenderContext = inlineRenderContext{
		escapeText: sanitize.EscapeMarkdownText,
	}
	tableCellInlineRenderContext = inlineRenderContext{
		escapeText: sanitize.EscapeMarkdownTableText,
		tableCell:  true,
	}
	preBlockHTMLEscaper = strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
	)
)

func renderInlines(inlines []model.IRInline) string {
	return renderInlinesWithContext(inlines, defaultInlineRenderContext)
}

func renderTableCellInlines(inlines []model.IRInline) string {
	rendered := renderInlinesWithContext(inlines, tableCellInlineRenderContext)
	return sanitize.NormalizeTableCellBreaks(rendered)
}

func renderInlinesWithContext(inlines []model.IRInline, ctx inlineRenderContext) string {
	var b strings.Builder
	for i := range inlines {
		if i > 0 && shouldInsertEmphasisBoundarySpace(inlines[i-1], inlines[i], ctx) {
			b.WriteByte(' ')
		}
		b.WriteString(renderInlineWithContext(inlines[i], ctx))
	}
	return b.String()
}

func renderInline(inline model.IRInline) string {
	return renderInlineWithContext(inline, defaultInlineRenderContext)
}

func renderInlineWithContext(inline model.IRInline, ctx inlineRenderContext) string {
	switch inline.Kind {
	case model.InlineText:
		return ctx.escape(inline.Text)
	case model.InlineStrong:
		rendered := renderInlineTextWithContext(inline, ctx)
		if strings.TrimSpace(rendered) == "" {
			return ""
		}
		return "**" + rendered + "**"
	case model.InlineEm:
		rendered := renderInlineTextWithContext(inline, ctx)
		if strings.TrimSpace(rendered) == "" {
			return ""
		}
		return "*" + rendered + "*"
	case model.InlineCode:
		text := inlinePlainText(inline)
		if strings.TrimSpace(text) == "" {
			return ""
		}
		if ctx.tableCell && strings.ContainsAny(text, "\r\n") {
			return "<pre>" + preBlockHTMLEscaper.Replace(text) + "</pre>"
		}
		text = strings.ReplaceAll(text, "`", "\\`")
		return "`" + text + "`"
	case model.InlineLink:
		target := inline.URL
		if target == "" && inline.Attrs != nil {
			target = inline.Attrs["href"]
		}
		label := renderInlineTextWithContext(inline, ctx)
		if label == "" {
			label = ctx.escape(target)
		}
		if target == "" {
			return label
		}
		return "[" + label + "](" + target + ")"
	case model.InlineImage:
		target := inline.URL
		if target == "" && inline.Attrs != nil {
			target = inline.Attrs["src"]
		}
		alt := renderInlineTextWithContext(inline, ctx)
		return "![" + alt + "](" + target + ")"
	case model.InlineRaw:
		return inline.Text
	default:
		return renderInlineTextWithContext(inline, ctx)
	}
}

func renderInlineText(inline model.IRInline) string {
	return renderInlineTextWithContext(inline, defaultInlineRenderContext)
}

func renderInlineTextWithContext(inline model.IRInline, ctx inlineRenderContext) string {
	if len(inline.Children) == 0 {
		return ctx.escape(inline.Text)
	}

	var b strings.Builder
	if inline.Text != "" {
		b.WriteString(ctx.escape(inline.Text))
	}
	for i := range inline.Children {
		b.WriteString(renderInlineWithContext(inline.Children[i], ctx))
	}
	return b.String()
}

func (ctx inlineRenderContext) escape(text string) string {
	if ctx.escapeText == nil {
		return sanitize.EscapeMarkdownText(text)
	}

	return ctx.escapeText(text)
}

func shouldInsertEmphasisBoundarySpace(prev, next model.IRInline, ctx inlineRenderContext) bool {
	prevEmphasis := isEmphasisInline(prev)
	nextEmphasis := isEmphasisInline(next)
	if !prevEmphasis && !nextEmphasis {
		return false
	}

	prevText := inlineBoundaryText(prev, ctx)
	nextText := inlineBoundaryText(next, ctx)
	if prevText == "" || nextText == "" {
		return false
	}
	if hasTrailingSpace(prevText) || hasLeadingSpace(nextText) {
		return false
	}

	prevRune, ok := lastRune(prevText)
	if !ok {
		return false
	}
	nextRune, ok := firstRune(nextText)
	if !ok {
		return false
	}

	if prevEmphasis && shouldSpaceAfterEmphasis(nextRune) {
		return true
	}
	if nextEmphasis && shouldSpaceBeforeEmphasis(prevRune) {
		return true
	}
	return false
}

func isEmphasisInline(inline model.IRInline) bool {
	return inline.Kind == model.InlineStrong || inline.Kind == model.InlineEm
}

func inlineBoundaryText(inline model.IRInline, _ inlineRenderContext) string {
	text := inlinePlainText(inline)
	if text != "" {
		return text
	}

	if inline.Kind == model.InlineLink {
		target := inline.URL
		if target == "" && inline.Attrs != nil {
			target = inline.Attrs["href"]
		}
		return target
	}

	return ""
}

func inlinePlainText(inline model.IRInline) string {
	if len(inline.Children) == 0 {
		return inline.Text
	}

	var b strings.Builder
	if inline.Text != "" {
		b.WriteString(inline.Text)
	}
	for i := range inline.Children {
		b.WriteString(inlinePlainText(inline.Children[i]))
	}
	return b.String()
}

func shouldSpaceAfterEmphasis(next rune) bool {
	return isInlineTokenRune(next)
}

func shouldSpaceBeforeEmphasis(prev rune) bool {
	return isInlineTokenRune(prev) || prev == ':'
}

func isInlineTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func hasLeadingSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsSpace(r)
}

func hasTrailingSpace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
}

func firstRune(s string) (rune, bool) {
	if s == "" {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && len(s) == 1 {
		return 0, false
	}
	return r, true
}

func lastRune(s string) (rune, bool) {
	if s == "" {
		return 0, false
	}
	r, _ := utf8.DecodeLastRuneInString(s)
	if r == utf8.RuneError && len(s) == 1 {
		return 0, false
	}
	return r, true
}
