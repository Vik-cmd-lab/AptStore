# AptStore

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A terminal-based "App Store" for APT, inspired by LazyVim and Lazygit.

**AptStore** is a lightweight TUI package manager for Debian/Ubuntu. Browse installed packages, read their details, and install or remove them in a clean split-pane interface — no need to memorize `apt` commands.

## Features

- **Split-pane UI**: package list on the left, detailed info on the right
- **Fast filtering**: press `/` to search packages by name
- **Safe actions**: install (`i`) and remove (`r`) with a confirmation modal
- **Clean package card**: version, section, size, dependencies, and description formatted nicely
- **Adaptive TokyoNight theme**: looks good on both dark and light terminals
- **Nerd Font icons**: status indicators and field icons

## Requirements

- Linux with `apt` (Debian, Ubuntu, or derivatives)
- A terminal with a **Nerd Font** installed (e.g. [JetBrainsMono Nerd Font](https://www.nerdfonts.com/)) for icons
- `sudo` privileges for installing and removing packages
- Go 1.21+ (if building from source)

## Installation

```bash
git clone https://github.com/Vik-cmd-lab/AptStore.git
cd AptStore
go mod tidy
go build -o aptstore .
./aptstore
```

> Run as a regular user. AptStore invokes `sudo apt` internally when needed.
