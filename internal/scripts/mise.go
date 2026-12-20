package scripts

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/scripts-cli/internal/domain"
)

// miseConfigNames are the project config files mise reads in a directory,
// highest precedence first: a task defined in an earlier file wins.
var miseConfigNames = []string{
	".mise.local.toml", "mise.local.toml", ".mise.toml", "mise.toml",
	filepath.Join(".mise", "config.toml"), filepath.Join("mise", "config.toml"),
	filepath.Join(".config", "mise.toml"), filepath.Join(".config", "mise", "config.toml"),
}

// miseTaskDirs are the directories mise reads file tasks from.
var miseTaskDirs = []string{
	filepath.Join(".mise", "tasks"), filepath.Join("mise", "tasks"),
	filepath.Join(".config", "mise", "tasks"), "mise-tasks", ".mise-tasks",
}

const (
	// miseTasksTable holds the tasks of a mise config file.
	miseTasksTable = "tasks"
	// miseTaskSeparator joins the path segments of a file task's name.
	miseTaskSeparator = ":"
	// miseDefaultTask is the file that names a task after its directory.
	miseDefaultTask = "_default"
	// maxFileTaskLines caps the lines of a file task kept for its preview.
	maxFileTaskLines = 200
)

var (
	// miseTableHeader matches [tasks] and [tasks.name] / [tasks."name"].
	miseTableHeader = regexp.MustCompile(`^\[\s*([^\[\]]+?)\s*\]\s*(#.*)?$`)
	// miseKeyLine matches `name = ...` / `"name" = ...` inside [tasks].
	miseKeyLine = regexp.MustCompile(`^("(?:[^"\\]|\\.)*"|'[^']*'|[A-Za-z0-9_:.-]+)\s*=`)
	// miseFileDirective matches `#MISE key=value` / `# [MISE] key=value`.
	miseFileDirective = regexp.MustCompile(`^#\s*(?:\[MISE\]|MISE)\s+(\w+)\s*=\s*(.+)$`)
)

// HasMiseConfig reports whether dir holds a mise config file or task
// directory.
func HasMiseConfig(dir string) bool {
	for _, name := range miseConfigNames {
		if isFile(filepath.Join(dir, name)) {
			return true
		}
	}
	for _, name := range miseTaskDirs {
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

// findMiseDir returns dir or the nearest parent that has a mise config.
func findMiseDir(dir string) string {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		if HasMiseConfig(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// LoadMise returns the tasks mise defines in dir: [tasks] in its config
// files, in file order, then its file tasks. Hidden tasks are skipped.
// Config files in parent directories and the global config are not merged.
func LoadMise(dir string) ([]domain.Script, error) {
	var out []domain.Script
	var errs []error
	seen := map[string]bool{}
	add := func(found []domain.Script) {
		for _, s := range found {
			if !seen[s.Name] {
				seen[s.Name] = true
				out = append(out, s)
			}
		}
	}
	for _, name := range miseConfigNames {
		path := filepath.Join(dir, name)
		if !isFile(path) {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		found, err := parseMiseConfig(path, dir, data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, err))
		}
		add(found)
	}
	for _, name := range miseTaskDirs {
		found, err := loadMiseFileTasks(filepath.Join(dir, name), dir)
		if err != nil {
			errs = append(errs, err)
		}
		add(found)
	}
	return out, errors.Join(errs...)
}

// miseTask is a task table, or a string / array shorthand.
type miseTask struct {
	Run         any    `toml:"run"`
	File        string `toml:"file"`
	Description string `toml:"description"`
	Hide        bool   `toml:"hide"`
	Depends     any    `toml:"depends"`
}

func parseMiseConfig(path, dir string, data []byte) ([]domain.Script, error) {
	var config struct {
		Tasks map[string]any `toml:"tasks"`
	}
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	spans := miseTaskSpans(lines)

	out := make([]domain.Script, 0, len(config.Tasks))
	for name, raw := range config.Tasks {
		var task miseTask
		switch v := raw.(type) {
		case string, []any:
			task.Run = v
		case map[string]any:
			// Round-trip the table to decode it into miseTask.
			encoded, err := toml.Marshal(v)
			if err != nil || toml.Unmarshal(encoded, &task) != nil {
				continue
			}
		}
		if task.Hide {
			continue
		}
		command := strings.Join(miseRunLines(task.Run), "\n")
		if command == "" && task.File != "" {
			command = task.File
		}
		if deps := miseRunLines(task.Depends); len(deps) > 0 {
			command = strings.TrimSpace(command + "\n# depends: " + strings.Join(deps, ", "))
		}
		span := spans[name]
		out = append(out, domain.Script{
			Name:        name,
			Source:      domain.SourceMise,
			Command:     command,
			Description: task.Description,
			Dir:         dir,
			File:        path,
			Line:        span[0],
			EndLine:     span[1],
			Definition:  lineRange(lines, span[0], span[1]),
		})
	}
	// Map iteration is random: order by position in the file, then name
	// for tasks whose line wasn't found (dotted or inline tables).
	sort.SliceStable(out, func(i, j int) bool {
		li, lj := out[i].Line, out[j].Line
		if (li == 0) != (lj == 0) {
			return lj == 0
		}
		if li != lj {
			return li < lj
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// miseRunLines returns a run / depends value as lines: a string, or an
// array of strings and { task = "..." } / { tasks = [...] } tables.
func miseRunLines(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{strings.TrimSpace(v)}
	case []any:
		var out []string
		for _, item := range v {
			switch item := item.(type) {
			case string:
				out = append(out, strings.TrimSpace(item))
			case map[string]any:
				if task, ok := item["task"].(string); ok {
					out = append(out, "mise run "+task)
				} else if tasks, ok := item["tasks"].([]any); ok {
					out = append(out, "mise run "+strings.Join(miseRunLines(tasks), " ::: "))
				}
			}
		}
		return out
	}
	return nil
}

// miseTaskSpans finds the 1-indexed first and last line of each task in
// a mise config: [tasks.name] tables, and `name = ...` keys in [tasks].
func miseTaskSpans(lines []string) map[string][2]int {
	spans := map[string][2]int{}
	table := ""
	current := ""
	closeSpan := func(next int) {
		if current == "" {
			return
		}
		span := spans[current]
		spans[current] = [2]int{span[0], trimTrailing(lines, span[0], next-1)}
		current = ""
	}
	for i, line := range lines {
		n := i + 1
		trimmed := strings.TrimSpace(line)
		if m := miseTableHeader.FindStringSubmatch(trimmed); m != nil && !strings.HasPrefix(trimmed, "[[") {
			name, isTask := strings.CutPrefix(m[1], miseTasksTable+".")
			if isTask && current != "" && strings.HasPrefix(name, current+".") {
				continue // a sub-table of the current task: [tasks.build.env]
			}
			closeSpan(n)
			table = m[1]
			if isTask {
				current = unquoteTOMLKey(name)
				spans[current] = [2]int{n, n}
			}
			continue
		}
		if table != miseTasksTable || isIndented(line) {
			continue
		}
		if m := miseKeyLine.FindStringSubmatch(trimmed); m != nil {
			closeSpan(n)
			current = unquoteTOMLKey(m[1])
			spans[current] = [2]int{n, n}
		}
	}
	closeSpan(len(lines) + 1)
	return spans
}

// unquoteTOMLKey removes the quotes of a quoted TOML key.
func unquoteTOMLKey(key string) string {
	key = strings.TrimSpace(key)
	if strings.HasPrefix(key, `"`) {
		if s, err := strconv.Unquote(key); err == nil {
			return s
		}
	}
	return strings.Trim(key, `'`)
}

// loadMiseFileTasks returns the executable files under taskDir as tasks
// named by their path: build, test/unit -> test:unit, test/_default -> test.
func loadMiseFileTasks(taskDir, dir string) ([]domain.Script, error) {
	if info, err := os.Stat(taskDir); err != nil || !info.IsDir() {
		return nil, nil
	}
	var out []domain.Script
	err := filepath.WalkDir(taskDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil || info.Mode().Perm()&0o111 == 0 {
			return nil
		}
		rel, err := filepath.Rel(taskDir, path)
		if err != nil {
			return nil
		}
		segments := strings.Split(filepath.ToSlash(rel), "/")
		if segments[len(segments)-1] == miseDefaultTask && len(segments) > 1 {
			segments = segments[:len(segments)-1]
		}
		s, ok := parseMiseFileTask(path, dir, strings.Join(segments, miseTaskSeparator))
		if ok {
			out = append(out, s)
		}
		return nil
	})
	return out, err
}

// parseMiseFileTask reads a file task's #MISE directives and body.
func parseMiseFileTask(path, dir, name string) (domain.Script, bool) {
	f, err := os.Open(path)
	if err != nil {
		return domain.Script{}, false
	}
	defer f.Close()
	var lines, body []string
	description := ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() && len(lines) < maxFileTaskLines {
		line := scanner.Text()
		lines = append(lines, line)
		trimmed := strings.TrimSpace(line)
		if m := miseFileDirective.FindStringSubmatch(trimmed); m != nil {
			value := strings.TrimSpace(m[2])
			if unquoted, err := strconv.Unquote(value); err == nil {
				value = unquoted
			}
			switch m[1] {
			case "description":
				description = value
			case "hide":
				if value == "true" {
					return domain.Script{}, false
				}
			}
			continue
		}
		if len(lines) == 1 && strings.HasPrefix(trimmed, "#!") {
			continue
		}
		body = append(body, line)
	}
	if scanner.Err() != nil {
		return domain.Script{}, false
	}
	return domain.Script{
		Name:        name,
		Source:      domain.SourceMise,
		Command:     strings.TrimSpace(strings.Join(body, "\n")),
		Description: description,
		Dir:         dir,
		File:        path,
		Line:        1,
		EndLine:     len(lines),
		Definition:  lines,
	}, true
}
