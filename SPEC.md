# DTemplate protocol v1

## Goal

Keep a human and an unattended coding agent on the same project standard from initial generation through maintenance.

## Scope

One project, one primary language, one root manifest. Offline generation and structural documentation checks only. The CLI does not resolve dependency versions, verify technical claims, migrate existing content or execute packet files.

## Design

PROJECT comes first. Each block starts with a standalone `<Start path>` and ends with `<End>`. One outer Markdown fence is optional. Delimiter lines are reserved even inside file contents. Use UTF-8, up to 8 MiB and 512 blocks. ASCII path segments start with a letter, digit or underscore. Subsequent characters can include dots and hyphens. Paths are relative. No hidden segments, repeated paths or case collisions.

The JSON header requires integer format 1, a lower-case kebab name beginning with a letter, language, dependencies and devDependencies. The latter two are objects. Duplicate fields are rejected, including case variants of top-level fields. Use registry version strings. Rust also supports objects with version and features. Go combines both groups and checks that each module path agrees with its version's major number. See [the embedded prompt](prompt.md). The package manager determines actual compatibility.

The base profile requires README, SPEC and AGENTS in Markdown. Each uses the ordered level-two headings returned by `darz schema --json`. Extra headings are allowed. Profile documents must be nonempty and generated TODO markers fail audit. Auditing verifies the root manifest exists and has content. A directory without config uses the base profile unless overridden. In the absence of a configured or explicit language, one recognized regular root manifest file is required for language inference. Configured document paths are checked for case and file-versus-directory collisions before init writes templates.

Check reads the full input without writing. New validates again and reserves a fresh directory. Files are created exclusively. An I/O error can leave partial output. Inspect it before retrying. Init can add templates in an existing project. A successful init may list pending issues.

For automation use a file or stdin and `--json`. Success exits 0. Audit findings exit 1. Input and filesystem errors exit 2. JSON has a boolean success field. Audit findings use issues and other errors use error. Schema is a discovery object with an example.

## Acceptance criteria

- Piped and fenced versions of the example produce equivalent projects.
- A missing required heading or unsafe path fails before a new directory is created.
- Repeated new fails and repeated init preserves existing content.
- Each named profile rejects missing required documents.
- A generated example passes audit. An unfinished template fails.
