package adf

import (
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/normalize"
	"github.com/iw2rmb/mmw/pkg/confcvt/parser/storage"
	"github.com/iw2rmb/mmw/pkg/confcvt/render/markdown"
)

func TestParseADFEquivalentMarkdownToStorage(t *testing.T) {
	t.Parallel()

	adfInput := []byte(`{
		"type":"doc",
		"version":1,
		"content":[
			{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Heading"}]},
			{
				"type":"paragraph",
				"content":[
					{"type":"text","text":"Hello "},
					{"type":"text","text":"world","marks":[{"type":"strong"}]}
				]
			},
			{
				"type":"bulletList",
				"content":[
					{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"item"}]}]}
				]
			}
		]
	}`)

	storageInput := `<h2>Heading</h2><p>Hello <strong>world</strong></p><ul><li>item</li></ul>`

	adfDoc, err := ParseADF(adfInput)
	if err != nil {
		t.Fatalf("ParseADF error: %v", err)
	}
	storageDoc, err := storage.ParseStorage(storageInput)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if err := normalize.Normalize(&adfDoc, normalize.NormalizeOptions{}); err != nil {
		t.Fatalf("normalize ADF error: %v", err)
	}
	if err := normalize.Normalize(&storageDoc, normalize.NormalizeOptions{}); err != nil {
		t.Fatalf("normalize storage error: %v", err)
	}

	adfMarkdown, err := markdown.Render(adfDoc)
	if err != nil {
		t.Fatalf("render ADF markdown error: %v", err)
	}
	storageMarkdown, err := markdown.Render(storageDoc)
	if err != nil {
		t.Fatalf("render storage markdown error: %v", err)
	}

	if adfMarkdown != storageMarkdown {
		t.Fatalf("markdown mismatch:\nadf:\n%s\nstorage:\n%s", adfMarkdown, storageMarkdown)
	}
}
