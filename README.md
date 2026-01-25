<h1 align="center">
  <br>
  <img src="Heimdall.gif" alt="Heimdall" width="200">
  <br>
  Heimdall
  <br>
</h1>

<h4 align="center">🔱 The Watchman of Your Platform Bridge</h4>

<p align="center">
  <a href="#-features">Features</a> •
  <a href="#-installation">Installation</a> •
  <a href="#-quick-start">Quick Start</a> •
  <a href="#-usage">Usage</a> •
  <a href="#-troubleshooting">Troubleshooting</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/Platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platform">
  <img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License">
</p>

---

## 📖 Overview

**Heimdall** is a unified CLI that bundles four essential platform toolsets into a single, elegant command-line interface, plus an AWS SSO helper to get you logged in fast:

| Toolset | Description |
|---------|-------------|
| **Teleport Helper** | Interactive Teleport setup, VS Code/Cursor config, SSH config refresh, and node connection |
| **AWS Secrets Manager** | Full secret lifecycle management—list, get, set, create, delete, diff, and audit |
| **EC2 Power** | Interactive power controls: list, start, and stop instances (bring your AWS creds; use the SSO helper if needed) |
| **Sealed Secrets** | Bulk-convert `*.plain.yaml` → `*.sealed.yaml` with bundled or custom public keys |
| **AWS SSO Helper** | Writes SSO config with your Scicom defaults (or custom) and runs `aws sso login` |

> *In Norse mythology, Heimdall was the watchman of the rainbow bridge Bifröst. This Heimdall guards your platform bridge—a single gate keeping Teleport access, AWS secrets, and Kubernetes sealed secrets in one protected place.*

---

## ✨ Features

### Teleport Integration
- **GitHub SSO Login** — One-click authentication via GitHub connector
- **Local Account Setup** — Traditional Teleport credential login
- **SSH Config Management** — Auto-refresh `~/.ssh/config` with Teleport nodes
- **VS Code/Cursor Integration** — Automatically configure Remote-SSH for Teleport
- **Interactive SSH** — Browse and connect to nodes with a visual picker

### AWS Secrets Manager
- **Full CRUD Operations** — List, get, set, create, unset, and delete secrets
- **Version Diffing** — Compare secret versions side-by-side
- **Audit Trail** — View CloudTrail logs for secret access
- **Multiple Output Formats** — JSON, table, or plain text
- **AWS SSO Auto-Login** — Seamlessly handles expired credentials

### EC2 Power Controls
- **Interactive by Default** — `heimdall ec2` opens a menu (no flags required)
- **List/Start/Stop** — Browse instances and start/stop with confirmations
- **Bring Your Creds** — Expects an AWS profile; pair with the AWS SSO helper if you need setup/login
- **Profile Flexibility** — Use default profile or a custom one (suggested: `scicom`)

### AWS SSO Helper
- **Guided Setup** — `heimdall aws-sso` walks you through `aws configure sso`, showing the values to paste (Scicom defaults: start URL + region)
- **No Auto-Writes** — Avoids editing `~/.aws/config` directly; checks for profile conflicts before launching
- **Profile Choice** — Use `default`, `scicom`, or any name you choose; the AWS CLI writes the config

### Sealed Secrets
- **Bulk Sealing** — Convert all `*.plain.yaml` files at once
- **Bundled Public Key** — Works out-of-the-box with included key
- **Custom Key Support** — Override with your own public key
- **Flexible Output** — Write sealed files to any directory

---

## 📋 Prerequisites

Heimdall runs without any dependencies, but individual features require their respective CLIs:

| Feature | Required CLI | Installation Guide |
|---------|-------------|-------------------|
| Teleport | `tsh` | [Teleport Docs](https://goteleport.com/docs/installation/) |
| Secrets Manager | `aws` (v2) | [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) |
| EC2 Power | `aws` (v2) | [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) |
| Sealed Secrets | `kubeseal` | [Sealed Secrets](https://github.com/bitnami-labs/sealed-secrets#installation) |

> 💡 **Note:** If a required CLI is missing, Heimdall will display helpful guidance on how to install it.

---

## 📦 Installation

### Quick Install (Recommended)

<details>
<summary><strong>🍎 macOS (Apple Silicon)</strong></summary>

```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-darwin-arm64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```
</details>

<details>
<summary><strong>🍎 macOS (Intel)</strong></summary>

```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-darwin-amd64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```
</details>

<details>
<summary><strong>🐧 Linux (AMD64)</strong></summary>

```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-linux-amd64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```
</details>

<details>
<summary><strong>🐧 Linux (ARM64)</strong></summary>

```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-linux-arm64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```
</details>

<details>
<summary><strong>🪟 Windows (AMD64)</strong></summary>

```powershell
Invoke-WebRequest -Uri "https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-windows-amd64.exe" -OutFile "heimdall.exe"
# Add to your PATH or move to a directory in PATH
```
</details>

### Build from Source

```bash
# Clone the repository
git clone https://github.com/Scicom-AI-Enterprise-Organization/heimdall.git
cd heimdall

# Build (requires Go 1.23+)
go mod download
make build

# Binary will be at bin/heimdall
```

---

## Quick Start

### Interactive Mode (Default)

Simply run `heimdall` to launch the interactive menu:

```
$ heimdall

? Select a toolset:
  ▸  Teleport
     Secret Manager
     Sealed Secret
     EC2
     Configure AWS AIES Scicom SSO
     Exit
```

### Direct Commands

```bash
# Get help for any command
heimdall --help
heimdall teleport --help
heimdall secret --help
heimdall sealed-secret --help
heimdall ec2 --help
heimdall aws-sso --help
```

---

## 📚 Usage

### Teleport Commands

| Command | Description |
|---------|-------------|
| `heimdall teleport` | Interactive Teleport menu |
| `heimdall teleport setup-github` | Login via GitHub SSO |
| `heimdall teleport setup-local` | Login with local credentials |
| `heimdall teleport update-nodes` | Refresh SSH config with Teleport nodes |
| `heimdall teleport configure-vscode` | Configure VS Code/Cursor for Teleport |
| `heimdall teleport ssh` | Interactive node selection and SSH |

**Example workflow:**
```bash
# First-time setup
heimdall teleport setup-github

# Update your SSH config with available nodes
heimdall teleport update-nodes

# Connect to a node
heimdall teleport ssh
```

### Secrets Manager Commands

| Command | Description |
|---------|-------------|
| `heimdall secret list` | List all secrets |
| `heimdall secret get secrets` | Get secret value (interactive or by ID) |
| `heimdall secret get permissions` | View secret's resource policy |
| `heimdall secret get history` | View secret version history |
| `heimdall secret get audit` | View CloudTrail audit logs |
| `heimdall secret set secret` | Update a secret value |
| `heimdall secret create secret` | Create a new secret |
| `heimdall secret delete secret` | Delete a secret |
| `heimdall secret diff secret` | Compare secret versions |

**Examples:**
```bash
# List all secrets
heimdall secret list

# Get a secret in table format
heimdall secret get secrets --secret-id prod/database --output table

# Extract a specific key from a JSON secret
heimdall secret get secrets --secret-id prod/database --key password

# Update a secret value
heimdall secret set secret --secret-id prod/database --key password --value "new-secret"

# Create a new secret
heimdall secret create secret --secret-id staging/api-keys --key token --value "abc123" --create

# Compare two versions
heimdall secret diff secret --secret-id prod/database
```

### EC2 Power Commands

| Command | Description |
|---------|-------------|
| `heimdall ec2` | Interactive EC2 menu (list/start/stop) |
| `heimdall ec2 list` | List instances in the chosen profile/region |
| `heimdall ec2 start` | Start stopped instances (interactive select) |
| `heimdall ec2 stop` | Stop running instances (interactive select with confirm) |

**Note:** EC2 flows expect an AWS profile. If you need to set up or log in via SSO, use the AWS SSO helper below first.

### AWS SSO Helper

| Command | Description |
|---------|-------------|
| `heimdall aws-sso` | Guided SSO setup: launches `aws configure sso` with values shown on screen |

Defaults shown (editable): start URL `https://aies.awsapps.com/start`, region `ap-southeast-5`. Pick profile `default`, `scicom`, or any name that is not already in `~/.aws/config`.

### Sealed Secrets Commands

| Flag | Description |
|------|-------------|
| `--public-key` | Path to custom public key (default: bundled key) |
| `--output-dir` | Directory to write sealed files |
| `--force` | Overwrite existing sealed files |
| `--yes` | Skip confirmation prompts |

**Examples:**
```bash
# Seal all *.plain.yaml files in current directory
heimdall sealed-secret

# Use a custom public key
heimdall sealed-secret --public-key /path/to/my-key.pem

# Non-interactive mode with custom output
heimdall sealed-secret --yes --output-dir ./sealed/ --force
```

---

## ⚠️ Troubleshooting

### Common Issues

<details>
<summary>🔴 <strong>"tsh: command not found"</strong></summary>

**Problem:** The Teleport CLI is not installed.

**Solution:**
```bash
# macOS
brew install teleport

# Linux (Debian/Ubuntu)
curl https://goteleport.com/static/install.sh | bash -s
```
</details>

<details>
<summary>🔴 <strong>"aws: command not found"</strong></summary>

**Problem:** AWS CLI v2 is not installed.

**Solution:**
```bash
# macOS
brew install awscli

# Linux
curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip"
unzip awscliv2.zip
sudo ./aws/install
```
</details>

<details>
<summary>🔴 <strong>"kubeseal: command not found"</strong></summary>

**Problem:** The kubeseal CLI is not installed.

**Solution:**
```bash
# macOS
brew install kubeseal

# Linux
wget https://github.com/bitnami-labs/sealed-secrets/releases/download/v0.24.0/kubeseal-0.24.0-linux-amd64.tar.gz
tar -xvf kubeseal-0.24.0-linux-amd64.tar.gz
sudo mv kubeseal /usr/local/bin/
```
</details>

<details>
<summary>🟠 <strong>AWS SSO session expired</strong></summary>

**Problem:** Your AWS SSO session has expired.

**Solution:** Heimdall will automatically prompt you to re-authenticate. Alternatively:
```bash
aws sso login --profile your-profile
```
</details>

<details>
<summary>🟠 <strong>Teleport session expired</strong></summary>

**Problem:** Your Teleport session (12-hour limit) has expired.

**Solution:**
```bash
heimdall teleport setup-github
# or
heimdall teleport setup-local
```
</details>

---

## 📁 Project Structure

```
heimdall/
├── cmd/
│   ├── heimdall/
│   │   └── main.go           # Binary entrypoint
│   ├── root.go               # Root command & interactive menu
│   ├── teleport_cmd.go       # Teleport command wrapper
│   ├── secret_cmd.go         # Secret command wrapper
│   └── sealed_cmd.go         # Sealed secret command wrapper
├── internal/
│   ├── teleport/             # Teleport functionality
│   │   ├── teleport.go       # Main command definition
│   │   ├── setup.go          # GitHub SSO & local setup
│   │   ├── ssh.go            # SSH node connection
│   │   ├── update_nodes.go   # SSH config management
│   │   └── vscode.go         # VS Code configuration
│   ├── secret/               # AWS Secrets Manager
│   │   └── cli.go            # Complete secret manager CLI
│   └── sealed/               # Sealed Secrets
│       ├── sealed.go         # Sealing logic
│       └── publickey.go      # Bundled public key
├── .github/workflows/        # CI/CD pipelines
├── Makefile                  # Build automation
└── README.md                 # You are here!
```

---

## 🔒 Security

Heimdall includes automated security scanning:

| Scanner | Purpose |
|---------|---------|
| **gosec** | Go-specific vulnerability scanning |
| **Semgrep** | Pattern-based security analysis |

Scans run automatically on:
- ✅ Pull requests
- ✅ Pushes to main
- ✅ Daily schedule
- ✅ Manual dispatch

---

## 🛠️ Development

```bash
# Download dependencies
go mod download

# Build
make build

# Run tests
make test

# Run linter
make lint

# Tidy modules
make tidy
```

---

## 📄 Configuration Notes

| Setting | Details |
|---------|---------|
| **Teleport Proxy** | Defaults to `teleport-iam.aies.scicom.dev`; modify in source if needed |
| **AWS Profiles** | Honors AWS CLI profiles and region flags |
| **Sealed Secrets Key** | Uses bundled key from `internal/sealed/sealed-secrets-public.pem` |

---

## 🚢 Releases

Heimdall uses GitHub Actions for automated releases:

- **Manual Release** (`create-release.yml`): Version bump + multi-platform builds
- **Tag Release** (`release.yml`): Tag-triggered artifact generation

Supported platforms:
- `darwin-arm64` (macOS Apple Silicon)
- `darwin-amd64` (macOS Intel)
- `linux-amd64`
- `linux-arm64`
- `windows-amd64`

---

## 📞 Support

Having issues? Here's how to get help:

1. Check the [Troubleshooting](#-troubleshooting) section above
2. Open an issue on [GitHub](https://github.com/Scicom-AI-Enterprise-Organization/heimdall/issues)

---

## 📚 Additional Resources

- [Teleport Documentation](https://goteleport.com/docs/)
- [AWS Secrets Manager User Guide](https://docs.aws.amazon.com/secretsmanager/latest/userguide/)
- [Sealed Secrets Documentation](https://github.com/bitnami-labs/sealed-secrets)

---

<p align="center">
  <strong>🔱 Heimdall</strong> — Guarding your platform bridge, one secret at a time.
</p>
