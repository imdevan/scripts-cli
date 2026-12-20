package scripts

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/scripts-cli/internal/domain"
)

// taskfileNames are the file names go-task reads, in its lookup order.
var taskfileNames = []string{
	"Taskfile.yml", "taskfile.yml", "Taskfile.yaml", "taskfile.yaml",
	"Taskfile.dist.yml", "taskfile.dist.yml", "Taskfile.dist.yaml", "taskfile.dist.yaml",
}

// taskfileTasksKey holds the tasks of a Taskfile.
const taskfileTasksKey = "tasks"

// LoadTaskfile returns the tasks of a Taskfile, in file order. Tasks marked
// internal are skipped. Included Taskfiles are not followed.
func LoadTaskfile(path string) ([]domain.Script, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out, err := parseTaskfile(path, data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return out, nil
}

func parseTaskfile(path string, data []byte) ([]domain.Script, error) {
	root, err := yamlRoot(data)
	if err != nil || root == nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	tasks := yamlValue(root, taskfileTasksKey)
	limit := yamlSectionEnd(root, taskfileTasksKey, lines)
	dir := filepath.Dir(path)

	var out []domain.Script
	for _, e := range yamlEntries(tasks, lines, limit) {
		s := domain.Script{
			Name:       e.key,
			Source:     domain.SourceTask,
			Dir:        dir,
			File:       path,
			Line:       e.line,
			EndLine:    e.endLine,
			Definition: lineRange(lines, e.line, e.endLine),
		}
		switch e.value.Kind {
		case yaml.ScalarNode, yaml.SequenceNode:
			// Shorthand: `name: echo hi` or `name: [cmd, cmd]`.
			s.Command = strings.Join(taskCommands(e.value), "\n")
		case yaml.MappingNode:
			if yamlBool(yamlValue(e.value, "internal")) {
				continue
			}
			s.Description = yamlString(yamlValue(e.value, "desc"))
			if s.Description == "" {
				s.Description = firstLine(yamlString(yamlValue(e.value, "summary")))
			}
			cmds := taskCommands(yamlValue(e.value, "cmds"))
			if cmd := yamlValue(e.value, "cmd"); cmd != nil {
				cmds = append(taskCommands(cmd), cmds...)
			}
			s.Command = strings.Join(cmds, "\n")
		}
		out = append(out, s)
	}
	return out, nil
}

// taskCommands returns the commands of a cmds list: strings, {cmd: ...},
// and {task: ...} calls.
func taskCommands(n *yaml.Node) []string {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.ScalarNode {
		return []string{n.Value}
	}
	var out []string
	for _, item := range n.Content {
		switch item.Kind {
		case yaml.ScalarNode:
			out = append(out, item.Value)
		case yaml.MappingNode:
			if cmd := yamlString(yamlValue(item, "cmd")); cmd != "" {
				out = append(out, cmd)
			} else if task := yamlString(yamlValue(item, "task")); task != "" {
				out = append(out, "task "+task)
			} else if deferred := yamlString(yamlValue(item, "defer")); deferred != "" {
				out = append(out, "defer "+deferred)
			}
		}
	}
	return out
}

// firstLine returns the first line of s.
func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}
