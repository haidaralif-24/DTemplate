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
