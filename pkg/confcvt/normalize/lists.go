package normalize

import "github.com/iw2rmb/mmw/pkg/confcvt/model"

func normalizeListBlock(block *model.IRBlock) {
	if block.Ordered && block.Start < 1 {
		block.Start = 1
	}
	if !block.Ordered {
		block.Start = 0
	}

	tight := true
	for i := range block.Children {
		child := &block.Children[i]

		if child.Kind == model.BlockTaskItem && child.Checked == nil {
			checked := false
			child.Checked = &checked
		}

		if len(child.Children) > 0 {
			for _, nested := range child.Children {
				if nested.Kind != model.BlockList {
					tight = false
					break
				}
			}
		}
		if !tight {
			break
		}
	}

	block.Tight = tight
}
