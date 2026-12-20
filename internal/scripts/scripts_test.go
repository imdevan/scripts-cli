package scripts

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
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
	if got[1].Calls != nil {
		t.Fatalf("expected no calls, got %+v", got[1].Calls)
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
	if len(build.Calls) != 2 {
		t.Fatalf("build calls = %+v", build.Calls)
	}
	b := build.Calls[0]
	if b.Runner != "turbo" || b.Task != "build" || !reflect.DeepEqual(b.DependsOn, []string{"^build"}) {
		t.Fatalf("build call = %+v", b)
	}
	want := []domain.NestedScript{
		{Package: "web", Path: "apps/web", Command: "next build"},
		{Package: "@acme/ui", Path: "packages/ui", Command: "tsc"},
	}
	if !reflect.DeepEqual(b.Runs, want) {
		t.Fatalf("build runs = %+v, want %+v", b.Runs, want)
	}
	if lint := build.Calls[1]; lint.Task != "lint" || len(lint.Runs) != 1 || lint.Runs[0].Package != "@acme/ui" {
		t.Fatalf("lint call = %+v", lint)
	}
	dev := got[1].Calls
	if len(dev) != 1 || len(dev[0].Runs) != 1 || dev[0].Runs[0].Package != "web" {
		t.Fatalf("dev calls = %+v", dev)
	}
	if got[2].Calls != nil {
		t.Fatalf("plain calls = %+v", got[2].Calls)
	}
}

func TestNestedPackageManagerCalls(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), `{
  "name": "mono",
  "workspaces": ["apps/*"],
  "scripts": {
    "ios": "bun run --cwd apps/native install:ios:iipro",
    "both": "bun run lint && npm run typecheck",
    "web": "pnpm --filter web dev",
    "yw": "yarn workspace native start",
    "all": "pnpm -r run lint",
    "lint": "eslint .",
    "typecheck": "tsc --noEmit",
    "loop": "bun run loop",
    "file": "bun run src/index.ts"
  }
}`)
	writeFile(t, filepath.Join(root, "apps/native/package.json"), `{
  "name": "native",
  "scripts": {
    "install:ios:iipro": "bun run prebuild && expo run:ios --device 'iPhone Pro'",
    "prebuild": "expo prebuild",
    "start": "expo start",
    "lint": "eslint src"
  }
}`)
	writeFile(t, filepath.Join(root, "apps/web/package.json"), `{"name": "web", "scripts": {"dev": "vite", "lint": "eslint ."}}`)

	got, err := LoadPackageJSON(filepath.Join(root, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]domain.Script{}
	for _, s := range got {
		byName[s.Name] = s
	}

	ios := byName["ios"].Calls
	if len(ios) != 1 || ios[0].Runner != "bun" || ios[0].Dir != "apps/native" || len(ios[0].Runs) != 1 {
		t.Fatalf("ios calls = %+v", ios)
	}
	run := ios[0].Runs[0]
	if run.Path != "apps/native" || run.Package != "native" || !strings.HasPrefix(run.Command, "bun run prebuild") {
		t.Fatalf("ios run = %+v", run)
	}
	if len(run.Calls) != 1 || run.Calls[0].Task != "prebuild" || run.Calls[0].Runs[0].Command != "expo prebuild" {
		t.Fatalf("nested calls = %+v", run.Calls)
	}

	both := byName["both"].Calls
	if len(both) != 2 || both[0].Runs[0].Command != "eslint ." || both[1].Runner != "npm" || both[1].Runs[0].Path != "." {
		t.Fatalf("both calls = %+v", both)
	}
	if web := byName["web"].Calls; len(web) != 1 || web[0].Runs[0].Command != "vite" {
		t.Fatalf("web calls = %+v", web)
	}
	if yw := byName["yw"].Calls; len(yw) != 1 || yw[0].Runs[0].Command != "expo start" {
		t.Fatalf("yw calls = %+v", yw)
	}
	if all := byName["all"].Calls; len(all) != 1 || len(all[0].Runs) != 2 || !all[0].AllWorkspaces {
		t.Fatalf("all calls = %+v", all)
	}
	if loop := byName["loop"].Calls; loop != nil {
		t.Fatalf("self call should be cut, got %+v", loop)
	}
	if file := byName["file"].Calls; file != nil {
		t.Fatalf("unresolved bun run should be dropped, got %+v", file)
	}
}

func TestNestedPackageFindsMonorepoRoot(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), `{"name": "mono", "workspaces": ["apps/*"]}`)
	writeFile(t, filepath.Join(root, "apps/a/package.json"), `{"name": "a", "scripts": {"go": "bun --filter b run hi"}}`)
	writeFile(t, filepath.Join(root, "apps/b/package.json"), `{"name": "b", "scripts": {"hi": "echo hi"}}`)
	got, err := LoadPackageJSON(filepath.Join(root, "apps/a/package.json"))
	if err != nil {
		t.Fatal(err)
	}
	calls := got[0].Calls
	if len(calls) != 1 || calls[0].Runs[0].Path != "apps/b" {
		t.Fatalf("calls = %+v", calls)
	}
}

func TestDiscoverUsesMonorepoRoot(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), `{"name": "mono", "workspaces": ["apps/*"], "scripts": {"build": "bun --filter '*' run build"}}`)
	writeFile(t, filepath.Join(root, "apps/web/package.json"), `{"name": "web", "scripts": {"build": "vite build", "dev": "vite"}}`)
	sub := filepath.Join(root, "apps/web/src")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Discover(sub)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"build"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	if got[0].Dir != root {
		t.Fatalf("dir = %q, want %q", got[0].Dir, root)
	}
	if calls := got[0].Calls; len(calls) != 1 || len(calls[0].Runs) != 1 || calls[0].Runs[0].Path != "apps/web" {
		t.Fatalf("calls = %+v", calls)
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

func TestRunnerParsing(t *testing.T) {
	tests := []struct {
		runner string
		args   string
		want   []invocation
	}{
		{"bun", "run --cwd apps/x build", []invocation{{tasks: []string{"build"}, dir: "apps/x"}}},
		{"bun", "dev", []invocation{{tasks: []string{"dev"}}}},
		{"bun", "install", nil},
		{"bun", "test", nil},
		{"bun", "--filter '*' run lint", []invocation{{tasks: []string{"lint"}, all: true, filters: []string{}}}},
		{"npm", "run build --prefix apps/x", []invocation{{tasks: []string{"build"}, dir: "apps/x"}}},
		{"npm", "-w web run dev", []invocation{{tasks: []string{"dev"}, filters: []string{"web"}}}},
		{"npm", "t", []invocation{{tasks: []string{"test"}}}},
		{"npm", "install", nil},
		{"yarn", "--cwd apps/x lint", []invocation{{tasks: []string{"lint"}, dir: "apps/x"}}},
		{"yarn", "workspace web run dev", []invocation{{tasks: []string{"dev"}, filters: []string{"web"}}}},
		{"yarn", "workspaces foreach -A --exclude docs run build", []invocation{{tasks: []string{"build"}, all: true, filters: []string{"!docs"}}}},
		{"yarn", "add react", nil},
		{"pnpm", "-C apps/x build", []invocation{{tasks: []string{"build"}, dir: "apps/x"}}},
		{"pnpm", "--filter web dev", []invocation{{tasks: []string{"dev"}, filters: []string{"web"}}}},
		{"pnpm", "-r run lint", []invocation{{tasks: []string{"lint"}, all: true}}},
		{"pnpm", "exec tsc", nil},
		{"turbo", "run test --concurrency 2 -F ./apps/*", []invocation{{tasks: []string{"test"}, filters: []string{"./apps/*"}, turbo: true}}},
		{"turbo", "a b -- --watch", []invocation{{tasks: []string{"a", "b"}, turbo: true, all: true}}},
	}
	for _, tt := range tests {
		runner, ok := runnerNamed(tt.runner)
		if !ok {
			t.Fatalf("runner %q missing", tt.runner)
		}
		if got := runner.parse(shellWords(tt.args)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s %s = %+v, want %+v", tt.runner, tt.args, got, tt.want)
		}
	}
}

func TestCommandSegments(t *testing.T) {
	got := commandSegments(`FOO=1 bun run a&&echo "x && y" | cat; (npm test)`)
	want := [][]string{{"FOO=1", "bun", "run", "a"}, {"echo", "x && y"}, {"cat"}, {"npm", "test"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("segments = %q, want %q", got, want)
	}
}

func TestRunnerNames(t *testing.T) {
	if got, want := RunnerNames(), []string{"bun", "npm", "yarn", "pnpm", "turbo"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("RunnerNames = %v, want %v", got, want)
	}
}

func TestMatchesFilters(t *testing.T) {
	p := &pkg{name: "@acme/ui", rel: "packages/ui"}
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
		if got := matchesFilters(p, tt.filters); got != tt.want {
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

// TestReadmeListsRunners keeps the README's supported runners list in step
// with Runners.
func TestReadmeListsRunners(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(data)
	for _, name := range RunnerNames() {
		if !strings.Contains(readme, "| `"+name+"` |") {
			t.Errorf("README.md supported runners table is missing %q", name)
		}
	}
}
