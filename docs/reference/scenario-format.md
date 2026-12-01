---
icon: lucide/list-checks
---

# Scenario format

`internal/scenario/schema` is the versioned YAML/JSON document for `mcpdev test`. This page is the file contract. `internal/scenario/runner` connects with the same protocol services as one-shot commands and evaluates assertions. Invalid files fail at load time (usage, exit class `2`) before any MCP session is opened.

The language is deliberately small: ordered cases, one MCP operation per step, and a closed assertion set. It is not a general workflow engine. There are no loops, branches, includes, or shell steps.

Command stdout/stderr and the `test` exit classes stay those in [CLI](cli.md). Snapshot files used by compare steps stay those in [Snapshot format](snapshot-format.md).

## Document shape

YAML or JSON. The first non-space byte `{` or `[` selects JSON; anything else is YAML. Quote YAML strings that contain `{` (URI templates, interpolations) so they are not parsed as flow mappings. `schema_version` is the integer `1`. Newer versions are rejected by name. Extra properties are errors, not ignored.

| Field | Role |
| --- | --- |
| `schema_version` | Must be `1`. |
| `name` | Suite identity for reports. |
| `description` | Optional prose. |
| `target` | Exactly one of `profile`, `command` (argv array), or `url`. |
| `protocol` | Optional `auto`, `2025-11-25`, or `2026-07-28`. |
| `defaults.timeout` / `defaults.connect_timeout` | Go duration strings (`10s`). Cases may override `timeout`. |
| `variables` | String map. Literals only (no nested interpolation). |
| `secrets` | Map of `{from_env: ENV_NAME}`. No `value` field. |
| `setup` / `cleanup` | Optional hooks (see below). |
| `cases` | Non-empty. Unique `name`. Each case has a non-empty `steps` list. |

The published JSON Schema is [suite.v1.json](https://phillarmonic.github.io/mcpdev/schema/suite.v1.json), byte-identical to `internal/scenario/schema/suite.v1.json` (also `schema.FormalJSON`); a test fails if the two drift. A YAML suite can hand it to an editor on the first line:

```yaml
# yaml-language-server: $schema=https://phillarmonic.github.io/mcpdev/schema/suite.v1.json
```

JSON has no comment syntax, so a JSON suite needs the association in the editor rather than in the file.

### Target

Same exclusivity as the CLI: one connection. `command` is an argv array, the same rule as `mcpdev.toml` profiles. A shell string is invalid.

```yaml
target:
  profile: lab
# or
target:
  command: ["go", "run", "./cmd/server"]
# or
target:
  url: http://127.0.0.1:8080/mcp
```

### Secrets

Reference process environment. The loaded suite never stores the resolved value, so reports and round-trips cannot serialize it. At run time a missing `from_env` is an explicit missing-value error, not an empty string.

Use `${secrets.name}` inside later string fields (tool arguments, URIs). Do not put the token in `variables`.

## Steps

Each step has exactly one operation:

| Key | Meaning |
| --- | --- |
| `inspect` | List `tools`, `prompts`, `resources`, `templates`, or `all` (or omit `kind` for all). |
| `call` | `tools/call`. `arguments` is an opaque JSON object (including keys such as `command`). |
| `prompt` | `prompts/get`. Argument values are strings. |
| `read` | `resources/read`. Exactly one of `uri` or `template` (plus string `arguments` for RFC 6570). |
| `snapshot` | Compare the live public interface to a baseline file (`fail_on`, `ignore`, `rename` match `mcpdev diff`). |

Optional on any step:

- `id` for stable reports (unique in the case).
- `expect_failure.category` when the step must fail. Categories: `usage`, `connection`, `protocol`, `assertion`, `interface_change`, `incomplete`, `internal`, `tool_error` (`isError` from the server).
- `capture` entries `{name, path}` bind a JSON Path or JSON Pointer from this step's structured result to a case-local name. A missing path at run time is an error, not a silent empty capture. Names must not collide with `variables` or `secrets`.
- `assert` (closed set below).

Interpolation in strings: `${variable}`, `${capture}`, or `${secrets.name}`. It applies to step arguments, prompt/read string arguments, and the value-bearing assertion fields: `equal.value`, `contains.value`, and the string values inside an inline `schema`. Paths and closed-vocabulary fields (`error_category.equals`, `latency.max`) stay literal. Unknown names fail at load time when they can be proven missing, and at run time when a capture path is absent.

### Typed substitution

A placeholder's position decides the JSON type of the value it produces:

| Placeholder position | Result |
| --- | --- |
| the whole string, e.g. `"${id}"` | the captured value, with the type it was captured with |
| embedded in a longer string, e.g. `"id-${id}"` | text, always a string |
| `${variable}` or `${secrets.name}` | a string, in any position |

A numeric capture sends a JSON number, a boolean sends a boolean, `null` sends null, and an object or array sends that structure unquoted. Prompt arguments, read arguments, URIs, and hook `argv` stay on the string path whatever the position.

A suite captures a number and passes it to a tool that declares an integer argument:

```yaml
- id: seed
  call: {tool: create_item}
  capture: [{name: id, path: $.result.structured.id}]
- id: replay
  call:
    tool: delete_item
    arguments:
      # id captured 42, so this sends the JSON number 42, not the string "42"
      id: "${id}"
```

The same capture embedded in a longer string is text:

```yaml
call: {tool: log_item, arguments: {label: "id-${id}"}}
# sends the string "id-42"
```

`testdata/scenarios/valid/typed-capture.yaml` locks the whole-value rule against the fixture laboratory: the seed call captures an integer from `$.result.structured.count` and the replay call sends it back to the same `typed` tool, which refuses the quoted form with `-32602`.

A captured number is passed on with every digit intact. mcpdev keeps the JSON text of a number instead of a `float64`, so a value with no exact double form is never rounded on the way to the tool:

```yaml
- id: seed
  call: {tool: create_batch}
  capture: [{name: job, path: $.result.structured.job}]
- id: replay
  call:
    tool: cancel_batch
    arguments:
      # job captured 18014398509481985, sent back as that exact integer
      job: "${job}"
```

A `float64` stores `18014398509481985` as `18014398509481984`, so a runner that parsed captures as doubles would cancel a batch the server never issued. The preserved literal is internal: it does not appear in a report, it does not change the suite format, and `schema_version` stays `1`. A suite writes its own literals as YAML or JSON and those are read exactly as before, so an existing suite needs no edit. Assertions compare numbers as numbers: `equal.value` written as `18014398509481985` matches the captured value, an inline `schema` of `{"type": "integer"}` accepts a whole literal and rejects a fractional one, and a failure diff prints the number instead of a rounded or empty value.

## Assertions

Exactly one kind per `assert` item:

| Kind | Check |
| --- | --- |
| `equal` | JSON Path equals `value`, or equals a `variable` / prior capture. |
| `contains` | String or array at `path` contains `value`. |
| `json_path` | `exists` and/or `count` at a JSON Path. |
| `schema` | Value at `path` matches inline JSON Schema or `file`. |
| `content_type` | MIME `equals`. |
| `latency` | Step duration `max` (Go duration). |
| `error_category` | Classified failure, same vocabulary as `expect_failure`. |

The `equal.value` and `contains.value` fields accept `${...}` interpolation (see Typed substitution under Steps), so a prior capture can be asserted without duplicating its literal. Inside inline `schema`, string values interpolate too. An interpolated whole-value `equal.value` keeps the captured type, so `value: "${count}"` against a captured integer compares as the number rather than its text. The `variable:` form is unchanged: it compares the named binding directly, and `variable:` is still the clearer choice when the whole value is a binding.

Unavailable assertions are later recorded as failed or skipped by the runner. They must not be encoded as a pass in this file format.

## Setup and cleanup

Not a shell. Allowed hooks:

- `snapshot`: `{path, as?}` names a baseline file (setup only).
- `exec`: `{argv, cwd?}`. Argv array, same as profile `command`. Use this only for a local helper the operator already trusts (for example `go build`). Never interpolate server-returned strings into `argv`.

Rejected keys on the **suite document** (not inside opaque JSON) include `shell`, `sh`, `bash`, `run`, `script`, and `cmd`. `command` is only an mcpdev field on `target`, and only as an argv array. The same names are allowed as keys inside `call.arguments`, `prompt.arguments`, `read.arguments`, and assertion `value` / inline `schema` objects, because those are MCP or JSON payloads rather than mcpdev spawn configuration.

A server tool that takes a command can look like this (the `command` key is the tool argument):

```yaml
call:
  tool: run_command
  arguments:
    command: testdata/mcpdev/fixtures/vendor/bin/phpunit
    cwd: "${secrets.workspace}"
```

mcpdev itself locks that envelope with `testdata/scenarios/valid/call-command-arg.yaml`: `echo` plus a `command` argument, then `fail` with `expect_failure.category: tool_error` and `$.result.isError`. Interpreter lookup on a merged PATH belongs to the server process, not this file format.

## Examples

Valid suites live in `testdata/scenarios/valid/` (YAML covering profile targets, the stdio lab primitives, and a captured integer that reaches a typed argument, JSON covering a stdio argv target). Invalid suites in `testdata/scenarios/invalid/` cover shell keys, mixed operations, string `target.command`, unknown fields, inline secret values, and missing interpolations. Load reports every useful issue in one usage error.

```bash
mcpdev --profile lab test testdata/scenarios/valid/stdio-profile.yaml
mcpdev --command ./bin/server test testdata/scenarios/valid/stdio.json
```

How cases run, reports, and cleanup is in [Declarative tests](../guides/testing.md).

## Compatibility

| `schema_version` | Reader |
| --- | --- |
| `1` | Current. Unknown fields are errors. |
| greater than `1` | Rejected; upgrade mcpdev. |
| missing or older | Rejected. |

Additive v1 fields would need a documentation update and `omitzero` on the Go types. Do not silently coerce a newer file into v1.

## Packages

| Package | Role |
| --- | --- |
| `internal/scenario/schema` | Load YAML/JSON, reject unknown/forbidden keys, semantic checks, redacted report JSON |
| `internal/scenario/runner` | Execute cases, assertions, cleanup |
| `internal/assert` | Typed assertion results |
| `internal/app/test` | Load files, resolve targets, map exit classes |
| `internal/errclass` | Load failures are `Usage`; run failures keep their class |
