package scripts

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// moonProjectNames are the file names of a moon project config.
var moonProjectNames = []string{"moon.yml", "moon.yaml"}

// moonWorkspaceDir is the directory at a moon workspace root.
const moonWorkspaceDir = ".moon"

// moonGlobalTaskFiles are the workspace-level task files every project
// inherits, relative to the workspace's .moon directory (moon v1, v2).
var moonGlobalTaskFiles = []string{"tasks.yml", "tasks.yaml", filepath.Join("tasks", "all.yml"), filepath.Join("tasks", "all.yaml")}

// moonTasksKey holds the tasks of a moon config.
const moonTasksKey = "tasks"

// LoadMoonProject returns the tasks of a moon project: those in its
// moon.yml, then the inherited global tasks it does not override. Tasks
// whose options mark them internal are skipped. Tag- and language-scoped
// inherited tasks (.moon/tasks/*.yml other than all.yml) are not read.
func LoadMoonProject(path string) ([]domain.Script, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	project, own, err := parseMoonConfig(path, data, "")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if project == "" {
		project = filepath.Base(dir)
	}
	for i := range own {
		own[i].Project = project
	}

	defined := map[string]bool{}
	for _, s := range own {
		defined[s.Name] = true
	}
	var errs []error
	for _, global := range moonGlobalTasks(dir) {
		data, err := os.ReadFile(global)
		if err != nil {
			continue
		}
		_, inherited, err := parseMoonConfig(global, data, project)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", global, err))
			continue
		}
		for _, s := range inherited {
			if defined[s.Name] {
				continue
			}
			// Inherited tasks run in the project, not the workspace root.
			s.Dir = dir
			defined[s.Name] = true
			own = append(own, s)
		}
	}
	if len(errs) > 0 {
		return own, errs[0]
	}
	return own, nil
}

// moonGlobalTasks returns the global task files of the moon workspace
// that contains dir.
func moonGlobalTasks(dir string) []string {
	ws := findUpDir(dir, moonWorkspaceDir)
	if ws == "" {
		return nil
	}
	var out []string
	for _, name := range moonGlobalTaskFiles {
		if path := filepath.Join(ws, name); isFile(path) {
			out = append(out, path)
		}
	}
	return out
}

// parseMoonConfig returns the id and the tasks of a moon.yml or a global
// tasks file.
func parseMoonConfig(path string, data []byte, project string) (string, []domain.Script, error) {
	root, err := yamlRoot(data)
	if err != nil || root == nil {
		return "", nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	tasks := yamlValue(root, moonTasksKey)
	limit := yamlSectionEnd(root, moonTasksKey, lines)
	dir := filepath.Dir(path)

	var out []domain.Script
	for _, e := range yamlEntries(tasks, lines, limit) {
		if yamlBool(yamlValue(yamlValue(e.value, "options"), "internal")) {
			continue
		}
		command := yamlString(yamlValue(e.value, "script"))
		if command == "" {
			parts := append(yamlStrings(yamlValue(e.value, "command")), yamlStrings(yamlValue(e.value, "args"))...)
			command = strings.Join(parts, " ")
		}
		if deps := yamlStrings(yamlValue(e.value, "deps")); len(deps) > 0 {
			command = strings.TrimSpace(command + "\n# deps: " + strings.Join(deps, ", "))
		}
		out = append(out, domain.Script{
			Name:        e.key,
			Source:      domain.SourceMoon,
			Command:     command,
			Description: yamlString(yamlValue(e.value, "description")),
			Project:     project,
			Dir:         dir,
			File:        path,
			Line:        e.line,
			EndLine:     e.endLine,
			Definition:  lineRange(lines, e.line, e.endLine),
		})
	}
	return yamlString(yamlValue(root, "id")), out, nil
}

// findUpDir returns the first directory named name found in dir or one of
// its parents.
func findUpDir(dir, name string) string {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
