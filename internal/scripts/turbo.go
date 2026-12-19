package scripts

import (
	"bufio"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// turboValueFlags are turbo run flags that take their value as the next
// argument, so that value is not read as a task name.
var turboValueFlags = map[string]bool{
	"--filter": true, "-F": true, "--concurrency": true, "--cache-dir": true,
	"--log-order": true, "--output-logs": true, "--env-mode": true,
	"--ui": true, "--graph": true, "--summarize": true, "--cache": true,
	"--log-prefix": true, "--profile": true, "--affected-base": true,
}

// commandSeparators split a script into the commands it runs.
var commandSeparators = []string{"&&", "||", ";", "|"}

// workspace is one package of a monorepo.
type workspace struct {
	name    string
	rel     string
	scripts []entry
}

// monorepo resolves turbo tasks to workspace scripts. Workspaces are read
// lazily, only when a script calls turbo.
type monorepo struct {
	root       string
	patterns   []string
	workspaces []workspace
	loaded     bool
	dependsOn  map[string][]string
}

func newMonorepo(root string, manifest packageManifest) *monorepo {
	patterns := workspacePatterns(manifest.Workspaces)
	if len(patterns) == 0 {
		patterns = pnpmWorkspacePatterns(filepath.Join(root, "pnpm-workspace.yaml"))
	}
	return &monorepo{root: root, patterns: patterns}
}

// expand returns the turbo tasks a command runs, or nil when it doesn't
// call turbo.
func (m *monorepo) expand(command string) []domain.TurboTask {
	var tasks []domain.TurboTask
	for _, call := range turboCalls(command) {
		m.load()
		for _, name := range call.tasks {
			task := domain.TurboTask{Task: name, DependsOn: m.dependsOn[name], Filters: call.filters}
			for _, ws := range m.workspaces {
				if !matchesFilters(ws, call.filters) {
					continue
				}
				for _, e := range ws.scripts {
					if e.Key == name {
						task.Runs = append(task.Runs, domain.WorkspaceScript{Package: ws.name, Path: ws.rel, Command: e.Value})
					}
				}
			}
			tasks = append(tasks, task)
		}
	}
	return tasks
}

func (m *monorepo) load() {
	if m.loaded {
		return
	}
	m.loaded = true
	m.dependsOn = turboDependsOn(m.root)
	seen := map[string]bool{}
	for _, pattern := range m.patterns {
		if strings.HasPrefix(pattern, "!") {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(m.root, filepath.FromSlash(strings.TrimSuffix(pattern, "/"))))
		sort.Strings(matches)
		for _, dir := range matches {
			if seen[dir] || excluded(m.root, dir, m.patterns) {
				continue
			}
			seen[dir] = true
			data, err := os.ReadFile(filepath.Join(dir, packageJSONName))
			if err != nil {
				continue
			}
			manifest, entries, err := parseManifest(data)
			if err != nil {
				continue
			}
			rel, _ := filepath.Rel(m.root, dir)
			m.workspaces = append(m.workspaces, workspace{name: manifest.Name, rel: filepath.ToSlash(rel), scripts: entries})
		}
	}
}

// excluded reports whether dir matches a negated ("!") workspace pattern.
func excluded(root, dir string, patterns []string) bool {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return false
	}
	for _, p := range patterns {
		if neg, ok := strings.CutPrefix(p, "!"); ok {
			if matched, _ := path.Match(strings.TrimSuffix(neg, "/"), filepath.ToSlash(rel)); matched {
				return true
			}
		}
	}
	return false
}

// workspacePatterns reads package.json "workspaces": an array of globs or
// an object with a "packages" array (yarn).
func workspacePatterns(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var obj struct {
		Packages []string `json:"packages"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return obj.Packages
	}
	return nil
}

// pnpmWorkspacePatterns reads the "packages" list of a pnpm-workspace.yaml.
func pnpmWorkspacePatterns(file string) []string {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	var patterns []string
	inPackages := false
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(trimmed, "-") {
			inPackages = strings.HasPrefix(trimmed, "packages:")
			continue
		}
		if item, ok := strings.CutPrefix(trimmed, "-"); ok && inPackages {
			patterns = append(patterns, strings.Trim(strings.TrimSpace(item), `"'`))
		}
	}
	return patterns
}

// turboDependsOn reads each task's dependsOn from turbo.json ("tasks", or
// "pipeline" in turbo 1.x). A file that isn't plain JSON is skipped.
func turboDependsOn(root string) map[string][]string {
	data, err := os.ReadFile(filepath.Join(root, "turbo.json"))
	if err != nil {
		return nil
	}
	type taskConfig struct {
		DependsOn []string `json:"dependsOn"`
	}
	var cfg struct {
		Tasks    map[string]taskConfig `json:"tasks"`
		Pipeline map[string]taskConfig `json:"pipeline"`
	}
	if json.Unmarshal(data, &cfg) != nil {
		return nil
	}
	out := map[string][]string{}
	for _, tasks := range []map[string]taskConfig{cfg.Pipeline, cfg.Tasks} {
		for name, t := range tasks {
			out[name] = t.DependsOn
		}
	}
	return out
}

// turboCall is one `turbo [run] <tasks...> [flags]` invocation.
type turboCall struct {
	tasks   []string
	filters []string
}

// turboCalls finds the turbo invocations in a script command.
func turboCalls(command string) []turboCall {
	var calls []turboCall
	for _, segment := range splitCommands(command) {
		fields := strings.Fields(segment)
		start := -1
		for i, f := range fields {
			if path.Base(f) == "turbo" {
				start = i + 1
				break
			}
		}
		if start < 0 {
			continue
		}
		args := fields[start:]
		if len(args) > 0 && args[0] == "run" {
			args = args[1:]
		}
		call := parseTurboArgs(args)
		if len(call.tasks) > 0 {
			calls = append(calls, call)
		}
	}
	return calls
}

func parseTurboArgs(args []string) turboCall {
	var call turboCall
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") {
			call.tasks = append(call.tasks, arg)
			continue
		}
		flag, value, hasValue := strings.Cut(arg, "=")
		if !hasValue && turboValueFlags[flag] && i+1 < len(args) {
			i++
			value, hasValue = args[i], true
		}
		if hasValue && (flag == "--filter" || flag == "-F") {
			call.filters = append(call.filters, strings.Trim(value, `"'`))
		}
	}
	return call
}

// splitCommands splits a shell command on &&, ||, ; and |.
func splitCommands(command string) []string {
	parts := []string{command}
	for _, sep := range commandSeparators {
		var next []string
		for _, p := range parts {
			next = append(next, strings.Split(p, sep)...)
		}
		parts = next
	}
	return parts
}

// matchesFilters reports whether a workspace is selected by turbo --filter
// values: package names or globs, ./ or {} paths, with ... and ^ graph
// markers ignored and ! negations excluding.
func matchesFilters(ws workspace, filters []string) bool {
	included := false
	hasInclude := false
	for _, f := range filters {
		negate := strings.HasPrefix(f, "!")
		f = strings.TrimPrefix(f, "!")
		f = strings.TrimSuffix(strings.TrimPrefix(f, "..."), "...")
		f = strings.TrimPrefix(f, "^")
		if f == "" || strings.Contains(f, "[") {
			// Git-range filters ([main...HEAD]) depend on changes; show all.
			continue
		}
		if !negate {
			hasInclude = true
		}
		if filterMatches(ws, f) {
			if negate {
				return false
			}
			included = true
		}
	}
	return included || !hasInclude
}

func filterMatches(ws workspace, filter string) bool {
	if inner, ok := strings.CutPrefix(filter, "{"); ok {
		filter = strings.TrimSuffix(inner, "}")
		if !strings.HasPrefix(filter, "./") {
			filter = "./" + filter
		}
	}
	if rel, ok := strings.CutPrefix(filter, "./"); ok {
		matched, _ := path.Match(strings.TrimSuffix(rel, "/"), ws.rel)
		return matched
	}
	matched, _ := path.Match(filter, ws.name)
	return matched
}
