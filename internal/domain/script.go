package domain

// ScriptSource identifies the kind of file a script was read from.
type ScriptSource string

const (
	// SourcePackageJSON is a "scripts" entry in a package.json file.
	SourcePackageJSON ScriptSource = "package.json"
	// SourceJust is a recipe in a justfile.
	SourceJust ScriptSource = "just"
	// SourceMake is a target in a Makefile.
	SourceMake ScriptSource = "make"
	// SourceTask is a task in a Taskfile (go-task).
	SourceTask ScriptSource = "task"
	// SourceMoon is a task in a moon project's moon.yml.
	SourceMoon ScriptSource = "moon"
	// SourceMise is a task in a mise config file or a mise file task.
	SourceMise ScriptSource = "mise"
)

// Script is one runnable entry: a package.json script, a just recipe, a
// make target, or a task (go-task, moon, mise).
type Script struct {
	// Name is what the user picks and what is passed to the runner.
	Name string
	// Source is the kind of file the script came from.
	Source ScriptSource
	// Command is the script's one-line command (package.json) or the
	// recipe / target / task body joined with newlines.
	Command string
	// Description is a short summary (the recipe's doc comment).
	Description string
	// Params are the recipe's parameters as written (just only).
	Params []string
	// Dir is the directory the defining file lives in.
	Dir string
	// Project is the moon project id the task belongs to (moon only).
	Project string
	// File is the path of the defining file.
	File string
	// Line and EndLine are the 1-indexed lines of the definition in File.
	Line, EndLine int
	// Definition is the definition as written in File (doc comments,
	// attributes, header, and body).
	Definition []string
	// Calls are the other scripts this script runs (package.json only):
	// `bun run --cwd apps/web build`, `pnpm --filter ui lint`, `turbo build`.
	Calls []ScriptCall
}

// ScriptCall is one script invocation found inside another script's
// command, and the scripts it resolves to.
type ScriptCall struct {
	// Runner is the program that runs the script: bun, npm, yarn, pnpm, turbo.
	Runner string
	// Task is the script name being run.
	Task string
	// Dir is the --cwd / --prefix / -C directory, as written.
	Dir string
	// Filters are the workspace filters (--filter, -w, yarn workspace).
	Filters []string
	// AllWorkspaces is set when the call runs in every workspace
	// (pnpm -r, npm -ws, yarn workspaces foreach, turbo without filters).
	AllWorkspaces bool
	// DependsOn is the task's dependsOn list from turbo.json (turbo only).
	DependsOn []string
	// Runs are the scripts the call resolves to, one per package.
	Runs []NestedScript
}

// NestedScript is a script in one package that a ScriptCall runs.
type NestedScript struct {
	// Package is the package.json name.
	Package string
	// Path is the package directory relative to the monorepo root ("."
	// for the root itself).
	Path string
	// Command is the script's command.
	Command string
	// Calls are the scripts this script runs in turn.
	Calls []ScriptCall
}
