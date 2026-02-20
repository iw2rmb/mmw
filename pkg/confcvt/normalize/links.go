package normalize

import (
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func normalizeBlockLinks(block *model.IRBlock) {
	if block.URL != "" {
		block.URL = normalizeLinkTarget(block.URL)
	}

	if block.Attrs == nil {
		return
	}

	for _, key := range []string{"href", "src"} {
		if raw, ok := block.Attrs[key]; ok {
			block.Attrs[key] = normalizeLinkTarget(raw)
		}
	}
}

func normalizeInlineLinks(inline *model.IRInline) {
	if inline.URL != "" {
		inline.URL = normalizeLinkTarget(inline.URL)
	}

	if inline.Attrs == nil {
		return
	}

	for _, key := range []string{"href", "src"} {
		if raw, ok := inline.Attrs[key]; ok {
			inline.Attrs[key] = normalizeLinkTarget(raw)
		}
	}
}

func normalizeLinkTarget(raw string) string {
	target := strings.TrimSpace(raw)
	if target == "" {
		return ""
	}

	if strings.HasPrefix(target, "#") {
		slug := slugify(strings.TrimPrefix(target, "#"))
		if slug == "" {
			return "#"
		}
		return "#" + slug
	}

	if strings.Contains(target, " ") {
		target = strings.ReplaceAll(target, " ", "%20")
	}

	return target
}
