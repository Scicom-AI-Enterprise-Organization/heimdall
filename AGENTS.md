# AGENTS.md

This guide is for coding agents working in the **heimdall** Go repo. Follow these rules before making changes or running commands.

## Build, lint, test
- Go version: **1.23** (see `go.mod`).
- Build CLI: `make build` (outputs `bin/heimdall`).
- Lint (static vet): `make lint` (runs `go vet ./...`).
- Full test suite: `make test` or `go test ./...`.
- Single package test: `go test ./internal/ec2`.
- Single test (no cache): `go test ./internal/ec2 -run TestName -count=1`.
- Dependency tidy: `make tidy` (runs `go mod tidy`).
- Do **not** commit `bin/heimdall` or other build artifacts.

## Core binaries / commands
- Entrypoint: `cmd/heimdall/main.go` → Cobra root in `cmd/root.go`.
- Subcommands: `teleport`, `secret`, `sealed-secret`, `ec2`, `aws-sso` (interactive menus by default). Avoid breaking existing names/UX.

## External prerequisites (runtime expectations)
- Teleport flows require `tsh` in PATH; fail gracefully with guidance if missing.
- Secrets Manager/EC2 flows require `aws` CLI v2; show helpful errors if missing.
- Sealed secrets require `kubeseal`; use bundled public key by default.
- AWS SSO helper (`heimdall aws-sso`) must **not** edit `~/.aws/config` directly; it runs `aws configure sso` after showing start URL + region and checking profile conflicts.

## Imports and formatting
- Always run `gofmt` on touched Go files (`gofmt -w file.go`).
- Keep imports grouped by stdlib, third-party, then local; `gofmt` order is acceptable (no custom goimports config present).
- Do not introduce unused imports; vet will fail.

## Error handling
- Return errors; avoid `panic` except in truly unrecoverable init cases.
- Wrap upstream errors with context (`fmt.Errorf("context: %w", err)`), especially around AWS/IO.
- Interactive commands should print user-friendly messages and continue where possible; abort only on critical failures.

## Logging / output
- CLI uses `fmt.Println`/`Printf` for user output; keep it concise and actionable.
- For status messaging in EC2 flows, keep clear progress lines (e.g., fetching regions/instances) and table output.
- Do not add noisy debug logging by default.

## Concurrency and AWS calls
- EC2 fetches are parallelized across regions in `FetchInstancesAcrossRegions`; preserve concurrency and error aggregation when modifying.
- Use region-aware operations: loop per-region for start/stop actions, and surface which region failed.
- Keep contexts available; current code uses `context.Background()`—if you add long-running calls, consider wiring a context parameter.

## CLI conventions
- Default execution of a subcommand with no args should open an interactive menu (teleport/secret/ec2).
- Respect existing flag names and behaviors. Add examples to help text when you add flags.
- Preflight checks (tsh/aws/kubeseal) should fail with helpful guidance, not stack traces.

## Secrets and credentials
- Never log secret values or AWS credentials.
- Do not write to `~/.aws/config` programmatically in new code; use the `aws configure sso` path (as in `aws-sso` helper) and show values to paste.
- Keep Sealed Secrets using the bundled public key by default; allow override flags.

## File/structure notes
- Teleport code: `internal/teleport/` (menus, SSH config, VS Code config).
- Secrets Manager code: `internal/secret/cli.go` (flag-driven API preserved from upstream tool).
- Sealed secrets: `internal/sealed/` with embedded public key.
- EC2 power: `internal/ec2/` (list/start/stop, all-region, tabular output).
- AWS SSO helper: `internal/awsconfig/` (guides `aws configure sso`).
- CLI wiring: `cmd/teleport_cmd.go`, `cmd/secret_cmd.go`, `cmd/sealed_cmd.go`, `cmd/ec2_cmd.go`, `cmd/aws_sso_cmd.go`.

## Naming and types
- Use descriptive names; avoid stutter (prefer `cfg`, `profileName`, `regionIDs`).
- Prefer explicit types over `interface{}`; use structs for option bundles.
- Keep exported identifiers to commands/options only; internal helpers should remain unexported unless needed elsewhere.

## Formatting specifics
- String formatting: use `fmt.Sprintf` for user-facing strings; avoid manual concatenation when interpolating.
- Tables: use `text/tabwriter` as in EC2 listing to align columns.
- Newlines: ensure user output ends with newline.

## Dependencies
- Cobra for CLI (`github.com/spf13/cobra`).
- Survey for prompts (`github.com/AlecAivazis/survey/v2`).
- AWS SDK v2 for AWS calls; reuse existing clients/patterns.
- Keep `go.mod` tidy after adding deps (`make tidy`).

## Tests and validation
- No dedicated test suite present; if adding tests, prefer table-driven Go tests near the code they cover.
- Use `go test ./...` before committing when you add logic.
- For single failing test rerun: `go test ./... -run TestName -count=1`.

## Git Hygiene

### Commit Message Convention

All commits **MUST** follow [Conventional Commits](https://www.conventionalcommits.org/) format:

```
<type>(<scope>): <description>
```

**Types:** `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`

**Scopes:** `teleport`, `secret`, `sealed`, `ec2`, `aws-sso`, `cli`, `docs`

**Examples:**
```bash
feat(ec2): add instance filtering by tag
fix(sealed): handle missing public key gracefully
docs(readme): update installation instructions
refactor(teleport): simplify SSH config generation
chore(deps): update cobra to v1.8.0
```

### Important Notes
- **DO NOT** add `Co-authored-by:` trailers to commits
- **DO NOT** add co-author attribution in PR descriptions

###
- Don’t commit build outputs (`bin/`), editor swap files, or local configs.
- Keep commits scoped and descriptive; prefer not to mix formatting-only changes with logic when possible.

## Documentation updates
- Update `README.md` and `HEIMDALL_PLAN.md` when changing CLI surface or prerequisites.
- Keep help text in Cobra commands in sync with behavior (examples, defaults, required tools).

## What to avoid
- Introducing auto-writes to user config files (AWS, SSH) beyond existing behavior.
- Hardcoding secrets or credentials.
- Diverging from interactive-first UX for top-level commands.

## Quick reference snippets
- Build: `make build`
- Lint: `make lint`
- Test all: `make test`
- Single test: `go test ./internal/ec2 -run TestName -count=1`
- Tidy deps: `make tidy`
- Format Go: `gofmt -w <files>`

## Feature-specific cues
- Teleport: keep proxy/auth defaults intact; menu wording should remain friendly and concise. When adding steps, warn before overwriting SSH config and keep backups.
- Secrets Manager: preserve existing flag names and outputs (table/json/text). Interactive flows should mask sensitive input where appropriate.
- Sealed secrets: keep bundled public key embedding; when adding outputs, avoid leaking secret content. Honor `--force`, `--output-dir`, and `--public-key` flags.
- EC2: all-region listing is expected; table output should remain compact (ID/STATE/TYPE/AZ/NAME). Start/stop must confirm destructive actions and report per-region errors with context.
- AWS SSO helper: only guide users through `aws configure sso`; do not write AWS config directly. Detect profile conflicts and surface clear instructions to copy/paste start URL and region.

## Context & env assumptions
- Commands assume POSIX-like shells; Windows users rely on PowerShell for download snippets only.
- Network access may be required for AWS/Teleport; handle lack of connectivity with friendly errors.
- Avoid adding environment-variable dependencies unless documented in README.

## Patterns to emulate
- Use option structs for subcommands (e.g., `Options` in EC2) to reduce parameter sprawl.
- Keep user prompts consistent with Survey defaults; provide sensible defaults and allow cancellation without stack traces.
- For AWS region/profile selection, prefer prompting with Survey when flags are absent.

## Patterns to avoid
- No silent failures: if a preflight check fails, print the reason and exit that flow.
- Don’t spawn long-running goroutines without synchronization; ensure errors bubble up.
- Avoid global state for AWS configs; pass configs explicitly.
- Don’t bypass `aws configure sso` with ad-hoc file writes.

## When adding tests
- Prefer table-driven tests. Place tests next to the code they cover.
- Use `-count=1` when validating flaky cases locally.
- Keep tests hermetic; avoid real AWS calls—abstract clients if you need to mock.

## Documentation style
- Keep README concise with platform-specific install blocks (macOS, Linux amd64/arm64, Windows).
- Update command examples when adding flags/subcommands.
- If you change prerequisites or tooling, add a short note in README and, if relevant, HEIMDALL_PLAN.md.

## Release workflows
- Release workflows live under `.github/workflows/` (`create-release.yml`, `release.yml`, `security-scan.yml`). Match artifact naming (`heimdall-<os-arch>`); don’t reintroduce ECR builds.
- Security scan workflow runs gosec + Semgrep; keep it lightweight (no Trivy).

## Binary/assets
- Don’t replace or rename `Heimdall.gif`; README expects that path.
- Keep embedded public key at `internal/sealed/sealed-secrets-public.pem` in sync if updated.

## Cursor/Copilot rules
- No repo-specific Cursor or Copilot rules detected. Use the guidelines above; keep assistants conservative and non-destructive.

(End of AGENTS guidelines)
