---
icon: lucide/badge-alert
---

# Schema lint

`mcpdev lint` checks every advertised tool's `inputSchema` for shapes that strict MCP clients reject before a call is ever sent. It connects to the target, lists tools, and reports findings without mutating anything.

```bash
mcpdev lint --command ./bin/server
mcpdev --format json --url http://127.0.0.1:8080/mcp lint
mcpdev lint --name grpc --command ./bin/server
```

Exit class `30` when any finding is reported, `0` when clean, `60` when the tools catalog did not finish, and the usual `2` / `10` / `20` for usage, connection, and protocol failures. Pass `--allow-incomplete` to report partial findings and still exit `0` unless findings are present.

## Findings

Each finding carries the tool name, a JSON Pointer to the offending schema node relative to `inputSchema`, a stable code, and a message.

| Code | Meaning |
| --- | --- |
| `array_items_missing` | An array schema has no `items` keyword. VS Code Copilot rejects the whole tool for this shape. |
| `array_items_untyped` | An array schema's `items` is absent a concrete type or typed composition, including the empty `{}` schema. Strict clients and providers reject the whole tool. |
| `schema_invalid` | The tool's `inputSchema` is not valid JSON or is not a JSON object. |

For an array parameter the fix is to declare what the items are:

```json
{
  "type": "array",
  "items": { "type": "string" }
}
```

The checker walks properties, definitions, composition keywords, items, and other nested schema positions. It treats a typed `type`, a non-empty `anyOf`, `oneOf`, or `allOf`, and a `$ref` as typed items.

## JSON output

`--format json` writes one compact envelope. `findings` is always an array and is ordered by tool name, JSON Pointer, and code.

```json
{"ok":false,"command":"lint","target":{"kind":"stdio","command":["./bin/server"]},"protocol":"2025-11-25","discover":"not_applicable","incomplete":false,"incomplete_reasons":[],"result":{"findings":[{"tool":"grpc","pointer":"/properties/requests","code":"array_items_untyped","message":"..."}],"tools":1,"finding_count":1},"error":"schema findings found"}
```

`ok` is false when findings are present or the run failed. Connection and incomplete failures keep the diagnostic behavior described in [Diagnostics](diagnostics.md); an incomplete catalog still includes its `incomplete` flag and reasons.
