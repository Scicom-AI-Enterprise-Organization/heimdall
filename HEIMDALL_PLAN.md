# Heimdall Integration Plan (Merged Codebase)

## Objectives
- Merge `teleport-setup/scicom-helper` and `secret-manager` Go CLIs into a single `heimdall` codebase (no external binary delegation).
- Provide top-level interactive menu when running `heimdall` with no args, and command-based usage via `heimdall teleport ...` and `heimdall secret ...`.
- Keep help scoped per command: `heimdall --help` vs `heimdall teleport --help` vs `heimdall secret --help`.
- Preserve existing behaviors (interactive flows, AWS SSO auto-login, Teleport setup/SSH features) while aligning UX in one binary.
- Make the command tree extensible for future top-level features (e.g., sealed-secret wrapper) without breaking current UX.

## Current State (source repos)
- Teleport tool: Go 1.22, Cobra-based CLI under `/Users/adhasahar/dev/teleport` (`cmd/*`, `main.go`). Interactive, menu-driven by default.
- Secret Manager: Go 1.23 (toolchain 1.24), flag-based CLI in `/Users/adhasahar/dev/secret-manager/main.go`, interactive flows via promptui.

## Target Architecture
- Single Go module `heimdall` with Cobra for consistent CLI parsing and nested commands.
- Command tree (extensible):
  - `heimdall` (interactive selector: Teleport, Secret Manager; future options like sealed-secret)
  - `heimdall teleport ...` (all existing scicom-helper commands)
  - `heimdall secret ...` (renamed from secret-manager; preserves list/get/set/create/unset/delete/diff/audit)
- Package layout:
  - `cmd/root` (bootstrap, interactive menu, shared flags/version)
  - `cmd/teleport/*` and `internal/teleport/*` (ported from scicom-helper)
  - `cmd/secret/*` and `internal/secret/*` (ported from secret-manager; AWS clients, interactive helpers split into packages)
  - `internal/ui` for shared prompt/menu helpers (optional) and `internal/config` for common env/profile handling.
- Help outputs customized per command via Cobra’s `Use/Short/Long/Example` fields; future commands follow same pattern.
- Go version: unify on >=1.23 (ok to bump Teleport code) while keeping behavior identical.

## Migration Plan
1) Repo setup
- Initialize Go module `heimdall`; set Go version to 1.23 or 1.24 to match newer code.
- Add combined dependencies (Cobra, survey/promptui, AWS SDK v2, etc.).
- Create Makefile/scripts for build/test/lint mirroring existing projects.

2) Port Teleport CLI
- Copy `cmd` and supporting files into `cmd/teleport`/`internal/teleport`.
- Update module imports to `heimdall/...`, remove old binary naming, register under `teleport` parent command.
- Validate teleport interactive menu still works inside nested command.

3) Port Secret Manager CLI
- Refactor flag-based `main.go` into Cobra subcommands under `cmd/secret` (matching current hierarchy).
- Extract AWS/session/helpers into `internal/secret` packages; keep promptui interactive flows.
- Preserve outputs/behaviors so `heimdall secret --help` matches existing usage.

4) Root command & interactive menu
- Implement `cmd/root` default action launching menu (Teleport, Secret Manager, Exit; future options can be appended).
- Allow direct `heimdall teleport`/`heimdall secret` to bypass menu; interactive when no subcommand provided.

5) Help & UX polish
- Scope help per command; add examples for interactive and direct invocation.
- Keep error messages clear; ensure unknown commands suggest available top-level options.

6) Build/test automation (local)
- Add `make build`, `make test`, `make lint`; ensure `go mod tidy` works with merged deps.
- Run or add smoke tests covering representative teleport and secret flows.

7) CI/CD to AWS ECR (GitHub Actions)
- Workflow (e.g., `.github/workflows/build-and-push-ecr.yml`):
  - Triggers: push to `main`, tags (v*), and manual dispatch.
  - Steps: checkout → setup Go → `go test ./...` → `go build ./...` → build container image for `heimdall` binary.
  - Auth: `aws-actions/configure-aws-credentials` (OIDC to AWS or access keys) → `aws-actions/amazon-ecr-login`.
  - Tagging: `latest` + `github.sha`; on tags, add version tag (e.g., `v1.2.3`).
  - Push: `docker build -t $ECR_REGISTRY/$ECR_REPO:$TAG ...` and push all tags.
  - Optional: multi-arch build via `docker buildx` if required later.
- Secrets/inputs needed: AWS role ARN or keys, `AWS_REGION`, `ECR_REPO` (and optionally `ECR_REGISTRY` if not inferable).

8) Validation checklist
- Manual flows: `heimdall` (menu -> teleport/secret), `heimdall teleport --help`, `heimdall secret --help`, representative teleport actions, `heimdall secret get secrets ...` interactive/direct.
- Confirm SSO/login prompts still work and Teleport SSH config updates behave as before.
- Verify binary naming (`heimdall`) and any release artifacts reflect new entrypoint.

## Phase 2: Sealed Secret Wrapper
- Goal: add `heimdall sealed-secret` (name TBD) to convert `*.plain.yaml` → `*.sealed.yaml` in the current directory using the repo’s public key.
- UX: enumerate detected `*.plain.yaml` files and display them before sealing; require confirmation; no-op with a clear message if none found.
- Inputs: default bundled public key from this repo (shipped with the binary); allow override flag to point to a user-provided key; optional output directory; default to writing sibling `.sealed.yaml` files; avoid overwriting unless `--force`.
- Behavior: per file, run sealing with the provided public key; stop on errors; skip or warn on existing outputs without force.
- Tooling: use `kubeseal` (or equivalent) with the supplied public key; surface a clear error if the binary is missing.
- Help: examples for bulk sealing, force overwrite, and key override.

## Phase 3: EC2 Power Wrapper + AWS SSO Helper
- Goal: add `heimdall ec2` (name TBD) to list EC2 instances (id/name/state) and allow start/stop actions.
- Prereqs: ensure `aws` CLI present; if missing, guide installation. Do **not** auto-bootstrap SSO inside EC2; instead offer a dedicated SSO setup command.
- Dedicated SSO setup: `heimdall aws-sso` guides you through `aws configure sso` using defaults (start URL `https://aies.awsapps.com/start`, region `ap-southeast-5`) or custom values; it checks for profile conflicts and lets the AWS CLI write config.
- Command UX:
  - `heimdall ec2` (interactive menu for list/start/stop).
  - `heimdall ec2 list [--profile p] [--region r]` (default region `ap-southeast-5`).
  - `heimdall ec2 start <instance-id> [...]` and `heimdall ec2 stop <instance-id> [...]`, with interactive selection when no IDs passed and confirmation before stop.
  - Optional filters for running/stopped lists to reduce choices (stretch).
- Safety: confirm before stopping multiple instances; show expected cost-impact note when starting.
- Output: concise table (id, name, state, type, az) with color for state; JSON option for scripting.
- Help: examples for list/start/stop and reference to SSO setup command.

## Preflight checks for top-level commands
- Teleport: ensure `tsh` is present before running teleport flows; if missing, print install guidance.
- Secret Manager: ensure `aws` CLI is present before running secret flows; if missing, prompt to install AWS CLI v2.
- Sealed secret: ensure `kubeseal` is present before sealing; if missing, instruct install and point to the public key location.
- EC2: ensure `aws` CLI present and SSO configured; otherwise guide through SSO bootstrap, then proceed.

## Open Questions
- Confirm target Go version (default to 1.23+); ok to upgrade Teleport code paths accordingly.
- Any preferred image layout/tags or base image for ECR (distroless vs alpine vs scratch)?
- Future top-level command naming (e.g., `sealed-secret`/`ec2`) and whether to reserve aliases now.
