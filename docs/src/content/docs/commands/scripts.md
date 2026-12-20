---
title: scripts
description: Pick and run package.json scripts and just recipes
---

Pick and run package.json scripts and just recipes

## Usage

```bash
scripts
```

## Flags

### Config

Define a config.toml file to use instead of the global one.

| Flag | Type | Description |
|------|------|-------------|
| -c, --config | string | config file path |

### Meta



| Flag | Type | Description |
|------|------|-------------|
| -v, --version | bool | print version information |

### Output

Print the scripts as a plain list instead of opening the picker.
Also the default when interactive_default = false.

| Flag | Type | Description |
|------|------|-------------|
| -l, --list | bool | print the scripts as a list instead of opening the picker |


## Available Commands


- [`completion`](/commands/completion) - Generate shell completion scripts
- [`config`](/commands/config) - View or edit configuration
- [`config-init`](/commands/config-init) - Generate a default config file

## Source

See [root.go](https://github.com/imdevan/scripts-cli/blob/main/cmd/scripts/root.go) for implementation details.
