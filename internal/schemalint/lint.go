package schemalint

import (
	"bytes"
	"cmp"
	jsonv2 "encoding/json/v2"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/phillarmonic/mcpdev/internal/model"
)

// Finding is one strict-client schema issue on an advertised tool.
type Finding struct {
	Tool    string `json:"tool"`
	Pointer string `json:"pointer"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Stable finding codes.
const (
	CodeArrayItemsMissing = "array_items_missing"
	CodeArrayItemsUntyped = "array_items_untyped"
	CodeSchemaInvalid     = "schema_invalid"
)

// Tools checks every tool's input schema and returns findings in deterministic
// tool and JSON Pointer order. An empty schema is skipped because the protocol
// adapter may not have captured one.
func Tools(tools []model.Tool) []Finding {
	findings := make([]Finding, 0)
	for _, tool := range tools {
		findings = append(findings, Tool(tool)...)
	}
	sortFindings(findings)
	return findings
}

func sortFindings(findings []Finding) {
	slices.SortFunc(findings, func(a, b Finding) int {
		if n := cmp.Compare(a.Tool, b.Tool); n != 0 {
			return n
		}
		if n := cmp.Compare(a.Pointer, b.Pointer); n != 0 {
			return n
		}
		return cmp.Compare(a.Code, b.Code)
	})
}

// Tool checks one tool's input schema. It reports findings relative to the
// input schema root, so a bad array under properties.requests points at
// /properties/requests.
func Tool(tool model.Tool) []Finding {
	raw := bytes.TrimSpace(tool.InputSchema)
	if len(raw) == 0 {
		return nil
	}
	var tree any
	if err := jsonv2.Unmarshal(raw, &tree); err != nil {
		return []Finding{{
			Tool:    tool.Name,
			Code:    CodeSchemaInvalid,
			Message: "input schema is not valid JSON: " + err.Error(),
		}}
	}
	root, ok := tree.(map[string]any)
	if !ok {
		return []Finding{{
			Tool:    tool.Name,
			Code:    CodeSchemaInvalid,
			Message: "input schema must be a JSON object",
		}}
	}
	c := checker{tool: tool.Name}
	c.walk(root, "")
	sortFindings(c.findings)
	return c.findings
}

type checker struct {
	tool     string
	findings []Finding
}

func (c *checker) add(pointer, code, message string) {
	c.findings = append(c.findings, Finding{
		Tool:    c.tool,
		Pointer: pointer,
		Code:    code,
		Message: message,
	})
}

func (c *checker) walk(node any, pointer string) {
	schema, ok := node.(map[string]any)
	if !ok {
		return
	}
	if isArrayType(schema["type"]) {
		items, present := schema["items"]
		switch {
		case !present:
			c.add(pointer, CodeArrayItemsMissing,
				`array schema has no items; VS Code Copilot rejects the whole tool. Declare items with a type, such as {"type":"string"}.`)
		default:
			itemsSchema, ok := items.(map[string]any)
			if !ok || !hasTypedItems(itemsSchema) {
				c.add(pointer, CodeArrayItemsUntyped,
					`array schema items has no type; strict clients and providers reject the whole tool. Declare a concrete items type or a typed composition.`)
			}
		}
	}
	walkSchemaMaps(c, schema, pointer)
	walkSchemaLists(c, schema, pointer)
	if items, ok := schema["items"].(map[string]any); ok {
		c.walk(items, childPointer(pointer, "items"))
	} else if items, ok := schema["items"].([]any); ok {
		base := childPointer(pointer, "items")
		for i, item := range items {
			c.walk(item, childPointer(base, strconv.Itoa(i)))
		}
	}
	for _, key := range []string{
		"additionalProperties", "additionalItems", "unevaluatedItems", "unevaluatedProperties",
		"not", "if", "then", "else", "contains", "propertyNames", "contentSchema",
	} {
		if sub, ok := schema[key].(map[string]any); ok {
			c.walk(sub, childPointer(pointer, key))
		}
	}
}

func walkSchemaMaps(c *checker, schema map[string]any, pointer string) {
	for _, key := range []string{"properties", "patternProperties", "$defs", "definitions", "dependentSchemas", "dependencies"} {
		group, ok := schema[key].(map[string]any)
		if !ok {
			continue
		}
		base := childPointer(pointer, key)
		for _, name := range sortedKeys(group) {
			c.walk(group[name], childPointer(base, name))
		}
	}
}

func walkSchemaLists(c *checker, schema map[string]any, pointer string) {
	for _, key := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		list, ok := schema[key].([]any)
		if !ok {
			continue
		}
		base := childPointer(pointer, key)
		for i, item := range list {
			c.walk(item, childPointer(base, strconv.Itoa(i)))
		}
	}
}

func isArrayType(v any) bool {
	switch t := v.(type) {
	case string:
		return t == "array"
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok && s == "array" {
				return true
			}
		}
	case []string:
		return slices.Contains(t, "array")
	}
	return false
}

func hasTypedItems(schema map[string]any) bool {
	if len(schema) == 0 {
		return false
	}
	if t, ok := schema["type"]; ok && hasType(t) {
		return true
	}
	for _, key := range []string{"anyOf", "oneOf", "allOf", "$ref"} {
		if v, ok := schema[key]; ok && nonEmpty(v) {
			return true
		}
	}
	return false
}

func hasType(v any) bool {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) != ""
	case []any:
		if len(t) == 0 {
			return false
		}
		for _, item := range t {
			s, ok := item.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return false
			}
		}
		return true
	case []string:
		if len(t) == 0 {
			return false
		}
		for _, s := range t {
			if strings.TrimSpace(s) == "" {
				return false
			}
		}
		return true
	}
	return false
}

func nonEmpty(v any) bool {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) != ""
	case []any:
		return len(t) > 0
	case []string:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	}
	return v != nil
}

func sortedKeys(m map[string]any) []string {
	return slices.Sorted(maps.Keys(m))
}

func childPointer(pointer, token string) string {
	return pointer + "/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(token)
}
