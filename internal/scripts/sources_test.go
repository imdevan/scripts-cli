package scripts

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/scripts-cli/internal/domain"
)

func TestParseMakefile(t *testing.T) {
	content := `.PHONY: build test
VERSION := 1.0
CC ?= gcc
export GOFLAGS = -mod=mod

# Build the binary
build: deps
	go build ./...

	@echo done

test: ## Run the tests
	go test ./...

%.o: %.c
	$(CC) -c $<

deps:
	go mod download

clean install:
	rm -rf bin

test: build
debug: CFLAGS = -g
`
	got := parseMakefile("/r/Makefile", content)
	if want := []string{"build", "test", "deps", "clean", "install"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	build := got[0]
	if build.Source != domain.SourceMake || build.Description != "Build the binary" || build.Line != 7 || build.EndLine != 10 {
		t.Fatalf("build = %+v", build)
	}
	if build.Command != "go build ./...\n\n@echo done" {
		t.Fatalf("build command = %q", build.Command)
	}
	if len(build.Definition) != 5 || build.Definition[0] != "# Build the binary" {
		t.Fatalf("build definition = %q", build.Definition)
	}
	// The later prerequisite-only rule does not replace the recipe.
	if test := got[1]; test.Description != "Run the tests" || test.Command != "go test ./..." {
		t.Fatalf("test = %+v", test)
	}
	if got[3].Command != "rm -rf bin" || got[4].Command != "rm -rf bin" {
		t.Fatalf("clean/install = %+v", got[3:])
	}
}

func TestParseMakefileKeepsRecipeFromLaterRule(t *testing.T) {
	got := parseMakefile("/r/Makefile", "all: build\n\nbuild: gen\nbuild:\n\tgo build\n")
	if len(got) != 2 || got[1].Name != "build" || got[1].Command != "go build" || got[1].Line != 4 {
		t.Fatalf("got %+v", got)
	}
}

func TestParseTaskfile(t *testing.T) {
	content := `version: '3'

vars:
  NAME: app

tasks:
  build:
    desc: Build the app
    cmds:
      - go build ./...
      - cmd: echo built
      - task: lint

  lint: golangci-lint run

  _helper:
    internal: true
    cmds: [echo hidden]

  fmt:
    summary: |
      Format the code.
      Long summary.
    cmd: gofmt -w .

  # trailing comment
includes:
  docs: ./docs
`
	got, err := parseTaskfile("/r/Taskfile.yml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"build", "lint", "fmt"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	build := got[0]
	if build.Description != "Build the app" || build.Command != "go build ./...\necho built\ntask lint" {
		t.Fatalf("build = %+v", build)
	}
	if build.Line != 7 || build.EndLine != 12 || len(build.Definition) != 6 {
		t.Fatalf("build lines = %d-%d %q", build.Line, build.EndLine, build.Definition)
	}
	if got[1].Command != "golangci-lint run" {
		t.Fatalf("lint = %+v", got[1])
	}
	fmt := got[2]
	if fmt.Description != "Format the code." || fmt.Command != "gofmt -w ." || fmt.EndLine != 24 {
		t.Fatalf("fmt = %+v", fmt)
	}
}

func TestLoadMoonProject(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".moon", "workspace.yml"), "projects:\n  - 'apps/*'\n")
	writeFile(t, filepath.Join(root, ".moon", "tasks.yml"), `tasks:
  lint:
    command: eslint .
  build:
    command: global-build
`)
	project := filepath.Join(root, "apps", "web")
	writeFile(t, filepath.Join(project, "moon.yml"), `language: typescript

tasks:
  build:
    description: Build the web app
    command: vite build
    args: [--mode, production]
    deps: ['~:gen']
  gen:
    script: 'bun run gen && echo ok'
  secret:
    command: echo
    options:
      internal: true
`)
	got, err := LoadMoonProject(filepath.Join(project, "moon.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"build", "gen", "lint"}; !reflect.DeepEqual(names(got), want) {
		t.Fatalf("names = %v, want %v", names(got), want)
	}
	build := got[0]
	if build.Project != "web" || build.Description != "Build the web app" ||
		build.Command != "vite build --mode production\n# deps: ~:gen" || build.Line != 4 {
		t.Fatalf("build = %+v", build)
	}
	if got[1].Command != "bun run gen && echo ok" {
		t.Fatalf("gen = %+v", got[1])
	}
	lint := got[2]
	if lint.Dir != project || lint.Project != "web" || lint.File != filepath.Join(root, ".moon", "tasks.yml") {
		t.Fatalf("lint = %+v", lint)
	}
	if args := RunArgs(build, ""); !reflect.DeepEqual(args, []string{"moon", "run", "web:build"}) {
		t.Fatalf("RunArgs = %v", args)
	}
}

func TestLoadMoonProjectUsesID(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "moon.yml"), "id: site\ntasks:\n  dev:\n    command: vite\n")
	got, err := LoadMoonProject(filepath.Join(dir, "moon.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Project != "site" {
		t.Fatalf("got %+v", got)
	}
}

func TestDiscoverAllSources(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), `{"scripts": {"dev": "vite"}}`)
	writeFile(t, filepath.Join(root, "justfile"), "fmt:\n    gofmt -w .\n")
	writeFile(t, filepath.Join(root, "Makefile"), "build:\n\tgo build\n")
	writeFile(t, filepath.Join(root, "Taskfile.yml"), "version: '3'\ntasks:\n  lint: golangci-lint run\n")
	writeFile(t, filepath.Join(root, "moon.yml"), "tasks:\n  check:\n    command: tsc\n")
	sub := filepath.Join(root, "src")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Discover(sub)
	if err != nil {
		t.Fatal(err)
	}
	var sources []domain.ScriptSource
	for _, s := range got {
		sources = append(sources, s.Source)
	}
	want := []domain.ScriptSource{domain.SourcePackageJSON, domain.SourceJust, domain.SourceMake, domain.SourceTask, domain.SourceMoon}
	if !reflect.DeepEqual(sources, want) {
		t.Fatalf("sources = %v, want %v", sources, want)
	}
}

func TestRunArgsTaskRunners(t *testing.T) {
	cases := []struct {
		script  domain.Script
		args    []string
		display string
	}{
		{domain.Script{Name: "build", Source: domain.SourceMake, File: "/r/Makefile", Dir: "/r"},
			[]string{"make", "--no-print-directory", "-C", "/r", "-f", "/r/Makefile", "build"}, "make build"},
		{domain.Script{Name: "lint", Source: domain.SourceTask, File: "/r/Taskfile.yml", Dir: "/r"},
			[]string{"task", "--taskfile", "/r/Taskfile.yml", "lint"}, "task lint"},
		{domain.Script{Name: "check", Source: domain.SourceMoon, Project: "web"},
			[]string{"moon", "run", "web:check"}, "moon run web:check"},
	}
	for _, c := range cases {
		if got := RunArgs(c.script, ""); !reflect.DeepEqual(got, c.args) {
			t.Errorf("RunArgs(%s) = %v, want %v", c.script.Source, got, c.args)
		}
		if got := DisplayCommand(c.script, ""); got != c.display {
			t.Errorf("DisplayCommand(%s) = %q, want %q", c.script.Source, got, c.display)
		}
	}
}
