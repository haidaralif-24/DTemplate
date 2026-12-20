# DTemplate

## Overview

DTemplate turns a single AI response into a project directory. Its CLI, `darz`, checks the same documentation structure when you start a project and when you revisit it months later. It uses the Go standard library and runs offline.

## Status

Version 0.1 reads Darz Seed v1 packets for Rust, Go, Python, JavaScript and TypeScript. It creates a root manifest, `.gitignore`, `darz.json` and the supplied files. Review the packet before building. DTemplate never installs dependencies or runs generated code. A passing audit checks structure only.

## Quick start

Use Go 1.25 or later. From this directory on macOS or Linux, run

```sh
go build -o darz .
./darz example | ./darz check -
./darz example | ./darz new - --into /tmp
./darz audit /tmp/hello-relay
```

The demo requires a free destination named `hello-relay`. For daily use, put the binary in a directory on PATH. Check `command -v darz` first if you installed the Python prototype.

```sh
mkdir -p "$HOME/.local/bin"
cp -in ./darz "$HOME/.local/bin/darz"
export PATH="$HOME/.local/bin:$PATH"
```

### Start from chat

1. Run `darz prompt --profile systems | pbcopy`. Paste into your assistant and append a brief.
2. Copy the complete response. Run `darz check --profile systems` in an interactive Mac terminal. Review the files and manifest.
3. Run `darz new --profile systems` with the same clipboard. The project name comes from PROJECT.

On Linux or in an agent, use `darz check packet.md --json` and `darz new packet.md --json --into .`. Use `-` for piped input. The example is [here](examples/hello.md). Print `darz schema --json` for supported languages, required headings and profiles.

### Adopt an existing repository

Run `darz audit . --profile web --language typescript` to inspect a repository without config. Use `darz init . --profile web --language typescript` to add only missing documents and config. Fill the TODOs and rerun `darz audit .`. Init leaves existing content unchanged. With no config or language flag, a regular package.json file defaults to JavaScript. Specify `--language` if the repository has no recognized manifest file or has several.

| Profile | Additional Markdown files |
| --- | --- |
| base | None |
| systems | ARCHITECTURE, BENCHMARKS |
| web | ARCHITECTURE, DEPLOYMENT |
| embedded | HARDWARE, ARCHITECTURE, BENCHMARKS |
| ai | ARCHITECTURE, EVALUATION, DEPLOYMENT |
| research | METHODS, SOURCES |

Use the optional `"extra": ["docs/DECISIONS.md"]` field in darz.json for your own required files. Paths that differ only in case or use a required file as a directory are rejected before init writes templates. Rerun init to add missing templates. Configured values take precedence and conflicting flags fail.

## Verification

Run `go test ./...`, `go vet ./...` and `go run . audit . --json`. See [SPEC.md](SPEC.md) for the validation contract and [AGENTS.md](AGENTS.md) for development instructions. A portable [agent skill](skills/darz-seed/SKILL.md) is included.
