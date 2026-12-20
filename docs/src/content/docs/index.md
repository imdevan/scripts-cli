---
title: scripts
description: Pick and run the scripts of the current package: package.json scripts and justfile recipes, with fuzzy search and a preview of what each one runs, including the scripts each one calls (bun, npm, yarn, pnpm, turbo).
---


Easily see and run your scripts/tasks/recipes/etc, with fuzzy search and a preview of what each one runs.

Like `just --choose`, for all of the things! 

## Features

- One inline picker for `package.json` scripts and `justfile` recipes
- fzf-style fuzzy search; matched characters are highlighted and the best match is selected
- Split view: scripts on the left, what the selected one runs on the right
  - just recipes are shown as written, with their doc comment and line numbers
  - package.json scripts show their command, plus the scripts it calls, nested: `bun run --cwd apps/native ios`, `pnpm --filter web dev`, `yarn workspace web build`, `turbo build` (every workspace's `build`), and so on, recursively
- Runs the script in the foreground with your terminal attached and exits with its exit code
- Inline Bubble Tea UI (no full-screen takeover)
- Configurable package manager, default focus, list density, and colors

## Usage

```bash
scripts                         # Pick a script from the current package and run it
scripts --config ./my.toml      # Use a specific config file
scripts config                  # View or edit configuration
scripts config init             # Generate default config file
scripts completion zsh          # Generate shell completion scripts
```

`scripts` looks for the nearest `package.json` and the nearest `justfile` (`justfile`, `Justfile`, `.justfile`), walking up from the current directory, and lists both.

- package.json scripts run with `<js_package_manager> run <name>` (default `bun run <name>`) in the package's directory.
- just recipes run with `just <name>`. Private recipes (`_name` or `[private]`) are hidden; `[doc("...")]` and the comment above a recipe are used as its description.

### Nested scripts

When a package.json script runs another script, the preview shows that script's command too, nested below it, and follows its own calls in turn (up to 4 levels; cycles are cut). For example:

```
"ios": "bun run --cwd apps/native install:ios:iipro"

bun install:ios:iipro · cwd apps/native
└─ apps/native · native
   bun run prebuild && expo run:ios --device 'iPhone 15 Pro'
   bun prebuild
   └─ apps/native · native
      expo prebuild --clean
```

Calls are resolved to the package they target: a directory (`--cwd`, `--prefix`, `-C`), workspace filters (`--filter`, `-w`, `yarn workspace`), all workspaces (`-r`, `-ws`, `yarn workspaces foreach`, `turbo` without `--filter`), or the same package. Workspaces come from the monorepo root's package.json `workspaces` (array or `{ "packages": [...] }`) or `pnpm-workspace.yaml`; the root is found by walking up, so this also works from inside a workspace. Filters match package names, globs, and `./path` / `{path}`; `!` excludes. Package manager calls that match no script (`bun run src/index.ts`, `bun install`) are not shown; turbo tasks always are, with turbo.json `dependsOn`.

### Supported runners

Script calls made with these runners are followed. To add one, add it to `Runners` in `internal/scripts/runners.go` (and to this list; a test checks).

| Runner | Recognized calls |
|--------|------------------|
| `bun` | `bun run <script>`, `bun <script>`, `bun run --cwd <dir> <script>`, `bun --filter <pkg> run <script>` |
| `npm` | `npm run <script>` (`run-script`), `npm test\|start\|stop\|restart`, `npm --prefix <dir> run <script>`, `npm -w <workspace> run <script>`, `npm run <script> -ws` |
| `yarn` | `yarn <script>`, `yarn run <script>`, `yarn --cwd <dir> <script>`, `yarn workspace <pkg> <script>`, `yarn workspaces foreach -A run <script>` |
| `pnpm` | `pnpm <script>`, `pnpm run <script>`, `pnpm -C <dir> <script>`, `pnpm --filter <pkg> <script>`, `pnpm -r run <script>` |
| `turbo` | `turbo <task...>`, `turbo run <task...> --filter <pkg>` (also via `npx`/`bunx`/`pnpm`) |

`js_package_manager` (the runner used to start a picked package.json script) can be any of the package managers above.

### Keys

The picker opens with the search focused (see `default_focus`).

| Key | Search focused | List focused |
|-----|----------------|--------------|
| `enter` | Run the selected script (the best match while searching) | Run the selected script |
| `esc` / `tab` | Focus the list | Focus the search |
| `↑` / `↓` (`ctrl+p` / `ctrl+n`) | Move the selection | Move the selection |
| `j` / `k` | Typed into the search | Move the selection |
| `h` / `l`, `←` / `→` | Edit the search | Previous / next page |
| `g` / `G` | Typed into the search | First / last script |
| `/` | Typed into the search | Focus the search |
| `J` / `K`, `ctrl+d` / `ctrl+u` | | Scroll the preview |
| `shift+↑` / `shift+↓` | Scroll the preview | Scroll the preview |
| `?` | | More help |
| `c` / `y` | Typed into the search | Copy the selected script to the clipboard (see `copy_with_package_manager`, `close_on_copy`) |
| `o` | Typed into the search | Open the selected script's file at its line in `editor`; the picker resumes when the editor exits |
| `q` | Typed into the search | Quit |
| `ctrl+c` | Quit | Quit |

The preview is shown side by side when the terminal is at least 80 columns wide.

## Configuration

Configuration is stored at `$XDG_CONFIG_HOME/scripts/config.toml` (typically `~/.config/scripts/config.toml`); a project-local `.scripts/config.toml` overrides it.

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `js_package_manager` | string | `bun` | Package manager that runs package.json scripts (`<manager> run <script>`) |
| `copy_with_package_manager` | bool | `true` | `c` or `y` copies the full command (`bun run <script>`, `just <recipe>`); `false` copies only the name |
| `close_on_copy` | bool | `true` | Close the picker after `c` or `y` copies a script |
| `default_focus` | string | `search` | Where keys go when the picker opens: `search` or `list` |
| `list_spacing` | string | `compact` | List density: `compact` (name only), `tight` (name + description), `space` (with spacing) |
| `editor` | string | `nvim` | Editor opened by `scripts config` and by `o` in the picker |
| `headings`, `primary`, `secondary`, `text`, `text_highlight`, `description_highlight`, `tags`, `flags`, `muted`, `border` | string | | Theme colors |
| `match` | string | `03` | Color of the characters matched by the search |

Colors accept named values, terminal palette indices, or hex strings (e.g. `7`, `"#ff8800"`).

See `CONFIG.md` for the full reference or `example-config.toml` for a ready-to-copy example.

## Installation

See `INSTALL.md` for installation options.

## Requirements

- [Go](https://go.dev/) to build.
- [Just](https://just.systems/) to run justfile recipes (and this repo's own recipes).
- The package manager set in `js_package_manager` (default [Bun](https://bun.sh/)) to run package.json scripts.

## Architecture

```
.
├── cmd/scripts/                # CLI commands
│   ├── main.go                 # Binary entry point, exit codes
│   ├── root.go                 # Discovers scripts, runs the picker, runs the choice
│   ├── config.go               # `config` subcommand
│   ├── config_init.go          # `config init` subcommand
│   └── completion.go           # Shell completion subcommand
│
└── internal/
    ├── package/package.toml    # Project metadata (run `just sync` after editing)
    ├── config/                 # Loads config.toml (defaults < global < local)
    ├── domain/                 # Config and Script types
    ├── scripts/                # Script discovery and running
    │   ├── discover.go         # Finds the nearest package.json and justfile
    │   ├── packagejson.go      # package.json scripts, in file order
    │   ├── runners.go          # Supported runners (bun, npm, yarn, pnpm, turbo) and their call parsers
    │   ├── calls.go            # Resolves script calls to nested scripts, recursively
    │   ├── workspace.go        # Monorepo root, workspaces, filters, turbo.json
    │   ├── justfile.go         # justfile recipe parser
    │   └── run.go              # Runs a script with the terminal attached
    ├── ui/                     # Bubble Tea components
    │   ├── script_picker.go    # Search + list + preview picker
    │   ├── script_list.go      # List items and the match-highlighting delegate
    │   ├── script_preview.go   # Recipe / turbo preview pane
    │   ├── split.go            # Two-pane layout
    │   ├── tokens.go           # Layout, glyph, and text tokens
    │   ├── styles.go           # Styles derived from the theme
    │   └── theme.go            # Colors from config
    ├── adapters/               # Editor, tty, clipboard, shell helpers
    └── utils/                  # XDG paths, display paths
```

## Development

```bash
just build           # Build the binary to bin/scripts
just build-run       # Build and run
just test            # Run all tests
just install         # Install to /usr/local/bin
just sync            # Sync names and paths from internal/package/package.toml
just docs-dev        # Generate docs and start the docs dev server (bun)
```

