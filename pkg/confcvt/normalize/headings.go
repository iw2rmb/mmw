package normalize

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func normalizeHeadingBlock(block *model.IRBlock, opts NormalizeOptions, state *normalizeState) {
	if block.Level < 1 {
		block.Level = 1
	}
	if block.Level > 6 {
		block.Level = 6
	}

	existingID := ""
	if block.Attrs != nil {
		existingID = strings.TrimSpace(block.Attrs["id"])
	}

	id := ""
	if opts.PreserveExistingHeadingIDs && existingID != "" {
		id = slugify(existingID)
	} else {
		id = slugify(blockPlainText(*block))
		if id == "" {
			id = "section"
		}
	}

	id = dedupeHeadingID(id, state.headingIDs)

	if block.Attrs == nil {
		block.Attrs = map[string]string{}
	}
	block.Attrs["id"] = id
}

func dedupeHeadingID(base string, seen map[string]int) string {
	count := seen[base]
	count++
	seen[base] = count
	if count == 1 {
		return base
	}

	return base + "-" + strconv.Itoa(count)
}

func blockPlainText(block model.IRBlock) string {
	if len(block.Inlines) > 0 {
		var b strings.Builder
		for _, inline := range block.Inlines {
			b.WriteString(inlinePlainText(inline))
		}
		return b.String()
	}

	return block.Text
}

func inlinePlainText(inline model.IRInline) string {
	if len(inline.Children) == 0 {
		return inline.Text
	}

	var b strings.Builder
	if inline.Text != "" {
		b.WriteString(inline.Text)
	}
	for _, child := range inline.Children {
		b.WriteString(inlinePlainText(child))
	}
	return b.String()
}

func slugify(in string) string {
	in = strings.ToLower(strings.TrimSpace(in))
	if in == "" {
		return ""
	}

	var b strings.Builder
	lastDash := false
	for _, r := range in {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || unicode.IsSpace(r):
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}

	out := strings.Trim(b.String(), "-")
	out = strings.ReplaceAll(out, "--", "-")
	return out
}
