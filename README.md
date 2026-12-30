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

## Screenshots
<img width="1920" height="1048" alt="AptStore, black theme" src="https://github.com/user-attachments/assets/2a7bf9aa-abf1-4e08-b97a-80ef9915bf3b" />


## Keybindings

### Main screen

| Key | Action |
|---|---|
| `j` / `↓`, `k` / `↑` | Move selection in package list |
| `/` | Start filtering packages by name |
| a | All/installed toggle |
| `Enter` | Apply filter |
| `Esc` | Clear filter / cancel modal |
| `Tab` | Switch focus between package list and info pane |
| `i` | Request install for selected package |
| `r` | Request removal for selected package |
| `q` / `Ctrl+C` | Quit |

### Info pane (when focused with `Tab`)

| Key | Action |
|---|---|
| `j` / `↓`, `k` / `↑` | Scroll line by line |
| `f` / `Space` / `PgDn` | Scroll page down |
| `b` / `PgUp` | Scroll page up |
| `d` / `Ctrl+D` | Scroll half-page down |
| `u` / `Ctrl+U` | Scroll half-page up |

### Confirmation modal

| Key | Action |
|---|---|
| `y` / `Y` / `Enter` | Confirm install or removal |
| `n` / `N` / `Esc` | Cancel and return to list |
| `Ctrl+C` | Quit |_

## Roadmap

- [x] Browse installed packages
- [x] Package detail view with Nerd Font icons
- [x] Install / remove with confirmation modal
- [x] Adaptive TokyoNight styling and status footer
- [x] Browse all available APT packages (toggle installed/all)
- [ ] Help overlay (`?`) with all keybindings
- [ ] Manual list refresh
- [ ] Improved performance for large package lists (~80k packages)
- [ ] Prebuilt binaries via GitHub Releases

## License

MIT — see [LICENSE](LICENSE).
