package scripts

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// makefileNames are the file names GNU make reads, in its lookup order.
var makefileNames = []string{"GNUmakefile", "makefile", "Makefile"}

// makeDirectives start top-level Makefile lines that aren't rules.
var makeDirectives = []string{"include ", "-include ", "sinclude ", "define ", "endef", "ifeq", "ifneq", "ifdef",
	"ifndef", "else", "endif", "export ", "unexport ", "override ", "vpath ", "undefine ", "private "}

// makeHelpMarker starts a self-documenting description after a rule's
// prerequisites: `build: deps ## Build the binary`.
const makeHelpMarker = "##"

// makeRecipePrefix starts every recipe line.
const makeRecipePrefix = "\t"

// LoadMakefile returns the targets of a Makefile, in file order. Special
// targets (.PHONY, .DEFAULT, ...), pattern rules, and targets built from
// variables are skipped.
func LoadMakefile(path string) ([]domain.Script, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseMakefile(path, string(data)), nil
}

func parseMakefile(path, content string) []domain.Script {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	dir := filepath.Dir(path)
	var out []domain.Script
	index := map[string]int{}
	var pending pendingRecipe
	pending.reset()

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			pending.reset()
			continue
		case strings.HasPrefix(line, makeRecipePrefix):
			continue
		case strings.HasPrefix(trimmed, "#"):
			pending.mark(i)
			pending.comments = append(pending.comments, strings.TrimSpace(strings.TrimLeft(trimmed, "#")))
			continue
		}

		targets, help, ok := makeRuleHeader(trimmed)
		if !ok {
			pending.reset()
			continue
		}
		end := makeRecipeEnd(lines, i)
		start := i
		if pending.start >= 0 {
			start = pending.start
		}
		description := help
		if description == "" && len(pending.comments) > 0 {
			description = pending.comments[len(pending.comments)-1]
		}
		body := make([]string, 0, end-i)
		for _, l := range lines[i+1 : end+1] {
			body = append(body, strings.TrimPrefix(l, makeRecipePrefix))
		}
		command := strings.TrimSpace(strings.Join(body, "\n"))
		for _, name := range targets {
			s := domain.Script{
				Name:        name,
				Source:      domain.SourceMake,
				Command:     command,
				Description: description,
				Dir:         dir,
				File:        path,
				Line:        i + 1,
				EndLine:     end + 1,
				Definition:  append([]string(nil), lines[start:end+1]...),
			}
			// A target can be named on several rules (e.g. a prerequisite
			// list, then the recipe): keep the first, unless a later rule
			// is the one with the recipe.
			if at, seen := index[name]; seen {
				if out[at].Command == "" && command != "" {
					if s.Description == "" {
						s.Description = out[at].Description
					}
					out[at] = s
				}
				continue
			}
			index[name] = len(out)
			out = append(out, s)
		}
		pending.reset()
		i = end
	}
	return out
}

// makeRuleHeader parses "targets: prerequisites [## help]" and returns the
// runnable target names. Variable assignments (=, :=, ::=, ?=, +=, !=),
// target-specific variables, and directives are not rules.
func makeRuleHeader(line string) (targets []string, help string, ok bool) {
	for _, d := range makeDirectives {
		if strings.HasPrefix(line, d) || line == strings.TrimSpace(d) {
			return nil, "", false
		}
	}
	colon := strings.IndexByte(line, ':')
	if colon <= 0 {
		return nil, "", false
	}
	head, rest := line[:colon], line[colon+1:]
	rest = strings.TrimPrefix(rest, ":") // double-colon rule
	if strings.ContainsAny(head, "=") || strings.HasPrefix(rest, "=") {
		return nil, "", false
	}
	if before, after, found := strings.Cut(rest, makeHelpMarker); found {
		rest, help = before, strings.TrimSpace(after)
	} else if before, _, found := strings.Cut(rest, "#"); found {
		rest = before
	}
	if strings.Contains(rest, "=") {
		return nil, "", false // target-specific variable
	}
	for _, name := range strings.Fields(head) {
		if strings.HasPrefix(name, ".") || strings.ContainsAny(name, "%$()") {
			continue
		}
		targets = append(targets, name)
	}
	return targets, help, len(targets) > 0
}

// makeRecipeEnd returns the 0-indexed last recipe line of the rule whose
// header is at index header (the header itself when it has no recipe).
// Blank lines inside a recipe are kept; comments end it.
func makeRecipeEnd(lines []string, header int) int {
	end := header
	for j := header + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "" {
			continue
		}
		if !strings.HasPrefix(lines[j], makeRecipePrefix) {
			break
		}
		end = j
	}
	return end
}
