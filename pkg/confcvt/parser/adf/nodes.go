package adf

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func (p *parser) parseBlocks(nodes []adfNode, basePath string) []model.IRBlock {
	if len(nodes) == 0 {
		return nil
	}

	blocks := make([]model.IRBlock, 0, len(nodes))
	for idx, node := range nodes {
		path := nodePath(basePath, idx)
		blocks = append(blocks, p.parseBlock(node, path))
	}
	return blocks
}

func (p *parser) parseBlock(node adfNode, path string) model.IRBlock {
	switch node.Type {
	case "paragraph":
		return model.IRBlock{
			Kind:    model.BlockParagraph,
			Inlines: p.parseInlines(node.Content, childPath(path, "content")),
		}
	case "heading":
		level := attrInt(node.Attrs, "level")
		if level < 1 {
			level = 1
		}
		return model.IRBlock{
			Kind:    model.BlockHeading,
			Level:   level,
			Inlines: p.parseInlines(node.Content, childPath(path, "content")),
		}
	case "bulletList":
		return model.IRBlock{
			Kind:     model.BlockList,
			Children: p.parseListItems(node.Content, childPath(path, "content"), false),
		}
	case "orderedList":
		start := attrInt(node.Attrs, "order")
		return model.IRBlock{
			Kind:     model.BlockList,
			Ordered:  true,
			Start:    start,
			Children: p.parseListItems(node.Content, childPath(path, "content"), false),
		}
	case "taskList":
		return model.IRBlock{
			Kind:     model.BlockList,
			Children: p.parseListItems(node.Content, childPath(path, "content"), true),
		}
	case "codeBlock":
		return model.IRBlock{
			Kind:     model.BlockCode,
			Language: attrString(node.Attrs, "language"),
			Text:     p.collectText(node.Content),
		}
	case "blockquote":
		return model.IRBlock{
			Kind:     model.BlockQuote,
			Children: p.parseBlocks(node.Content, childPath(path, "content")),
		}
	case "rule":
		return model.IRBlock{Kind: model.BlockHorizontal}
	case "table":
		return p.parseTable(node, path)
	}

	return p.unsupportedBlock(node.Type, path)
}

func (p *parser) parseListItems(nodes []adfNode, basePath string, tasks bool) []model.IRBlock {
	if len(nodes) == 0 {
		return nil
	}

	items := make([]model.IRBlock, 0, len(nodes))
	for idx, node := range nodes {
		path := nodePath(basePath, idx)
		if tasks {
			if node.Type != "taskItem" {
				items = append(items, p.unsupportedBlock(node.Type, path))
				continue
			}
			items = append(items, p.parseTaskItem(node, path))
			continue
		}
		if node.Type != "listItem" {
			items = append(items, p.unsupportedBlock(node.Type, path))
			continue
		}
		items = append(items, p.parseListItem(node, path))
	}
	return items
}

func (p *parser) parseListItem(node adfNode, path string) model.IRBlock {
	item := model.IRBlock{Kind: model.BlockListItem}
	blocks := p.parseBlocks(node.Content, childPath(path, "content"))
	assignListItemContent(&item, blocks)
	return item
}

func (p *parser) parseTaskItem(node adfNode, path string) model.IRBlock {
	checked := false
	switch strings.ToLower(attrString(node.Attrs, "state")) {
	case "done", "complete", "checked", "true":
		checked = true
	}

	item := model.IRBlock{
		Kind:    model.BlockTaskItem,
		Checked: boolPtr(checked),
	}
	blocks := p.parseBlocks(node.Content, childPath(path, "content"))
	assignListItemContent(&item, blocks)
	return item
}

func assignListItemContent(item *model.IRBlock, blocks []model.IRBlock) {
	if len(blocks) == 0 {
		return
	}

	if blocks[0].Kind == model.BlockParagraph {
		item.Inlines = blocks[0].Inlines
		item.Children = append(item.Children, blocks[1:]...)
		return
	}

	item.Children = append(item.Children, blocks...)
}

func (p *parser) parseTable(node adfNode, path string) model.IRBlock {
	table := model.IRBlock{Kind: model.BlockTable}
	contentPath := childPath(path, "content")

	for rowIdx, rowNode := range node.Content {
		rowPath := nodePath(contentPath, rowIdx)
		if rowNode.Type != "tableRow" {
			p.addWarning(warningUnsupportedNode, fmt.Sprintf("unsupported ADF node: %s", rowNode.Type), rowPath)
			continue
		}

		row := model.IRTableRow{}
		cellBasePath := childPath(rowPath, "content")
		for cellIdx, cellNode := range rowNode.Content {
			cellPath := nodePath(cellBasePath, cellIdx)
			switch cellNode.Type {
			case "tableCell", "tableHeader":
				cell := model.IRTableCell{
					ColSpan: attrInt(cellNode.Attrs, "colspan"),
					RowSpan: attrInt(cellNode.Attrs, "rowspan"),
					Inlines: p.blocksToCellInlines(p.parseBlocks(cellNode.Content, childPath(cellPath, "content"))),
				}
				if cell.ColSpan < 1 {
					cell.ColSpan = 1
				}
				if cell.RowSpan < 1 {
					cell.RowSpan = 1
				}
				if cellNode.Type == "tableHeader" {
					row.Header = true
				}
				row.Cells = append(row.Cells, cell)
			default:
				p.addWarning(warningUnsupportedNode, fmt.Sprintf("unsupported ADF node: %s", cellNode.Type), cellPath)
			}
		}
		if len(row.Cells) > 0 {
			table.Rows = append(table.Rows, row)
		}
	}

	return table
}

func (p *parser) parseInlines(nodes []adfNode, basePath string) []model.IRInline {
	if len(nodes) == 0 {
		return nil
	}

	inlines := make([]model.IRInline, 0, len(nodes))
	for idx, node := range nodes {
		path := nodePath(basePath, idx)
		inlines = append(inlines, p.parseInlineNode(node, path)...)
	}
	return cleanupInlines(inlines)
}

func (p *parser) parseInlineNode(node adfNode, path string) []model.IRInline {
	switch node.Type {
	case "text":
		inline := model.IRInline{Kind: model.InlineText, Text: node.Text}
		return []model.IRInline{p.applyMarks(inline, node.Marks, childPath(path, "marks"))}
	case "hardBreak":
		return []model.IRInline{{Kind: model.InlineText, Text: "\n"}}
	}

	p.addWarning(warningUnsupportedNode, fmt.Sprintf("unsupported ADF node: %s", node.Type), path)
	return []model.IRInline{{Kind: model.InlineRaw, Text: fmt.Sprintf("<!-- unsupported ADF inline node: %s -->", node.Type)}}
}

func (p *parser) blocksToCellInlines(blocks []model.IRBlock) []model.IRInline {
	if len(blocks) == 0 {
		return nil
	}

	inlines := make([]model.IRInline, 0, len(blocks))
	for idx, block := range blocks {
		if idx > 0 {
			inlines = append(inlines, model.IRInline{Kind: model.InlineText, Text: "\n"})
		}
		inlines = append(inlines, blockToInlines(block)...)
	}
	return cleanupInlines(inlines)
}

func blockToInlines(block model.IRBlock) []model.IRInline {
	switch block.Kind {
	case model.BlockParagraph, model.BlockHeading, model.BlockListItem, model.BlockTaskItem:
		return cloneInlines(block.Inlines)
	case model.BlockCode:
		return []model.IRInline{{Kind: model.InlineCode, Text: block.Text}}
	case model.BlockImage:
		return []model.IRInline{{Kind: model.InlineImage, Text: block.Text, URL: block.URL}}
	case model.BlockRawHTML:
		return []model.IRInline{{Kind: model.InlineRaw, Text: block.Text}}
	}

	if block.Text != "" {
		return []model.IRInline{{Kind: model.InlineText, Text: block.Text}}
	}
	return nil
}

func cloneInlines(in []model.IRInline) []model.IRInline {
	if len(in) == 0 {
		return nil
	}
	out := make([]model.IRInline, len(in))
	copy(out, in)
	return out
}

func (p *parser) unsupportedBlock(nodeType, path string) model.IRBlock {
	p.addWarning(warningUnsupportedNode, fmt.Sprintf("unsupported ADF node: %s", nodeType), path)
	return model.IRBlock{
		Kind: model.BlockRawHTML,
		Text: fmt.Sprintf("<!-- unsupported ADF node: %s -->", nodeType),
	}
}

func (p *parser) collectText(nodes []adfNode) string {
	var b strings.Builder
	for _, node := range nodes {
		switch node.Type {
		case "text":
			b.WriteString(node.Text)
		case "hardBreak":
			b.WriteByte('\n')
		default:
			if len(node.Content) > 0 {
				b.WriteString(p.collectText(node.Content))
			}
		}
	}
	return b.String()
}

func cleanupInlines(inlines []model.IRInline) []model.IRInline {
	if len(inlines) == 0 {
		return nil
	}

	out := make([]model.IRInline, 0, len(inlines))
	for _, inline := range inlines {
		if inline.Kind == model.InlineText {
			if inline.Text == "" {
				continue
			}
			if len(out) > 0 && out[len(out)-1].Kind == model.InlineText {
				out[len(out)-1].Text += inline.Text
				continue
			}
		}
		out = append(out, inline)
	}
	if len(out) == 0 {
		return nil
	}

	if out[0].Kind == model.InlineText {
		out[0].Text = strings.TrimLeftFunc(out[0].Text, unicode.IsSpace)
		if out[0].Text == "" {
			out = out[1:]
		}
	}
	if len(out) == 0 {
		return nil
	}

	if out[len(out)-1].Kind == model.InlineText {
		out[len(out)-1].Text = strings.TrimRightFunc(out[len(out)-1].Text, unicode.IsSpace)
		if out[len(out)-1].Text == "" {
			out = out[:len(out)-1]
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func attrString(attrs map[string]any, key string) string {
	if len(attrs) == 0 {
		return ""
	}
	raw, ok := attrs[key]
	if !ok || raw == nil {
		return ""
	}
	if s, ok := raw.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprintf("%v", raw))
}

func attrInt(attrs map[string]any, key string) int {
	if len(attrs) == 0 {
		return 0
	}
	raw, ok := attrs[key]
	if !ok || raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float32:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return int(i)
		}
		if f, err := strconv.ParseFloat(v.String(), 64); err == nil {
			return int(f)
		}
		return 0
	case fmt.Stringer:
		i, err := strconv.Atoi(strings.TrimSpace(v.String()))
		if err != nil {
			return 0
		}
		return i
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0
		}
		return i
	default:
		return 0
	}
}

func boolPtr(v bool) *bool {
	out := v
	return &out
}
