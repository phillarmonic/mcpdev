package assert

import (
	"strings"
	"testing"

	"github.com/phillarmonic/mcpdev/internal/jsonlit"
	"github.com/phillarmonic/mcpdev/internal/scenario/schema"
)

// A number decoded from a tool result is kept as its source text, so an
// assertion must compare it and type-check it by that text. A float64 would
// have rounded 2^54 + 1 before any assertion saw it.
func TestPreservedNumberLiteralAssertions(t *testing.T) {
	const big = "18014398509481985" // 2^54 + 1
	doc := map[string]any{"result": map[string]any{
		"count":    jsonlit.Number(big),
		"fraction": jsonlit.Number("1.5"),
		"scores":   []any{jsonlit.Number("7"), jsonlit.Number(big)},
	}}
	ctx := Context{Doc: doc}

	cases := []struct {
		name     string
		assert   schema.Assertion
		status   string
		contains []string
		excludes []string
	}{
		{
			name:   "equal accepts a preserved literal",
			assert: schema.Assertion{Equal: &schema.EqualAssert{Path: "$.result.count", Value: jsonlit.Number(big)}},
			status: StatusPass,
		},
		{
			name:   "equal accepts the same literal written in a suite",
			assert: schema.Assertion{Equal: &schema.EqualAssert{Path: "$.result.count", Value: int(18014398509481985)}},
			status: StatusPass,
		},
		{
			name:     "equal failure diff prints the number",
			assert:   schema.Assertion{Equal: &schema.EqualAssert{Path: "$.result.count", Value: jsonlit.Number("1")}},
			status:   StatusFail,
			contains: []string{"actual " + big},
			excludes: []string{"actual ,"},
		},
		{
			name:   "contains finds a preserved literal in a numeric array",
			assert: schema.Assertion{Contains: &schema.ContainsAssert{Path: "$.result.scores", Value: jsonlit.Number(big)}},
			status: StatusPass,
		},
		{
			name:   "schema integer accepts a preserved whole number",
			assert: schema.Assertion{Schema: &schema.SchemaAssert{Path: "$.result.count", Schema: []byte(`{"type":"integer"}`)}},
			status: StatusPass,
		},
		{
			name:     "schema integer rejects a preserved fractional number",
			assert:   schema.Assertion{Schema: &schema.SchemaAssert{Path: "$.result.fraction", Schema: []byte(`{"type":"integer"}`)}},
			status:   StatusFail,
			contains: []string{"type expected integer actual number"},
		},
		{
			name:   "schema number accepts a preserved fractional number",
			assert: schema.Assertion{Schema: &schema.SchemaAssert{Path: "$.result.fraction", Schema: []byte(`{"type":"number"}`)}},
			status: StatusPass,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Eval(tc.assert, ctx)
			if got.Status != tc.status {
				t.Fatalf("status = %s, want %s (%+v)", got.Status, tc.status, got)
			}
			for _, want := range tc.contains {
				if !strings.Contains(got.Diff, want) {
					t.Fatalf("diff %q does not contain %q", got.Diff, want)
				}
			}
			for _, unwanted := range tc.excludes {
				if strings.Contains(got.Diff, unwanted) {
					t.Fatalf("diff %q contains %q", got.Diff, unwanted)
				}
			}
		})
	}
}
