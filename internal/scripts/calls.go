package scripts

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// MaxCallDepth limits how deep nested script calls are followed.
const MaxCallDepth = 4

// shellOperators separate the commands of a script.
var shellOperators = set("&&", "||", ";", "|", "&", "(", ")")

// resolver turns script commands into the script calls they make.
type resolver struct {
	repo *monorepo
}

// visitKey identifies a script for cycle detection.
func visitKey(dir, task string) string { return dir + "\x00" + task }

// calls returns the script calls made by command, run from fromDir.
// visited holds the scripts on the current call path.
func (r *resolver) calls(command, fromDir string, visited map[string]bool, depth int) []domain.ScriptCall {
	if depth >= MaxCallDepth {
		return nil
	}
	var out []domain.ScriptCall
	for _, segment := range commandSegments(command) {
		for i, word := range segment {
			runner, ok := runnerNamed(path.Base(word))
			if !ok {
				continue
			}
			for _, inv := range runner.parse(segment[i+1:]) {
				out = append(out, r.resolve(runner.Name, inv, fromDir, visited, depth)...)
			}
		}
	}
	return out
}

// resolve finds the scripts an invocation runs. Package manager calls that
// match no script (e.g. `bun run src/index.ts`) are dropped; turbo tasks
// are kept so a missing task is visible.
func (r *resolver) resolve(runner string, inv invocation, fromDir string, visited map[string]bool, depth int) []domain.ScriptCall {
	targets := r.targets(inv, fromDir)
	var out []domain.ScriptCall
	for _, task := range inv.tasks {
		call := domain.ScriptCall{
			Runner:        runner,
			Task:          task,
			Dir:           inv.dir,
			Filters:       inv.filters,
			AllWorkspaces: inv.all,
		}
		if inv.turbo {
			call.DependsOn = r.repo.turboDependsOn(task)
		}
		for _, p := range targets {
			command, ok := p.script(task)
			key := visitKey(p.dir, task)
			if !ok || visited[key] {
				continue
			}
			visited[key] = true
			call.Runs = append(call.Runs, domain.NestedScript{
				Package: p.name,
				Path:    p.rel,
				Command: command,
				Calls:   r.calls(command, p.dir, visited, depth+1),
			})
			delete(visited, key)
		}
		if len(call.Runs) > 0 || inv.turbo {
			out = append(out, call)
		}
	}
	return out
}

// targets returns the packages an invocation runs in.
func (r *resolver) targets(inv invocation, fromDir string) []*pkg {
	var candidates []*pkg
	switch {
	case inv.dir != "":
		dir := inv.dir
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(fromDir, dir)
		}
		candidates = []*pkg{r.repo.pkgAt(dir)}
	case inv.root:
		candidates = []*pkg{r.repo.pkgAt(r.repo.root)}
	case inv.all || len(inv.filters) > 0:
		candidates = r.repo.listWorkspaces()
	default:
		candidates = []*pkg{r.repo.pkgAt(fromDir)}
	}
	var out []*pkg
	for _, p := range candidates {
		if p != nil && (inv.dir != "" || matchesFilters(p, inv.filters)) {
			out = append(out, p)
		}
	}
	return out
}

// commandSegments splits a shell command into the words of each simple
// command, honoring quotes and escapes.
func commandSegments(command string) [][]string {
	var segments [][]string
	var current []string
	for _, word := range shellWords(command) {
		if shellOperators[word] {
			if len(current) > 0 {
				segments = append(segments, current)
			}
			current = nil
			continue
		}
		current = append(current, word)
	}
	if len(current) > 0 {
		segments = append(segments, current)
	}
	return segments
}

// shellWords splits a command into words and operator tokens. Quotes are
// removed; operators inside quotes are kept as text.
func shellWords(s string) []string {
	var words []string
	var b strings.Builder
	inWord := false
	flush := func() {
		if inWord {
			words = append(words, b.String())
			b.Reset()
			inWord = false
		}
	}
	runes := []rune(s)
	var quote rune
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else if r == '\\' && quote == '"' && i+1 < len(runes) {
				i++
				b.WriteRune(runes[i])
			} else {
				b.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
			inWord = true
		case r == '\\' && i+1 < len(runes):
			i++
			b.WriteRune(runes[i])
			inWord = true
		case r == ' ' || r == '\t' || r == '\n':
			flush()
		case r == ';' || r == '(' || r == ')':
			flush()
			words = append(words, string(r))
		case r == '&' || r == '|':
			flush()
			op := string(r)
			if i+1 < len(runes) && runes[i+1] == r {
				op += string(r)
				i++
			}
			words = append(words, op)
		default:
			b.WriteRune(r)
			inWord = true
		}
	}
	flush()
	return words
}
