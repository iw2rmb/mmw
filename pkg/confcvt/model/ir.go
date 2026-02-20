package model

// BlockKind identifies the semantic type of a block-level IR node.
type BlockKind string

const (
	BlockHeading    BlockKind = "heading"
	BlockParagraph  BlockKind = "paragraph"
	BlockList       BlockKind = "list"
	BlockListItem   BlockKind = "list_item"
	BlockTaskItem   BlockKind = "task_item"
	BlockCode       BlockKind = "code"
	BlockQuote      BlockKind = "quote"
	BlockTable      BlockKind = "table"
	BlockImage      BlockKind = "image"
	BlockHorizontal BlockKind = "horizontal_rule"
	BlockRawHTML    BlockKind = "raw_html"
)

// InlineKind identifies the semantic type of an inline IR node.
type InlineKind string

const (
	InlineText   InlineKind = "text"
	InlineStrong InlineKind = "strong"
	InlineEm     InlineKind = "emphasis"
	InlineCode   InlineKind = "code"
	InlineLink   InlineKind = "link"
	InlineImage  InlineKind = "image"
	InlineRaw    InlineKind = "raw_html"
)

// IRDocument is the shared internal representation passed between parser,
// normalization, and rendering stages.
type IRDocument struct {
	Blocks   []IRBlock
	Warnings []Warning
}

// IRBlock represents a block-level node in the shared IR.
type IRBlock struct {
	Kind     BlockKind
	Level    int
	Ordered  bool
	Start    int
	Tight    bool
	Checked  *bool
	Text     string
	Language string
	URL      string
	Rows     []IRTableRow
	Inlines  []IRInline
	Children []IRBlock
	Attrs    map[string]string
}

// IRInline represents an inline-level node in the shared IR.
type IRInline struct {
	Kind     InlineKind
	Text     string
	URL      string
	Children []IRInline
	Attrs    map[string]string
}

// IRTableRow represents one logical table row.
type IRTableRow struct {
	Cells  []IRTableCell
	Header bool
}

// IRTableCell represents one table cell.
type IRTableCell struct {
	Inlines []IRInline
	ColSpan int
	RowSpan int
	Attrs   map[string]string
}

// Warning captures a non-fatal conversion warning.
type Warning struct {
	Code    string
	Message string
	Path    string
}
