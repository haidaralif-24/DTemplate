Generate one DTemplate Seed v1 Markdown packet for my project brief. Output only the packet, preferably in one four-backtick markdown code block so I can copy it. No preamble. Use exactly this structure, replacing the example content with project-specific details. The example shows a complete minimal Rust project.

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
````

Rules
- PROJECT must come first. Use strict JSON, format 1, lowercase kebab-case name (letters first), language rust, python, go, typescript or javascript. Include dependencies and devDependencies as maps. Versions are strings. No comments, install scripts, URLs, local paths or Git dependencies.
- Go uses module paths and v-prefixed semantic versions. Match the path's major version suffix, such as `example.com/lib/v2` for `v2.0.0` or `gopkg.in/yaml.v2` for `v2.4.0`. Go test dependencies share the same require block. Rust uses Cargo edition 2024. A crate can also use {"version":"1","features":["derive"]}. Python uses PEP 621, Python >=3.11, and specifiers like ">=2,<3". JS/TS use private ESM package.json with registry version ranges. Use pnpm for all JS/TS commands. Declare typescript as a dev dependency for TS if needed. DTemplate creates the root manifest, dtemplate.json and .gitignore. Omit those blocks.
- Use <Start relative/path> and <End> alone on lines. No nested blocks, absolute paths, hidden paths, lockfiles, credentials or shell commands to execute during generation. Include only plain text project files. Do not wrap individual file contents in extra fences. Use normal Markdown fences inside documents as needed.
- Include the five exact root document names above. Keep each required ## heading exactly as shown, in order, with substantive content. Extra sections are allowed. README describes what works today and how to run it. SPEC defines scope, interfaces, failure cases and numbered acceptance tests. Keep AGENTS portable. Cover discovery, task breakdown, parallel file ownership, integration, user file preservation, tests, review, document updates and evidence at handoff. Keep project details in the other documents. PLAN tracks current tasks, dependencies and next steps. CHANGELOG records delivered changes only. Never claim to have run checks you did not run.
- Include minimal runnable source and tests unless I request docs only. Match commands to the files supplied. No filler or ellipses. Close every block.

Project brief:
