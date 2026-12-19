---
title: completion
description: Generate shell completion scripts
---

Examples:
  scripts completion bash > /etc/bash_completion.d/scripts
  scripts completion zsh > ~/.zsh/completion/_scripts
  scripts completion fish > ~/.config/fish/completions/scripts.fish
  scripts completion powershell > scripts.ps1

## Usage

```bash
scripts completion [bash|zsh|fish|powershell]
```

## Source

See [completion.go](https://github.com/imdevan/scripts-cli/blob/main/cmd/scripts/completion.go) for implementation details.
