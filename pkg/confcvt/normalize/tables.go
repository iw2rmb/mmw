package normalize

import "github.com/iw2rmb/mmw/pkg/confcvt/model"

func normalizeTableBlock(block *model.IRBlock) {
	if len(block.Rows) == 0 {
		return
	}

	grid := make([][]*model.IRTableCell, len(block.Rows))
	rowHeader := map[int]bool{}

	for r, row := range block.Rows {
		rowHeader[r] = row.Header
		col := 0
		for _, cell := range row.Cells {
			col = nextFreeColumn(grid[r], col)

			colSpan := spanOrOne(cell.ColSpan)
			rowSpan := spanOrOne(cell.RowSpan)

			cell.ColSpan = 1
			cell.RowSpan = 1
			setGridCell(&grid, r, col, cloneCell(cell))

			for rr := r; rr < r+rowSpan; rr++ {
				for cc := col; cc < col+colSpan; cc++ {
					if rr == r && cc == col {
						continue
					}
					setGridCellIfNil(&grid, rr, cc, &model.IRTableCell{
						ColSpan: 1,
						RowSpan: 1,
					})
				}
			}

			col += colSpan
		}
	}

	maxCols := 0
	for _, row := range grid {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	if maxCols == 0 {
		maxCols = 1
	}

	out := make([]model.IRTableRow, len(grid))
	for r := range grid {
		rowCells := make([]model.IRTableCell, maxCols)
		for c := 0; c < maxCols; c++ {
			if c < len(grid[r]) && grid[r][c] != nil {
				rowCells[c] = *grid[r][c]
				continue
			}
			rowCells[c] = model.IRTableCell{
				ColSpan: 1,
				RowSpan: 1,
			}
		}

		out[r] = model.IRTableRow{
			Header: rowHeader[r],
			Cells:  rowCells,
		}
	}

	block.Rows = out
}

func spanOrOne(v int) int {
	if v < 1 {
		return 1
	}
	return v
}

func nextFreeColumn(row []*model.IRTableCell, start int) int {
	col := start
	for col < len(row) && row[col] != nil {
		col++
	}
	return col
}

func setGridCell(grid *[][]*model.IRTableCell, row int, col int, cell *model.IRTableCell) {
	ensureGridSize(grid, row, col)
	(*grid)[row][col] = cell
}

func setGridCellIfNil(grid *[][]*model.IRTableCell, row int, col int, cell *model.IRTableCell) {
	ensureGridSize(grid, row, col)
	if (*grid)[row][col] == nil {
		(*grid)[row][col] = cell
	}
}

func ensureGridSize(grid *[][]*model.IRTableCell, row int, col int) {
	for len(*grid) <= row {
		*grid = append(*grid, nil)
	}
	if len((*grid)[row]) <= col {
		(*grid)[row] = append((*grid)[row], make([]*model.IRTableCell, col-len((*grid)[row])+1)...)
	}
}

func cloneCell(cell model.IRTableCell) *model.IRTableCell {
	cp := cell
	return &cp
}
