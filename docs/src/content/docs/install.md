---
title: Installation
description: Installation instructions for scripts
---


`scripts` is set up to be released to Homebrew, the AUR, and GitHub releases with `just release` / `just publish`.

## Homebrew
```bash
brew install imdevan/scripts-cli/scripts
```

## Arch (AUR)
```bash
yay -S scripts
```

## GitHub Release

Download the latest binary for your platform from the [releases page](https://github.com/imdevan/scripts-cli/releases).

```bash
# Linux (amd64)
curl -L https://github.com/imdevan/scripts-cli/releases/latest/download/scripts-linux-amd64.tar.gz | tar -xz
sudo mv scripts-linux-amd64 /usr/local/bin/scripts
```

```bash
# macOS (Apple Silicon)
curl -L https://github.com/imdevan/scripts-cli/releases/latest/download/scripts-darwin-arm64.tar.gz | tar -xz
sudo mv scripts-darwin-arm64 /usr/local/bin/scripts
```

```bash
# macOS (Intel)
curl -L https://github.com/imdevan/scripts-cli/releases/latest/download/scripts-darwin-amd64.tar.gz | tar -xz
sudo mv scripts-darwin-amd64 /usr/local/bin/scripts
```

## Manual
```bash
gh repo clone imdevan/scripts-cli
cd scripts-cli
just build
sudo just install
```

