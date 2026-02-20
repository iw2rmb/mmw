package adf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/iw2rmb/mmw/pkg/confcvt/model"
)

const (
	warningUnsupportedNode = "adf_unsupported_node"
	warningUnsupportedMark = "adf_unsupported_mark"
)

type parser struct {
	warnings []model.Warning
}

type adfNode struct {
	Type    string         `json:"type"`
	Version int            `json:"version,omitempty"`
	Text    string         `json:"text,omitempty"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []adfNode      `json:"content,omitempty"`
	Marks   []adfMark      `json:"marks,omitempty"`
}

type adfMark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// ParseADF parses Atlassian Document Format JSON into the shared IR.
func ParseADF(input []byte) (model.IRDocument, error) {
	var root adfNode
	if err := decodeADF(input, &root); err != nil {
		return model.IRDocument{}, err
	}
	if root.Type != "doc" {
		return model.IRDocument{}, fmt.Errorf("invalid ADF JSON: root node type must be %q, got %q", "doc", root.Type)
	}

	p := &parser{}
	blocks := p.parseBlocks(root.Content, "$.content")
	return model.IRDocument{Blocks: blocks, Warnings: p.warnings}, nil
}

func decodeADF(input []byte, out *adfNode) error {
	if len(bytes.TrimSpace(input)) == 0 {
		return fmt.Errorf("invalid ADF JSON: empty input")
	}

	decoder := json.NewDecoder(bytes.NewReader(input))
	decoder.UseNumber()
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("invalid ADF JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return fmt.Errorf("invalid ADF JSON: unexpected trailing JSON value")
	}
	return nil
}

func nodePath(base string, idx int) string {
	return fmt.Sprintf("%s[%d]", base, idx)
}

func childPath(base, key string) string {
	return base + "." + strings.TrimSpace(key)
}

func (p *parser) addWarning(code, message, path string) {
	p.warnings = append(p.warnings, model.Warning{
		Code:    code,
		Message: message,
		Path:    path,
	})
}
