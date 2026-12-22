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
Run `cargo fmt --check` and `cargo test`. Confirm `cargo run --quiet` prints `{"status":"ok"}` and exits with code 0. See [the spec](SPEC.md) and [agent guidance](AGENTS.md).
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
- AC-01 The JSON object has exactly one key, status, with value ok.
- AC-02 The program exits successfully without environment variables.
<End>
<Start AGENTS.md>
# Contributor instructions

## Workflow
Read README.md for commands, SPEC.md for requirements and PLAN.md for current work. Inspect local changes and reproduce the problem. Split work by acceptance ID. For parallel work agree on interfaces and assign one owner per file. The lead integrates, reviews the combined diff and checks the result.

## Boundaries
Preserve user files. Follow existing conventions and limit changes to the agreed scope. Keep project decisions in SPEC.md and record delivered behavior in CHANGELOG.md.

## Checks
Add a regression test first. Run the README checks, review for regressions and data loss, and verify each affected criterion before marking work complete.

## Handoff
Update PLAN.md. Report the result, files changed, verification evidence including skipped checks, and the next step or remaining risk.
<End>
<Start PLAN.md>
# Hello Relay plan

## Milestones
Verify the local health message before extending the interface.

## Tasks
Check the JSON shape against AC-01 and the exit status against AC-02.

## Dependencies
Cargo needs access to serde_json for the first build.

## Current state
The entry point and unit test are supplied. Run the README checks in a trusted environment.
<End>
<Start CHANGELOG.md>
# Hello Relay changelog

## Unreleased
- Added a local command that prints a JSON health message.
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
