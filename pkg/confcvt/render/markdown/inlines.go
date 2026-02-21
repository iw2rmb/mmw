package markdown

import (
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
	"github.com/iw2rmb/mmw/pkg/confcvt/sanitize"
)

type inlineRenderContext struct {
	escapeText func(string) string
}

var (
	defaultInlineRenderContext = inlineRenderContext{
		escapeText: sanitize.EscapeMarkdownText,
	}
	tableCellInlineRenderContext = inlineRenderContext{
		escapeText: sanitize.EscapeMarkdownTableText,
	}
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
		return "**" + renderInlineTextWithContext(inline, ctx) + "**"
	case model.InlineEm:
		return "*" + renderInlineTextWithContext(inline, ctx) + "*"
	case model.InlineCode:
		text := renderInlineTextWithContext(inline, ctx)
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
