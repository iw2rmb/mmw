package markdown

import (
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

// Render converts normalized IR into markdown.
func Render(doc model.IRDocument) (string, error) {
	if len(doc.Blocks) == 0 {
		return "", nil
	}

	var b strings.Builder
	for i := range doc.Blocks {
		if i > 0 {
			b.WriteString("\n\n")
		}
		if err := renderBlock(&b, doc.Blocks[i], 0); err != nil {
			return "", err
		}
	}

	out := strings.TrimRight(b.String(), "\n")
	if out == "" {
		return "", nil
	}

	return out + "\n", nil
}
