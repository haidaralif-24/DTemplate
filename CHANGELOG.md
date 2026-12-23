# DTemplate changelog

## Unreleased

No pending changes.

## 1.0.1 — 2026-12-23

- The project wizard now accepts an existing parent or a full path ending in the project name. Missing folders and collisions are reported at Project location, before skill selection.
- Huh v2 text and selection controls add cursor editing, clearer selection feedback and a live destination preview.

- Added a curl installer for verified releases and a local `--source` build option. Both use `~/.local/bin` by default and preserve existing installations.

## 1.0.0 — 2026-12-22

### Changed

- The executable and project configuration use the same name. Build with `go build -o dtemplate ./cmd/dtemplate`. Projects use `dtemplate.json`.
- All profiles and Seed v1 packets require PLAN.md and CHANGELOG.md alongside README.md, SPEC.md and AGENTS.md. The example, prompt and schema reflect the new contract.
- Adoption rejects incomplete configuration, ambiguous paths, linked managed files and conflicting names before adding templates.
- Bubble Tea v2 now handles terminal input, resizing and rendering. Bracketed paste is limited to text fields. Offline builds require the Go modules to be cached.
- Source now lives under cmd/dtemplate and internal packages. The binary embeds reusable templates, prompts and examples from assets.

### Added

- `dtemplate tui` provides keyboard navigation, reviewed creation and adoption, Seed import, repository inspection, skill inventory, prompt viewing and tool diagnostics on macOS and Linux.
- Direct offline scaffolding for five languages across six profiles, including dry-run previews and portable contributor instructions.
- Optional local skill copying, inventory, audit drift findings and read-only sync previews.
- Version reporting, optional tool discovery, Bash, Zsh and Fish completions and JSON help.

## 0.1

The offline CLI checks and creates projects from DTemplate Seed v1 packets. It also audits existing repositories and adds missing documentation templates on request.
