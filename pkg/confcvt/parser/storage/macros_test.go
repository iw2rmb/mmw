package storage

import (
	"testing"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

func TestParseStorageTaskListMacro(t *testing.T) {
	t.Parallel()

	input := `<ac:task-list><ac:task><ac:task-status>incomplete</ac:task-status><ac:task-body>todo item</ac:task-body></ac:task><ac:task><ac:task-status>complete</ac:task-status><ac:task-body>done item</ac:task-body></ac:task></ac:task-list>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockList {
		t.Fatalf("unexpected task list block: %#v", doc.Blocks)
	}
	if got := len(doc.Blocks[0].Children); got != 2 {
		t.Fatalf("unexpected task list size: got %d, want 2", got)
	}
	first := doc.Blocks[0].Children[0]
	second := doc.Blocks[0].Children[1]
	if first.Kind != model.BlockTaskItem || second.Kind != model.BlockTaskItem {
		t.Fatalf("expected task item children, got %#v", doc.Blocks[0].Children)
	}
	if first.Checked == nil || *first.Checked {
		t.Fatalf("expected first task as unchecked")
	}
	if second.Checked == nil || !*second.Checked {
		t.Fatalf("expected second task as checked")
	}
}

func TestParseStorageLinkAndImageMacros(t *testing.T) {
	t.Parallel()

	input := `<p><ac:link ac:anchor="Anchor Link"><ri:page ri:space-key="SANDBOX" ri:content-title="Home"/><ac:link-body>Some <strong>Rich</strong> Text</ac:link-body></ac:link></p><ac:image ac:alt="logo"><ri:url ri:value="http://example.org/logo.png"/></ac:image>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("unexpected block count: got %d, want 2", len(doc.Blocks))
	}

	paragraph := doc.Blocks[0]
	if paragraph.Kind != model.BlockParagraph {
		t.Fatalf("unexpected first block kind: %s", paragraph.Kind)
	}
	if len(paragraph.Inlines) != 1 || paragraph.Inlines[0].Kind != model.InlineLink {
		t.Fatalf("expected single link inline, got %#v", paragraph.Inlines)
	}
	if got := paragraph.Inlines[0].URL; got != "page://SANDBOX/Home#anchor-link" {
		t.Fatalf("unexpected macro link target: got %q", got)
	}

	image := doc.Blocks[1]
	if image.Kind != model.BlockImage {
		t.Fatalf("unexpected second block kind: %s", image.Kind)
	}
	if image.URL != "http://example.org/logo.png" || image.Text != "logo" {
		t.Fatalf("unexpected image block: %#v", image)
	}
}

func TestParseStorageLayoutFlattensCells(t *testing.T) {
	t.Parallel()

	input := `<ac:layout><ac:layout-section ac:type="two_equal"><ac:layout-cell><p>A</p></ac:layout-cell><ac:layout-cell><p>B</p></ac:layout-cell></ac:layout-section></ac:layout>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("unexpected flattened block count: got %d, want 2", len(doc.Blocks))
	}
	if doc.Blocks[0].Kind != model.BlockParagraph || doc.Blocks[1].Kind != model.BlockParagraph {
		t.Fatalf("unexpected flattened blocks: %#v", doc.Blocks)
	}
}

func TestParseStorageUnknownMacroFallback(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="jira"><ac:parameter ac:name="jqlQuery">project = ABC</ac:parameter></ac:structured-macro>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockRawHTML {
		t.Fatalf("expected raw HTML fallback block, got %#v", doc.Blocks)
	}
	if len(doc.Warnings) != 1 {
		t.Fatalf("expected one warning, got %#v", doc.Warnings)
	}
	if doc.Warnings[0].Code != "unsupported_storage_macro" {
		t.Fatalf("unexpected warning code: %q", doc.Warnings[0].Code)
	}
}
