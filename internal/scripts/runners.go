package scripts

import "strings"

// Runner is a program whose script invocations are followed into the
// scripts they run. Add new package managers and task runners here.
type Runner struct {
	// Name is the executable name, e.g. "bun".
	Name string
	// Forms are the invocations recognized, for documentation.
	Forms []string
	parse func(args []string) []invocation
}

// invocation is one parsed call: run tasks in the selected packages.
type invocation struct {
	tasks []string
	// dir is a --cwd / --prefix / -C directory, relative to the caller.
	dir string
	// filters select workspaces by name, glob, or path.
	filters []string
	// all selects every workspace.
	all bool
	// root selects the monorepo root package.
	root bool
	// turbo marks turbo tasks: dependsOn is read and unresolved tasks shown.
	turbo bool
}

// Runners is the list of supported runners, in documentation order.
var Runners = []Runner{
	{
		Name:  "bun",
		Forms: []string{"bun run <script>", "bun <script>", "bun run --cwd <dir> <script>", "bun --filter <pkg> run <script>"},
		parse: parseBun,
	},
	{
		Name:  "npm",
		Forms: []string{"npm run <script>", "npm test|start|stop|restart", "npm --prefix <dir> run <script>", "npm -w <workspace> run <script>", "npm run <script> -ws"},
		parse: parseNpm,
	},
	{
		Name:  "yarn",
		Forms: []string{"yarn <script>", "yarn run <script>", "yarn --cwd <dir> <script>", "yarn workspace <pkg> <script>", "yarn workspaces foreach -A run <script>"},
		parse: parseYarn,
	},
	{
		Name:  "pnpm",
		Forms: []string{"pnpm <script>", "pnpm run <script>", "pnpm -C <dir> <script>", "pnpm --filter <pkg> <script>", "pnpm -r run <script>"},
		parse: parsePnpm,
	},
	{
		Name:  "turbo",
		Forms: []string{"turbo <task...>", "turbo run <task...> --filter <pkg>"},
		parse: parseTurbo,
	},
}

// RunnerNames returns the names of the supported runners.
func RunnerNames() []string {
	names := make([]string, len(Runners))
	for i, r := range Runners {
		names[i] = r.Name
	}
	return names
}

func runnerNamed(name string) (Runner, bool) {
	for _, r := range Runners {
		if r.Name == name {
			return r, true
		}
	}
	return Runner{}, false
}

// set builds a lookup set.
func set(values ...string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

// flag is a parsed option and its value ("" for boolean flags).
type flag struct {
	name  string
	value string
}

// scanArgs splits args into positionals and flags. Flags in valueFlags
// take the next argument as their value unless written --flag=value.
// Scanning stops at "--".
func scanArgs(args []string, valueFlags map[string]bool) (positional []string, flags []flag) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positional = append(positional, arg)
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if !hasValue && valueFlags[name] && i+1 < len(args) {
			i++
			value = args[i]
		}
		flags = append(flags, flag{name: name, value: value})
	}
	return positional, flags
}

// scriptShorthands are lifecycle scripts runnable without "run".
var scriptShorthands = map[string]string{
	"test": "test", "t": "test", "tst": "test",
	"start": "start", "stop": "stop", "restart": "restart",
}

// taskFrom returns the script named by positionals: after a run command,
// a lifecycle shorthand, or (when bareScripts) any non-builtin command.
func taskFrom(positional []string, runCommands, builtins map[string]bool, bareScripts bool) (string, bool) {
	if len(positional) == 0 {
		return "", false
	}
	first := positional[0]
	if runCommands[first] {
		if len(positional) < 2 {
			return "", false
		}
		return positional[1], true
	}
	if script, ok := scriptShorthands[first]; ok && !builtins[first] {
		return script, true
	}
	if bareScripts && !builtins[first] {
		return first, true
	}
	return "", false
}

var (
	bunValueFlags = set("--cwd", "--filter", "-F", "--env-file", "--preload", "-r", "--config", "-c", "--elide-lines", "--shell")
	bunBuiltins   = set("install", "i", "add", "a", "remove", "rm", "update", "outdated", "link", "unlink", "pm",
		"x", "exec", "build", "test", "init", "create", "upgrade", "publish", "patch", "patch-commit", "audit", "info", "repl")
)

func parseBun(args []string) []invocation {
	positional, flags := scanArgs(args, bunValueFlags)
	task, ok := taskFrom(positional, set("run"), bunBuiltins, true)
	if !ok {
		return nil
	}
	inv := invocation{tasks: []string{task}}
	for _, f := range flags {
		switch f.name {
		case "--cwd":
			inv.dir = f.value
		case "--filter", "-F":
			inv.filters = append(inv.filters, f.value)
		case "--workspaces":
			inv.all = true
		}
	}
	return []invocation{normalizeAll(inv)}
}

var (
	npmValueFlags = set("--prefix", "-C", "-w", "--workspace", "--loglevel", "--userconfig", "--cache", "--script-shell")
	npmRun        = set("run", "run-script", "rum", "urn")
)

func parseNpm(args []string) []invocation {
	positional, flags := scanArgs(args, npmValueFlags)
	task, ok := taskFrom(positional, npmRun, nil, false)
	if !ok {
		return nil
	}
	inv := invocation{tasks: []string{task}}
	for _, f := range flags {
		switch f.name {
		case "--prefix", "-C":
			inv.dir = f.value
		case "-w", "--workspace":
			inv.filters = append(inv.filters, f.value)
		case "-ws", "--workspaces":
			inv.all = true
		}
	}
	return []invocation{inv}
}

var (
	yarnValueFlags    = set("--cwd")
	yarnForeachValues = set("--include", "--exclude", "--from", "-j", "--jobs", "--since")
	yarnBuiltins      = set("install", "add", "remove", "up", "upgrade", "init", "dlx", "exec", "info", "why", "link",
		"unlink", "pack", "publish", "config", "cache", "set", "plugin", "version", "workspaces", "workspace", "npm",
		"node", "bin", "constraints", "dedupe", "explain", "patch", "patch-commit", "rebuild", "search", "stage",
		"unplug", "global", "create", "import", "outdated", "audit", "login", "logout", "list", "licenses", "help")
)

func parseYarn(args []string) []invocation {
	positional, flags := scanArgs(args, yarnValueFlags)
	if len(positional) >= 2 && positional[0] == "workspace" {
		rest := afterPositional(args, positional[1])
		invs := parseYarn(rest)
		for i := range invs {
			invs[i].filters = append(invs[i].filters, positional[1])
		}
		return invs
	}
	if len(positional) >= 2 && positional[0] == "workspaces" && positional[1] == "foreach" {
		return parseYarnForeach(afterPositional(args, "foreach"))
	}
	task, ok := taskFrom(positional, set("run"), yarnBuiltins, true)
	if !ok {
		return nil
	}
	inv := invocation{tasks: []string{task}}
	for _, f := range flags {
		if f.name == "--cwd" {
			inv.dir = f.value
		}
	}
	return []invocation{inv}
}

func parseYarnForeach(args []string) []invocation {
	positional, flags := scanArgs(args, yarnForeachValues)
	task, ok := taskFrom(positional, set("run"), yarnBuiltins, true)
	if !ok {
		return nil
	}
	inv := invocation{tasks: []string{task}, all: true}
	for _, f := range flags {
		switch f.name {
		case "--include":
			inv.filters = append(inv.filters, f.value)
		case "--exclude":
			inv.filters = append(inv.filters, "!"+f.value)
		}
	}
	return []invocation{inv}
}

// afterPositional returns the args after the first occurrence of word.
func afterPositional(args []string, word string) []string {
	for i, a := range args {
		if a == word {
			return args[i+1:]
		}
	}
	return nil
}

var (
	pnpmValueFlags = set("-C", "--dir", "--filter", "-F", "--filter-prod", "--workspace-concurrency", "--reporter", "--loglevel", "--test-pattern", "--changed-files-ignore-pattern")
	pnpmRun        = set("run", "run-script")
	pnpmBuiltins   = set("install", "i", "add", "remove", "rm", "uninstall", "update", "up", "upgrade", "exec", "dlx",
		"create", "init", "link", "ln", "unlink", "publish", "pack", "store", "why", "list", "ls", "outdated", "audit",
		"import", "rebuild", "rb", "prune", "fetch", "patch", "patch-commit", "patch-remove", "deploy", "env", "setup",
		"root", "bin", "config", "c", "server", "licenses", "doctor", "install-test", "it", "dedupe", "self-update", "cat-file", "cat-index", "find-hash", "approve-builds", "ignored-builds")
)

func parsePnpm(args []string) []invocation {
	positional, flags := scanArgs(args, pnpmValueFlags)
	task, ok := taskFrom(positional, pnpmRun, pnpmBuiltins, true)
	if !ok {
		return nil
	}
	inv := invocation{tasks: []string{task}}
	for _, f := range flags {
		switch f.name {
		case "-C", "--dir":
			inv.dir = f.value
		case "--filter", "-F", "--filter-prod":
			inv.filters = append(inv.filters, f.value)
		case "-r", "--recursive":
			inv.all = true
		case "-w", "--workspace-root":
			inv.root = true
		}
	}
	return []invocation{normalizeAll(inv)}
}

var turboValueFlags = set("--filter", "-F", "--concurrency", "--cache-dir", "--log-order", "--output-logs", "--env-mode",
	"--ui", "--graph", "--summarize", "--cache", "--log-prefix", "--profile", "--affected-base")

func parseTurbo(args []string) []invocation {
	positional, flags := scanArgs(args, turboValueFlags)
	if len(positional) > 0 && positional[0] == "run" {
		positional = positional[1:]
	}
	if len(positional) == 0 {
		return nil
	}
	inv := invocation{tasks: positional, turbo: true}
	for _, f := range flags {
		if f.name == "--filter" || f.name == "-F" {
			inv.filters = append(inv.filters, f.value)
		}
	}
	inv.all = len(inv.filters) == 0
	return []invocation{inv}
}

// normalizeAll turns a "*" filter into all workspaces.
func normalizeAll(inv invocation) invocation {
	kept := inv.filters[:0]
	for _, f := range inv.filters {
		if f == "*" || f == "**" {
			inv.all = true
			continue
		}
		kept = append(kept, f)
	}
	inv.filters = kept
	return inv
}
