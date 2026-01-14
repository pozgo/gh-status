# gh-status

A beautiful CLI tool to check GitHub user activity across their latest repositories. View recent commits, stars, forks, pull requests, and more — right in your terminal.

![GitHub](https://img.shields.io/badge/GitHub-Activity_Checker-blue?style=flat-square&logo=github)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

## Features

- **Beautiful Terminal Output** — Rich, colorful display with Unicode symbols
- **Plain Mode** — Clean output for scripts and simple terminals
- **Telegram Mode** — Formatted output compatible with Telegram bots
- **Easy Setup** — Interactive configuration wizard
- **Cross-Platform** — Binaries for Linux and macOS (x86_64 & ARM64)

## Quick Start

### Installation

**Prerequisites:**
- Go 1.21 or later

**Clone and build:**
```bash
# Clone the repository
git clone https://github.com/pozgo/gh-status.git
cd gh-status

# Build for your current platform
./scripts/build.sh

# Install the binary
sudo mv gh-status /usr/local/bin/
```

**Build for a specific platform:**
```bash
# Linux x86_64
./scripts/build.sh --os linux --arch amd64

# Linux ARM64 (Raspberry Pi, etc.)
./scripts/build.sh --os linux --arch arm64

# macOS Intel
./scripts/build.sh --os darwin --arch amd64

# macOS Apple Silicon
./scripts/build.sh --os darwin --arch arm64

# Build all platforms at once
./scripts/build.sh --all
```

Binaries are output to the `dist/` directory when using `--os`/`--arch` or `--all` flags.

### Setup

Run the setup wizard to configure your GitHub token:

```bash
gh-status setup
```

Or manually create a `.env` file in your working directory:

```bash
cp .env.example .env
# Edit .env and add your GitHub token
```

### Usage

```bash
# Check activity for a GitHub user (beautiful output)
gh-status check --user octocat

# Plain output (no colors, no special characters)
gh-status check --user octocat --plain

# Telegram-compatible output
gh-status check --user octocat --telegram

# Show help
gh-status --help
```

## GitHub Token Setup

This tool requires a GitHub Personal Access Token with **read-only** permissions. We recommend using a **fine-grained token** for maximum security.

### Step-by-Step Guide

1. **Go to GitHub Settings**
   - Click your profile picture (top-right corner)
   - Click **Settings**

2. **Navigate to Developer Settings**
   - Scroll down in the left sidebar
   - Click **Developer settings** (at the bottom)

3. **Create Fine-Grained Token**
   - Click **Personal access tokens**
   - Click **Fine-grained tokens**
   - Click **Generate new token**

4. **Configure the Token**

   | Setting | Value |
   |---------|-------|
   | **Token name** | `gh-status` |
   | **Expiration** | 90 days (or custom) |
   | **Description** | `Read-only token for gh-status CLI tool` |
   | **Resource owner** | Your username |
   | **Repository access** | `All repositories` or `Public repositories only` |

5. **Set Permissions** (Read-only access only)

   Under **Repository permissions**, set:

   | Permission | Access Level |
   |------------|--------------|
   | **Contents** | Read |
   | **Metadata** | Read |
   | **Pull requests** | Read |
   | **Issues** | Read |

   Under **Account permissions**, set:

   | Permission | Access Level |
   |------------|--------------|
   | **Starring** | Read |
   | **Watching** | Read |

6. **Generate and Save**
   - Click **Generate token**
   - **Copy the token immediately** — you won't see it again!
   - Run `gh-status setup` and paste the token when prompted

### Security Notes

- This token has **read-only** access — it cannot modify your repositories
- The token is stored locally in `.env` file
- Never commit `.env` files to version control
- Rotate your token periodically for security

## Output Modes

### Default (Beautiful)

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  GitHub Activity Report: octocat
  Generated: 2026-01-14 20:30:00
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

📦 Repository: hello-world
   ⭐ Stars: 1,234  🍴 Forks: 567  👁️ Watchers: 89

   Recent Activity:
   ├─ 🔨 Commit: Fix typo in README (2h ago)
   ├─ 🔀 PR #42: Add new feature (1d ago)
   └─ ⭐ Starred by @user123 (3d ago)
```

### Plain Mode (`--plain`)

```
GitHub Activity Report: octocat
Generated: 2026-01-14 20:30:00

Repository: hello-world
Stars: 1234 | Forks: 567 | Watchers: 89

Recent Activity:
- Commit: Fix typo in README (2h ago)
- PR #42: Add new feature (1d ago)
- Starred by @user123 (3d ago)
```

### Telegram Mode (`--telegram`)

Optimized for Telegram bot messages with proper markdown escaping and character limits.

## Build Script Options

The `scripts/build.sh` script supports various options:

```bash
./scripts/build.sh --help
```

| Option | Description |
|--------|-------------|
| `--current` | Build for current platform (default) |
| `--all` | Build for all platforms |
| `--os <os>` | Target OS: `linux`, `darwin` |
| `--arch <arch>` | Target architecture: `amd64`, `arm64` |
| `--clean` | Remove dist directory before building |
| `--skip-tests` | Skip running tests before building |

**Examples:**
```bash
./scripts/build.sh                           # Current platform
./scripts/build.sh --all                     # All platforms
./scripts/build.sh --os linux --arch arm64   # Specific platform
./scripts/build.sh --skip-tests              # Quick build without tests
```

## Configuration

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `GITHUB_TOKEN` | Yes | GitHub Personal Access Token |
| `GITHUB_USER` | No | Default username to check |

### Config File Location

The tool looks for `.env` in the following order:
1. Current working directory
2. User's home directory (`~/.gh-status/.env`)

## n8n Integration

For use with n8n workflows, use the `--telegram` flag to get output suitable for sending via Telegram nodes:

```bash
gh-status check --user octocat --telegram
```

The output will be properly formatted for Telegram's message limits and markdown support.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License — see [LICENSE](LICENSE) file for details.

## Author

Created by [pozgo](https://github.com/pozgo)
