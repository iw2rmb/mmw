package storage

import (
	"strings"
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestParseStorageBasicBlocks(t *testing.T) {
	t.Parallel()

	input := `<h2>Heading</h2><p>Hello <strong>world</strong></p><hr/><pre><code class="language-go">fmt.Println("hi")</code></pre>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 4 {
		t.Fatalf("unexpected block count: got %d, want 4", len(doc.Blocks))
	}

	if doc.Blocks[0].Kind != model.BlockHeading || doc.Blocks[0].Level != 2 {
		t.Fatalf("unexpected heading block: %#v", doc.Blocks[0])
	}
	if doc.Blocks[1].Kind != model.BlockParagraph {
		t.Fatalf("unexpected paragraph block kind: %s", doc.Blocks[1].Kind)
	}
	if got := len(doc.Blocks[1].Inlines); got != 2 {
		t.Fatalf("unexpected paragraph inlines count: got %d, want 2", got)
	}
	if doc.Blocks[2].Kind != model.BlockHorizontal {
		t.Fatalf("unexpected hr block kind: %s", doc.Blocks[2].Kind)
	}
	if doc.Blocks[3].Kind != model.BlockCode || doc.Blocks[3].Language != "go" {
		t.Fatalf("unexpected code block: %#v", doc.Blocks[3])
	}
}

func TestParseStorageTables(t *testing.T) {
	t.Parallel()

	input := `<table><tbody><tr><th>H1</th><th>H2</th></tr><tr><td rowspan="2">A</td><td>B</td></tr><tr><td colspan="1">C</td></tr></tbody></table>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Blocks) != 1 {
		t.Fatalf("unexpected block count: got %d, want 1", len(doc.Blocks))
	}

	table := doc.Blocks[0]
	if table.Kind != model.BlockTable {
		t.Fatalf("unexpected block kind: got %s, want %s", table.Kind, model.BlockTable)
	}
	if len(table.Rows) != 3 {
		t.Fatalf("unexpected rows count: got %d, want 3", len(table.Rows))
	}
	if !table.Rows[0].Header {
		t.Fatalf("expected first row as header")
	}
	if got := table.Rows[1].Cells[0].RowSpan; got != 2 {
		t.Fatalf("unexpected rowspan: got %d, want 2", got)
	}
	if got := table.Rows[2].Cells[0].ColSpan; got != 1 {
		t.Fatalf("unexpected colspan defaulted value: got %d, want 1", got)
	}
}

func TestParseStorageTableCellAdjacentParagraphsPreserveBreak(t *testing.T) {
	t.Parallel()

	input := `<table><tbody><tr><td><p>first</p><p>second</p></td></tr></tbody></table>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Blocks) != 1 {
		t.Fatalf("unexpected block count: got %d, want 1", len(doc.Blocks))
	}

	table := doc.Blocks[0]
	if table.Kind != model.BlockTable {
		t.Fatalf("unexpected block kind: got %s, want %s", table.Kind, model.BlockTable)
	}
	if len(table.Rows) != 1 || len(table.Rows[0].Cells) != 1 {
		t.Fatalf("unexpected table shape: %#v", table.Rows)
	}

	cellInlines := table.Rows[0].Cells[0].Inlines
	if len(cellInlines) == 0 {
		t.Fatalf("expected table cell content")
	}
	if !strings.Contains(cellInlines[0].Text, "\n") {
		t.Fatalf("expected preserved paragraph break in cell inlines, got %#v", cellInlines)
	}
}

func TestParseStorageInvalidXML(t *testing.T) {
	t.Parallel()

	_, err := ParseStorage(`<p>broken`)
	if err == nil {
		t.Fatalf("expected parse error")
	}
}

func TestParseStorageNamedEntityRarr(t *testing.T) {
	t.Parallel()

	doc, err := ParseStorage(`<p>A &rarr; B</p>`)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 1 {
		t.Fatalf("unexpected block count: got %d, want 1", len(doc.Blocks))
	}
	if doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("unexpected block kind: got %s", doc.Blocks[0].Kind)
	}
	if got := doc.Blocks[0].Inlines[0].Text; got != "A → B" {
		t.Fatalf("unexpected paragraph text: got %q, want %q", got, "A → B")
	}
}

func TestNormalizeNamedEntitiesKeepsXMLBuiltins(t *testing.T) {
	t.Parallel()

	input := `&lt;a&gt;&amp;&quot;&apos; &rarr;`
	got := normalizeNamedEntities(input)
	want := `&lt;a&gt;&amp;&quot;&apos; →`
	if got != want {
		t.Fatalf("normalizeNamedEntities mismatch: got %q, want %q", got, want)
	}
}
