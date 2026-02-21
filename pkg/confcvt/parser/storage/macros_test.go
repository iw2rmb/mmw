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

func TestParseStorageMacroCode(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="code"><ac:parameter ac:name="language">json</ac:parameter><ac:parameter ac:name="title">Request</ac:parameter><ac:plain-text-body><![CDATA[{"a":1}]]></ac:plain-text-body></ac:structured-macro>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("unexpected block count: %#v", doc.Blocks)
	}
	if doc.Blocks[0].Kind != model.BlockParagraph || inlineText(doc.Blocks[0].Inlines) != "Code: Request" {
		t.Fatalf("unexpected title block: %#v", doc.Blocks[0])
	}
	if doc.Blocks[1].Kind != model.BlockCode {
		t.Fatalf("expected code block: %#v", doc.Blocks[1])
	}
	if doc.Blocks[1].Language != "json" || strings.TrimSpace(doc.Blocks[1].Text) != `{"a":1}` {
		t.Fatalf("unexpected code block payload: %#v", doc.Blocks[1])
	}
}

func TestParseStorageMacroCallouts(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		macroName  string
		wantPrefix string
	}{
		{name: "info", macroName: "info", wantPrefix: "Info"},
		{name: "note", macroName: "note", wantPrefix: "Note"},
		{name: "warning", macroName: "warning", wantPrefix: "Warning"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			input := `<ac:structured-macro ac:name="` + tc.macroName + `"><ac:parameter ac:name="title">Heads up</ac:parameter><ac:rich-text-body><p>Body</p></ac:rich-text-body></ac:structured-macro>`
			doc, err := ParseStorage(input)
			if err != nil {
				t.Fatalf("ParseStorage error: %v", err)
			}
			if len(doc.Warnings) != 0 {
				t.Fatalf("unexpected warnings: %#v", doc.Warnings)
			}

			if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockQuote {
				t.Fatalf("expected quote block, got %#v", doc.Blocks)
			}
			quote := doc.Blocks[0]
			if len(quote.Children) != 2 {
				t.Fatalf("unexpected quote children: %#v", quote.Children)
			}
			if inlineText(quote.Children[0].Inlines) != tc.wantPrefix+": Heads up" {
				t.Fatalf("unexpected callout header: %#v", quote.Children[0])
			}
			if inlineText(quote.Children[1].Inlines) != "Body" {
				t.Fatalf("unexpected callout body: %#v", quote.Children[1])
			}
		})
	}
}

func TestParseStorageMacroStatusInline(t *testing.T) {
	t.Parallel()

	input := `<p>State: <ac:structured-macro ac:name="status"><ac:parameter ac:name="colour">Green</ac:parameter><ac:parameter ac:name="title">MAINTANCE</ac:parameter></ac:structured-macro></p>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}
	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("unexpected blocks: %#v", doc.Blocks)
	}

	found := false
	for _, inl := range doc.Blocks[0].Inlines {
		if inl.Kind == model.InlineCode && inl.Text == "status:MAINTANCE [Green]" {
			found = true
		}
	}
	if !found {
		t.Fatalf("status inline token not found: %#v", doc.Blocks[0].Inlines)
	}
}

func TestParseStorageMacroDisclosure(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="expand"><ac:parameter ac:name="title">More</ac:parameter><ac:rich-text-body><p>A</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="details"><ac:parameter ac:name="title">Spec</ac:parameter><ac:parameter ac:name="id">Service Common</ac:parameter><ac:rich-text-body><p>B</p></ac:rich-text-body></ac:structured-macro>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}

	if len(doc.Blocks) != 4 {
		t.Fatalf("unexpected block count: %#v", doc.Blocks)
	}
	if inlineText(doc.Blocks[0].Inlines) != "Expand: More" {
		t.Fatalf("unexpected expand title: %#v", doc.Blocks[0])
	}
	if inlineText(doc.Blocks[1].Inlines) != "A" {
		t.Fatalf("unexpected expand body: %#v", doc.Blocks[1])
	}
	if inlineText(doc.Blocks[2].Inlines) != "Details: Spec (id: service-common)" {
		t.Fatalf("unexpected details title: %#v", doc.Blocks[2])
	}
	if inlineText(doc.Blocks[3].Inlines) != "B" {
		t.Fatalf("unexpected details body: %#v", doc.Blocks[3])
	}
}

func TestParseStorageMacroAnchor(t *testing.T) {
	t.Parallel()

	t.Run("block", func(t *testing.T) {
		t.Parallel()

		input := `<ac:structured-macro ac:name="anchor"><ac:parameter ac:name="">АЗ</ac:parameter></ac:structured-macro>`
		doc, err := ParseStorage(input)
		if err != nil {
			t.Fatalf("ParseStorage error: %v", err)
		}
		if len(doc.Warnings) != 0 {
			t.Fatalf("unexpected warnings: %#v", doc.Warnings)
		}
		if len(doc.Blocks) != 1 || inlineText(doc.Blocks[0].Inlines) != "{#аз}" {
			t.Fatalf("unexpected anchor block: %#v", doc.Blocks)
		}
	})

	t.Run("inline", func(t *testing.T) {
		t.Parallel()

		input := `<h2><ac:structured-macro ac:name="anchor"><ac:parameter ac:name="">АЗ</ac:parameter></ac:structured-macro>Авторизованная зона</h2>`
		doc, err := ParseStorage(input)
		if err != nil {
			t.Fatalf("ParseStorage error: %v", err)
		}
		if len(doc.Warnings) != 0 {
			t.Fatalf("unexpected warnings: %#v", doc.Warnings)
		}
		if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockHeading {
			t.Fatalf("unexpected blocks: %#v", doc.Blocks)
		}
		if !strings.Contains(inlineText(doc.Blocks[0].Inlines), "{#аз}") {
			t.Fatalf("anchor marker missing in heading: %#v", doc.Blocks[0].Inlines)
		}
	})
}

func TestParseStorageMacroPhase4Containers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		macroName string
		bodyText  string
	}{
		{name: "section", macroName: "section", bodyText: "Section body"},
		{name: "column", macroName: "column", bodyText: "Column body"},
		{name: "multiexcerpt", macroName: "multiexcerpt", bodyText: "Excerpt body"},
		{name: "htmlcomment", macroName: "htmlcomment", bodyText: "Hidden body"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			input := `<ac:structured-macro ac:name="` + tc.macroName + `"><ac:rich-text-body><p>` + tc.bodyText + `</p></ac:rich-text-body></ac:structured-macro>`
			doc, err := ParseStorage(input)
			if err != nil {
				t.Fatalf("ParseStorage error: %v", err)
			}
			if len(doc.Warnings) != 0 {
				t.Fatalf("unexpected warnings: %#v", doc.Warnings)
			}
			if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
				t.Fatalf("unexpected blocks: %#v", doc.Blocks)
			}
			if inlineText(doc.Blocks[0].Inlines) != tc.bodyText {
				t.Fatalf("unexpected body text: %#v", doc.Blocks[0].Inlines)
			}
		})
	}
}

func TestParseStorageMacroLocalTab(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="localtab"><ac:parameter ac:name="title">Overview</ac:parameter><ac:rich-text-body><p>Body</p></ac:rich-text-body></ac:structured-macro>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}

	if len(doc.Blocks) != 2 {
		t.Fatalf("unexpected block count: %#v", doc.Blocks)
	}
	if inlineText(doc.Blocks[0].Inlines) != "Tab: Overview" {
		t.Fatalf("unexpected tab title: %#v", doc.Blocks[0])
	}
	if inlineText(doc.Blocks[1].Inlines) != "Body" {
		t.Fatalf("unexpected tab body: %#v", doc.Blocks[1])
	}
}

func TestParseStorageMacroLocalTabGroup(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="localtabgroup"><ac:rich-text-body><ac:structured-macro ac:name="localtab"><ac:parameter ac:name="title">Overview</ac:parameter><ac:rich-text-body><p>Body</p></ac:rich-text-body></ac:structured-macro></ac:rich-text-body></ac:structured-macro>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}
	if len(doc.Blocks) != 2 {
		t.Fatalf("unexpected block count: %#v", doc.Blocks)
	}
	if inlineText(doc.Blocks[0].Inlines) != "Tab: Overview" {
		t.Fatalf("unexpected tab title block: %#v", doc.Blocks[0])
	}
	if inlineText(doc.Blocks[1].Inlines) != "Body" {
		t.Fatalf("unexpected tab body block: %#v", doc.Blocks[1])
	}
}

func TestParseStorageSupportedPhase4MacrosNoFallbackWarning(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="section"><ac:rich-text-body><p>s</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="column"><ac:rich-text-body><p>c</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="localtabgroup"><ac:rich-text-body><ac:structured-macro ac:name="localtab"><ac:parameter ac:name="title">t</ac:parameter><ac:rich-text-body><p>lt</p></ac:rich-text-body></ac:structured-macro></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="multiexcerpt"><ac:parameter ac:name="MultiExcerptName">m</ac:parameter><ac:rich-text-body><p>mx</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="htmlcomment"><ac:rich-text-body><p>hc</p></ac:rich-text-body></ac:structured-macro>`
	docA, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	docB, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage second run error: %v", err)
	}

	for _, warning := range docA.Warnings {
		if warning.Code == warningUnsupportedStorageMacro {
			t.Fatalf("unexpected unsupported warning: %#v", docA.Warnings)
		}
	}
	if hasRawFallback(docA.Blocks) {
		t.Fatalf("unexpected raw fallback in supported phase 4 macros: %#v", docA.Blocks)
	}
	if !reflect.DeepEqual(docA.Blocks, docB.Blocks) {
		t.Fatalf("non-deterministic blocks across reruns: A=%#v B=%#v", docA.Blocks, docB.Blocks)
	}
	if !reflect.DeepEqual(docA.Warnings, docB.Warnings) {
		t.Fatalf("non-deterministic warnings across reruns: A=%#v B=%#v", docA.Warnings, docB.Warnings)
	}
}

func TestParseStorageSupportedPhase3MacrosNoFallbackWarning(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="code"><ac:parameter ac:name="language">json</ac:parameter><ac:plain-text-body>{"a":1}</ac:plain-text-body></ac:structured-macro><ac:structured-macro ac:name="info"><ac:rich-text-body><p>i</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="note"><ac:rich-text-body><p>n</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="warning"><ac:rich-text-body><p>w</p></ac:rich-text-body></ac:structured-macro><p><ac:structured-macro ac:name="status"><ac:parameter ac:name="title">OK</ac:parameter></ac:structured-macro></p><ac:structured-macro ac:name="expand"><ac:rich-text-body><p>e</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="details"><ac:parameter ac:name="id">id 1</ac:parameter><ac:rich-text-body><p>d</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="anchor"><ac:parameter ac:name="">a1</ac:parameter></ac:structured-macro>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	for _, warning := range doc.Warnings {
		if warning.Code == warningUnsupportedStorageMacro {
			t.Fatalf("unexpected unsupported warning: %#v", doc.Warnings)
		}
	}
	if hasRawFallback(doc.Blocks) {
		t.Fatalf("unexpected raw fallback in supported phase 3 macros: %#v", doc.Blocks)
	}
}

func TestParseStorageMacroPhase5Markers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		input  string
		expect string
	}{
		{
			name:   "toc",
			input:  `<ac:structured-macro ac:name="toc"><ac:parameter ac:name="MinLevel">2</ac:parameter><ac:parameter ac:name="exclude">Main</ac:parameter></ac:structured-macro>`,
			expect: "TOC (exclude=Main, minlevel=2)",
		},
		{
			name:   "children",
			input:  `<ac:structured-macro ac:name="children" />`,
			expect: "Children",
		},
		{
			name:   "gliffy",
			input:  `<ac:structured-macro ac:name="gliffy"><ac:parameter ac:name="name">System</ac:parameter></ac:structured-macro>`,
			expect: "Gliffy diagram (name=System)",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			doc, err := ParseStorage(tc.input)
			if err != nil {
				t.Fatalf("ParseStorage error: %v", err)
			}
			if len(doc.Warnings) != 0 {
				t.Fatalf("unexpected warnings: %#v", doc.Warnings)
			}
			if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
				t.Fatalf("unexpected blocks: %#v", doc.Blocks)
			}
			if got := inlineText(doc.Blocks[0].Inlines); got != tc.expect {
				t.Fatalf("unexpected marker text: got %q, want %q", got, tc.expect)
			}
		})
	}
}

func TestParseStorageMacroJira(t *testing.T) {
	t.Parallel()

	t.Run("key", func(t *testing.T) {
		t.Parallel()

		input := `<ac:structured-macro ac:name="jira"><ac:parameter ac:name="server">JIRA | TCS Bank</ac:parameter><ac:parameter ac:name="key">API-22152</ac:parameter></ac:structured-macro>`
		doc, err := ParseStorage(input)
		if err != nil {
			t.Fatalf("ParseStorage error: %v", err)
		}
		if len(doc.Warnings) != 0 {
			t.Fatalf("unexpected warnings: %#v", doc.Warnings)
		}
		if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
			t.Fatalf("unexpected blocks: %#v", doc.Blocks)
		}
		if len(doc.Blocks[0].Inlines) != 1 || doc.Blocks[0].Inlines[0].Kind != model.InlineLink {
			t.Fatalf("expected jira link inline, got %#v", doc.Blocks[0].Inlines)
		}

		link := doc.Blocks[0].Inlines[0]
		if link.URL != "jira://API-22152" {
			t.Fatalf("unexpected jira key URL: %q", link.URL)
		}
		if got := inlineText(link.Children); got != "Jira: API-22152 (server: JIRA | TCS Bank)" {
			t.Fatalf("unexpected jira key label: %q", got)
		}
	})

	t.Run("jql", func(t *testing.T) {
		t.Parallel()

		input := `<ac:structured-macro ac:name="jira"><ac:parameter ac:name="jqlQuery">project = ABC and status = Open</ac:parameter></ac:structured-macro>`
		doc, err := ParseStorage(input)
		if err != nil {
			t.Fatalf("ParseStorage error: %v", err)
		}
		if len(doc.Warnings) != 0 {
			t.Fatalf("unexpected warnings: %#v", doc.Warnings)
		}
		if len(doc.Blocks) != 1 || len(doc.Blocks[0].Inlines) != 1 || doc.Blocks[0].Inlines[0].Kind != model.InlineLink {
			t.Fatalf("expected jira query link inline, got %#v", doc.Blocks)
		}

		link := doc.Blocks[0].Inlines[0]
		if link.URL != "jira://jql?query=project+%3D+ABC+and+status+%3D+Open" {
			t.Fatalf("unexpected jira jql URL: %q", link.URL)
		}
		if got := inlineText(link.Children); got != "Jira query" {
			t.Fatalf("unexpected jira jql label: %q", got)
		}
	})
}

func TestParseStorageMacroPlantUML(t *testing.T) {
	t.Parallel()

	t.Run("rich_body", func(t *testing.T) {
		t.Parallel()

		input := `<ac:structured-macro ac:name="plantumlrender"><ac:parameter ac:name="title">Flow</ac:parameter><ac:rich-text-body><p>@startuml</p><p>A -&gt; B</p><p>@enduml</p></ac:rich-text-body></ac:structured-macro>`
		doc, err := ParseStorage(input)
		if err != nil {
			t.Fatalf("ParseStorage error: %v", err)
		}
		if len(doc.Warnings) != 0 {
			t.Fatalf("unexpected warnings: %#v", doc.Warnings)
		}
		if len(doc.Blocks) != 2 {
			t.Fatalf("unexpected block count: %#v", doc.Blocks)
		}
		if inlineText(doc.Blocks[0].Inlines) != "PlantUML: Flow" {
			t.Fatalf("unexpected PlantUML title block: %#v", doc.Blocks[0])
		}
		if doc.Blocks[1].Kind != model.BlockCode || doc.Blocks[1].Language != "plantuml" {
			t.Fatalf("expected PlantUML code block, got %#v", doc.Blocks[1])
		}
		if !strings.Contains(doc.Blocks[1].Text, "@startuml") || !strings.Contains(doc.Blocks[1].Text, "@enduml") {
			t.Fatalf("expected PlantUML source markers, got %q", doc.Blocks[1].Text)
		}
	})

	t.Run("plain_body_precedence", func(t *testing.T) {
		t.Parallel()

		input := `<ac:structured-macro ac:name="plantumlrender"><ac:plain-text-body>@startuml
A -&gt; B
@enduml</ac:plain-text-body><ac:rich-text-body><p>ignored</p></ac:rich-text-body></ac:structured-macro>`
		doc, err := ParseStorage(input)
		if err != nil {
			t.Fatalf("ParseStorage error: %v", err)
		}
		if len(doc.Warnings) != 0 {
			t.Fatalf("unexpected warnings: %#v", doc.Warnings)
		}
		if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockCode {
			t.Fatalf("expected only PlantUML code block, got %#v", doc.Blocks)
		}
		if !strings.Contains(doc.Blocks[0].Text, "@startuml") || strings.Contains(doc.Blocks[0].Text, "ignored") {
			t.Fatalf("unexpected PlantUML source: %q", doc.Blocks[0].Text)
		}
	})
}

func TestParseStorageMacroPhase5InlineRepresentations(t *testing.T) {
	t.Parallel()

	input := `<p>A <ac:structured-macro ac:name="toc" /> B <ac:structured-macro ac:name="jira"><ac:parameter ac:name="key">API-1</ac:parameter></ac:structured-macro> C <ac:structured-macro ac:name="gliffy"><ac:parameter ac:name="name">Diag</ac:parameter></ac:structured-macro> D <ac:structured-macro ac:name="plantumlrender"><ac:parameter ac:name="title">Flow</ac:parameter></ac:structured-macro></p>`
	doc, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	if len(doc.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", doc.Warnings)
	}
	if len(doc.Blocks) != 1 || doc.Blocks[0].Kind != model.BlockParagraph {
		t.Fatalf("unexpected blocks: %#v", doc.Blocks)
	}

	inlines := doc.Blocks[0].Inlines
	foundTOC := false
	foundJira := false
	foundGliffy := false
	foundPlantUML := false
	for _, inline := range inlines {
		switch {
		case inline.Kind == model.InlineCode && inline.Text == "TOC":
			foundTOC = true
		case inline.Kind == model.InlineLink && inline.URL == "jira://API-1":
			foundJira = true
		case inline.Kind == model.InlineCode && inline.Text == "Gliffy diagram (name=Diag)":
			foundGliffy = true
		case inline.Kind == model.InlineCode && inline.Text == "plantuml:Flow":
			foundPlantUML = true
		}
	}
	if !foundTOC || !foundJira || !foundGliffy || !foundPlantUML {
		t.Fatalf("missing expected inline phase 5 markers: %#v", inlines)
	}
}

func TestParseStorageSupportedPhase5MacrosNoFallbackWarning(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="toc"><ac:parameter ac:name="style">none</ac:parameter></ac:structured-macro><ac:structured-macro ac:name="children" /><ac:structured-macro ac:name="jira"><ac:parameter ac:name="key">API-1</ac:parameter></ac:structured-macro><ac:structured-macro ac:name="plantumlrender"><ac:parameter ac:name="title">Flow</ac:parameter><ac:rich-text-body><p>@startuml</p><p>@enduml</p></ac:rich-text-body></ac:structured-macro><ac:structured-macro ac:name="gliffy"><ac:parameter ac:name="name">Diag</ac:parameter></ac:structured-macro>`
	docA, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage error: %v", err)
	}
	docB, err := ParseStorage(input)
	if err != nil {
		t.Fatalf("ParseStorage second run error: %v", err)
	}
	for _, warning := range docA.Warnings {
		if warning.Code == warningUnsupportedStorageMacro {
			t.Fatalf("unexpected unsupported warning: %#v", docA.Warnings)
		}
	}
	if hasRawFallback(docA.Blocks) {
		t.Fatalf("unexpected raw fallback in supported phase 5 macros: %#v", docA.Blocks)
	}
	if !reflect.DeepEqual(docA.Blocks, docB.Blocks) {
		t.Fatalf("non-deterministic blocks across reruns: A=%#v B=%#v", docA.Blocks, docB.Blocks)
	}
	if !reflect.DeepEqual(docA.Warnings, docB.Warnings) {
		t.Fatalf("non-deterministic warnings across reruns: A=%#v B=%#v", docA.Warnings, docB.Warnings)
	}
}

func TestParseStorageUnknownMacroFallback(t *testing.T) {
	t.Parallel()

	input := `<ac:structured-macro ac:name="mystery-widget"><ac:parameter ac:name="id">1</ac:parameter></ac:structured-macro>`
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

	input := `<p>before <ac:structured-macro ac:name="mystery-widget"><ac:parameter ac:name="id">1</ac:parameter></ac:structured-macro> after</p>`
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

func inlineText(inlines []model.IRInline) string {
	var b strings.Builder
	for _, inl := range inlines {
		if inl.Text != "" {
			b.WriteString(inl.Text)
		}
		if len(inl.Children) > 0 {
			b.WriteString(inlineText(inl.Children))
		}
	}
	return b.String()
}

func hasRawFallback(blocks []model.IRBlock) bool {
	for _, block := range blocks {
		if block.Kind == model.BlockRawHTML {
			return true
		}
		for _, inl := range block.Inlines {
			if hasRawInline(inl) {
				return true
			}
		}
		if hasRawFallback(block.Children) {
			return true
		}
	}
	return false
}

func hasRawInline(inline model.IRInline) bool {
	if inline.Kind == model.InlineRaw {
		return true
	}
	for _, child := range inline.Children {
		if hasRawInline(child) {
			return true
		}
	}
	return false
}
