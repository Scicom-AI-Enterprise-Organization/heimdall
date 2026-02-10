# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
make build          # Build binary → bin/heimdall
make lint           # Static analysis (go vet ./...)
make test           # Run all tests (go test ./...)
make tidy           # go mod tidy
gofmt -w <file>     # Format Go files
```

Single package test: `go test ./internal/ec2`
Single test (no cache): `go test ./internal/ec2 -run TestName -count=1`

## Architecture

Heimdall is a unified CLI tool (Go 1.23, Cobra + Survey) with five subcommands, each backed by a dedicated `internal/` package:

- **Entry point**: `cmd/heimdall/main.go` → `cmd.Execute()` in `cmd/root.go`
- **Root command** (no args): interactive menu loop via Survey, routes to subcommands
- **On startup**: `internal/status/auth.go` prints Teleport & AWS login status (silent if CLIs missing)

| Subcommand | Cmd wiring | Internal package | Purpose |
|---|---|---|---|
| `teleport` | `cmd/teleport_cmd.go` | `internal/teleport/` | Teleport auth, SSH config, VS Code config |
| `secret` | `cmd/secret_cmd.go` | `internal/secret/` | AWS Secrets Manager (list/get/set/create/delete/diff/audit) |
| `sealed-secret` | `cmd/sealed_cmd.go` | `internal/sealed/` | Seal `*.plain.yaml` files via kubeseal with bundled public key |
| `ec2` | `cmd/ec2_cmd.go` | `internal/ec2/` | List/start/stop EC2 instances across regions |
| `aws-sso` | `cmd/aws_sso_cmd.go` | `internal/awsconfig/` | Guide AWS SSO setup (runs `aws configure sso`) |

### Key Design Patterns

- **Interactive-first**: subcommands with no args open interactive menus; flags for non-interactive use
- **Preflight checks**: each flow checks for required CLIs (`tsh`, `aws`, `kubeseal`) and fails gracefully with install guidance
- **Option structs**: subcommands use option structs to bundle parameters (e.g., `ec2.Options`)
- **EC2 concurrency**: `FetchInstancesAcrossRegions()` uses goroutines per region with channel-based error aggregation
- **Secret CLI**: uses `flag.FlagSet` (not standard Cobra pattern) — preserved from upstream tool
- **AWS auth retry**: `awsconfig.EnsureConfig()` validates credentials and auto-retries with `aws sso login`
- **Bundled assets**: sealed secrets public key embedded at `internal/sealed/sealed-secrets-public.pem`

## Commit Convention

Conventional Commits format required:

```
<type>(<scope>): <description>
```

**Types:** `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`
**Scopes:** `teleport`, `secret`, `sealed`, `ec2`, `aws-sso`, `cli`, `docs`

**Do NOT** add `Co-authored-by:` trailers or co-author attribution.

## Key Constraints

- Never write to `~/.aws/config` programmatically — always delegate to `aws configure sso`
- Never log secret values or AWS credentials
- Don't break existing command names, flag names, or interactive UX
- Don't commit `bin/` or build artifacts
- Keep Teleport proxy/auth defaults intact (proxy: `teleport-iam.aies.scicom.dev`)
- EC2 start/stop must confirm destructive actions and report per-region errors
- Don't replace `Heimdall.gif` or rename it (README references it)

## Dependencies

- **CLI framework**: `github.com/spf13/cobra`
- **Interactive prompts**: `github.com/AlecAivazis/survey/v2` (main), `github.com/manifoldco/promptui` (secrets)
- **AWS**: AWS SDK v2 (`github.com/aws/aws-sdk-go-v2/...`)
- **Runtime CLIs**: `tsh` (Teleport), `aws` (AWS CLI v2), `kubeseal` (Sealed Secrets)

## Testing

No test files exist yet. When adding tests: prefer table-driven tests next to the code they cover, keep tests hermetic (no real AWS calls — abstract clients for mocking).
