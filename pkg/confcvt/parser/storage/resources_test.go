package storage

import (
	"strings"
	"testing"

	"github.com/antchfx/xmlquery"
)

func TestResolveResourceTargetURL(t *testing.T) {
	t.Parallel()

	node := mustFindResourceNode(t, `<ri:url ri:value="http://example.org/sample.gif"/>`, "ri:url")
	target, label := resolveResourceTarget(node)
	if target != "http://example.org/sample.gif" {
		t.Fatalf("unexpected target: %q", target)
	}
	if label != "http://example.org/sample.gif" {
		t.Fatalf("unexpected label: %q", label)
	}
}

func TestResolveResourceTargetAttachment(t *testing.T) {
	t.Parallel()

	node := mustFindResourceNode(t, `<ri:attachment ri:filename="my image.png"/>`, "ri:attachment")
	target, label := resolveResourceTarget(node)
	if target != "attachment://my%20image.png" {
		t.Fatalf("unexpected attachment target: %q", target)
	}
	if label != "my image.png" {
		t.Fatalf("unexpected attachment label: %q", label)
	}
}

func TestResolveResourceTargetPage(t *testing.T) {
	t.Parallel()

	node := mustFindResourceNode(t, `<ri:page ri:space-key="SANDBOX" ri:content-title="Home Page"/>`, "ri:page")
	target, label := resolveResourceTarget(node)
	if target != "page://SANDBOX/Home%20Page" {
		t.Fatalf("unexpected page target: %q", target)
	}
	if label != "Home Page" {
		t.Fatalf("unexpected page label: %q", label)
	}
}

func TestResolveResourceTargetUserKey(t *testing.T) {
	t.Parallel()

	node := mustFindResourceNode(t, `<ri:user ri:userkey="8a5483908f97aa33018fadb34c9b0143"/>`, "ri:user")
	target, label := resolveResourceTarget(node)
	if target != "user://8a5483908f97aa33018fadb34c9b0143" {
		t.Fatalf("unexpected user target: %q", target)
	}
	if label != "8a5483908f97aa33018fadb34c9b0143" {
		t.Fatalf("unexpected user label: %q", label)
	}
}

func TestResolveResourceTargetUserFallbackAttrs(t *testing.T) {
	t.Parallel()

	nodeAccountID := mustFindResourceNode(t, `<ri:user ri:account-id="acc id"/>`, "ri:user")
	target, label := resolveResourceTarget(nodeAccountID)
	if target != "user://acc%20id" {
		t.Fatalf("unexpected account-id target: %q", target)
	}
	if label != "acc id" {
		t.Fatalf("unexpected account-id label: %q", label)
	}

	nodeUsername := mustFindResourceNode(t, `<ri:user ri:username="john.doe"/>`, "ri:user")
	target, label = resolveResourceTarget(nodeUsername)
	if target != "user://john.doe" {
		t.Fatalf("unexpected username target: %q", target)
	}
	if label != "john.doe" {
		t.Fatalf("unexpected username label: %q", label)
	}
}

func mustFindResourceNode(t *testing.T, snippet, wantName string) *xmlquery.Node {
	t.Helper()

	doc, err := xmlquery.Parse(strings.NewReader(wrapStorageXML(snippet)))
	if err != nil {
		t.Fatalf("xml parse failed: %v", err)
	}
	root := xmlquery.FindOne(doc, "/"+wrapperTag)
	if root == nil {
		t.Fatalf("wrapper root not found")
	}

	var walk func(*xmlquery.Node) *xmlquery.Node
	walk = func(node *xmlquery.Node) *xmlquery.Node {
		if node == nil {
			return nil
		}
		if node.Type == xmlquery.ElementNode && qualifiedName(node) == wantName {
			return node
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if found := walk(child); found != nil {
				return found
			}
		}
		return nil
	}

	found := walk(root)
	if found == nil {
		t.Fatalf("resource node not found: %s", wantName)
	}
	return found
}
