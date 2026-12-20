---
title: Configuration
description: Configuration options for scripts
---


Configuration file location: `$XDG_CONFIG_HOME/scripts/config.toml` (typically `~/.config/scripts/config.toml`).
A project-local `.scripts/config.toml` overrides the global file.

## Configuration Options

### General Settings

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `editor` | string | `nvim` | Editor used by `scripts config` and by `o` in the picker |
| `interactive_default` | bool | `true` | `true` opens the picker; `false` prints the scripts as a list (like `--list`) |

### Scripts

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `js_package_manager` | string | `bun` | Package manager that runs package.json scripts (`<manager> run <script>`), e.g. `bun`, `npm`, `pnpm`, `yarn` (see Supported runners in the README) |
| `copy_with_package_manager` | bool | `true` | `c` or `y` copies the full command (`bun run <script>`, `npm run <script>`, `just <recipe>`, `make <target>`, `task <name>`, `moon run <project>:<task>`, `mise run <name>`); `false` copies only the script name |
| `close_on_copy` | bool | `true` | Close the picker after `c` or `y` copies a script |

### Display Settings

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `default_focus` | string | `search` | Where keys go when the picker opens: `search` (type to filter) or `list` (hjkl/arrow keys navigate) |
| `list_spacing` | string | `compact` | List item spacing: `compact` (name only), `tight` (name + description), `space` (name + description, with spacing) |

### Colors

Colors support named, numeric, or hex values (e.g., `7`, `13`, `"#ff8800"`).

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `headings` | string | `15` | Script name in the preview |
| `primary` | string | `02` | Cursor, turbo tasks, marked recipe line |
| `secondary` | string | `06` | Active search prompt, workspace paths, key help |
| `text` | string | `07` | Text color |
| `text_highlight` | string | `06` | Selected script name |
| `description_highlight` | string | `05` | Selected script description |
| `tags` | string | `13` | `just` badge |
| `flags` | string | `12` | Package manager badge |
| `muted` | string | `08` | Muted text color |
| `border` | string | `08` | Pane borders |
| `match` | string | `03` | Characters matched by the search |

## Example Configuration

```toml
# General
editor = "nvim"

# CLI behavior
interactive_default = true

# Scripts
# Package manager that runs package.json scripts (<manager> run <script>): bun, npm, pnpm, yarn, ...
js_package_manager = "bun"
# c or y copies the selected script: true copies the full command (bun run <script>, just <recipe>, make <target>, ...), false only the name
copy_with_package_manager = true
# close the picker after copying a script
close_on_copy = true

# UI
# default_focus options: search (type to filter right away), list (hjkl/arrow keys navigate)
default_focus = "search"
# list_spacing options: compact (default, name only), tight (name + description), space (name + description, with spacing)
list_spacing = "compact"

# Colors
# Colors support named, numeric, or hex values (ex: 7, 13, "#ff8800").
headings = "15"
primary = "02"
secondary = "06"
text = "07"
text_highlight = "06"
description_highlight = "05"
tags = "13"
flags = "12"
muted = "08"
border = "08"
# match colors the characters matched by the search
match = "03"
```

## Initializing Configuration

To create a new configuration file with default values:

```bash
scripts config init
```

To overwrite an existing configuration:

```bash
scripts config init --force
```

To create and immediately open in your editor:

```bash
scripts config init --editor
```

## Editing Configuration

```bash
scripts config
```

This opens the config file in your configured editor.

