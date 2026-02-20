package normalize

import (
	"encoding/json"
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestNormalizeHeadingsAndLinks(t *testing.T) {
	t.Parallel()

	doc := &model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind:  model.BlockHeading,
				Level: 0,
				Text:  "Hello World!",
			},
			{
				Kind:  model.BlockHeading,
				Level: 8,
				Inlines: []model.IRInline{
					{Kind: model.InlineText, Text: "Hello World"},
				},
			},
			{
				Kind: model.BlockParagraph,
				Inlines: []model.IRInline{
					{
						Kind: model.InlineLink,
						URL:  "  #Anchor Link  ",
					},
				},
			},
		},
	}

	if err := Normalize(doc, NormalizeOptions{}); err != nil {
		t.Fatalf("normalize: %v", err)
	}

	if got := doc.Blocks[0].Level; got != 1 {
		t.Fatalf("heading level clamp failed: got %d, want 1", got)
	}
	if got := doc.Blocks[1].Level; got != 6 {
		t.Fatalf("heading level clamp failed: got %d, want 6", got)
	}

	if got := doc.Blocks[0].Attrs["id"]; got != "hello-world" {
		t.Fatalf("unexpected heading id: got %q, want %q", got, "hello-world")
	}
	if got := doc.Blocks[1].Attrs["id"]; got != "hello-world-2" {
		t.Fatalf("unexpected heading id dedupe: got %q, want %q", got, "hello-world-2")
	}

	if got := doc.Blocks[2].Inlines[0].URL; got != "#anchor-link" {
		t.Fatalf("unexpected anchor normalization: got %q, want %q", got, "#anchor-link")
	}
}

func TestNormalizeTablesFlattenRowAndColSpan(t *testing.T) {
	t.Parallel()

	doc := &model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind: model.BlockTable,
				Rows: []model.IRTableRow{
					{
						Header: true,
						Cells: []model.IRTableCell{
							{Inlines: []model.IRInline{{Kind: model.InlineText, Text: "H1"}}},
							{Inlines: []model.IRInline{{Kind: model.InlineText, Text: "H2"}}},
						},
					},
					{
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{{Kind: model.InlineText, Text: "A"}},
								RowSpan: 2,
							},
							{
								Inlines: []model.IRInline{{Kind: model.InlineText, Text: "B"}},
							},
						},
					},
					{
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{{Kind: model.InlineText, Text: "C"}},
							},
						},
					},
				},
			},
		},
	}

	if err := Normalize(doc, NormalizeOptions{}); err != nil {
		t.Fatalf("normalize: %v", err)
	}

	table := doc.Blocks[0]
	if len(table.Rows) != 3 {
		t.Fatalf("unexpected row count: got %d, want 3", len(table.Rows))
	}

	for i, row := range table.Rows {
		if len(row.Cells) != 2 {
			t.Fatalf("row %d column count: got %d, want 2", i, len(row.Cells))
		}
	}

	if got := table.Rows[2].Cells[0].Inlines; len(got) != 0 {
		t.Fatalf("expected flattened filler cell to be empty, got %#v", got)
	}
	if got := table.Rows[2].Cells[1].Inlines[0].Text; got != "C" {
		t.Fatalf("unexpected flattened trailing cell: got %q, want %q", got, "C")
	}
}

func TestNormalizeIdempotent(t *testing.T) {
	t.Parallel()

	doc := &model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind: model.BlockHeading,
				Text: "Idempotent",
			},
			{
				Kind: model.BlockTable,
				Rows: []model.IRTableRow{
					{
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{{Kind: model.InlineText, Text: "A"}},
								ColSpan: 2,
							},
						},
					},
				},
			},
		},
	}

	if err := Normalize(doc, NormalizeOptions{}); err != nil {
		t.Fatalf("first normalize: %v", err)
	}

	first, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal first: %v", err)
	}

	if err := Normalize(doc, NormalizeOptions{}); err != nil {
		t.Fatalf("second normalize: %v", err)
	}

	second, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal second: %v", err)
	}

	if string(first) != string(second) {
		t.Fatalf("normalize is not idempotent:\nfirst=%s\nsecond=%s", string(first), string(second))
	}
}

func TestNormalizeLists(t *testing.T) {
	t.Parallel()

	doc := &model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind:    model.BlockList,
				Ordered: true,
				Children: []model.IRBlock{
					{
						Kind: model.BlockTaskItem,
					},
				},
			},
			{
				Kind: model.BlockList,
				Children: []model.IRBlock{
					{
						Kind: model.BlockListItem,
						Children: []model.IRBlock{
							{Kind: model.BlockParagraph, Text: "loose"},
						},
					},
				},
			},
		},
	}

	if err := Normalize(doc, NormalizeOptions{}); err != nil {
		t.Fatalf("normalize: %v", err)
	}

	if got := doc.Blocks[0].Start; got != 1 {
		t.Fatalf("expected ordered list start=1, got %d", got)
	}
	if doc.Blocks[0].Children[0].Checked == nil || *doc.Blocks[0].Children[0].Checked {
		t.Fatalf("expected task list item default checked=false")
	}
	if !doc.Blocks[0].Tight {
		t.Fatalf("expected simple list to be tight")
	}
	if doc.Blocks[1].Tight {
		t.Fatalf("expected list with paragraph child to be loose")
	}
}
