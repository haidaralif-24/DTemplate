# DTemplate 1.0

## Milestones

1. Standardize the command, configuration, Seed v1 and five root documents.
2. Share project rendering between direct starters and validated packets.
3. Verify adoption, local skills, automation and cross-platform readiness.

## Tasks

- [x] AC-15 — Validate the folder at entry, preview the effective destination and use Huh controls throughout the wizard.

- [x] AC-14 — Verify installation from GitHub and from a local checkout.

- [x] AC-11 — Separate the executable, internal packages, assets and end-to-end tests.
- [x] AC-12, AC-13 — Implement and verify explicit terminal workflows.
- [x] AC-01, AC-02, AC-07 — Align the repository, schema, agent guidance, prompt and Rust example.
- [x] AC-03, AC-04, AC-05 — Exercise all 30 starters, synthetic skill copies and read-only previews.
- [x] AC-08, AC-09 — Test discovery commands, missing tools, adoption and interrupted writes.
- [x] AC-06, AC-10 — Complete integrated verification and record outstanding platform checks.

## Dependencies

Use [README.md](README.md) for toolchains and [AGENTS.md](AGENTS.md) for checks. Cache the pinned Go modules before building offline.

## Current state

Version 1.0.1 adds Huh controls and early location validation under AC-15. The dnotes fixture covers full-path entry, missing parents, collisions and cancellation. Version 1.0.0 covers AC-01 through AC-13. The AC-14 installer now targets v1.0.1. A pseudo-terminal test of the packaged macOS ARM64 binary created one dnotes folder with three synthetic skills and passed audit. Both installation paths passed in disposable directories, including checksum failure, a custom path, an existing destination and a dangling symlink. Update the pinned version in install.sh and its fixture when publishing the next release. The direct starter matrix covers 30 combinations. Fish 4.10.0 loaded the generated completion in an isolated interactive session. The macOS pseudo-terminal checks covered preview cancellation, bracketed paste, creation, audit and terminal restoration.

The [Verify workflow](https://github.com/haidaralif-24/DTemplate/actions/workflows/check.yml) records the macOS and Linux results by commit. Publish only from a commit that passed both jobs. The [release page](https://github.com/haidaralif-24/DTemplate/releases/tag/v1.0.1) holds platform archives and SHA256SUMS.
