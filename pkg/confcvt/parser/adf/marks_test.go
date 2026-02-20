package adf

import (
	"strings"
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestParseADFMarksMatrix(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"type":"doc",
		"version":1,
		"content":[
			{
				"type":"paragraph",
				"content":[
					{
						"type":"text",
						"text":"styled link",
						"marks":[
							{"type":"strong"},
							{"type":"em"},
							{"type":"code"},
							{"type":"link","attrs":{"href":"https://example.org"}}
						]
					}
				]
			}
		]
	}`)

	doc, err := ParseADF(input)
	if err != nil {
		t.Fatalf("ParseADF error: %v", err)
	}
	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("unexpected paragraph block: %#v", doc.Blocks)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("expected no warnings, got %#v", doc.Warnings)
	}

	got := doc.Blocks[0].Inlines
	if len(got) != 1 {
		t.Fatalf("unexpected inline count: got %d, want 1", len(got))
	}

	link := got[0]
	if link.Kind != model.InlineLink || link.URL != "https://example.org" {
		t.Fatalf("unexpected top inline: %#v", link)
	}
	if len(link.Children) != 1 || link.Children[0].Kind != model.InlineStrong {
		t.Fatalf("expected strong under link, got %#v", link.Children)
	}
	strong := link.Children[0]
	if len(strong.Children) != 1 || strong.Children[0].Kind != model.InlineEm {
		t.Fatalf("expected em under strong, got %#v", strong.Children)
	}
	em := strong.Children[0]
	if len(em.Children) != 1 || em.Children[0].Kind != model.InlineCode {
		t.Fatalf("expected code under em, got %#v", em.Children)
	}
	code := em.Children[0]
	if len(code.Children) != 1 || code.Children[0].Kind != model.InlineText || code.Children[0].Text != "styled link" {
		t.Fatalf("unexpected text under code mark: %#v", code.Children)
	}
}

func TestParseADFUnsupportedMarkWarning(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"type":"doc",
		"version":1,
		"content":[
			{
				"type":"paragraph",
				"content":[
					{
						"type":"text",
						"text":"plain",
						"marks":[{"type":"subsup","attrs":{"type":"sub"}}]
					}
				]
			}
		]
	}`)

	doc, err := ParseADF(input)
	if err != nil {
		t.Fatalf("ParseADF error: %v", err)
	}
	if len(doc.Blocks) != 1 || len(doc.Blocks[0].Inlines) != 1 {
		t.Fatalf("unexpected parsed structure: %#v", doc.Blocks)
	}
	if doc.Blocks[0].Inlines[0].Kind != model.InlineText || doc.Blocks[0].Inlines[0].Text != "plain" {
		t.Fatalf("expected plain text inline fallback, got %#v", doc.Blocks[0].Inlines[0])
	}

	if len(doc.Warnings) != 1 {
		t.Fatalf("unexpected warning count: got %d, want 1", len(doc.Warnings))
	}
	w := doc.Warnings[0]
	if w.Code != warningUnsupportedMark {
		t.Fatalf("unexpected warning code: got %q, want %q", w.Code, warningUnsupportedMark)
	}
	if !strings.Contains(w.Path, "$.content[0].content[0].marks[0]") {
		t.Fatalf("unexpected warning path: %q", w.Path)
	}
}
