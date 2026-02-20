package adf

import (
	"strings"
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestParseADFInvalidJSON(t *testing.T) {
	t.Parallel()

	_, err := ParseADF([]byte(`{"type":"doc","content":[}`))
	if err == nil {
		t.Fatalf("expected parse error for invalid JSON")
	}
}

func TestParseADFInvalidRootType(t *testing.T) {
	t.Parallel()

	_, err := ParseADF([]byte(`{"type":"paragraph","content":[]}`))
	if err == nil {
		t.Fatalf("expected parse error for invalid root type")
	}
}

func TestParseADFUnsupportedNodeFallback(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"type":"doc",
		"version":1,
		"content":[
			{"type":"mysteryBlock","attrs":{"x":1}}
		]
	}`)

	doc, err := ParseADF(input)
	if err != nil {
		t.Fatalf("ParseADF error: %v", err)
	}
	if len(doc.Blocks) != 1 {
		t.Fatalf("unexpected block count: got %d, want 1", len(doc.Blocks))
	}

	fallback := doc.Blocks[0]
	if fallback.Kind != model.BlockRawHTML {
		t.Fatalf("unexpected fallback kind: got %s, want %s", fallback.Kind, model.BlockRawHTML)
	}
	if got, want := fallback.Text, "<!-- unsupported ADF node: mysteryBlock -->"; got != want {
		t.Fatalf("unexpected fallback text: got %q, want %q", got, want)
	}

	if len(doc.Warnings) != 1 {
		t.Fatalf("unexpected warning count: got %d, want 1", len(doc.Warnings))
	}
	w := doc.Warnings[0]
	if w.Code != warningUnsupportedNode {
		t.Fatalf("unexpected warning code: got %q, want %q", w.Code, warningUnsupportedNode)
	}
	if !strings.Contains(w.Path, "$.content[0]") {
		t.Fatalf("unexpected warning path: %q", w.Path)
	}
}
