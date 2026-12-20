// Package scripts finds the scripts that can be run from a directory:
// package.json scripts and justfile recipes.
package scripts

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/scripts-cli/internal/domain"
)

// File names searched for, in order of preference.
const packageJSONName = "package.json"

// justfileNames are the file names just accepts, in its lookup order.
var justfileNames = []string{"justfile", "Justfile", ".justfile", "JUSTFILE"}

// Discover returns the scripts available from dir: the scripts of the
// nearest package.json and the recipes of the nearest justfile, each found
// by walking up from dir. Inside a monorepo the package.json is the root's:
// workspace scripts are shown as the calls of the root scripts, not listed.
func Discover(dir string) ([]domain.Script, error) {
	var all []domain.Script
	var errs []error

	if path := findUp(dir, packageJSONName); path != "" {
		path = monorepoManifest(path)
		found, err := LoadPackageJSON(path)
		if err != nil {
			errs = append(errs, err)
		}
		all = append(all, found...)
	}
	if path := findUp(dir, justfileNames...); path != "" {
		found, err := LoadJustfile(path)
		if err != nil {
			errs = append(errs, err)
		}
		all = append(all, found...)
	}
	return all, errors.Join(errs...)
}

// monorepoManifest returns the root package.json of the monorepo that
// contains path, or path itself when it is not in a monorepo.
func monorepoManifest(path string) string {
	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return path
	}
	repo := newMonorepo(dir)
	if len(repo.patterns) == 0 {
		return path
	}
	if root := filepath.Join(repo.root, packageJSONName); isFile(root) {
		return root
	}
	return path
}

// findUp returns the first of names found in dir or one of its parents.
func findUp(dir string, names ...string) string {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for {
		for _, name := range names {
			path := filepath.Join(dir, name)
			if isFile(path) {
				return path
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}
