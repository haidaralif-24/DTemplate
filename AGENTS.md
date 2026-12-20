# DTemplate engineering guide

## Workflow

Read SPEC.md and reproduce the requested behavior with a fixture. Keep the legacy Rust example working. Check the current diff before editing.

## Boundaries

Keep parsing and documentation rules in packet.go, language output in manifest.go and I/O in main.go. Use the standard library. Never execute packet content or install packages during generation. Preserve existing user files.

## Checks

Run `gofmt -w *.go` on edited Go sources, `go test ./...`, `go vet ./...` and `go run . audit . --json`. For protocol changes, test the prompt and example together and add a malformed fixture.

## Handoff

Report behavior changes, compatibility impact, executed tests and remaining risks. Update the example and prompt when a contract changes.
