package scripts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// entry is one key/value pair of a JSON object, in file order.
type entry struct {
	Key   string
	Value string
}

// packageManifest is the part of a package.json this tool reads.
type packageManifest struct {
	Name       string          `json:"name"`
	Scripts    json.RawMessage `json:"scripts"`
	Workspaces json.RawMessage `json:"workspaces"`
}

// LoadPackageJSON returns the scripts of a package.json, in file order.
// Scripts that call turbo list the workspace scripts each task runs.
func LoadPackageJSON(path string) ([]domain.Script, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	_, entries, err := parseManifest(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	scriptsLine := keyLine(lines, "scripts", 0)
	r := resolver{repo: newMonorepo(dir)}

	out := make([]domain.Script, 0, len(entries))
	for _, e := range entries {
		line := keyLine(lines, e.Key, scriptsLine)
		s := domain.Script{
			Name:    e.Key,
			Source:  domain.SourcePackageJSON,
			Command: e.Value,
			Dir:     dir,
			File:    path,
			Line:    line,
			EndLine: line,
		}
		if line > 0 {
			s.Definition = []string{strings.TrimSpace(lines[line-1])}
		}
		s.Calls = r.calls(e.Value, dir, map[string]bool{visitKey(dir, e.Key): true}, 0)
		out = append(out, s)
	}
	return out, nil
}

func parseManifest(data []byte) (packageManifest, []entry, error) {
	var manifest packageManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, nil, err
	}
	entries, err := orderedStrings(manifest.Scripts)
	return manifest, entries, err
}

// orderedStrings decodes a JSON object of strings keeping key order.
// Non-string values are skipped.
func orderedStrings(raw json.RawMessage) ([]entry, error) {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("scripts: expected an object")
	}
	var out []entry
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := tok.(string)
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		var s string
		if json.Unmarshal(value, &s) == nil {
			out = append(out, entry{Key: key, Value: s})
		}
	}
	return out, nil
}

// keyLine returns the 1-indexed line at or after the 1-indexed line from
// where "key" appears as an object key, or 0.
func keyLine(lines []string, key string, from int) int {
	needle := strconv.Quote(key)
	for i := max(from, 1) - 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, needle) && strings.HasPrefix(strings.TrimSpace(trimmed[len(needle):]), ":") {
			return i + 1
		}
	}
	return 0
}

// RunArgs returns the command line that runs a script with the given
// package manager (package.json) or just (justfile).
func RunArgs(s domain.Script, packageManager string) []string {
	switch s.Source {
	case domain.SourceJust:
		return []string{"just", "--justfile", s.File, "--working-directory", s.Dir, s.Name}
	default:
		if strings.TrimSpace(packageManager) == "" {
			packageManager = domain.DefaultJSPackageManager
		}
		return []string{packageManager, "run", s.Name}
	}
}

// DisplayCommand is the short form of RunArgs shown to the user.
func DisplayCommand(s domain.Script, packageManager string) string {
	if s.Source == domain.SourceJust {
		return "just " + s.Name
	}
	return strings.Join(RunArgs(s, packageManager), " ")
}
