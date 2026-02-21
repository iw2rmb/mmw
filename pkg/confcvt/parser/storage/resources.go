package storage

import (
	"net/url"
	"strings"

	"github.com/antchfx/xmlquery"
)

func firstResourceElement(node *xmlquery.Node) *xmlquery.Node {
	if node == nil {
		return nil
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xmlquery.ElementNode && child.Prefix == "ri" {
			return child
		}
	}
	return nil
}

func selectAttrBySpace(node *xmlquery.Node, space, local string) string {
	if node == nil {
		return ""
	}
	for _, attr := range node.Attr {
		if attr.Name.Local != local {
			continue
		}
		if space == "" {
			if attr.Name.Space == "" {
				return attr.Value
			}
			continue
		}
		if attr.Name.Space == space {
			return attr.Value
		}
	}
	return ""
}

func resolveResourceTarget(node *xmlquery.Node) (string, string) {
	if node == nil {
		return "", ""
	}

	switch qualifiedName(node) {
	case "ri:url":
		raw := strings.TrimSpace(selectAttrBySpace(node, "ri", "value"))
		return raw, raw
	case "ri:attachment":
		filename := strings.TrimSpace(selectAttrBySpace(node, "ri", "filename"))
		if filename == "" {
			return "attachment://", "attachment"
		}
		return "attachment://" + url.PathEscape(filename), filename
	case "ri:page":
		space := strings.TrimSpace(selectAttrBySpace(node, "ri", "space-key"))
		title := strings.TrimSpace(selectAttrBySpace(node, "ri", "content-title"))
		id := strings.TrimSpace(selectAttrBySpace(node, "ri", "content-id"))

		segments := make([]string, 0, 2)
		if space != "" {
			segments = append(segments, url.PathEscape(space))
		}
		if title != "" {
			segments = append(segments, url.PathEscape(title))
		} else if id != "" {
			segments = append(segments, "id-"+url.PathEscape(id))
		}

		target := "page://"
		if len(segments) > 0 {
			target += strings.Join(segments, "/")
		}

		label := title
		if label == "" {
			label = id
		}
		if label == "" {
			label = "page"
		}
		return target, label
	case "ri:user":
		key := strings.TrimSpace(selectAttrBySpace(node, "ri", "userkey"))
		if key == "" {
			key = strings.TrimSpace(selectAttrBySpace(node, "ri", "account-id"))
		}
		if key == "" {
			key = strings.TrimSpace(selectAttrBySpace(node, "ri", "username"))
		}
		if key == "" {
			return "user://", "user"
		}
		return "user://" + url.PathEscape(key), key
	default:
		return "", ""
	}
}
