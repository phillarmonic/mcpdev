# Changelog

Keep this file in reverse chronological order. Every release that changes the MCP protocol matrix or the on-disk snapshot schema must name those changes in the notes (eras `2025-11-25` and `2026-07-28`; snapshot `schema_version` is currently `1`). Do not describe a schema bump as a compatible no-op.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Release sections are promoted from `Unreleased` by `xdrun prepare-release`.

## [Unreleased]

### Added

- The docs site publishes `llms.txt` and `robots.txt`, and the README and install docs include a prompt asking a coding agent to read `llms.txt` and set up `mcpdev`.

### Fixed

## [0.3.0] - 2026-12-20

### Added

- `mcpdev lint` checks advertised tool input schemas for shapes strict clients reject, including array schemas with missing or untyped `items`. Findings carry a stable code and JSON Pointer, human and JSON output are deterministic, and a finding exits `30`.

- The scenario suite JSON Schema is published at [suite.v1.json](https://phillarmonic.github.io/mcpdev/schema/suite.v1.json), beside the `mcpdev.toml` schema, and its `$id` now names that URL instead of the unresolvable `phillarmonic.dev`. A YAML suite can point an editor at it with `# yaml-language-server: $schema=...` on the first line. Publishing exposed that the file had never been parsed: a `jsonPath` pattern carried a bare `\$` escape, so the document was not valid JSON. A test now parses the embedded schema, pins `$id`, and fails when the site copy drifts.

### Fixed

## [0.2.1] - 2026-12-01

### Added

- `xdrun prepare-release` cuts a release from the changelog: it refuses a version that is already tagged, promotes `Unreleased` into a dated section, aligns the version in every file, and runs `xdrun ci`. `xdrun release-notes` turns the promoted section into the GitHub release body, so the release page describes the change instead of listing pull request titles.
- A published [JSON Schema for `mcpdev.toml`](https://phillarmonic.github.io/mcpdev/schema/mcpdev.v1.json), pointed at from the first line with `#:schema`. Editors complete and validate profiles while the file is typed. A `"$schema"` key is accepted and ignored for the JSON-style habit; neither form replaces the load-time checks for interpolation, secrets, or URL policy.

### Fixed

- A `watch` run stopped while a reconnect handshake is still in flight exits `0` instead of `10`. The shutdown note still names the child that died from its closed pipes, but a requested stop is not a connection failure.

## [0.2.0] - 2026-12-01

### Added

- An [AI agents](docs/guides/ai-agents.md) guide describing the public `mcpdev` Repertoire skill, the managed `AGENTS.md` pointer, and the `setup-mcpdev` action it shares a release with.
- Typed substitution for scenario captures: a suite argument that is exactly one `${capture}` placeholder sends the captured JSON type instead of its string form, so a captured id reaches an integer field as a number.
- Exact-number preservation: a captured whole number keeps every source digit, including values above 2^53 that `float64` would round.
- The fixture laboratory's `typed` tool answers `-32602` naming the field when an argument's JSON kind does not match its declared schema, so a suite that sends a string where an integer is declared fails at the call.

### Changed

- Typed capture changes what a string field receives: a whole-token numeric capture now sends a number instead of its string form, so the field schema decides whether the call succeeds. Placeholders embedded in longer strings, variables, and secrets still send text.

### Fixed

- A stdio child that exits before writing JSON-RPC now reports a connection failure when the OS closes the pipe first, instead of an internal error.
- A captured whole number above 2^53 keeps every source digit on its way into a tool argument, because the runner and the `--args` decode now read the literal number text instead of rounding it through `float64`.

## [0.1.1] - 2026-11-10

### Changed

- The macOS and Windows matrix jobs run on pushes to `master`, not only on pull requests.
- The [`setup-mcpdev`](https://github.com/phillarmonic/setup-mcpdev) GitHub Action is documented in [GitHub Actions](docs/guides/github-actions.md) and linked from the README.

### Fixed

- Stdio shutdown errors and watch notes include the child's stderr tail when the child dies during shutdown.

[Unreleased]: https://github.com/phillarmonic/mcpdev/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/phillarmonic/mcpdev/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/phillarmonic/mcpdev/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/phillarmonic/mcpdev/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/phillarmonic/mcpdev/compare/v0.1.0...v0.1.1
