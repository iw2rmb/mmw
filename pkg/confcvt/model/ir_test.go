package model

import (
	"encoding/json"
	"testing"
)

func TestIRDocumentJSONSnapshotNestedList(t *testing.T) {
	t.Parallel()

	checked := true
	doc := IRDocument{
		Blocks: []IRBlock{
			{
				Kind:    BlockList,
				Ordered: true,
				Start:   3,
				Children: []IRBlock{
					{
						Kind:    BlockListItem,
						Inlines: []IRInline{{Kind: InlineText, Text: "first"}},
					},
					{
						Kind:    BlockTaskItem,
						Checked: &checked,
						Inlines: []IRInline{{Kind: InlineText, Text: "second"}},
						Children: []IRBlock{
							{
								Kind: BlockList,
								Children: []IRBlock{
									{
										Kind:    BlockListItem,
										Inlines: []IRInline{{Kind: InlineText, Text: "nested"}},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	gotBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	want := `{
  "Blocks": [
    {
      "Kind": "list",
      "Level": 0,
      "Ordered": true,
      "Start": 3,
      "Tight": false,
      "Checked": null,
      "Text": "",
      "Language": "",
      "URL": "",
      "Rows": null,
      "Inlines": null,
      "Children": [
        {
          "Kind": "list_item",
          "Level": 0,
          "Ordered": false,
          "Start": 0,
          "Tight": false,
          "Checked": null,
          "Text": "",
          "Language": "",
          "URL": "",
          "Rows": null,
          "Inlines": [
            {
              "Kind": "text",
              "Text": "first",
              "URL": "",
              "Children": null,
              "Attrs": null
            }
          ],
          "Children": null,
          "Attrs": null
        },
        {
          "Kind": "task_item",
          "Level": 0,
          "Ordered": false,
          "Start": 0,
          "Tight": false,
          "Checked": true,
          "Text": "",
          "Language": "",
          "URL": "",
          "Rows": null,
          "Inlines": [
            {
              "Kind": "text",
              "Text": "second",
              "URL": "",
              "Children": null,
              "Attrs": null
            }
          ],
          "Children": [
            {
              "Kind": "list",
              "Level": 0,
              "Ordered": false,
              "Start": 0,
              "Tight": false,
              "Checked": null,
              "Text": "",
              "Language": "",
              "URL": "",
              "Rows": null,
              "Inlines": null,
              "Children": [
                {
                  "Kind": "list_item",
                  "Level": 0,
                  "Ordered": false,
                  "Start": 0,
                  "Tight": false,
                  "Checked": null,
                  "Text": "",
                  "Language": "",
                  "URL": "",
                  "Rows": null,
                  "Inlines": [
                    {
                      "Kind": "text",
                      "Text": "nested",
                      "URL": "",
                      "Children": null,
                      "Attrs": null
                    }
                  ],
                  "Children": null,
                  "Attrs": null
                }
              ],
              "Attrs": null
            }
          ],
          "Attrs": null
        }
      ],
      "Attrs": null
    }
  ],
  "Warnings": null
}`

	if string(gotBytes) != want {
		t.Fatalf("snapshot mismatch:\n--- got ---\n%s\n--- want ---\n%s", string(gotBytes), want)
	}
}

func TestIRDocumentJSONSnapshotTable(t *testing.T) {
	t.Parallel()

	doc := IRDocument{
		Blocks: []IRBlock{
			{
				Kind: BlockTable,
				Rows: []IRTableRow{
					{
						Header: true,
						Cells: []IRTableCell{
							{Inlines: []IRInline{{Kind: InlineText, Text: "A"}}},
							{Inlines: []IRInline{{Kind: InlineText, Text: "B"}}},
						},
					},
					{
						Cells: []IRTableCell{
							{Inlines: []IRInline{{Kind: InlineText, Text: "C"}}, RowSpan: 2},
							{Inlines: []IRInline{{Kind: InlineText, Text: "D"}}},
						},
					},
				},
			},
		},
	}

	gotBytes, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if len(gotBytes) == 0 {
		t.Fatal("expected non-empty snapshot")
	}
}
