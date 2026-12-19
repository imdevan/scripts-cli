package domain

// ScriptSource identifies the kind of file a script was read from.
type ScriptSource string

const (
	// SourcePackageJSON is a "scripts" entry in a package.json file.
	SourcePackageJSON ScriptSource = "package.json"
	// SourceJust is a recipe in a justfile.
	SourceJust ScriptSource = "just"
)

// Script is one runnable entry: a package.json script or a just recipe.
type Script struct {
	// Name is what the user picks and what is passed to the runner.
	Name string
	// Source is the kind of file the script came from.
	Source ScriptSource
	// Command is the script's one-line command (package.json) or the
	// recipe's body joined with newlines (just).
	Command string
	// Description is a short summary (the recipe's doc comment).
	Description string
	// Params are the recipe's parameters as written (just only).
	Params []string
	// Dir is the directory the defining file lives in.
	Dir string
	// File is the path of the defining file.
	File string
	// Line and EndLine are the 1-indexed lines of the definition in File.
	Line, EndLine int
	// Definition is the definition as written in File (doc comments,
	// attributes, header, and body).
	Definition []string
	// Turbo lists the workspace scripts each turbo task in Command runs.
	Turbo []TurboTask
}

// TurboTask is one task passed to `turbo run` and the workspace scripts
// it resolves to.
type TurboTask struct {
	// Task is the script name turbo runs in each workspace.
	Task string
	// DependsOn is the task's dependsOn list from turbo.json.
	DependsOn []string
	// Filters are the --filter values that limit which workspaces run.
	Filters []string
	// Runs are the workspace scripts the task runs.
	Runs []WorkspaceScript
}

// WorkspaceScript is a script in one workspace of a monorepo.
type WorkspaceScript struct {
	// Package is the workspace's package.json name.
	Package string
	// Path is the workspace directory relative to the repo root.
	Path string
	// Command is the workspace's script command.
	Command string
}
