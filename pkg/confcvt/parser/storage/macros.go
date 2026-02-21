package storage

import (
	"fmt"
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
	default:
		return parseFragment{blocks: []model.IRBlock{p.unsupportedStructuredMacroBlock(node)}}
	}
}

func (p *parser) parseInlineStructuredMacro(node *xmlquery.Node) []model.IRInline {
	payload := extractMacroPayload(node)

	switch payload.Name {
	default:
		return []model.IRInline{p.unsupportedStructuredMacroInline(node)}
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

func macroParams(node *xmlquery.Node) map[string]string {
	if node == nil {
		return nil
	}

	params := make(map[string]string)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xmlquery.ElementNode || qualifiedName(child) != "ac:parameter" {
			continue
		}
		name := strings.TrimSpace(selectAttrBySpace(child, "ac", "name"))
		if name == "" {
			continue
		}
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
