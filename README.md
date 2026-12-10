# SSH Tunnel Manager

A lightweight cross-platform desktop app for managing SSH port-forwarding tunnels. Built with Go and Wails v2 (WebView2).

![SSH Tunnel Manager](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue)
![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8)
![License](https://img.shields.io/badge/license-MIT-green)

## Windows Quick Start

**Requirements**: Go 1.21+, Node.js 18+, npm

```powershell
# 1. Install Wails CLI (one-time)
go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1

# 2. Install frontend dependencies
cd frontend
npm install
cd ..

# 3. Development mode (live reload)
wails dev

# 4. Build release .exe
wails build
# Output: build\bin\sshtunnel.exe
```

## Features

- **Multiple Tunnels**: Manage multiple SSH tunnels simultaneously
- **Forwarding Types**:
  - Local forwarding (-L): Forward local port to remote host
  - Remote forwarding (-R): Forward remote port to local host
  - Dynamic SOCKS5 (-D): Create a SOCKS5 proxy
- **Authentication**: Password, SSH key (with passphrase), or ssh-agent
- **Jump Host Support**: Connect through bastion/jump hosts
- **Port Presets**: Quick setup for common services (PostgreSQL, MySQL, Redis, etc.)
- **Monitoring**: Real-time stats per tunnel:
  - Connection status (connected/connecting/error/stopped)
  - Uptime, active connections
  - Bytes in/out
  - Latency (SSH keepalive RTT)
- **Auto Features**:
  - Auto-start tunnels on app launch
  - Auto-reconnect on disconnect with exponential backoff
  - Lazy connect (SSH opens only when client connects)
  - Idle disconnect (close SSH after N minutes of no clients)
- **Security**:
  - Secrets stored in OS keychain (Windows Credential Manager, macOS Keychain, Linux secret storage)
  - Host key verification via known_hosts
- **Import/Export**: Share tunnel configurations

## Why Go + Wails?

This stack was chosen to meet the low-resource goal:

- **Small binary**: Single executable ~10-15MB, no runtime dependencies
- **Low memory**: Idle RAM usage ~20-40MB thanks to Go's efficient runtime
- **Native SSH**: Uses `golang.org/x/crypto/ssh` in-process (no spawning ssh.exe)
- **Connection pooling**: One SSH connection shared by all forwards to the same host
- **Minimal CPU when idle**: No polling; SSH keepalive on configurable interval (default 60s)
- **WebView2**: Uses system WebView (no bundled Chromium like Electron)

## Build Instructions

### Prerequisites

- Go 1.21+
- Node.js 18+
- Wails CLI v2.9.1: `go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1`

### Windows

```powershell
# Install Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1

# Install frontend deps and build
cd frontend && npm install && cd ..
wails build

# Output: build\bin\sshtunnel.exe
```

### macOS

```bash
# Install Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1

# Build
cd frontend && npm install && cd ..
wails build

# Output: build/bin/SSH Tunnel Manager.app
```

### Linux

```bash
# Install dependencies (Debian/Ubuntu)
sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev

# Install Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@v2.9.1

# Build
cd frontend && npm install && cd ..
wails build

# Output: build/bin/sshtunnel
```

### Development Mode

```bash
wails dev
```

This starts a hot-reloading dev server. Changes to Go or frontend code auto-refresh.

## Usage

### Creating a Tunnel

1. Click **Add Tunnel**
2. Fill in connection details:
   - **Name**: A friendly name for the tunnel
   - **SSH Host/Port**: Your bastion or SSH server
   - **SSH User**: Username for SSH connection
   - **Authentication**: Choose password, SSH key, or ssh-agent
3. Configure forwarding:
   - Select **Forward Type**: Local (-L), Remote (-R), or Dynamic (-D)
   - Use **Quick Presets** to auto-fill common ports
   - Set local bind address/port and remote host/port
4. Enable options as needed (auto-start, auto-reconnect, lazy connect)
5. Click **Create**

### Starting Tunnels

- Click the **Play** button on a tunnel card to start it
- Use **Start All** in the header to start all tunnels
- Tunnels with "Auto Start" will start automatically when the app opens

### Monitoring

Each tunnel card shows real-time stats when running:
- Status indicator (green = connected, yellow = connecting, red = error)
- Uptime, active connections, latency
- Traffic (bytes in/out)

### Import/Export

Header menus **Import ▾** and **Export ▾**:

| Menu item | What it does |
|-----------|--------------|
| Import → From SSH command… | Paste one or more `ssh` command lines. Supports `-L`, `-R`, `-D` (with optional bind address), `-p`, `-i`, `-J`, `-l`, `user@host`, `ssh://user@host:port` and `-o Port/User/HostName/IdentityFile/ProxyJump/ServerAliveInterval/LocalForward/RemoteForward/DynamicForward`. Flags like `-N -f -T -C -v -q` are ignored; clustered flags (`-NfL 8080:web:80`), line continuations (`\`, `^`, `` ` ``) and Windows paths work. Each forward becomes one tunnel. Host aliases are resolved from `~/.ssh/config`. |
| Import → From SSH config… | Reads `~/.ssh/config` (`%USERPROFILE%\.ssh\config` on Windows) or a chosen file. Host blocks with `HostName`, `User`, `Port`, `IdentityFile`, `ProxyJump`, `LocalForward`, `RemoteForward`, `DynamicForward`, `ServerAliveInterval` are applied with OpenSSH semantics (first value wins, `Host *` defaults apply). Wildcard hosts, `Match` and `Include` are skipped. |
| Import → From JSON backup… | Restores the app's own JSON export. |
| Export → As SSH command… | `ssh -N ...` for all, the selected (checkbox on each card), or one tunnel. Tunnels with the same host/user/key/jump are merged into one command. POSIX or PowerShell/cmd quoting. Copy to clipboard. |
| Export → As SSH config… | `Host` blocks. Copy, *Save as file…*, *Append to ~/.ssh/config* or *Append to other file…*. Existing files are backed up to `<file>.bak` (or `<file>.<timestamp>.bak`) first and existing aliases are never reused. |
| Export → As JSON backup… | Full app backup (no secrets). |

Both importers show a preview with checkboxes (duplicates of existing tunnels are unchecked) and let you rename tunnels before importing. Passwords and key passphrases are **never** exported; after importing a password-auth host, set its password in the tunnel editor. A terminal icon on each tunnel card opens the SSH command export for that tunnel.

Limitations: only the first hop of a multi-hop `ProxyJump` is used; `ProxyCommand`, Unix-socket forwards and remote dynamic forwards (`-R port` without destination) are not supported and are reported as warnings.

`ServerAliveInterval` maps to a per-tunnel keepalive (Options tab → *Keepalive interval*, 0 = global setting).

### System tray & closing the window

- The **Minimize to tray** button in the header (⤡) hides the window to the system tray; tunnels keep running. Left-click or double-click the tray icon (or choose *Show SSH Tunnel Manager*) to restore it. The tray menu also has *Start all tunnels*, *Stop all tunnels* and *Quit*; its tooltip shows how many tunnels are active.
- Clicking the window **X** asks *"Close SSH Tunnel Manager?"* → **Minimize to tray** / **Exit app** / Cancel. Tick *Remember my choice* to skip the question; change it later in **Settings → When I click the window close (X) button**. *Exit app* stops all tunnels before quitting.
- Settings → *Minimize button hides the window to the system tray* sends the normal minimize button to the tray as well; *Start hidden in the system tray* (Windows) starts the app in the tray.
- The tray uses [energye/systray](https://github.com/energye/systray) on Windows and Linux (StatusNotifierItem). On macOS the tray is disabled and "minimize to tray" minimizes the window.

### Unsaved changes & notifications

- Every dialog tracks unsaved input. Closing it with ✕, Cancel, Esc or a click on the backdrop asks **"Discard unsaved changes?"** (Keep editing / Discard) when something was changed, and closes immediately otherwise. A text selection dragged out of an input no longer closes the dialog.
- Closing the app window while a dialog has unsaved input asks before quitting.
- Saves, imports, exports, copies, deletes and start/stop actions show a toast; failures show a red error toast.

## Configuration

Config is stored in the user config directory:

- **Windows**: `%APPDATA%\sshtunnel\sshtunnel.json`
- **macOS**: `~/Library/Application Support/sshtunnel/sshtunnel.json`
- **Linux**: `~/.config/sshtunnel/sshtunnel.json`

Secrets (passwords, passphrases) are stored separately in the OS keychain.

## Port Presets

Built-in presets for quick setup:

| Service | Default Port |
|---------|-------------|
| PostgreSQL | 5432 |
| MySQL/MariaDB | 3306 |
| SQL Server | 1433 |
| MongoDB | 27017 |
| Redis | 6379 |
| Elasticsearch | 9200 |
| RabbitMQ AMQP | 5672 |
| RabbitMQ Management | 15672 |
| Kafka | 9092 |
| Oracle | 1521 |
| HTTP | 80, 8080 |
| HTTPS | 443 |
| RDP | 3389 |
| SSH | 22 |
| VNC | 5900 |

## Architecture

```
sshtunnel/
├── main.go              # App entry, Wails setup
├── app.go               # Backend API exposed to frontend
├── internal/
│   ├── config/          # Tunnel profiles, settings, presets
│   ├── keychain/        # OS keychain integration (Win/Mac/Linux)
│   ├── tunnel/          # SSH connection and forwarding logic
│   └── stats/           # Per-tunnel statistics collector
└── frontend/
    └── src/             # Svelte 5 UI
```

## Running Tests

```bash
go test ./... -v
```

## License

MIT
