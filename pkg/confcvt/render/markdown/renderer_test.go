package markdown

import (
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestRenderMarkdownFixture(t *testing.T) {
	t.Parallel()

	checked := true
	doc := model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind:  model.BlockHeading,
				Level: 2,
				Inlines: []model.IRInline{
					{Kind: model.InlineText, Text: "Title"},
				},
			},
			{
				Kind: model.BlockParagraph,
				Inlines: []model.IRInline{
					{Kind: model.InlineText, Text: "See "},
					{
						Kind: model.InlineLink,
						URL:  "#anchor-link",
						Children: []model.IRInline{
							{Kind: model.InlineText, Text: "Anchor"},
						},
					},
					{Kind: model.InlineText, Text: " and "},
					{Kind: model.InlineCode, Text: "x*y"},
				},
			},
			{
				Kind: model.BlockList,
				Children: []model.IRBlock{
					{
						Kind:    model.BlockListItem,
						Inlines: []model.IRInline{{Kind: model.InlineText, Text: "first"}},
					},
					{
						Kind:    model.BlockTaskItem,
						Checked: &checked,
						Inlines: []model.IRInline{{Kind: model.InlineText, Text: "done"}},
					},
					{
						Kind:    model.BlockListItem,
						Inlines: []model.IRInline{{Kind: model.InlineText, Text: "parent"}},
						Children: []model.IRBlock{
							{
								Kind: model.BlockList,
								Children: []model.IRBlock{
									{
										Kind:    model.BlockListItem,
										Inlines: []model.IRInline{{Kind: model.InlineText, Text: "child"}},
									},
								},
							},
						},
					},
				},
			},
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
							{Inlines: []model.IRInline{{Kind: model.InlineText, Text: "A"}}},
							{Inlines: []model.IRInline{{Kind: model.InlineText, Text: "B"}}},
						},
					},
				},
			},
			{
				Kind:     model.BlockCode,
				Language: "go",
				Text:     "fmt.Println(\"hi\")\n",
			},
		},
	}

	got, err := Render(doc)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	want := "## Title\n\nSee [Anchor](#anchor-link) and `x*y`\n\n- first\n- [x] done\n- parent\n  - child\n\n| H1 | H2 |\n| --- | --- |\n| A | B |\n\n```go\nfmt.Println(\"hi\")\n```\n"
	if got != want {
		t.Fatalf("markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestRenderDeterministicAndTrailingNewline(t *testing.T) {
	t.Parallel()

	doc := model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind:  model.BlockParagraph,
				Text:  "alpha",
				Attrs: map[string]string{"x": "1"},
			},
		},
	}

	first, err := Render(doc)
	if err != nil {
		t.Fatalf("first render: %v", err)
	}
	second, err := Render(doc)
	if err != nil {
		t.Fatalf("second render: %v", err)
	}

	if first != second {
		t.Fatalf("render output is not deterministic:\nfirst=%q\nsecond=%q", first, second)
	}

	if first != "alpha\n" {
		t.Fatalf("unexpected output: got %q, want %q", first, "alpha\n")
	}
}

func TestRenderTableCellPreservesInlineMarkdown(t *testing.T) {
	t.Parallel()

	doc := model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind: model.BlockTable,
				Rows: []model.IRTableRow{
					{
						Header: true,
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{
									{Kind: model.InlineText, Text: "Action"},
								},
							},
						},
					},
					{
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{
									{Kind: model.InlineText, Text: "Check "},
									{
										Kind: model.InlineLink,
										URL:  "https://example.com/main-guide",
										Children: []model.IRInline{
											{Kind: model.InlineText, Text: "Main Guide"},
										},
									},
									{Kind: model.InlineText, Text: " with "},
									{
										Kind: model.InlineStrong,
										Children: []model.IRInline{
											{Kind: model.InlineText, Text: "bold"},
										},
									},
									{Kind: model.InlineText, Text: " and "},
									{
										Kind: model.InlineEm,
										Children: []model.IRInline{
											{Kind: model.InlineText, Text: "em"},
										},
									},
									{Kind: model.InlineText, Text: " and "},
									{Kind: model.InlineCode, Text: "x*y"},
									{Kind: model.InlineText, Text: " and value | v\nnext"},
								},
							},
						},
					},
				},
			},
		},
	}

	got, err := Render(doc)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	want := "| Action |\n| --- |\n| Check [Main Guide](https://example.com/main-guide) with **bold** and *em* and `x*y` and value \\| v<br />next |\n"
	if got != want {
		t.Fatalf("markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestRenderTableCellMultilineCodeUsesPreTag(t *testing.T) {
	t.Parallel()

	doc := model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind: model.BlockTable,
				Rows: []model.IRTableRow{
					{
						Header: true,
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{
									{Kind: model.InlineText, Text: "Code"},
								},
							},
						},
					},
					{
						Cells: []model.IRTableCell{
							{
								Inlines: []model.IRInline{
									{Kind: model.InlineCode, Text: "<tag \"q\">\nline&2"},
								},
							},
						},
					},
				},
			},
		},
	}

	got, err := Render(doc)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	want := "| Code |\n| --- |\n| <pre>&lt;tag \"q\"&gt;<br />line&amp;2</pre> |\n"
	if got != want {
		t.Fatalf("markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestRenderUnderscoreEscapingInTextAndCode(t *testing.T) {
	t.Parallel()

	doc := model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind: model.BlockParagraph,
				Inlines: []model.IRInline{
					{Kind: model.InlineText, Text: "text user_id and _wrapped_ and "},
					{Kind: model.InlineCode, Text: "code user_id _wrapped_"},
				},
			},
		},
	}

	got, err := Render(doc)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	want := "text user_id and \\_wrapped\\_ and `code user_id _wrapped_`\n"
	if got != want {
		t.Fatalf("markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestRenderInlineEmphasisBoundarySpacing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		inlines []model.IRInline
		want    string
	}{
		{
			name: "space after bold when glued to text",
			inlines: []model.IRInline{
				{
					Kind: model.InlineStrong,
					Children: []model.IRInline{
						{Kind: model.InlineText, Text: "Application:"},
					},
				},
				{Kind: model.InlineText, Text: "top-application-prefill"},
			},
			want: "**Application:** top-application-prefill\n",
		},
		{
			name: "space before italic when glued after label colon",
			inlines: []model.IRInline{
				{Kind: model.InlineText, Text: "Application:"},
				{
					Kind: model.InlineEm,
					Children: []model.IRInline{
						{Kind: model.InlineText, Text: "top-application-prefill"},
					},
				},
			},
			want: "Application: *top-application-prefill*\n",
		},
		{
			name: "no space inserted before punctuation",
			inlines: []model.IRInline{
				{
					Kind: model.InlineStrong,
					Children: []model.IRInline{
						{Kind: model.InlineText, Text: "Application"},
					},
				},
				{Kind: model.InlineText, Text: ","},
			},
			want: "**Application**,\n",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			doc := model.IRDocument{
				Blocks: []model.IRBlock{
					{
						Kind:    model.BlockParagraph,
						Inlines: tt.inlines,
					},
				},
			}

			got, err := Render(doc)
			if err != nil {
				t.Fatalf("render: %v", err)
			}
			if got != tt.want {
				t.Fatalf("markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, tt.want)
			}
		})
	}
}

func TestRenderSkipsEmptyFormattingDelimiters(t *testing.T) {
	t.Parallel()

	doc := model.IRDocument{
		Blocks: []model.IRBlock{
			{
				Kind: model.BlockParagraph,
				Inlines: []model.IRInline{
					{Kind: model.InlineText, Text: "Channel -"},
					{Kind: model.InlineStrong},
					{
						Kind: model.InlineLink,
						URL:  "https://time.tbank.ru/tinkoff/channels/origination-platform-ask",
						Children: []model.IRInline{
							{Kind: model.InlineText, Text: "origination-platform-ask"},
						},
					},
					{Kind: model.InlineEm},
					{Kind: model.InlineCode},
				},
			},
		},
	}

	got, err := Render(doc)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	want := "Channel -[origination-platform-ask](https://time.tbank.ru/tinkoff/channels/origination-platform-ask)\n"
	if got != want {
		t.Fatalf("markdown mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}
