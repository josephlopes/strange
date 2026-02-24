# Strange

⚡ A lightning-fast version manager for your development tools, written in Go.

Strange helps you manage multiple runtime versions with a single CLI tool. Similar to [asdf](https://asdf-vm.com/) and [mise](https://github.com/jdx/mise), but built with Go for speed and simplicity.

## Features

- 🚀 **Fast**: Built with Go for maximum performance
- 🔧 **Simple**: Easy to use CLI interface
- 📦 **Extensible**: Plugin system for adding new tools
- 🎯 **Modern**: Uses `.strange.toml` for configuration
- 🔄 **Version switching**: Automatic version switching per directory
- 🛠️ **Shims**: Transparent binary interception

## Installation

### From Source

```bash
git clone https://github.com/joseph.lopes/strange.git
cd strange
go build -o strange ./cmd/strange
sudo mv strange /usr/local/bin/
```

### Add to PATH

Add Strange's shim directory to your PATH:

```bash
# Add to your ~/.bashrc, ~/.zshrc, or ~/.profile
export PATH="$HOME/.local/share/strange/shims:$PATH"
```

## Quick Start

```bash
# Install a specific version
strange install node@20.10.0

# Set global version
strange global node 20.10.0

# Set local version (creates .strange.toml)
strange local node 20.10.0

# List installed versions
strange list node

# Show current version
strange current node

# Uninstall a version
strange uninstall node@20.10.0
```

## Usage

### Installing Tools

Install a specific version:
```bash
strange install node@20.10.0
strange install python@3.12.1
strange install go@1.21.5
```

Install all tools from `.strange.toml`:
```bash
strange install
```

### Managing Versions

Set a global version (applies system-wide):
```bash
strange global node 20.10.0
```

Set a local version (applies to current directory):
```bash
strange local node 20.10.0
```

This creates a `.strange.toml` file:
```toml
[versions]
node = "20.10.0"
python = "3.12.1"
```

### Listing Versions

List installed versions:
```bash
strange list node
```

List all available versions:
```bash
strange list node --all
```

### Current Version

Check which version is currently active:
```bash
strange current node
```

## How It Works

Strange uses a **shim-based approach**:

1. **Shims**: When you install a tool, Strange creates shim executables in `~/.local/share/strange/shims`
2. **Version Resolution**: When you run a command (e.g., `node`), the shim determines which version to use by checking:
   - `.strange.toml` file in current directory (and parent directories)
   - Global configuration (`~/.config/strange/config.toml`)
3. **Execution**: The shim executes the correct version of the tool

## Directory Structure

```
~/.config/strange/          # Configuration
~/.local/share/strange/     # Data directory
  ├── installs/             # Installed tool versions
  │   ├── node/
  │   │   ├── 20.10.0/
  │   │   └── 18.19.0/
  │   └── python/
  │       └── 3.12.1/
  ├── downloads/            # Downloaded archives
  └── shims/                # Shim executables
```

## Plugin System

Strange uses a plugin system to support different tools. Each plugin handles:
- Listing available versions
- Downloading the tool
- Installing the tool
- Providing binary names for shim creation

### Built-in Plugins

- Node.js (coming soon)
- Python (coming soon)
- Go (coming soon)

### Adding Custom Plugins

```bash
strange plugin add mytool https://github.com/user/strange-plugin-mytool.git
```

## Development

### Building

```bash
go build -o strange ./cmd/strange
```

### Running Tests

```bash
go test ./...
```

### Project Structure

```
strange/
├── cmd/
│   └── strange/          # CLI entrypoint
├── internal/
│   ├── config/           # Configuration management
│   ├── plugin/           # Plugin system
│   ├── installer/        # Installation logic
│   ├── shim/             # Shim management
│   └── resolver/         # Version resolution
├── pkg/
│   └── version/          # Version parsing and comparison
└── README.md
```

## Comparison with Other Tools

| Feature | Strange | asdf | mise |
|---------|---------|------|------|
| Language | Go | Shell | Rust |
| Speed | ⚡⚡⚡ | ⚡ | ⚡⚡⚡ |
| Single binary | ✅ | ❌ | ✅ |
| Config format | TOML | Plain text | TOML |
| Plugin system | ✅ | ✅ | ✅ |

## Roadmap

- [ ] Node.js plugin
- [ ] Python plugin
- [ ] Go plugin
- [ ] Ruby plugin
- [ ] Java plugin
- [ ] Global configuration file support
- [ ] Parallel downloads
- [ ] Version aliasing (latest, lts, etc.)
- [ ] Shell integration (auto-switching)
- [ ] Auto-install on version mismatch

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Acknowledgments

Inspired by:
- [asdf](https://asdf-vm.com/)
- [mise](https://github.com/jdx/mise) (formerly rtx)
- [n](https://github.com/tj/n)
- [nvm](https://github.com/nvm-sh/nvm)
a tool version manager
