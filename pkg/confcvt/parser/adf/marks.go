package adf

import (
	"fmt"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func (p *parser) applyMarks(base model.IRInline, marks []adfMark, basePath string) model.IRInline {
	if len(marks) == 0 {
		return base
	}

	known := map[string]adfMark{}
	for idx, mark := range marks {
		if mark.Type == "" {
			continue
		}

		switch mark.Type {
		case "link", "strong", "em", "code":
			if _, exists := known[mark.Type]; !exists {
				known[mark.Type] = mark
			}
		default:
			p.addWarning(
				warningUnsupportedMark,
				fmt.Sprintf("unsupported ADF mark: %s", mark.Type),
				nodePath(basePath, idx),
			)
		}
	}

	current := base
	for _, markType := range []string{"code", "em", "strong", "link"} {
		mark, ok := known[markType]
		if !ok {
			continue
		}
		current = wrapInlineWithMark(current, mark)
	}

	return current
}

func wrapInlineWithMark(inline model.IRInline, mark adfMark) model.IRInline {
	switch mark.Type {
	case "strong":
		return model.IRInline{
			Kind:     model.InlineStrong,
			Children: []model.IRInline{inline},
		}
	case "em":
		return model.IRInline{
			Kind:     model.InlineEm,
			Children: []model.IRInline{inline},
		}
	case "code":
		return model.IRInline{
			Kind:     model.InlineCode,
			Children: []model.IRInline{inline},
		}
	case "link":
		return model.IRInline{
			Kind:     model.InlineLink,
			URL:      attrString(mark.Attrs, "href"),
			Children: []model.IRInline{inline},
		}
	default:
		return inline
	}
}
