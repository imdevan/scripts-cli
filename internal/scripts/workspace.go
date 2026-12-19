package scripts

import (
	"bufio"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// pnpmWorkspaceFile lists pnpm workspaces.
const pnpmWorkspaceFile = "pnpm-workspace.yaml"

// turboConfigFile holds turbo task settings.
const turboConfigFile = "turbo.json"

// pkg is a package.json that scripts can be run from.
type pkg struct {
	name    string
	dir     string
	rel     string // relative to the monorepo root, "." for the root
	scripts []entry
}

func (p pkg) script(name string) (string, bool) {
	for _, e := range p.scripts {
		if e.Key == name {
			return e.Value, true
		}
	}
	return "", false
}

// monorepo reads the packages of a repo lazily: workspaces are only listed
// when a script needs them.
type monorepo struct {
	root       string
	patterns   []string
	packages   map[string]*pkg // by absolute dir; nil value = no package
	workspaces []*pkg
	listed     bool
	dependsOn  map[string][]string
	turboRead  bool
}

// newMonorepo returns the monorepo containing dir: the nearest directory
// at or above dir whose package.json declares workspaces (or that has a
// pnpm-workspace.yaml), else dir itself.
func newMonorepo(dir string) *monorepo {
	root, patterns := dir, []string(nil)
	for d := dir; ; d = filepath.Dir(d) {
		if found := workspacePatternsIn(d); len(found) > 0 {
			root, patterns = d, found
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return &monorepo{root: root, patterns: patterns, packages: map[string]*pkg{}}
}

func workspacePatternsIn(dir string) []string {
	if data, err := os.ReadFile(filepath.Join(dir, packageJSONName)); err == nil {
		var manifest packageManifest
		if json.Unmarshal(data, &manifest) == nil {
			if patterns := workspacePatterns(manifest.Workspaces); len(patterns) > 0 {
				return patterns
			}
		}
	}
	return pnpmWorkspacePatterns(filepath.Join(dir, pnpmWorkspaceFile))
}

// pkgAt returns the package in dir, or nil when it has no package.json.
func (m *monorepo) pkgAt(dir string) *pkg {
	dir = filepath.Clean(dir)
	if p, ok := m.packages[dir]; ok {
		return p
	}
	var p *pkg
	if data, err := os.ReadFile(filepath.Join(dir, packageJSONName)); err == nil {
		if manifest, entries, err := parseManifest(data); err == nil {
			rel, err := filepath.Rel(m.root, dir)
			if err != nil {
				rel = dir
			}
			p = &pkg{name: manifest.Name, dir: dir, rel: filepath.ToSlash(rel), scripts: entries}
		}
	}
	m.packages[dir] = p
	return p
}

// listWorkspaces returns the workspace packages, in pattern then path order.
func (m *monorepo) listWorkspaces() []*pkg {
	if m.listed {
		return m.workspaces
	}
	m.listed = true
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
			if p := m.pkgAt(dir); p != nil {
				m.workspaces = append(m.workspaces, p)
			}
		}
	}
	return m.workspaces
}

// turboDependsOn returns a task's dependsOn from turbo.json.
func (m *monorepo) turboDependsOn(task string) []string {
	if !m.turboRead {
		m.turboRead = true
		m.dependsOn = readTurboDependsOn(m.root)
	}
	return m.dependsOn[task]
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

// readTurboDependsOn reads each task's dependsOn from turbo.json ("tasks",
// or "pipeline" in turbo 1.x). A file that isn't plain JSON is skipped.
func readTurboDependsOn(root string) map[string][]string {
	data, err := os.ReadFile(filepath.Join(root, turboConfigFile))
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

// matchesFilters reports whether a package is selected by workspace
// filters: package names or globs, ./ or {} paths, with ... and ^ graph
// markers ignored and ! negations excluding.
func matchesFilters(p *pkg, filters []string) bool {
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
		if filterMatches(p, f) {
			if negate {
				return false
			}
			included = true
		}
	}
	return included || !hasInclude
}

func filterMatches(p *pkg, filter string) bool {
	if inner, ok := strings.CutPrefix(filter, "{"); ok {
		filter = strings.TrimSuffix(inner, "}")
		if !strings.HasPrefix(filter, "./") {
			filter = "./" + filter
		}
	}
	if rel, ok := strings.CutPrefix(filter, "./"); ok {
		matched, _ := path.Match(strings.TrimSuffix(rel, "/"), p.rel)
		return matched
	}
	if filter == p.rel {
		return true
	}
	matched, _ := path.Match(filter, p.name)
	return matched
}
