Generate one Darz Seed v1 Markdown packet for my project brief. Output only the packet, preferably in one four-backtick markdown code block so I can copy it. No preamble. Use exactly this structure, replacing the example content with project-specific details. The example shows a complete minimal Rust project.

````markdown
<Start PROJECT>
{"format":1,"name":"hello-relay","language":"rust","dependencies":{"serde_json":"1"},"devDependencies":{}}
<End>
<Start README.md>
# Hello Relay

## Overview
Print a JSON health message locally.

## Status
First demo. No server or credentials required.

## Quick start
Run `cargo run` with stable Rust and access to crates.io for the first build.

## Verification
Run `cargo test`. See [the spec](SPEC.md) and [agent guidance](AGENTS.md).
<End>
<Start SPEC.md>
# Hello Relay specification

## Goal
Give a developer one predictable response for checking the toolchain.

## Scope
Print one line and exit. Networking is out of scope.

## Design
The status function builds a JSON value. The entry point writes it to stdout.

## Acceptance criteria
- [ ] The JSON object has exactly one key, status, with value ok.
- [ ] The program exits successfully without environment variables.
<End>
<Start AGENTS.md>
# Contributor instructions

## Workflow
Read SPEC.md. Reproduce any failing case before editing.

## Boundaries
Keep the status function pure. No network or credential reads.

## Checks
Run `cargo fmt --check` and `cargo test` before reporting success.

## Handoff
Summarize changed behavior, test results and any remaining risks.
<End>
<Start src/main.rs>
fn status() -> serde_json::Value {
    serde_json::json!({"status": "ok"})
}

fn main() {
    println!("{}", status());
}

#[test]
fn health_message() {
    assert_eq!(status().to_string(), r#"{"status":"ok"}"#);
}
<End>
````

Rules
- PROJECT must come first. Use strict JSON, format 1, lowercase kebab-case name (letters first), language rust, python, go, typescript or javascript. Include dependencies and devDependencies as maps. Versions are strings. No comments, install scripts, URLs, local paths or Git dependencies.
- Go uses module paths and v-prefixed semantic versions. Match the path's major version suffix, such as `example.com/lib/v2` for `v2.0.0` or `gopkg.in/yaml.v2` for `v2.4.0`. Go test dependencies share the same require block. Rust uses Cargo edition 2024. A crate can also use {"version":"1","features":["derive"]}. Python uses PEP 621, Python >=3.11, and specifiers like ">=2,<3". JS/TS use private ESM package.json with npm ranges. Declare typescript as a dev dependency for TS if needed. Do not emit the root manifest. Darz creates it.
- Use <Start relative/path> and <End> alone on lines. No nested blocks, absolute paths, hidden paths, lockfiles, credentials or shell commands to execute during generation. Include only plain text project files. Do not wrap individual file contents in extra fences. Use normal Markdown fences inside documents as needed.
- Include the three exact root document names above. Keep each required ## heading exactly as shown, in order, with substantive content. Extra sections are allowed. README describes what works today and how to run it. SPEC defines scope, interfaces, failure cases and observable acceptance tests. AGENTS defines editing boundaries, checks and handoff. Keep plans separate from verified behavior. Never claim to have run checks you did not run.
- Include minimal runnable source and tests unless I request docs only. Match commands to the files supplied. No filler or ellipses. Close every block.

Project brief:
