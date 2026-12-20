package scripts

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// yamlEntry is one key of a YAML mapping, with its value and the 1-indexed
// lines its definition spans.
type yamlEntry struct {
	key           string
	value         *yaml.Node
	line, endLine int
}

// yamlRoot parses a YAML document and returns its top-level mapping.
func yamlRoot(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("expected a mapping at the top level")
	}
	return root, nil
}

// yamlEntries returns the entries of mapping m in file order. Each entry
// ends the line before the next one starts; the last ends at limit (a
// 1-indexed line, inclusive). Trailing blank and comment lines are trimmed.
func yamlEntries(m *yaml.Node, lines []string, limit int) []yamlEntry {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	var out []yamlEntry
	for i := 0; i+1 < len(m.Content); i += 2 {
		key, value := m.Content[i], m.Content[i+1]
		end := limit
		if i+2 < len(m.Content) {
			end = m.Content[i+2].Line - 1
		}
		out = append(out, yamlEntry{key: key.Value, value: value, line: key.Line, endLine: trimTrailing(lines, key.Line, end)})
	}
	return out
}

// yamlValue returns the value of key in mapping m, or nil.
func yamlValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// yamlSectionEnd returns the 1-indexed last line of the top-level key that
// holds section: the line before the next top-level key, or the last line.
func yamlSectionEnd(root *yaml.Node, section string, lines []string) int {
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == section && i+2 < len(root.Content) {
			return root.Content[i+2].Line - 1
		}
	}
	return len(lines)
}

// yamlString returns a scalar's value, or "".
func yamlString(n *yaml.Node) string {
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return n.Value
}

// yamlBool reports whether n is the scalar true.
func yamlBool(n *yaml.Node) bool {
	var b bool
	return n != nil && n.Kind == yaml.ScalarNode && n.Decode(&b) == nil && b
}

// yamlStrings returns a scalar as one string, or a sequence's scalars.
func yamlStrings(n *yaml.Node) []string {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case yaml.ScalarNode:
		return []string{n.Value}
	case yaml.SequenceNode:
		var out []string
		for _, item := range n.Content {
			if item.Kind == yaml.ScalarNode {
				out = append(out, item.Value)
			}
		}
		return out
	}
	return nil
}

// trimTrailing returns end moved up past blank and comment lines, but not
// above start (both 1-indexed).
func trimTrailing(lines []string, start, end int) int {
	end = min(end, len(lines))
	for end > start {
		t := strings.TrimSpace(lines[end-1])
		if t != "" && !strings.HasPrefix(t, "#") {
			break
		}
		end--
	}
	return end
}

// lineRange returns the 1-indexed lines start..end, inclusive.
func lineRange(lines []string, start, end int) []string {
	if start < 1 || end < start || end > len(lines) {
		return nil
	}
	return append([]string(nil), lines[start-1:end]...)
}
