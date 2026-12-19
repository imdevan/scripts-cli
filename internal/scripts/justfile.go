package scripts

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// justKeywords start top-level justfile lines that aren't recipes.
var justKeywords = []string{"set ", "alias ", "export ", "import ", "import? ", "mod ", "mod? "}

// docAttribute matches [doc("...")] / [doc('...')].
var docAttribute = regexp.MustCompile(`doc\(\s*["'](.*)["']\s*\)`)

// LoadJustfile returns the public recipes of a justfile, in file order.
// Recipes starting with _ or marked [private] are skipped.
func LoadJustfile(path string) ([]domain.Script, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseJustfile(path, string(data)), nil
}

// pendingRecipe collects the comments and attributes above a recipe.
type pendingRecipe struct {
	start      int // 0-indexed first comment/attribute line, -1 if none
	comments   []string
	attributes []string
}

func (p *pendingRecipe) reset() { *p = pendingRecipe{start: -1} }

func (p *pendingRecipe) mark(i int) {
	if p.start < 0 {
		p.start = i
	}
}

func parseJustfile(path, content string) []domain.Script {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	dir := filepath.Dir(path)
	var out []domain.Script
	var pending pendingRecipe
	pending.reset()

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			pending.reset()
			continue
		case isIndented(line):
			continue
		case strings.HasPrefix(trimmed, "#"):
			if strings.HasPrefix(trimmed, "#!") {
				continue
			}
			pending.mark(i)
			pending.comments = append(pending.comments, strings.TrimSpace(strings.TrimPrefix(trimmed, "#")))
			continue
		case strings.HasPrefix(trimmed, "["):
			pending.mark(i)
			pending.attributes = append(pending.attributes, trimmed)
			continue
		}

		name, params, ok := recipeHeader(trimmed)
		if !ok {
			pending.reset()
			continue
		}
		end := recipeEnd(lines, i)
		start := i
		if pending.start >= 0 {
			start = pending.start
		}
		body := dedent(lines[i+1 : end+1])
		private := strings.HasPrefix(name, "_")
		description := ""
		if len(pending.comments) > 0 {
			description = pending.comments[len(pending.comments)-1]
		}
		for _, attr := range pending.attributes {
			if strings.Contains(attr, "private") {
				private = true
			}
			if m := docAttribute.FindStringSubmatch(attr); m != nil {
				description = m[1]
			}
		}
		if !private {
			out = append(out, domain.Script{
				Name:        name,
				Source:      domain.SourceJust,
				Command:     strings.Join(body, "\n"),
				Description: description,
				Params:      params,
				Dir:         dir,
				File:        path,
				Line:        i + 1,
				EndLine:     end + 1,
				Definition:  append([]string(nil), lines[start:end+1]...),
			})
		}
		pending.reset()
		i = end
	}
	return out
}

// recipeHeader parses "[@]name [params...]: [deps]" and reports whether
// the line is a recipe header (and not an assignment or setting).
func recipeHeader(line string) (name string, params []string, ok bool) {
	for _, kw := range justKeywords {
		if strings.HasPrefix(line, kw) {
			return "", nil, false
		}
	}
	colon := unquotedColon(line)
	if colon <= 0 || (colon+1 < len(line) && line[colon+1] == '=') {
		return "", nil, false
	}
	fields := strings.Fields(line[:colon])
	if len(fields) == 0 {
		return "", nil, false
	}
	name = strings.TrimPrefix(fields[0], "@")
	if !isIdentifier(name) {
		return "", nil, false
	}
	return name, fields[1:], true
}

// unquotedColon returns the index of the first ':' outside quotes, or -1.
func unquotedColon(line string) int {
	var quote rune
	for i, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'' || r == '`':
			quote = r
		case r == ':':
			return i
		}
	}
	return -1
}

func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		letter := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !letter && (i == 0 || r != '-' && (r < '0' || r > '9')) {
			return false
		}
	}
	return true
}

// recipeEnd returns the 0-indexed last body line of the recipe whose
// header is at index header (the header itself when it has no body).
func recipeEnd(lines []string, header int) int {
	end := header
	for j := header + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "" {
			continue
		}
		if !isIndented(lines[j]) {
			break
		}
		end = j
	}
	return end
}

func isIndented(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

// dedent removes the indentation of the first non-blank line from every
// line.
func dedent(lines []string) []string {
	indent := ""
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			indent = l[:len(l)-len(strings.TrimLeft(l, " \t"))]
			break
		}
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.TrimPrefix(l, indent)
	}
	return out
}
