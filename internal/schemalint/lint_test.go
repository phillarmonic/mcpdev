package schemalint_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpdev/internal/model"
	"github.com/phillarmonic/mcpdev/internal/schemalint"
)

func TestCleanSchemas(t *testing.T) {
	tools := []model.Tool{
		{
			Name: "clean",
			InputSchema: json.RawMessage(`{
				"type":"object",
				"properties":{
					"tags":{"type":"array","items":{"type":"string"}},
					"values":{"type":"array","items":{"anyOf":[{"type":"string"},{"type":"number"}]}},
					"nested":{"type":"array","items":{"type":"array","items":{"type":"object"}}},
					"ref":{"type":"array","items":{"$ref":"#/$defs/item"}}
				},
				"$defs":{"item":{"type":"object"}}
			}`),
		},
		{
			Name: "empty",
		},
	}
	if got := schemalint.Tools(tools); len(got) != 0 {
		t.Fatalf("unexpected findings: %+v", got)
	}
}

func TestArrayItemsFindings(t *testing.T) {
	tool := model.Tool{
		Name: "grpc",
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"missing":{"type":"array"},
				"empty":{"type":"array","items":{}},
				"described":{"type":"array","items":{"description":"only words"}},
				"tuple":{"type":"array","items":[{"type":"string"},{"type":"number"}]},
				"nested":{"type":"object","properties":{"items":{"type":["null","array"]}}},
				"a/b~c":{"type":"array","items":{"type":"integer"}}
			},
			"$defs":{"deep":{"type":"array","items":{}}}
		}`),
	}
	got := schemalint.Tool(tool)
	want := map[string]string{
		"/properties/missing":                 schemalint.CodeArrayItemsMissing,
		"/properties/empty":                   schemalint.CodeArrayItemsUntyped,
		"/properties/described":               schemalint.CodeArrayItemsUntyped,
		"/properties/tuple":                   schemalint.CodeArrayItemsUntyped,
		"/properties/nested/properties/items": schemalint.CodeArrayItemsMissing,
		"/$defs/deep":                         schemalint.CodeArrayItemsUntyped,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d findings, want %d: %+v", len(got), len(want), got)
	}
	for _, finding := range got {
		if finding.Tool != "grpc" {
			t.Fatalf("tool %q", finding.Tool)
		}
		code, ok := want[finding.Pointer]
		if !ok || code != finding.Code {
			t.Fatalf("unexpected finding %+v", finding)
		}
	}
}

func TestNestedCompositionFindings(t *testing.T) {
	tool := model.Tool{
		Name: "nested",
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"choice":{"anyOf":[
					{"type":"array"},
					{"type":"object","properties":{"rows":{"type":"array","items":{"type":"object"}}}}
				]}
			},
			"allOf":[{"type":"array","items":{}}]
		}`),
	}
	got := schemalint.Tool(tool)
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	if got[0].Pointer != "/allOf/0" || got[0].Code != schemalint.CodeArrayItemsUntyped {
		t.Fatalf("first %+v", got[0])
	}
	if got[1].Pointer != "/properties/choice/anyOf/0" || got[1].Code != schemalint.CodeArrayItemsMissing {
		t.Fatalf("second %+v", got[1])
	}
}

func TestInvalidSchema(t *testing.T) {
	got := schemalint.Tools([]model.Tool{
		{Name: "broken", InputSchema: json.RawMessage(`{"type":`)},
		{Name: "array-root", InputSchema: json.RawMessage(`[]`)},
	})
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	for _, finding := range got {
		if finding.Code != schemalint.CodeSchemaInvalid {
			t.Fatalf("finding %+v", finding)
		}
	}
	if got[0].Tool != "array-root" || got[1].Tool != "broken" {
		t.Fatalf("order %+v", got)
	}
	if !strings.Contains(got[1].Message, "not valid JSON") {
		t.Fatalf("message %q", got[1].Message)
	}
}
