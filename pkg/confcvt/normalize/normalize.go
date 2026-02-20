package normalize

import "github.com/iw2rmb/mmw/pkg/confcvt/model"

// NormalizeOptions controls optional normalization behavior.
type NormalizeOptions struct {
	// PreserveExistingHeadingIDs keeps parser-provided heading ids if present.
	PreserveExistingHeadingIDs bool
}

type normalizeState struct {
	headingIDs map[string]int
}

// Normalize applies shared normalization passes over IR.
func Normalize(doc *model.IRDocument, opts NormalizeOptions) error {
	if doc == nil {
		return nil
	}

	state := &normalizeState{
		headingIDs: map[string]int{},
	}

	for i := range doc.Blocks {
		normalizeBlock(&doc.Blocks[i], opts, state)
	}

	return nil
}

func normalizeBlock(block *model.IRBlock, opts NormalizeOptions, state *normalizeState) {
	normalizeBlockLinks(block)

	for i := range block.Inlines {
		normalizeInline(&block.Inlines[i])
	}

	for i := range block.Children {
		normalizeBlock(&block.Children[i], opts, state)
	}

	for rowIdx := range block.Rows {
		for cellIdx := range block.Rows[rowIdx].Cells {
			cell := &block.Rows[rowIdx].Cells[cellIdx]
			for inlineIdx := range cell.Inlines {
				normalizeInline(&cell.Inlines[inlineIdx])
			}
		}
	}

	switch block.Kind {
	case model.BlockHeading:
		normalizeHeadingBlock(block, opts, state)
	case model.BlockList:
		normalizeListBlock(block)
	case model.BlockTable:
		normalizeTableBlock(block)
	}
}

func normalizeInline(inline *model.IRInline) {
	normalizeInlineLinks(inline)
	for i := range inline.Children {
		normalizeInline(&inline.Children[i])
	}
}
