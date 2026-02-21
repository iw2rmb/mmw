package storage

import (
	"reflect"
	"strings"
	"testing"

	"github.com/antchfx/xmlquery"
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

func TestParseStorageLinkMacroWithUserResource(t *testing.T) {
	t.Parallel()

	input := `<p><ac:link><ri:user ri:userkey="8a5483908f97aa33018fadb34c9b0143"/></ac:link></p>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("unexpected blocks: %#v", doc.Blocks)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}
	if len(doc.Blocks[0].Inlines) != 1 || doc.Blocks[0].Inlines[0].Kind != model.InlineLink {
		t.Fatalf("expected user link inline, got %#v", doc.Blocks[0].Inlines)
	}

	link := doc.Blocks[0].Inlines[0]
	if link.URL != "user://8a5483908f97aa33018fadb34c9b0143" {
		t.Fatalf("unexpected user link target: %q", link.URL)
	}
	if len(link.Children) != 1 || link.Children[0].Kind != model.InlineText || link.Children[0].Text != "8a5483908f97aa33018fadb34c9b0143" {
		t.Fatalf("unexpected user link body: %#v", link.Children)
	}
}

func TestParseStorageInlineCommentMarkerUnwrap(t *testing.T) {
	t.Parallel()

	input := `<p>Hello <ac:inline-comment-marker ac:ref="r1"><strong>world</strong></ac:inline-comment-marker>!</p>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("unexpected blocks: %#v", doc.Blocks)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}

	inlines := doc.Blocks[0].Inlines
	if len(inlines) != 3 {
		t.Fatalf("unexpected inline count: got %d, want 3 (%#v)", len(inlines), inlines)
	}
	if inlines[0].Kind != model.InlineText || inlines[0].Text != "Hello " {
		t.Fatalf("unexpected first inline: %#v", inlines[0])
	}
	if inlines[1].Kind != model.InlineStrong || len(inlines[1].Children) != 1 || inlines[1].Children[0].Text != "world" {
		t.Fatalf("unexpected marker inline body: %#v", inlines[1])
	}
	if inlines[2].Kind != model.InlineText || inlines[2].Text != "!" {
		t.Fatalf("unexpected trailing inline: %#v", inlines[2])
	}
}

func TestParseStorageNestedACWrappersAreUnwrapped(t *testing.T) {
	t.Parallel()

	input := `<ac:rich-text-body><p>Rich body text</p></ac:rich-text-body><ac:plain-text-body>plain body text</ac:plain-text-body><ac:parameter ac:name="title">Title value</ac:parameter>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 3 {
		t.Fatalf("unexpected block count: got %d, want 3 (%#v)", len(doc.Blocks), doc.Blocks)
	}
	for _, block := range doc.Blocks {
		if block.Kind == model.BlockRawHTML {
			t.Fatalf("unexpected raw fallback block: %#v", block)
		}
	}
	if doc.Blocks[0].Kind != model.BlockParagraph || doc.Blocks[0].Inlines[0].Text != "Rich body text" {
		t.Fatalf("unexpected rich body block: %#v", doc.Blocks[0])
	}
	if doc.Blocks[1].Kind != model.BlockParagraph || doc.Blocks[1].Inlines[0].Text != "plain body text" {
		t.Fatalf("unexpected plain body block: %#v", doc.Blocks[1])
	}
	if doc.Blocks[2].Kind != model.BlockParagraph || doc.Blocks[2].Inlines[0].Text != "Title value" {
		t.Fatalf("unexpected parameter block: %#v", doc.Blocks[2])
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

func TestParseStorageInlineStructuredMacroFallback(t *testing.T) {
	t.Parallel()

	input := `<p>before <ac:structured-macro ac:name="jira"><ac:parameter ac:name="jqlQuery">project = ABC</ac:parameter></ac:structured-macro> after</p>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}

	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("expected one paragraph block, got %#v", doc.Blocks)
	}

	foundRaw := false
	for _, inl := range doc.Blocks[0].Inlines {
		if inl.Kind == model.InlineRaw {
			foundRaw = true
			break
		}
	}
	if !foundRaw {
		t.Fatalf("expected inline raw fallback for unsupported macro, got %#v", doc.Blocks[0].Inlines)
	}

	if len(doc.Warnings) != 1 {
		t.Fatalf("expected one warning, got %#v", doc.Warnings)
	}
	if doc.Warnings[0].Code != "unsupported_storage_macro" {
		t.Fatalf("unexpected warning code: %q", doc.Warnings[0].Code)
	}
}

func TestExtractMacroPayloadOrderIndependence(t *testing.T) {
	t.Parallel()

	xmlA := `<ac:structured-macro ac:name="code">
		<ac:parameter ac:name="language">go</ac:parameter>
		<ac:parameter ac:name="title">Example</ac:parameter>
		<ac:rich-text-body><p>Hello <strong>world</strong></p></ac:rich-text-body>
		<ac:plain-text-body><![CDATA[line1
line2]]></ac:plain-text-body>
	</ac:structured-macro>`
	xmlB := `<ac:structured-macro ac:name="code">
		<ac:plain-text-body><![CDATA[line1
line2]]></ac:plain-text-body>
		<ac:rich-text-body><p>Hello <strong>world</strong></p></ac:rich-text-body>
		<ac:parameter ac:name="title">Example</ac:parameter>
		<ac:parameter ac:name="language">go</ac:parameter>
	</ac:structured-macro>`

	payloadA := extractMacroPayload(mustMacroNode(t, xmlA))
	payloadB := extractMacroPayload(mustMacroNode(t, xmlB))

	if payloadA.Name != "code" || payloadB.Name != "code" {
		t.Fatalf("unexpected payload name: A=%q B=%q", payloadA.Name, payloadB.Name)
	}
	if !reflect.DeepEqual(payloadA.Params, payloadB.Params) {
		t.Fatalf("expected params to match, got A=%#v B=%#v", payloadA.Params, payloadB.Params)
	}
	if payloadA.PlainBody != payloadB.PlainBody {
		t.Fatalf("expected plain body to match, got A=%q B=%q", payloadA.PlainBody, payloadB.PlainBody)
	}
	if payloadA.RichBody == nil || payloadB.RichBody == nil {
		t.Fatalf("expected rich body in both payloads")
	}
	if strings.TrimSpace(payloadA.RichBody.InnerText()) != strings.TrimSpace(payloadB.RichBody.InnerText()) {
		t.Fatalf("expected rich body text to match, got A=%q B=%q", payloadA.RichBody.InnerText(), payloadB.RichBody.InnerText())
	}
}

func TestExtractMacroPayloadParamLastWins(t *testing.T) {
	t.Parallel()

	xml := `<ac:structured-macro ac:name="expand">
		<ac:parameter ac:name="title">old</ac:parameter>
		<ac:parameter ac:name="title">new</ac:parameter>
	</ac:structured-macro>`
	payload := extractMacroPayload(mustMacroNode(t, xml))
	if payload.Params["title"] != "new" {
		t.Fatalf("expected last value to win, got %q", payload.Params["title"])
	}
}

func mustMacroNode(t *testing.T, macroXML string) *xmlquery.Node {
	t.Helper()

	wrapped := wrapStorageXML(macroXML)
	doc, err := xmlquery.Parse(strings.NewReader(wrapped))
	if err != nil {
		t.Fatalf("xml parse error: %v", err)
	}

	root := xmlquery.FindOne(doc, "/"+wrapperTag)
	if root == nil {
		t.Fatalf("missing wrapper root")
	}

	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode {
			continue
		}
		name := qualifiedName(child)
		if name == "ac:structured-macro" || name == "ac:macro" {
			return child
		}
	}
	t.Fatalf("macro node not found")
	return nil
}
