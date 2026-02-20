package markdown

import (
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
	"github.com/iw2rmb/mmw/pkg/confcvt/sanitize"
)

func renderInlines(inlines []model.IRInline) string {
	var b strings.Builder
	for i := range inlines {
		b.WriteString(renderInline(inlines[i]))
	}
	return b.String()
}

func renderInline(inline model.IRInline) string {
	switch inline.Kind {
	case model.InlineText:
		return sanitize.EscapeMarkdownText(inline.Text)
	case model.InlineStrong:
		return "**" + renderInlineText(inline) + "**"
	case model.InlineEm:
		return "*" + renderInlineText(inline) + "*"
	case model.InlineCode:
		text := renderInlineText(inline)
		text = strings.ReplaceAll(text, "`", "\\`")
		return "`" + text + "`"
	case model.InlineLink:
		target := inline.URL
		if target == "" && inline.Attrs != nil {
			target = inline.Attrs["href"]
		}
		label := renderInlineText(inline)
		if label == "" {
			label = sanitize.EscapeMarkdownText(target)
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
		alt := renderInlineText(inline)
		return "![" + alt + "](" + target + ")"
	case model.InlineRaw:
		return inline.Text
	default:
		return renderInlineText(inline)
	}
}

func renderInlineText(inline model.IRInline) string {
	if len(inline.Children) == 0 {
		return sanitize.EscapeMarkdownText(inline.Text)
	}

	var b strings.Builder
	if inline.Text != "" {
		b.WriteString(sanitize.EscapeMarkdownText(inline.Text))
	}
	for i := range inline.Children {
		b.WriteString(renderInline(inline.Children[i]))
	}
	return b.String()
}
