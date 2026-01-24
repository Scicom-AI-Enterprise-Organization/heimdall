# Heimdall

Unified CLI that bundles three toolsets:
- **Teleport helper**: interactive Teleport setup, VS Code/Cursor config, SSH config refresh, and SSH connect.
- **AWS Secrets Manager wrapper**: interactive and flag-driven flows to list/get/set/create/unset/delete/diff/audit secrets (uses AWS SSO login when needed).
- **Sealed secret wrapper**: bulk-convert `*.plain.yaml` → `*.sealed.yaml` with a bundled public key; supports overriding the key.

## Prerequisites by feature
- **Teleport**: `tsh` CLI installed and authenticated to your Teleport proxy (e.g., `teleport-iam.aies.scicom.dev`).
- **Secrets Manager**: AWS CLI v2 installed and configured/SSO-capable; Heimdall preflights for `aws` before running secret commands.
- **Sealed secrets**: `kubeseal` installed; Heimdall preflights for `kubeseal` and falls back to a bundled public key unless `--public-key` is provided.

Heimdall itself runs without these tools, but feature commands will be skipped/errored with guidance if their prerequisite CLI is missing.

## Install
Download a released binary from the latest GitHub release (once published) and place it in your PATH:

**macOS (Apple Silicon)**
```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-darwin-arm64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```

**Linux (AMD64)**
```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-linux-amd64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```

**Linux (ARM64)**
```bash
curl -L -o heimdall https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-linux-arm64
chmod +x heimdall
sudo mv heimdall /usr/local/bin/
```

**Windows (AMD64)**
```powershell
Invoke-WebRequest -Uri "https://github.com/Scicom-AI-Enterprise-Organization/heimdall/releases/latest/download/heimdall-windows-amd64.exe" -OutFile "heimdall.exe"
```

## Quick start
- Interactive menu: `heimdall`
- Teleport help: `heimdall teleport --help`
- Secrets Manager help: `heimdall secret --help`
- Sealed secrets help: `heimdall sealed-secret --help`

### Teleport (requires `tsh`)
- Run `heimdall teleport` and choose:
  - **Teleport Setup (GitHub SSO)** or **Teleport Setup (Local Account)**
  - **Configure VS Code for Teleport** (fixes Remote-SSH settings)
  - **Teleport Update Nodes** (refreshes `~/.ssh/config`)
  - **Teleport SSH** (pick a node/login and connect)

### AWS Secrets Manager (requires `aws`)
- Examples:
  - `heimdall secret list`
  - `heimdall secret get secrets --secret-id my/app --output table`
  - `heimdall secret set secret --secret-id my/app --key PASSWORD --value secret --create`
  - `heimdall secret diff secret --secret-id my/app` (interactive if args omitted)
- Lacks AWS CLI? Command exits with a message to install AWS CLI v2.

### Sealed secrets (requires `kubeseal`)
- `heimdall sealed-secret` (shows detected `*.plain.yaml`, prompts, writes `*.sealed.yaml` next to them)
- Flags:
  - `--public-key /path/to/key.pem` (override bundled key)
  - `--output-dir out/` (write sealed files elsewhere)
  - `--force` (overwrite existing sealed files)
  - `--yes` (skip confirmation)

## Configuration notes
- Teleport proxy defaults are inherited from the original scicom-helper (`teleport-iam.aies.scicom.dev`); adjust in code/config if your environment differs.
- Secrets Manager commands honor AWS CLI profiles/region flags and will trigger `aws sso login` when needed.
- Sealed secrets use the bundled `internal/sealed/sealed-secrets-public.pem` by default.

## Build from source
Prerequisite: Go 1.23+

```bash
go mod download
make build   # outputs bin/heimdall
```

## CI/CD
Workflows replicated from scicom-helper (no container/ECR build here):
- **create-release.yml**: manual version bump + multi-platform release artifacts.
- **release.yml**: tag-driven release artifacts.
- **security-scan.yml**: gosec + Semgrep SAST on PRs, pushes, schedule, and manual dispatch (Trivy omitted).
