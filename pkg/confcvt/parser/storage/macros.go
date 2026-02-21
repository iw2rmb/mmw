package storage

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/antchfx/xmlquery"
	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

type macroPayload struct {
	Name      string
	Params    map[string]string
	RichBody  *xmlquery.Node
	PlainBody string
}

const (
	warningUnsupportedStorageMacro = "unsupported_storage_macro"
	unsupportedStorageMacroMessage = "unsupported storage macro rendered as raw HTML"
)

func (p *parser) parseACTaskList(node *xmlquery.Node) model.IRBlock {
	list := model.IRBlock{Kind: model.BlockList}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode || qualifiedName(child) != "ac:task" {
			continue
		}

		checked := strings.EqualFold(strings.TrimSpace(childElementText(child, "ac", "task-status")), "complete")
		body := firstElementChild(child, "ac", "task-body")
		if body == nil {
			body = child
		}

		inlines, children := p.parseListItemContent(body)
		item := model.IRBlock{
			Kind:     model.BlockTaskItem,
			Checked:  boolPtr(checked),
			Inlines:  inlines,
			Children: children,
		}
		if len(item.Inlines) == 0 && len(item.Children) == 0 {
			text := strings.TrimSpace(body.InnerText())
			if text != "" {
				item.Inlines = []model.IRInline{{Kind: model.InlineText, Text: text}}
			}
		}
		list.Children = append(list.Children, item)
	}
	return list
}

func boolPtr(v bool) *bool {
	vv := v
	return &vv
}

func (p *parser) parseACLayout(node *xmlquery.Node) []model.IRBlock {
	var out []model.IRBlock
	for section := node.FirstChild; section != nil; section = section.NextSibling {
		if section.Type != xmlquery.ElementNode || qualifiedName(section) != "ac:layout-section" {
			continue
		}
		for cell := section.FirstChild; cell != nil; cell = cell.NextSibling {
			if cell.Type != xmlquery.ElementNode || qualifiedName(cell) != "ac:layout-cell" {
				continue
			}
			out = append(out, p.parseBlockChildren(cell)...)
		}
	}
	if len(out) > 0 {
		return out
	}
	return p.parseBlockChildren(node)
}

func (p *parser) parseACLink(el *xmlquery.Node) (model.IRInline, error) {
	link := model.IRInline{Kind: model.InlineLink}

	resource := firstResourceElement(el)
	if resource != nil {
		target, fallbackText := resolveResourceTarget(resource)
		link.URL = target
		if fallbackText != "" {
			link.Text = fallbackText
		}
	}

	if anchor := strings.TrimSpace(selectAttrBySpace(el, "ac", "anchor")); anchor != "" {
		fragment := formatAnchorFragment(anchor)
		if link.URL == "" {
			link.URL = "#" + fragment
		} else {
			link.URL = link.URL + "#" + fragment
		}
	}

	if plain := firstElementChild(el, "ac", "plain-text-link-body"); plain != nil {
		text := strings.TrimSpace(plain.InnerText())
		if text != "" {
			link.Children = []model.IRInline{{Kind: model.InlineText, Text: text}}
		}
	} else if rich := firstElementChild(el, "ac", "link-body"); rich != nil {
		link.Children = p.parseInlineChildren(rich)
	}

	if len(link.Children) == 0 && link.Text != "" {
		link.Children = []model.IRInline{{Kind: model.InlineText, Text: link.Text}}
	}

	if link.URL == "" && len(link.Children) == 0 {
		return model.IRInline{}, fmt.Errorf("empty ac:link")
	}

	return link, nil
}

func (p *parser) parseACImageBlock(node *xmlquery.Node) model.IRBlock {
	url, alt, attrs := p.parseACImageParts(node)
	return model.IRBlock{
		Kind:  model.BlockImage,
		Text:  alt,
		URL:   url,
		Attrs: attrs,
	}
}

func (p *parser) parseACImageInline(node *xmlquery.Node) model.IRInline {
	url, alt, attrs := p.parseACImageParts(node)
	return model.IRInline{
		Kind:  model.InlineImage,
		Text:  alt,
		URL:   url,
		Attrs: attrs,
	}
}

func (p *parser) parseACImageParts(node *xmlquery.Node) (string, string, map[string]string) {
	resource := firstResourceElement(node)
	url := ""
	fallbackAlt := ""
	if resource != nil {
		url, fallbackAlt = resolveResourceTarget(resource)
	}

	attrs := map[string]string{}
	for _, attr := range node.Attr {
		if attr.Name.Space != "ac" {
			continue
		}
		attrs[attr.Name.Local] = strings.TrimSpace(attr.Value)
	}

	alt := strings.TrimSpace(attrs["alt"])
	if alt == "" {
		alt = strings.TrimSpace(attrs["title"])
	}
	if alt == "" {
		alt = fallbackAlt
	}
	if url != "" {
		attrs["src"] = url
	}
	if len(attrs) == 0 {
		attrs = nil
	}
	return url, alt, attrs
}

func (p *parser) parseStructuredMacro(node *xmlquery.Node) parseFragment {
	payload := extractMacroPayload(node)

	switch payload.Name {
	case "code":
		return p.parseMacroCode(payload)
	case "info", "note", "warning":
		return p.parseMacroCallout(payload)
	case "status":
		return parseFragment{inlines: []model.IRInline{parseMacroStatusInline(payload)}}
	case "expand", "details":
		return p.parseMacroDisclosure(payload)
	case "anchor":
		return p.parseMacroAnchor(payload)
	case "section", "column", "localtabgroup", "multiexcerpt", "htmlcomment":
		return p.parseMacroContainer(payload)
	case "localtab":
		return p.parseMacroLocalTab(payload)
	case "toc", "children", "jira", "plantumlrender", "gliffy":
		return p.parseMacroIntegration(payload)
	default:
		return parseFragment{blocks: []model.IRBlock{p.unsupportedStructuredMacroBlock(node)}}
	}
}

func (p *parser) parseInlineStructuredMacro(node *xmlquery.Node) []model.IRInline {
	payload := extractMacroPayload(node)

	switch payload.Name {
	case "code":
		return parseMacroCodeInline(payload)
	case "info", "note", "warning":
		return p.parseMacroCalloutInline(payload)
	case "status":
		return []model.IRInline{parseMacroStatusInline(payload)}
	case "expand", "details":
		return p.parseMacroDisclosureInline(payload)
	case "anchor":
		return []model.IRInline{{Kind: model.InlineText, Text: parseMacroAnchorInlineMarker(payload)}}
	case "section", "column", "localtabgroup", "multiexcerpt", "htmlcomment":
		return p.parseMacroContainerInline(payload)
	case "localtab":
		return p.parseMacroLocalTabInline(payload)
	case "toc", "children", "jira", "plantumlrender", "gliffy":
		return p.parseMacroIntegrationInline(payload)
	default:
		return []model.IRInline{p.unsupportedStructuredMacroInline(node)}
	}
}

func (p *parser) parseMacroCode(payload macroPayload) parseFragment {
	text := payload.PlainBody
	if strings.TrimSpace(text) == "" && payload.RichBody != nil {
		text = payload.RichBody.InnerText()
	}

	code := model.IRBlock{
		Kind:     model.BlockCode,
		Language: macroParam(payload, "language"),
		Text:     text,
	}

	title := macroParam(payload, "title")
	if title == "" {
		return parseFragment{blocks: []model.IRBlock{code}}
	}

	return parseFragment{
		blocks: []model.IRBlock{
			newParagraphTextBlock("Code: " + title),
			code,
		},
	}
}

func parseMacroCodeInline(payload macroPayload) []model.IRInline {
	text := strings.Join(strings.Fields(payload.PlainBody), " ")
	if text == "" {
		text = "code"
	}

	if title := macroParam(payload, "title"); title != "" {
		text = title + ": " + text
	}

	return []model.IRInline{{Kind: model.InlineCode, Text: text}}
}

func (p *parser) parseMacroCallout(payload macroPayload) parseFragment {
	label := macroKindLabel(payload.Name)
	if title := macroParam(payload, "title"); title != "" {
		label += ": " + title
	}

	children := []model.IRBlock{newParagraphTextBlock(label)}
	children = append(children, p.parseMacroBodyBlocks(payload)...)
	return parseFragment{blocks: []model.IRBlock{{Kind: model.BlockQuote, Children: children}}}
}

func (p *parser) parseMacroCalloutInline(payload macroPayload) []model.IRInline {
	prefix := macroKindLabel(payload.Name)
	if title := macroParam(payload, "title"); title != "" {
		prefix += ": " + title
	}
	return prefixBodyInlines(prefix, p.parseMacroBodyInlines(payload))
}

func (p *parser) parseMacroDisclosure(payload macroPayload) parseFragment {
	label := macroKindLabel(payload.Name)
	title := macroParam(payload, "title")
	if title == "" {
		title = label
	}
	header := label + ": " + title
	if payload.Name == "details" {
		if id := formatAnchorFragment(macroParam(payload, "id")); id != "" {
			header += " (id: " + id + ")"
		}
	}

	blocks := []model.IRBlock{newParagraphTextBlock(header)}
	blocks = append(blocks, p.parseMacroBodyBlocks(payload)...)
	return parseFragment{blocks: blocks}
}

func (p *parser) parseMacroDisclosureInline(payload macroPayload) []model.IRInline {
	label := macroKindLabel(payload.Name)
	title := macroParam(payload, "title")
	if title == "" {
		title = label
	}
	return prefixBodyInlines(label+": "+title, p.parseMacroBodyInlines(payload))
}

func (p *parser) parseMacroAnchor(payload macroPayload) parseFragment {
	return parseFragment{blocks: []model.IRBlock{newParagraphTextBlock(parseMacroAnchorMarker(payload))}}
}

func (p *parser) parseMacroContainer(payload macroPayload) parseFragment {
	return parseFragment{blocks: p.parseMacroBodyBlocks(payload)}
}

func (p *parser) parseMacroContainerInline(payload macroPayload) []model.IRInline {
	return p.parseMacroBodyInlines(payload)
}

func (p *parser) parseMacroLocalTab(payload macroPayload) parseFragment {
	blocks := make([]model.IRBlock, 0, 1)
	if title := strings.TrimSpace(macroParam(payload, "title")); title != "" {
		blocks = append(blocks, newParagraphTextBlock("Tab: "+title))
	}
	blocks = append(blocks, p.parseMacroBodyBlocks(payload)...)
	return parseFragment{blocks: blocks}
}

func (p *parser) parseMacroLocalTabInline(payload macroPayload) []model.IRInline {
	title := strings.TrimSpace(macroParam(payload, "title"))
	prefix := "Tab"
	if title == "" {
		return prefixBodyInlines(prefix, p.parseMacroBodyInlines(payload))
	}
	return prefixBodyInlines(prefix+": "+title, p.parseMacroBodyInlines(payload))
}

func (p *parser) parseMacroIntegration(payload macroPayload) parseFragment {
	switch payload.Name {
	case "toc":
		return parseFragment{blocks: []model.IRBlock{newParagraphTextBlock(macroMarkerText("TOC", payload))}}
	case "children":
		return parseFragment{blocks: []model.IRBlock{newParagraphTextBlock(macroMarkerText("Children", payload))}}
	case "jira":
		return p.parseMacroJira(payload)
	case "plantumlrender":
		return p.parseMacroPlantUML(payload)
	case "gliffy":
		return parseFragment{blocks: []model.IRBlock{newParagraphTextBlock(macroMarkerText("Gliffy diagram", payload))}}
	default:
		return parseFragment{}
	}
}

func (p *parser) parseMacroIntegrationInline(payload macroPayload) []model.IRInline {
	switch payload.Name {
	case "toc":
		return []model.IRInline{{Kind: model.InlineCode, Text: macroMarkerText("TOC", payload)}}
	case "children":
		return []model.IRInline{{Kind: model.InlineCode, Text: macroMarkerText("Children", payload)}}
	case "jira":
		return p.parseMacroJiraInline(payload)
	case "plantumlrender":
		title := strings.TrimSpace(macroParam(payload, "title"))
		if title == "" {
			return []model.IRInline{{Kind: model.InlineCode, Text: "plantuml"}}
		}
		return []model.IRInline{{Kind: model.InlineCode, Text: "plantuml:" + title}}
	case "gliffy":
		return []model.IRInline{{Kind: model.InlineCode, Text: macroMarkerText("Gliffy diagram", payload)}}
	default:
		return nil
	}
}

func (p *parser) parseMacroJira(payload macroPayload) parseFragment {
	inline := p.parseMacroJiraInline(payload)
	if len(inline) == 0 {
		return parseFragment{}
	}
	return parseFragment{blocks: []model.IRBlock{{Kind: model.BlockParagraph, Inlines: inline}}}
}

func (p *parser) parseMacroJiraInline(payload macroPayload) []model.IRInline {
	server := strings.TrimSpace(macroParam(payload, "server"))
	if key := strings.TrimSpace(macroParam(payload, "key")); key != "" {
		label := "Jira: " + key
		if server != "" {
			label += " (server: " + server + ")"
		}
		return []model.IRInline{{
			Kind: model.InlineLink,
			URL:  "jira://" + url.PathEscape(key),
			Children: []model.IRInline{
				{Kind: model.InlineText, Text: label},
			},
		}}
	}

	query := strings.TrimSpace(macroParam(payload, "jqlquery", "jql"))
	if query != "" {
		label := "Jira query"
		if server != "" {
			label += " (server: " + server + ")"
		}
		return []model.IRInline{{
			Kind: model.InlineLink,
			URL:  "jira://jql?query=" + url.QueryEscape(query),
			Children: []model.IRInline{
				{Kind: model.InlineText, Text: label},
			},
		}}
	}

	return []model.IRInline{{Kind: model.InlineCode, Text: macroMarkerText("Jira", payload)}}
}

func (p *parser) parseMacroPlantUML(payload macroPayload) parseFragment {
	source := payload.PlainBody
	if strings.TrimSpace(source) == "" {
		source = macroRichBodyText(payload.RichBody)
	}

	blocks := make([]model.IRBlock, 0, 2)
	if title := strings.TrimSpace(macroParam(payload, "title")); title != "" {
		blocks = append(blocks, newParagraphTextBlock("PlantUML: "+title))
	}
	blocks = append(blocks, model.IRBlock{
		Kind:     model.BlockCode,
		Language: "plantuml",
		Text:     source,
	})
	return parseFragment{blocks: blocks}
}

func parseMacroAnchorInlineMarker(payload macroPayload) string {
	return parseMacroAnchorMarker(payload) + " "
}

func parseMacroAnchorMarker(payload macroPayload) string {
	anchor := formatAnchorFragment(macroParam(payload, "anchor", "id", "", "title"))
	if anchor == "" {
		anchor = "anchor"
	}
	return "{#" + anchor + "}"
}

func parseMacroStatusInline(payload macroPayload) model.IRInline {
	title := macroParam(payload, "title")
	if title == "" {
		title = "status"
	}

	token := "status:" + title
	if colour := macroParam(payload, "colour", "color"); colour != "" {
		token += " [" + colour + "]"
	}
	return model.IRInline{Kind: model.InlineCode, Text: token}
}

func (p *parser) parseMacroBodyBlocks(payload macroPayload) []model.IRBlock {
	if payload.RichBody != nil {
		return p.parseBlockChildren(payload.RichBody)
	}
	text := strings.TrimSpace(payload.PlainBody)
	if text == "" {
		return nil
	}
	return []model.IRBlock{newParagraphTextBlock(text)}
}

func (p *parser) parseMacroBodyInlines(payload macroPayload) []model.IRInline {
	if payload.RichBody != nil {
		return p.parseInlineChildren(payload.RichBody)
	}
	text := strings.TrimSpace(payload.PlainBody)
	if text == "" {
		return nil
	}
	return []model.IRInline{{Kind: model.InlineText, Text: text}}
}

func macroParam(payload macroPayload, names ...string) string {
	if len(payload.Params) == 0 || len(names) == 0 {
		return ""
	}

	for _, name := range names {
		key := strings.ToLower(strings.TrimSpace(name))
		value, ok := payload.Params[key]
		if ok {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func macroMarkerText(label string, payload macroPayload) string {
	pairs := macroParamPairsSorted(payload)
	if len(pairs) == 0 {
		return label
	}
	return label + " (" + strings.Join(pairs, ", ") + ")"
}

func macroParamPairsSorted(payload macroPayload) []string {
	if len(payload.Params) == 0 {
		return nil
	}

	keys := make([]string, 0, len(payload.Params))
	for key := range payload.Params {
		cleanKey := strings.ToLower(strings.TrimSpace(key))
		if cleanKey == "" {
			continue
		}
		keys = append(keys, cleanKey)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+strings.TrimSpace(payload.Params[key]))
	}
	return pairs
}

func macroKindLabel(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "info":
		return "Info"
	case "note":
		return "Note"
	case "warning":
		return "Warning"
	case "expand":
		return "Expand"
	case "details":
		return "Details"
	default:
		return "Macro"
	}
}

func prefixBodyInlines(prefix string, body []model.IRInline) []model.IRInline {
	if len(body) == 0 {
		return []model.IRInline{{Kind: model.InlineText, Text: prefix}}
	}
	out := make([]model.IRInline, 0, len(body)+1)
	out = append(out, model.IRInline{Kind: model.InlineText, Text: prefix + " "})
	out = append(out, body...)
	return out
}

func newParagraphTextBlock(text string) model.IRBlock {
	return model.IRBlock{
		Kind: model.BlockParagraph,
		Inlines: []model.IRInline{
			{Kind: model.InlineText, Text: text},
		},
	}
}

func extractMacroPayload(node *xmlquery.Node) macroPayload {
	return macroPayload{
		Name:      strings.ToLower(strings.TrimSpace(selectAttrBySpace(node, "ac", "name"))),
		Params:    macroParams(node),
		RichBody:  firstMacroRichBody(node),
		PlainBody: firstMacroPlainBody(node),
	}
}

func firstMacroRichBody(node *xmlquery.Node) *xmlquery.Node {
	return firstElementChild(node, "ac", "rich-text-body")
}

func firstMacroPlainBody(node *xmlquery.Node) string {
	body := firstElementChild(node, "ac", "plain-text-body")
	if body == nil {
		return ""
	}
	return body.InnerText()
}

func macroRichBodyText(node *xmlquery.Node) string {
	if node == nil {
		return ""
	}

	lines := make([]string, 0, 8)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode && child.Type != xmlquery.TextNode {
			continue
		}
		line := strings.TrimSpace(child.InnerText())
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) > 0 {
		return strings.Join(lines, "\n")
	}
	return strings.TrimSpace(node.InnerText())
}

func macroParams(node *xmlquery.Node) map[string]string {
	if node == nil {
		return nil
	}

	params := make(map[string]string)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode || qualifiedName(child) != "ac:parameter" {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(selectAttrBySpace(child, "ac", "name")))
		params[name] = strings.TrimSpace(child.InnerText())
	}

	if len(params) == 0 {
		return nil
	}
	return params
}

func (p *parser) unsupportedStructuredMacroBlock(node *xmlquery.Node) model.IRBlock {
	p.addWarning(warningUnsupportedStorageMacro, unsupportedStorageMacroMessage, node)
	return p.newRawHTMLFallback(node)
}

func (p *parser) unsupportedStructuredMacroInline(node *xmlquery.Node) model.IRInline {
	p.addWarning(warningUnsupportedStorageMacro, unsupportedStorageMacroMessage, node)
	return model.IRInline{
		Kind: model.InlineRaw,
		Text: node.OutputXML(true),
	}
}

func (p *parser) newRawHTMLFallback(node *xmlquery.Node) model.IRBlock {
	return model.IRBlock{
		Kind: model.BlockRawHTML,
		Text: strings.TrimSpace(node.OutputXML(true)),
	}
}

func (p *parser) addWarning(code, message string, node *xmlquery.Node) {
	p.warnings = append(p.warnings, model.Warning{
		Code:    code,
		Message: message,
		Path:    nodePath(node),
	})
}

func nodePath(node *xmlquery.Node) string {
	if node == nil {
		return ""
	}

	parts := make([]string, 0, 8)
	for current := node; current != nil; current = current.Parent {
		if current.Type != xmlquery.ElementNode {
			continue
		}
		name := qualifiedName(current)
		parts = append(parts, name)
		if current.Data == wrapperTag && current.Prefix == "" {
			break
		}
	}

	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return "/" + strings.Join(parts, "/")
}

func childElementText(node *xmlquery.Node, prefix, local string) string {
	child := firstElementChild(node, prefix, local)
	if child == nil {
		return ""
	}
	return child.InnerText()
}

func formatAnchorFragment(anchor string) string {
	anchor = strings.TrimSpace(strings.ToLower(anchor))
	if anchor == "" {
		return ""
	}
	parts := strings.Fields(anchor)
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "-")
}
