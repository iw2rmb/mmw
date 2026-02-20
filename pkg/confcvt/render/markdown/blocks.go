package markdown

import (
	"fmt"
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
	"github.com/iw2rmb/mmw/pkg/confcvt/sanitize"
)

func renderBlock(b *strings.Builder, block model.IRBlock, indent int) error {
	switch block.Kind {
	case model.BlockHeading:
		level := block.Level
		if level < 1 {
			level = 1
		}
		if level > 6 {
			level = 6
		}
		writeIndent(b, indent)
		b.WriteString(strings.Repeat("#", level))
		b.WriteByte(' ')
		b.WriteString(renderBlockText(block))
	case model.BlockParagraph:
		writeIndent(b, indent)
		b.WriteString(renderBlockText(block))
	case model.BlockList:
		if err := renderListBlock(b, block, indent); err != nil {
			return err
		}
	case model.BlockListItem:
		if err := renderListItemBlock(b, block, indent, false, 0); err != nil {
			return err
		}
	case model.BlockTaskItem:
		if err := renderListItemBlock(b, block, indent, true, 0); err != nil {
			return err
		}
	case model.BlockCode:
		writeIndent(b, indent)
		b.WriteString("```")
		b.WriteString(strings.TrimSpace(block.Language))
		b.WriteByte('\n')
		code := sanitize.EscapeCodeFenceText(block.Text)
		b.WriteString(strings.TrimRight(code, "\n"))
		b.WriteByte('\n')
		writeIndent(b, indent)
		b.WriteString("```")
	case model.BlockQuote:
		text := renderBlockText(block)
		if len(block.Children) > 0 {
			var q strings.Builder
			for i := range block.Children {
				if i > 0 {
					q.WriteString("\n\n")
				}
				if err := renderBlock(&q, block.Children[i], 0); err != nil {
					return err
				}
			}
			text = q.String()
		}
		lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
		for i, line := range lines {
			if i > 0 {
				b.WriteByte('\n')
			}
			writeIndent(b, indent)
			b.WriteString("> ")
			b.WriteString(line)
		}
	case model.BlockTable:
		renderTableBlock(b, block, indent)
	case model.BlockHorizontal:
		writeIndent(b, indent)
		b.WriteString("---")
	case model.BlockRawHTML:
		writeIndent(b, indent)
		b.WriteString(strings.TrimSpace(block.Text))
	case model.BlockImage:
		writeIndent(b, indent)
		alt := sanitize.EscapeMarkdownText(block.Text)
		src := block.URL
		if src == "" && block.Attrs != nil {
			src = block.Attrs["src"]
		}
		b.WriteString("![")
		b.WriteString(alt)
		b.WriteString("](")
		b.WriteString(src)
		b.WriteString(")")
	default:
		writeIndent(b, indent)
		b.WriteString(renderBlockText(block))
	}

	return nil
}

func renderBlockText(block model.IRBlock) string {
	if len(block.Inlines) > 0 {
		return renderInlines(block.Inlines)
	}

	return sanitize.EscapeMarkdownText(block.Text)
}

func renderListBlock(b *strings.Builder, block model.IRBlock, indent int) error {
	start := block.Start
	if start < 1 {
		start = 1
	}

	for i := range block.Children {
		if i > 0 {
			b.WriteByte('\n')
		}
		if err := renderListItemBlock(b, block.Children[i], indent, block.Children[i].Kind == model.BlockTaskItem, orderedIndex(block, start, i)); err != nil {
			return err
		}
	}

	return nil
}

func orderedIndex(list model.IRBlock, start int, idx int) int {
	if !list.Ordered {
		return 0
	}
	return start + idx
}

func renderListItemBlock(b *strings.Builder, item model.IRBlock, indent int, task bool, orderedIndex int) error {
	writeIndent(b, indent)

	switch {
	case orderedIndex > 0:
		fmt.Fprintf(b, "%d. ", orderedIndex)
	case task:
		checked := false
		if item.Checked != nil {
			checked = *item.Checked
		}
		if checked {
			b.WriteString("- [x] ")
		} else {
			b.WriteString("- [ ] ")
		}
	default:
		b.WriteString("- ")
	}

	b.WriteString(renderBlockText(item))

	for i := range item.Children {
		b.WriteByte('\n')
		child := item.Children[i]
		if child.Kind == model.BlockList {
			if err := renderListBlock(b, child, indent+2); err != nil {
				return err
			}
			continue
		}
		if err := renderBlock(b, child, indent+2); err != nil {
			return err
		}
	}

	return nil
}

func renderTableBlock(b *strings.Builder, block model.IRBlock, indent int) {
	if len(block.Rows) == 0 {
		return
	}

	headerIdx := -1
	for i, row := range block.Rows {
		if row.Header {
			headerIdx = i
			break
		}
	}
	if headerIdx == -1 {
		headerIdx = 0
	}

	maxCols := 0
	for _, row := range block.Rows {
		if len(row.Cells) > maxCols {
			maxCols = len(row.Cells)
		}
	}
	if maxCols == 0 {
		maxCols = 1
	}

	writeIndent(b, indent)
	b.WriteString(renderTableRow(block.Rows[headerIdx], maxCols))
	b.WriteByte('\n')
	writeIndent(b, indent)
	b.WriteString(renderTableSeparator(maxCols))

	for i, row := range block.Rows {
		if i == headerIdx {
			continue
		}
		b.WriteByte('\n')
		writeIndent(b, indent)
		b.WriteString(renderTableRow(row, maxCols))
	}
}

func renderTableRow(row model.IRTableRow, columns int) string {
	cells := make([]string, columns)
	for col := 0; col < columns; col++ {
		if col >= len(row.Cells) {
			cells[col] = ""
			continue
		}
		raw := renderInlines(row.Cells[col].Inlines)
		cells[col] = sanitize.EscapeTableCellText(strings.TrimSpace(raw))
	}

	return "| " + strings.Join(cells, " | ") + " |"
}

func renderTableSeparator(columns int) string {
	parts := make([]string, columns)
	for i := 0; i < columns; i++ {
		parts[i] = "---"
	}
	return "| " + strings.Join(parts, " | ") + " |"
}

func writeIndent(b *strings.Builder, indent int) {
	if indent <= 0 {
		return
	}
	b.WriteString(strings.Repeat(" ", indent))
}
