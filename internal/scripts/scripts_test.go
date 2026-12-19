package scripts

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/scripts-cli/internal/domain"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(scripts []domain.Script) []string {
	out := make([]string, len(scripts))
	for i, s := range scripts {
		out[i] = s.Name
	}
	return out
}

func TestLoadPackageJSONKeepsOrderAndLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "package.json")
	writeFile(t, path, `{
  "name": "app",
  "scripts": {
    "zeta": "echo z",
    "build": "tsc",
    "alpha": "echo a"
  }
}
`)
	got, err := LoadPackageJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"zeta", "build", "alpha"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	if got[1].Command != "tsc" || got[1].Line != 5 || got[1].Source != domain.SourcePackageJSON {
		t.Fatalf("build = %+v", got[1])
	}
	if got[1].Turbo != nil {
		t.Fatalf("expected no turbo tasks, got %+v", got[1].Turbo)
	}
}

func TestLoadPackageJSONExpandsTurbo(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), `{
  "name": "mono",
  "workspaces": ["apps/*", "packages/*"],
  "scripts": {
    "build": "turbo run build lint --filter=!docs",
    "dev": "turbo dev --filter web",
    "plain": "echo hi"
  }
}`)
	writeFile(t, filepath.Join(root, "turbo.json"), `{"tasks": {"build": {"dependsOn": ["^build"]}}}`)
	writeFile(t, filepath.Join(root, "apps/web/package.json"), `{"name": "web", "scripts": {"build": "next build", "dev": "next dev"}}`)
	writeFile(t, filepath.Join(root, "apps/docs/package.json"), `{"name": "docs", "scripts": {"build": "astro build"}}`)
	writeFile(t, filepath.Join(root, "packages/ui/package.json"), `{"name": "@acme/ui", "scripts": {"build": "tsc", "lint": "eslint ."}}`)

	got, err := LoadPackageJSON(filepath.Join(root, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	build := got[0]
	if len(build.Turbo) != 2 {
		t.Fatalf("build turbo tasks = %+v", build.Turbo)
	}
	b := build.Turbo[0]
	if b.Task != "build" || !reflect.DeepEqual(b.DependsOn, []string{"^build"}) {
		t.Fatalf("build task = %+v", b)
	}
	want := []domain.WorkspaceScript{
		{Package: "web", Path: "apps/web", Command: "next build"},
		{Package: "@acme/ui", Path: "packages/ui", Command: "tsc"},
	}
	if !reflect.DeepEqual(b.Runs, want) {
		t.Fatalf("build runs = %+v, want %+v", b.Runs, want)
	}
	if lint := build.Turbo[1]; lint.Task != "lint" || len(lint.Runs) != 1 || lint.Runs[0].Package != "@acme/ui" {
		t.Fatalf("lint task = %+v", lint)
	}

	dev := got[1].Turbo
	if len(dev) != 1 || len(dev[0].Runs) != 1 || dev[0].Runs[0].Package != "web" {
		t.Fatalf("dev turbo = %+v", dev)
	}
	if got[2].Turbo != nil {
		t.Fatalf("plain turbo = %+v", got[2].Turbo)
	}
}

func TestPnpmWorkspacePatterns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pnpm-workspace.yaml")
	writeFile(t, path, "packages:\n  - 'apps/*'\n  - \"packages/*\"\n  - '!**/test/**'\ncatalog:\n  - nope\n")
	got := pnpmWorkspacePatterns(path)
	want := []string{"apps/*", "packages/*", "!**/test/**"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("patterns = %v, want %v", got, want)
	}
}

func TestTurboCalls(t *testing.T) {
	tests := []struct {
		command string
		want    []turboCall
	}{
		{"echo hi", nil},
		{"turbo build", []turboCall{{tasks: []string{"build"}}}},
		{"bunx turbo run test --concurrency 2 -F ./apps/*", []turboCall{{tasks: []string{"test"}, filters: []string{"./apps/*"}}}},
		{"prisma generate && ./node_modules/.bin/turbo run a b -- --watch", []turboCall{{tasks: []string{"a", "b"}}}},
	}
	for _, tt := range tests {
		if got := turboCalls(tt.command); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("turboCalls(%q) = %+v, want %+v", tt.command, got, tt.want)
		}
	}
}

func TestMatchesFilters(t *testing.T) {
	ws := workspace{name: "@acme/ui", rel: "packages/ui"}
	tests := []struct {
		filters []string
		want    bool
	}{
		{nil, true},
		{[]string{"@acme/ui"}, true},
		{[]string{"@acme/*"}, true},
		{[]string{"web"}, false},
		{[]string{"!@acme/ui"}, false},
		{[]string{"./packages/*"}, true},
		{[]string{"{packages/ui}"}, true},
		{[]string{"...@acme/ui"}, true},
		{[]string{"[main...HEAD]"}, true},
	}
	for _, tt := range tests {
		if got := matchesFilters(ws, tt.filters); got != tt.want {
			t.Errorf("matchesFilters(%v) = %v, want %v", tt.filters, got, tt.want)
		}
	}
}

const sampleJustfile = `set shell := ["zsh", "-cu"]

PACKAGE := "app"
url := "http://x:1"

default:
	@just --choose

# Build the binary
build:
	go build ./...
	echo done

_hidden:
	echo private

[private]
also-hidden:
	true

[doc("Deploy it")]
[no-cd]
deploy env="prod:eu" *args: build
  echo {{env}}

  echo {{args}}

alias b := build

@quiet:
	echo shh
`

func TestParseJustfile(t *testing.T) {
	got := parseJustfile("/repo/justfile", sampleJustfile)
	if want := []string{"default", "build", "deploy", "quiet"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	build := got[1]
	if build.Description != "Build the binary" || build.Line != 10 || build.EndLine != 12 {
		t.Fatalf("build = %+v", build)
	}
	if build.Command != "go build ./...\necho done" {
		t.Fatalf("build command = %q", build.Command)
	}
	if want := []string{"# Build the binary", "build:", "\tgo build ./...", "\techo done"}; !reflect.DeepEqual(build.Definition, want) {
		t.Fatalf("build definition = %q", build.Definition)
	}
	deploy := got[2]
	if deploy.Description != "Deploy it" || !reflect.DeepEqual(deploy.Params, []string{`env="prod:eu"`, "*args"}) {
		t.Fatalf("deploy = %+v", deploy)
	}
	if deploy.Command != "echo {{env}}\n\necho {{args}}" || deploy.Dir != "/repo" {
		t.Fatalf("deploy command = %q", deploy.Command)
	}
}

func TestDiscoverWalksUp(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "justfile"), "build:\n\techo hi\n")
	writeFile(t, filepath.Join(root, "pkg/package.json"), `{"scripts": {"test": "bun test"}}`)
	sub := filepath.Join(root, "pkg/src/deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Discover(sub)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"test", "build"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	if got[0].Dir != filepath.Join(root, "pkg") || got[1].Dir != root {
		t.Fatalf("dirs = %q, %q", got[0].Dir, got[1].Dir)
	}
}

func TestRunArgs(t *testing.T) {
	pkg := domain.Script{Name: "build", Source: domain.SourcePackageJSON}
	if got := RunArgs(pkg, ""); !reflect.DeepEqual(got, []string{"bun", "run", "build"}) {
		t.Errorf("default manager = %v", got)
	}
	if got := RunArgs(pkg, "pnpm"); !reflect.DeepEqual(got, []string{"pnpm", "run", "build"}) {
		t.Errorf("pnpm = %v", got)
	}
	just := domain.Script{Name: "test", Source: domain.SourceJust, File: "/r/justfile", Dir: "/r"}
	if got := DisplayCommand(just, "bun"); got != "just test" {
		t.Errorf("just display = %q", got)
	}
}
