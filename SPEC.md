# DTemplate specification

## Goal

Keep a human and an unattended coding agent on the same project standard from initial generation through maintenance.

## Scope

The current CLI uses one project, one primary language, one root manifest and one optional `dtemplate.json` configuration file. Offline generation and structural documentation checks only. The CLI does not resolve dependency versions, verify technical claims, migrate existing content or execute packet files.

## Design

### Current contract · DTemplate Seed v1

PROJECT comes first. Each block starts with a standalone `<Start path>` and ends with `<End>`. One outer Markdown fence is optional. Delimiter lines are reserved even inside file contents. Use UTF-8, up to 8 MiB and 512 blocks. ASCII path segments start with a letter, digit or underscore. Subsequent characters can include dots and hyphens. Paths are relative. No hidden segments, repeated paths or case collisions.

The JSON header requires integer format 1, a lower-case kebab name beginning with a letter, language, dependencies and devDependencies. The latter two are objects. Duplicate fields are rejected, including case variants of top-level fields. Use registry version strings. Rust also supports objects with version and features. Go combines both groups and checks that each module path agrees with its version's major number. See [the embedded prompt](assets/prompts/seed.md). The package manager determines actual compatibility.

The `dtemplate` command writes `dtemplate.json` on new projects and during init when no configuration exists. Its keys are `format`, `profile`, `language` and optional `extra` and `skills` (skill name to lowercase SHA-256 digest). The configuration is generated locally. A packet cannot supply it.

The base profile requires README, SPEC, AGENTS, PLAN and CHANGELOG in Markdown. Each uses the ordered level-two headings returned by `dtemplate schema --json`. Extra headings are allowed. Profile documents must be nonempty and generated TODO markers fail audit. Auditing verifies the root manifest exists and has content. A directory without config uses the base profile unless overridden. In the absence of a configured or explicit language, one recognized regular root manifest file is required for language inference. Configured document paths are checked for case and file-versus-directory collisions before init writes templates.

Check reads the full input without writing. New validates again and reserves a fresh directory. Files are created exclusively. An I/O error can leave partial output. Inspect it before retrying. Init can add templates in an existing project. A successful init may list pending issues.

For automation use a file or stdin and `--json`. Success exits 0. Audit findings exit 1. Input and filesystem errors exit 2. JSON has a boolean success field. Audit findings use issues and other errors use error. Schema is a discovery object with an example.

### v1.0 · shared project standard

Use the same five root documents for every new project and profile. Keep the existing ordered headings for README, SPEC and AGENTS. Add ordered sections for PLAN and CHANGELOG. Additional project-specific sections remain allowed. Keep profile documents additive.

| File | Owns | Required level-two headings in order |
| --- | --- | --- |
| README.md | How to use and check the project | Overview, Status, Quick start, Verification |
| SPEC.md | Behavior, scope and observable acceptance tests | Goal, Scope, Design, Acceptance criteria |
| AGENTS.md | Collaboration, constraints and evidence | Workflow, Boundaries, Checks, Handoff |
| PLAN.md | Work in progress and resumption | Milestones, Tasks, Dependencies, Current state |
| CHANGELOG.md | Delivered user-visible behavior | Unreleased, followed by optional release headings |

The generated working agreement must be useful across projects. Include the five document roles, one owner per change, the lead’s integration responsibilities, test commands or a link to README, preservation of user files and a result/files/evidence/next handoff. Keep personal and machine-specific instructions global. Use pnpm for JavaScript workflows.

Use the same document rules for scaffold, prompt, example, schema, check, new, init and audit. Update the embedded example and its prompt together. A new packet must supply all required documents. Direct scaffolding supplies them locally. For existing projects, init creates only missing documents with explicit unfinished markers. Keep the existing distinction between unfinished work and invalid input.

### v1.0 · local commands

- `dtemplate scaffold NAME --language LANG [--profile PROFILE] [--into DIR] [--dry-run]` builds a fresh project without an AI packet. Default to base and the current parent directory. Reuse the existing name validation, manifests, profile layout, .gitignore, config and exclusive file creation. Provide a minimal entry point per language, honest setup instructions and useful starting documents. No network, dependency resolution, Git initialization or code execution.
- `dtemplate skills list [DIR]` reports the project copies of `ponytail`, `ponytail-review` and `verification-before-completion` under `.agents/skills/<name>/SKILL.md`. Distinguish missing, invalid, modified and present. Skill content is data. Ignore unrelated skills. A regular Markdown file with matching frontmatter is required. Reject linked paths and never follow a link outside the selected directory.
- For a new scaffold only, an explicit `--with-skills` requests copies of those three already-installed single-file skills from the user's local `~/.codex/skills`. Preflight all sources before writing. Missing, linked, mismatched or multi-file sources fail without creating a project. No catalog installs, bundled third-party text, global writes or silent updates. Use isolated synthetic homes in tests. A project that opts in records the expected copies and their content hashes in `dtemplate.json` so audit can detect missing or changed files offline. Never accept a source path, skill or hidden path from a packet.
- `dtemplate sync [DIR] --dry-run` previews missing required files, structural findings and any configured skill drift. Show paths and reasons, with stable ordering. Treat authored project prose as editable. No destructive replacement, automatic migration or write mode in v1.0. Without the flag, fail with usage guidance.

### Operational decisions

Starter profiles add domain notes to a dependency-free host program. Direct Go modules use example.com/NAME to avoid standard library collisions. Seed packets retain their bare Go module name. Rust starters reject Cargo binary names build, deps, examples and incremental. TypeScript uses Node native type stripping. No starter requires a registry during generation or its smoke test.

Use existing real project and output directories. Parent directories above the selected root are trusted. Refuse linked managed path components, case variants and ambiguous directory traversal. Use regular files for explicit packet inputs. Limit each document, config and skill read to 8 MiB. Creation is exclusive and nontransactional. Never remove partial output automatically. Keep .gitignore local to fresh generation. Init and audit allow existing ignore policies. Sync adds missing configuration to the audit findings.

Skill frontmatter uses a single top-level plain or quoted name between delimiter lines and a nonempty UTF-8 body. Hash the original bytes. Inventory compares project copies only to configured digests. Doctor uses PATH lookup only. Completion suggests top-level commands. All non-TUI commands support JSON and unattended operation.

### Terminal interface

The executable in cmd/dtemplate delegates to internal/cli. Explicit `dtemplate tui` sessions use a separate view and navigation model under internal/tui. Huh v2 manages text and selection fields. Bubble Tea v2 manages terminal state, rendering, input events and resize notifications. Pin the Go 1.25-compatible release in go.mod. Keep terminal dependencies in internal/tui. Offline builds require cached modules. Runtime operations remain offline. No implicit launches, clipboard reads, shell commands or additional configuration files are involved.

Interactive creation holds the reviewed file map in memory and checks the destination again before exclusive creation. Adoption recalculates the missing file list and refuses to continue if it changed. For direct scaffolding, a location ending in the exact project name is the destination. Otherwise it is the existing parent, with blank meaning the current directory. The CLI flag `--into` always names a parent. The preview briefly suppresses queued confirmation keys when it opens. A timer from a previous preview, bracketed paste, key release or undersized window cannot confirm a write. The terminal requires at least 32 columns and 10 rows. Escape returns to the previous step. No operation replaces existing files.

### Installation

The POSIX shell installer targets the pinned v1.0.0 release on Darwin and Linux for ARM64 and AMD64. Verify the exact archive against the checksum file from the same GitHub release before extracting the executable. This checks integrity and relies on the release publisher for authenticity. Source mode builds the local checkout with Go. Stage in the selected bin directory and create the final name with a hard link so competing installers cannot overwrite it. The target filesystem must support hard links.

## Acceptance criteria

### Version 1.0

| ID | Observable result |
| --- | --- |
| AC-01 | Help, diagnostics, README, skill, CI and built binary use `dtemplate`. New and init write only `dtemplate.json`. The repository passes self-audit. |
| AC-02 | Schema lists the five documents. Prompt and example agree. Direct, piped and fenced Rust packets round-trip. Missing, empty, out-of-order or unfinished required sections fail validation. Profile requirements still apply. |
| AC-03 | Scaffold works across all five languages and six profiles. Dry-run predicts the paths without writes. A new project passes audit. Invalid names, collisions and existing destinations leave contents unchanged. |
| AC-04 | No skills are copied by default. Explicit opt-in with three synthetic local sources creates valid independent copies. Missing or unsafe sources fail before writes. Inventory and audit report missing or changed expected skills. Packets containing hidden paths fail. |
| AC-05 | Sync preview makes no changes, including on a second run. It reports actionable paths, skips unrelated prose and rejects a missing dry-run flag. Repeated init preserves edited files. |
| AC-06 | All commands intended for automation accept JSON and non-interactive operation. Stable exit codes are 0 for successful operations including previews, 1 for audit findings and 2 for invalid input or I/O errors. Tests cover these cases and the repository checks pass. CI covers macOS and Linux. |
| AC-07 | Generated instructions cover discovery, decomposition, ownership, review, verification, document upkeep and concise handoffs. Profile notes remain separate. |
| AC-08 | Version reports build identity. Doctor reports optional local tool availability without running tools. Completion prints Bash, Zsh or Fish command suggestions. Help and README cover installation, examples and recovery. |
| AC-09 | Reject incomplete config, reserved path conflicts, linked managed files and unsafe adoption before writes. Exclusive creation protects partial trees on retry. Test malformed inputs and permission failures. |
| AC-10 | Run the built CLI in isolation, exercise local starters, inspect CI for both OS targets, run race and coverage checks and independently review integrated changes before release. |

### Package layout and terminal workflows

| ID | Observable result |
| --- | --- |
| AC-11 | Build cmd/dtemplate with domain packages under internal, embedded templates and a separate end-to-end suite. Preserve Seed v1, generated bytes and CLI behavior. |
| AC-12 | Explicit terminal mode provides scaffold, packet import, adoption, audit, preview, inventory, prompt and diagnostics. Reject automation flags and redirected sessions before interaction. |
| AC-13 | Both interfaces share operations. Show planned files before creation, preserve user data on cancellation, and test parity, resizing, navigation and write safeguards. |
| AC-14 | The curl installer verifies the archive and the local source installer builds with cached modules. Both support a custom bin directory, preserve existing files and links, and leave no partial executable after failure. |
| AC-15 | The Huh wizard shows the target folder and validates it before language and skills. A path ending in the exact project name selects that destination. Other paths select existing parents. Missing parents, links and collisions fail without creating anything. |
