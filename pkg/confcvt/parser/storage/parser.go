package storage

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/antchfx/xmlquery"
	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

var (
	namedEntityPattern = regexp.MustCompile(`&([A-Za-z][A-Za-z0-9]+);`)
	xmlNamedEntities   = map[string]struct{}{
		"amp":  {},
		"lt":   {},
		"gt":   {},
		"quot": {},
		"apos": {},
	}
)

const (
	wrapperTag  = "mmw-root"
	acNamespace = "http://atlassian.com/content"
	riNamespace = "http://atlassian.com/resource/identifier"
	atNamespace = "http://atlassian.com/template"
)

type parser struct {
	warnings []model.Warning
}

type parseFragment struct {
	blocks  []model.IRBlock
	inlines []model.IRInline
}

// ParseStorage parses Confluence storage XML/XHTML into the shared IR.
func ParseStorage(input string) (model.IRDocument, error) {
	wrapped := wrapStorageXML(input)
	doc, err := xmlquery.Parse(strings.NewReader(wrapped))
	if err != nil {
		return model.IRDocument{}, fmt.Errorf("parse storage XML: %w", err)
	}

	root := xmlquery.FindOne(doc, "/"+wrapperTag)
	if root == nil {
		return model.IRDocument{}, fmt.Errorf("parse storage XML: wrapper root not found")
	}

	p := &parser{}
	blocks := p.parseBlockChildren(root)
	return model.IRDocument{Blocks: blocks, Warnings: p.warnings}, nil
}

func wrapStorageXML(input string) string {
	normalized := strings.TrimSpace(stripXMLDeclaration(input))
	normalized = normalizeNamedEntities(normalized)
	return "<" + wrapperTag +
		" xmlns:ac=\"" + acNamespace + "\"" +
		" xmlns:ri=\"" + riNamespace + "\"" +
		" xmlns:at=\"" + atNamespace + "\"" +
		">" + normalized + "</" + wrapperTag + ">"
}

func stripXMLDeclaration(input string) string {
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "<?xml") {
		return input
	}

	idx := strings.Index(trimmed, "?>")
	if idx == -1 {
		return input
	}
	return strings.TrimSpace(trimmed[idx+2:])
}

func normalizeNamedEntities(input string) string {
	if input == "" {
		return ""
	}

	return namedEntityPattern.ReplaceAllStringFunc(input, func(entity string) string {
		name := strings.ToLower(entity[1 : len(entity)-1])
		if _, ok := xmlNamedEntities[name]; ok {
			return entity
		}

		decoded := html.UnescapeString(entity)
		if decoded == "" || decoded == entity {
			return entity
		}

		return decoded
	})
}

func (p *parser) parseBlockChildren(parent *xmlquery.Node) []model.IRBlock {
	if parent == nil {
		return nil
	}

	var blocks []model.IRBlock
	var inlineBuffer []model.IRInline

	flushInlineBuffer := func() {
		inlines := cleanupInlines(inlineBuffer)
		if len(inlines) > 0 {
			blocks = append(blocks, model.IRBlock{Kind: model.BlockParagraph, Inlines: inlines})
		}
		inlineBuffer = nil
	}

	for child := parent.FirstChild; child != nil; child = child.NextSibling {
		frag := p.parseNodeInBlockContext(child)
		if len(frag.blocks) > 0 {
			flushInlineBuffer()
			blocks = append(blocks, frag.blocks...)
		}
		if len(frag.inlines) > 0 {
			inlineBuffer = append(inlineBuffer, frag.inlines...)
		}
	}

	flushInlineBuffer()
	return blocks
}

func (p *parser) parseNodeInBlockContext(node *xmlquery.Node) parseFragment {
	if node == nil {
		return parseFragment{}
	}

	switch node.Type {
	case xmlquery.TextNode:
		text := normalizeTextNodeValue(node.Data)
		if text == "" {
			return parseFragment{}
		}
		return parseFragment{inlines: []model.IRInline{{Kind: model.InlineText, Text: text}}}
	case xmlquery.ElementNode:
	default:
		return parseFragment{}
	}

	switch qualifiedName(node) {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return parseFragment{blocks: []model.IRBlock{p.parseHeadingBlock(node)}}
	case "p":
		return parseFragment{blocks: []model.IRBlock{p.parseParagraphBlock(node)}}
	case "ul", "ol":
		return parseFragment{blocks: []model.IRBlock{p.parseListBlock(node)}}
	case "blockquote":
		return parseFragment{blocks: []model.IRBlock{p.parseBlockQuote(node)}}
	case "pre":
		return parseFragment{blocks: []model.IRBlock{p.parseCodeBlock(node)}}
	case "table":
		return parseFragment{blocks: []model.IRBlock{p.parseTableBlock(node)}}
	case "hr":
		return parseFragment{blocks: []model.IRBlock{{Kind: model.BlockHorizontal}}}
	case "ac:task-list":
		return parseFragment{blocks: []model.IRBlock{p.parseACTaskList(node)}}
	case "ac:layout":
		return parseFragment{blocks: p.parseACLayout(node)}
	case "ac:rich-text-body", "ac:plain-text-body", "ac:parameter":
		return parseFragment{blocks: p.parseBlockChildren(node)}
	case "ac:placeholder":
		inlines := p.parseInlineChildren(node)
		if len(inlines) == 0 {
			return parseFragment{}
		}
		return parseFragment{blocks: []model.IRBlock{{Kind: model.BlockParagraph, Inlines: inlines}}}
	case "ac:inline-comment-marker":
		return parseFragment{inlines: p.parseInlineChildren(node)}
	case "ac:image":
		return parseFragment{blocks: []model.IRBlock{p.parseACImageBlock(node)}}
	case "ac:link":
		link, err := p.parseACLink(node)
		if err != nil {
			return parseFragment{blocks: []model.IRBlock{p.newRawHTMLFallback(node)}}
		}
		return parseFragment{inlines: []model.IRInline{link}}
	case "ac:structured-macro", "ac:macro":
		return p.parseStructuredMacro(node)
	}

	if node.Prefix == "ac" {
		return parseFragment{blocks: []model.IRBlock{p.newRawHTMLFallback(node)}}
	}

	if isInlineTag(node) {
		return parseFragment{inlines: p.parseInlineNode(node)}
	}

	if isContainerTag(node) {
		return parseFragment{blocks: p.parseBlockChildren(node)}
	}

	inlines := p.parseInlineChildren(node)
	if len(inlines) > 0 {
		return parseFragment{inlines: inlines}
	}

	if text := normalizeTextNodeValue(node.InnerText()); text != "" {
		return parseFragment{inlines: []model.IRInline{{Kind: model.InlineText, Text: text}}}
	}

	return parseFragment{}
}

func (p *parser) parseHeadingBlock(node *xmlquery.Node) model.IRBlock {
	level := 1
	if len(node.Data) > 1 {
		if parsed, err := strconv.Atoi(node.Data[1:]); err == nil && parsed >= 1 && parsed <= 6 {
			level = parsed
		}
	}
	return model.IRBlock{
		Kind:    model.BlockHeading,
		Level:   level,
		Inlines: p.parseInlineChildren(node),
	}
}

func (p *parser) parseParagraphBlock(node *xmlquery.Node) model.IRBlock {
	inlines := p.parseInlineChildren(node)
	if len(inlines) == 0 {
		text := strings.TrimSpace(node.InnerText())
		if text != "" {
			inlines = []model.IRInline{{Kind: model.InlineText, Text: text}}
		}
	}
	return model.IRBlock{Kind: model.BlockParagraph, Inlines: inlines}
}

func (p *parser) parseListBlock(node *xmlquery.Node) model.IRBlock {
	list := model.IRBlock{
		Kind:    model.BlockList,
		Ordered: node.Data == "ol",
	}

	if list.Ordered {
		if raw := node.SelectAttr("start"); raw != "" {
			if start, err := strconv.Atoi(raw); err == nil && start > 0 {
				list.Start = start
			}
		}
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode || child.Data != "li" {
			continue
		}
		list.Children = append(list.Children, p.parseListItem(child))
	}

	return list
}

func (p *parser) parseListItem(node *xmlquery.Node) model.IRBlock {
	item := model.IRBlock{Kind: model.BlockListItem}
	inlines, children := p.parseListItemContent(node)
	item.Inlines = inlines
	item.Children = children
	return item
}

func (p *parser) parseListItemContent(node *xmlquery.Node) ([]model.IRInline, []model.IRBlock) {
	var inlines []model.IRInline
	var children []model.IRBlock
	var inlineBuffer []model.IRInline

	flushInlineBuffer := func() {
		cleaned := cleanupInlines(inlineBuffer)
		if len(cleaned) == 0 {
			inlineBuffer = nil
			return
		}

		if len(inlines) == 0 {
			inlines = append(inlines, cleaned...)
		} else {
			children = append(children, model.IRBlock{Kind: model.BlockParagraph, Inlines: cleaned})
		}

		inlineBuffer = nil
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		frag := p.parseNodeInBlockContext(child)
		if len(frag.blocks) > 0 {
			flushInlineBuffer()
			children = append(children, frag.blocks...)
		}
		if len(frag.inlines) > 0 {
			inlineBuffer = append(inlineBuffer, frag.inlines...)
		}
	}

	flushInlineBuffer()
	return inlines, children
}

func (p *parser) parseBlockQuote(node *xmlquery.Node) model.IRBlock {
	children := p.parseBlockChildren(node)
	if len(children) == 0 {
		return model.IRBlock{
			Kind:    model.BlockQuote,
			Inlines: p.parseInlineChildren(node),
		}
	}
	return model.IRBlock{Kind: model.BlockQuote, Children: children}
}

func (p *parser) parseCodeBlock(node *xmlquery.Node) model.IRBlock {
	language := extractCodeLanguage(node)
	text := node.InnerText()
	if code := firstElementChild(node, "", "code"); code != nil {
		text = code.InnerText()
		if language == "" {
			language = extractCodeLanguage(code)
		}
	}

	return model.IRBlock{
		Kind:     model.BlockCode,
		Language: language,
		Text:     text,
	}
}

func extractCodeLanguage(node *xmlquery.Node) string {
	for _, key := range []string{"data-language", "language", "class"} {
		if raw := strings.TrimSpace(node.SelectAttr(key)); raw != "" {
			if key == "class" {
				if idx := strings.Index(raw, "language-"); idx != -1 {
					candidate := raw[idx+len("language-"):]
					if cut := strings.IndexFunc(candidate, unicode.IsSpace); cut >= 0 {
						candidate = candidate[:cut]
					}
					return strings.TrimSpace(candidate)
				}
			}
			return raw
		}
	}
	return ""
}

func (p *parser) parseTableBlock(node *xmlquery.Node) model.IRBlock {
	table := model.IRBlock{Kind: model.BlockTable}
	for _, rowNode := range findTableRowNodes(node) {
		row := model.IRTableRow{}
		for cell := rowNode.FirstChild; cell != nil; cell = cell.NextSibling {
			if cell.Type != xmlquery.ElementNode || (cell.Data != "td" && cell.Data != "th") {
				continue
			}
			if cell.Data == "th" {
				row.Header = true
			}

			tableCell := model.IRTableCell{Inlines: p.parseTableCellInlines(cell)}
			if tableCell.ColSpan = parsePositiveInt(cell.SelectAttr("colspan")); tableCell.ColSpan == 0 {
				tableCell.ColSpan = 1
			}
			if tableCell.RowSpan = parsePositiveInt(cell.SelectAttr("rowspan")); tableCell.RowSpan == 0 {
				tableCell.RowSpan = 1
			}
			row.Cells = append(row.Cells, tableCell)
		}
		if len(row.Cells) > 0 {
			table.Rows = append(table.Rows, row)
		}
	}
	return table
}

func findTableRowNodes(table *xmlquery.Node) []*xmlquery.Node {
	var rows []*xmlquery.Node
	for child := table.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode {
			continue
		}
		switch child.Data {
		case "tr":
			rows = append(rows, child)
		case "tbody", "thead", "tfoot":
			for tr := child.FirstChild; tr != nil; tr = tr.NextSibling {
				if tr.Type == xmlquery.ElementNode && tr.Data == "tr" {
					rows = append(rows, tr)
				}
			}
		}
	}
	return rows
}

func (p *parser) parseTableCellInlines(cell *xmlquery.Node) []model.IRInline {
	blocks := p.parseBlockChildren(cell)
	if len(blocks) == 0 {
		return nil
	}

	inlines := make([]model.IRInline, 0, len(blocks))
	for idx, block := range blocks {
		if idx > 0 {
			inlines = append(inlines, model.IRInline{Kind: model.InlineText, Text: "\n"})
		}
		inlines = append(inlines, p.blockToTableCellInlines(block)...)
	}

	return cleanupInlines(inlines)
}

func (p *parser) blockToTableCellInlines(block model.IRBlock) []model.IRInline {
	var inlines []model.IRInline

	switch block.Kind {
	case model.BlockParagraph, model.BlockHeading, model.BlockListItem, model.BlockTaskItem:
		inlines = append(inlines, cloneInlines(block.Inlines)...)
	case model.BlockCode:
		inlines = append(inlines, model.IRInline{Kind: model.InlineCode, Text: block.Text})
	case model.BlockImage:
		inlines = append(inlines, model.IRInline{Kind: model.InlineImage, Text: block.Text, URL: block.URL, Attrs: block.Attrs})
	case model.BlockRawHTML:
		inlines = append(inlines, model.IRInline{Kind: model.InlineRaw, Text: block.Text})
	default:
		if block.Text != "" {
			inlines = append(inlines, model.IRInline{Kind: model.InlineText, Text: block.Text})
		}
	}

	for _, child := range block.Children {
		childInlines := p.blockToTableCellInlines(child)
		if len(childInlines) == 0 {
			continue
		}
		if len(inlines) > 0 {
			inlines = append(inlines, model.IRInline{Kind: model.InlineText, Text: "\n"})
		}
		inlines = append(inlines, childInlines...)
	}

	return inlines
}

func parsePositiveInt(raw string) int {
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0
	}
	return value
}

func (p *parser) parseInlineChildren(node *xmlquery.Node) []model.IRInline {
	if node == nil {
		return nil
	}

	var inlines []model.IRInline
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		inlines = append(inlines, p.parseInlineNode(child)...)
	}
	return cleanupInlines(inlines)
}

func (p *parser) parseInlineNode(node *xmlquery.Node) []model.IRInline {
	if node == nil {
		return nil
	}

	switch node.Type {
	case xmlquery.TextNode:
		text := normalizeTextNodeValue(node.Data)
		if text == "" {
			return nil
		}
		return []model.IRInline{{Kind: model.InlineText, Text: text}}
	case xmlquery.ElementNode:
	default:
		return nil
	}

	switch qualifiedName(node) {
	case "strong", "b":
		return []model.IRInline{{Kind: model.InlineStrong, Children: p.parseInlineChildren(node)}}
	case "em", "i":
		return []model.IRInline{{Kind: model.InlineEm, Children: p.parseInlineChildren(node)}}
	case "code", "tt":
		children := p.parseInlineChildren(node)
		inline := model.IRInline{Kind: model.InlineCode, Children: children}
		if len(children) == 0 {
			inline.Text = strings.TrimSpace(node.InnerText())
		}
		return []model.IRInline{inline}
	case "a":
		link := model.IRInline{Kind: model.InlineLink, URL: strings.TrimSpace(node.SelectAttr("href")), Children: p.parseInlineChildren(node)}
		if len(link.Children) == 0 {
			link.Text = strings.TrimSpace(node.InnerText())
		}
		return []model.IRInline{link}
	case "img":
		image := model.IRInline{Kind: model.InlineImage, URL: strings.TrimSpace(node.SelectAttr("src")), Text: strings.TrimSpace(node.SelectAttr("alt"))}
		if image.Text == "" {
			image.Text = strings.TrimSpace(node.SelectAttr("title"))
		}
		return []model.IRInline{image}
	case "br":
		return []model.IRInline{{Kind: model.InlineText, Text: "\n"}}
	case "ac:link":
		link, err := p.parseACLink(node)
		if err != nil {
			return []model.IRInline{{Kind: model.InlineRaw, Text: node.OutputXML(true)}}
		}
		return []model.IRInline{link}
	case "ac:image":
		return []model.IRInline{p.parseACImageInline(node)}
	case "ac:emoticon":
		name := strings.TrimSpace(selectAttrBySpace(node, "ac", "name"))
		if name == "" {
			name = "emoticon"
		}
		return []model.IRInline{{Kind: model.InlineText, Text: ":" + name + ":"}}
	case "ac:placeholder":
		return p.parseInlineChildren(node)
	case "ac:inline-comment-marker", "ac:rich-text-body", "ac:plain-text-body", "ac:parameter":
		return p.parseInlineChildren(node)
	case "ac:structured-macro", "ac:macro":
		return p.parseInlineStructuredMacro(node)
	}

	if node.Prefix == "ac" {
		return []model.IRInline{{Kind: model.InlineRaw, Text: node.OutputXML(true)}}
	}

	children := p.parseInlineChildren(node)
	if len(children) > 0 {
		return children
	}

	if text := normalizeTextNodeValue(node.InnerText()); text != "" {
		return []model.IRInline{{Kind: model.InlineText, Text: text}}
	}

	return nil
}

func qualifiedName(node *xmlquery.Node) string {
	if node == nil {
		return ""
	}
	if node.Prefix == "" {
		return node.Data
	}
	return node.Prefix + ":" + node.Data
}

func isInlineTag(node *xmlquery.Node) bool {
	switch qualifiedName(node) {
	case "a", "img", "strong", "b", "em", "i", "code", "tt", "span", "u", "sub", "sup", "small", "big", "br", "s", "del", "ac:link", "ac:image", "ac:emoticon", "ac:placeholder", "ac:inline-comment-marker":
		return true
	default:
		return false
	}
}

func isContainerTag(node *xmlquery.Node) bool {
	switch qualifiedName(node) {
	case "div", "section", "article", "main", "body", "html", "tbody", "thead", "tfoot", "ac:layout-section", "ac:layout-cell":
		return true
	default:
		return false
	}
}

func normalizeTextNodeValue(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}

	collapsed := strings.Join(strings.Fields(raw), " ")
	if collapsed == "" {
		return ""
	}

	if hasLeadingWhitespace(raw) {
		collapsed = " " + collapsed
	}
	if hasTrailingWhitespace(raw) {
		collapsed = collapsed + " "
	}
	return collapsed
}

func hasLeadingWhitespace(s string) bool {
	for _, r := range s {
		return unicode.IsSpace(r)
	}
	return false
}

func hasTrailingWhitespace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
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

func cloneInlines(in []model.IRInline) []model.IRInline {
	if len(in) == 0 {
		return nil
	}

	out := make([]model.IRInline, len(in))
	copy(out, in)
	return out
}

func firstElementChild(node *xmlquery.Node, prefix, local string) *xmlquery.Node {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode {
			continue
		}
		if child.Data != local {
			continue
		}
		if prefix == "" && child.Prefix == "" {
			return child
		}
		if child.Prefix == prefix {
			return child
		}
	}
	return nil
}
