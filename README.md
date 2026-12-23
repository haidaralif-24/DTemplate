# DTemplate

## Overview

Start a small project from local templates, turn a reviewed Seed v1 packet into files, or check an existing repository against a shared documentation standard. The terminal interface uses Huh v2 fields and Bubble Tea v2. The CLI and TUI share the same project operations. Generation works offline and never runs packet code, installs dependencies or initializes Git.

## Status

Download [DTemplate v1.0.1](https://github.com/haidaralif-24/DTemplate/releases/tag/v1.0.1) for macOS or Linux on ARM64 or AMD64. Verify the archive against SHA256SUMS before extracting it. Seed v1 now requires five documents, including PLAN.md and CHANGELOG.md. Audit checks structure only. Review code, manifests and agent instructions before trusting a project.

## Quick start

### Install with curl

Run this in a shell on macOS or Linux. The [installer](install.sh) selects the v1.0.1 archive for your CPU, checks it against the release's SHA256SUMS and installs the executable in `$HOME/.local/bin`. This route requires curl, tar and either sha256sum or shasum. Go is optional.

```sh
curl -fsSL https://raw.githubusercontent.com/haidaralif-24/DTemplate/main/install.sh | sh
```

To choose another directory, replace `| sh` with `| sh -s -- --bin-dir "$HOME/bin"`. The installer refuses to overwrite an existing `dtemplate`. It never edits shell startup files or requests sudo.

If you already have v1.0.0, you can try the new release alongside it without replacing your binary.

```sh
curl -fsSL https://raw.githubusercontent.com/haidaralif-24/DTemplate/main/install.sh | sh -s -- --bin-dir "$HOME/.local/dtemplate-1.0.1/bin"
"$HOME/.local/dtemplate-1.0.1/bin/dtemplate" tui
```

### Build from source

Alternatively, use Go 1.25 or newer. From an existing checkout, run just the last command.

```sh
git clone https://github.com/haidaralif-24/DTemplate.git
cd DTemplate
sh install.sh --source
```

The first build needs the pinned Go modules. To prepare for offline builds, run `go mod download` and `go mod verify` while connected. Then run `GOPROXY=off sh install.sh --source`. For a development binary in the current directory, run `go build -o dtemplate ./cmd/dtemplate`.

### Check your installation

Add the chosen directory to your shell's PATH if needed. For Bash or Zsh with the default directory, run `export PATH="$HOME/.local/bin:$PATH"`. For Fish, run `set -gx PATH "$HOME/.local/bin" $PATH`.

```sh
dtemplate version
dtemplate doctor
work=$(mktemp -d)
dtemplate scaffold relay --language go --profile systems --into "$work" --dry-run
dtemplate scaffold relay --language go --profile systems --into "$work"
dtemplate audit "$work/relay"
```

With Go installed, run `(cd "$work/relay" && go run .)` to see `Hello, relay!`.

### Interactive terminal

Run `dtemplate tui` in a macOS or Linux terminal. Use the arrow keys or j/k to choose a workflow, Enter to continue and Esc to go back. Press Ctrl+U to clear a field, ? for dashboard help or Ctrl+C to quit. Leave the directory blank for the current directory.

- **Create project** asks for the name, project location, language, profile and optional trusted skills. For a project named `dnotes`, leave the location blank or enter `dnotes` to create `./dnotes`. You can also enter an existing parent such as `/work` or the full path `/work/dnotes`. The parent must exist. Check the displayed destination before continuing. Review the equivalent CLI command, paths and manifest. Press `y` when the write prompt appears. Bracketed paste only fills text fields.
- **Import Seed** reads a regular packet file. Choose its profile and destination. The preview uses the validated in-memory copy.
- **Initialize repository** previews missing files. Automatic settings use existing configuration or manifest inference. Choose explicit settings when the manifest is missing or ambiguous.
- **Audit repository**, **Sync preview**, **Project skills**, **Generate prompt** and **Doctor** are read-only. Use arrows or Page Up and Page Down to scroll.

Press `q` on a preview to cancel and return to the menu. Press `q` on the dashboard to quit. Use ordinary CLI commands for redirected input, JSON and unattended tasks.

### Choose a starter

Use a lowercase kebab-case name starting with a letter, up to 64 characters. Choose an existing, writable parent directory. The project directory must be new. Omit `--profile` for base.

| Language | Manifest and entry point | Local smoke test |
| --- | --- | --- |
| rust | Cargo.toml, src/main.rs | Rust 1.85+ with `cargo run --offline --quiet` |
| go | go.mod, main.go | Go 1.24+ with `go run .` |
| python | pyproject.toml, main.py | Python 3.11+ with `python3 main.py` |
| javascript | package.json, main.js | Node 24+ with `pnpm exec node main.js` |
| typescript | package.json, main.ts | Node 24+ with `pnpm exec node main.ts` |

Each starter includes README.md, SPEC.md, AGENTS.md, PLAN.md, CHANGELOG.md, dtemplate.json, .gitignore and any profile documents. Go starters use example.com as a placeholder module host. Native TypeScript execution strips types without type checking. Profiles add documentation for the domain and leave framework choices open.

### Start from chat

Try the bundled Rust packet first.

```sh
work=$(mktemp -d)
dtemplate example | dtemplate check - --json --non-interactive
dtemplate example | dtemplate new - --into "$work" --non-interactive
dtemplate audit "$work/hello-relay"
```

To generate your own packet on macOS, follow these steps.

1. Run `dtemplate prompt --profile systems | pbcopy`. Paste into your assistant and append a brief.
2. Copy the complete response. Run `dtemplate check --profile systems` in an interactive Mac terminal. Review the files and manifest.
3. Run `dtemplate new --profile systems` with the same clipboard. The project name comes from PROJECT.

On Linux or in an agent, use `dtemplate check packet.md --json` and `dtemplate new packet.md --json --into .`. Use `-` for piped input. The example is [here](assets/examples/hello.md). Print `dtemplate schema --json` for supported languages, required headings and profiles.

### Adopt an existing repository

Run `dtemplate audit . --profile web --language typescript` to inspect a repository without config. Use `dtemplate init . --profile web --language typescript` to add only missing documents and config. Fill the TODOs and rerun `dtemplate audit .`. Init leaves existing content unchanged. With no config or language flag, a regular package.json file defaults to JavaScript. Specify `--language` if the repository has no recognized manifest file or has several.

| Profile | Additional Markdown files |
| --- | --- |
| base | None |
| systems | ARCHITECTURE, BENCHMARKS |
| web | ARCHITECTURE, DEPLOYMENT |
| embedded | HARDWARE, ARCHITECTURE, BENCHMARKS |
| ai | ARCHITECTURE, EVALUATION, DEPLOYMENT |
| research | METHODS, SOURCES |

Use the optional `"extra": ["docs/DECISIONS.md"]` field in dtemplate.json for your own required files. Paths that differ only in case or use a required file as a directory are rejected before init writes templates. Rerun init to add missing templates. Configured values take precedence and conflicting flags fail.

### Inspect skills and drift

Use `dtemplate skills list .` to inspect local copies. Opt in to copying all three supported skills with `dtemplate scaffold relay --language rust --with-skills` or choose the copy option in the creation wizard. It reads ponytail, ponytail-review and verification-before-completion from `~/.codex/skills/<name>/SKILL.md`. Each directory must contain just that regular file with a matching frontmatter name and a body. Review sources before enabling them. Omit the flag if any are unavailable. Installation or catalog approval remains separate.

Copies live in `.agents/skills/<name>/SKILL.md`. The config stores SHA-256 digests. Inventory reports present, missing, invalid or modified. Audit reports drift only for configured copies. Run `dtemplate sync . --dry-run` to preview structural findings, missing configuration and drift. No command updates existing copies or rewrites prose.

### Automation and troubleshooting

Use `dtemplate --help` for command discovery. All non-TUI commands accept `--json --non-interactive`. Pass explicit files or pipe to `-`. JSON includes `success`, with `issues` for findings or `error` on failure. Exit 0 means success, including init and previews with findings. Exit 1 means audit findings. Exit 2 means invalid input or an I/O failure.

- Run `dtemplate doctor` to check PATH for optional tools. Check versions separately.
- Run `dtemplate completion zsh` to print command completions. Use `bash` or `fish` for those shells. Review the output before sourcing it. Zsh needs compinit.
- Use real directories and regular files, including for the packet input. On macOS use `mktemp -d` instead of the linked /tmp directory.
- If creation fails midway, inspect the partial project. Retry in a fresh destination. For interrupted init, inspect new files and rerun init to add missing ones. Edit incomplete files manually.

### Source layout

| Path | Responsibility |
| --- | --- |
| `cmd/dtemplate/` | Executable entry point |
| `internal/cli/` and `internal/tui/` | Command dispatch, output and interactive screens |
| `internal/project/` and `internal/seed/` | Project rules, rendering, packet validation and prompt generation |
| `internal/repository/` | Adoption, inspection, file creation and path checks |
| `internal/skills/`, `internal/diagnostics/`, `internal/textfile/` | Skill handling, tool discovery and bounded reads |
| `assets/` | Embedded prompts, examples and reusable starter templates |
| `tests/` | Cross-package and compiled CLI tests |
| `skills/` | Distributable agent instructions |

Unit tests live alongside the packages they exercise. Use `go run ./cmd/dtemplate tui` during development. Rebuild after changing embedded files.

## Verification

Run the [repository checks](AGENTS.md#checks) from the source root. Run `sh tests/install.sh` to exercise both installation paths with local fixtures. CI runs on macOS and Linux. See [SPEC.md](SPEC.md) for the acceptance contract and [the portable agent skill](skills/dtemplate-seed/SKILL.md) for unattended workflows.
