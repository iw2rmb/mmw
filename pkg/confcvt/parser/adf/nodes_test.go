package adf

import (
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestParseADFNodeMatrix(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"type":"doc",
		"version":1,
		"content":[
			{"type":"paragraph","content":[{"type":"text","text":"hello"}]},
			{"type":"heading","attrs":{"level":3},"content":[{"type":"text","text":"Title"}]},
			{
				"type":"orderedList",
				"attrs":{"order":3},
				"content":[
					{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"first"}]}]}
				]
			},
			{
				"type":"taskList",
				"content":[
					{"type":"taskItem","attrs":{"state":"TODO"},"content":[{"type":"paragraph","content":[{"type":"text","text":"todo"}]}]},
					{"type":"taskItem","attrs":{"state":"DONE"},"content":[{"type":"paragraph","content":[{"type":"text","text":"done"}]}]}
				]
			},
			{
				"type":"codeBlock",
				"attrs":{"language":"go"},
				"content":[{"type":"text","text":"fmt.Println(1)"}]
			},
			{
				"type":"table",
				"content":[
					{
						"type":"tableRow",
						"content":[
							{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"H"}]}]},
							{"type":"tableCell","attrs":{"colspan":2},"content":[{"type":"paragraph","content":[{"type":"text","text":"C"}]}]}
						]
					}
				]
			},
			{"type":"rule"}
		]
	}`)

	doc, err := ParseADF(input)
	if err != nil {
		t.Fatalf("ParseADF error: %v", err)
	}
	if got, want := len(doc.Blocks), 7; got != want {
		t.Fatalf("unexpected block count: got %d, want %d", got, want)
	}

	paragraph := doc.Blocks[0]
	if paragraph.Kind != model.BlockParagraph {
		t.Fatalf("unexpected paragraph kind: %s", paragraph.Kind)
	}
	if got := paragraph.Inlines[0].Text; got != "hello" {
		t.Fatalf("unexpected paragraph text: %q", got)
	}

	heading := doc.Blocks[1]
	if heading.Kind != model.BlockHeading || heading.Level != 3 {
		t.Fatalf("unexpected heading block: %#v", heading)
	}

	ordered := doc.Blocks[2]
	if ordered.Kind != model.BlockList || !ordered.Ordered || ordered.Start != 3 {
		t.Fatalf("unexpected ordered list block: %#v", ordered)
	}
	if len(ordered.Children) != 1 || ordered.Children[0].Kind != model.BlockListItem {
		t.Fatalf("unexpected ordered list children: %#v", ordered.Children)
	}

	taskList := doc.Blocks[3]
	if taskList.Kind != model.BlockList || len(taskList.Children) != 2 {
		t.Fatalf("unexpected task list block: %#v", taskList)
	}
	firstTask := taskList.Children[0]
	secondTask := taskList.Children[1]
	if firstTask.Kind != model.BlockTaskItem || secondTask.Kind != model.BlockTaskItem {
		t.Fatalf("unexpected task item kinds: %#v", taskList.Children)
	}
	if firstTask.Checked == nil || *firstTask.Checked {
		t.Fatalf("expected first task unchecked")
	}
	if secondTask.Checked == nil || !*secondTask.Checked {
		t.Fatalf("expected second task checked")
	}

	code := doc.Blocks[4]
	if code.Kind != model.BlockCode || code.Language != "go" || code.Text != "fmt.Println(1)" {
		t.Fatalf("unexpected code block: %#v", code)
	}

	table := doc.Blocks[5]
	if table.Kind != model.BlockTable || len(table.Rows) != 1 {
		t.Fatalf("unexpected table block: %#v", table)
	}
	if !table.Rows[0].Header {
		t.Fatalf("expected first table row to be header")
	}
	if len(table.Rows[0].Cells) != 2 {
		t.Fatalf("unexpected table row cell count: %d", len(table.Rows[0].Cells))
	}
	if table.Rows[0].Cells[1].ColSpan != 2 {
		t.Fatalf("unexpected colspan: %d", table.Rows[0].Cells[1].ColSpan)
	}

	rule := doc.Blocks[6]
	if rule.Kind != model.BlockHorizontal {
		t.Fatalf("unexpected rule block kind: %s", rule.Kind)
	}
}
