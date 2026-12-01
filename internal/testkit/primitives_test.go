package testkit

import (
	"strings"
	"testing"
)

func TestTypedToolRefusesStringifiedInteger(t *testing.T) {
	lab := startTypedLab(t)

	quoted, err := CallStdio(lab, Request{
		JSONRPC: jsonRPCVersion, ID: 20, Method: "tools/call",
		Params: mustMarshal(map[string]any{
			"name": "typed",
			"arguments": map[string]any{
				"count": "42", "flag": true, "meta": map[string]any{},
			},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if quoted.Error == nil || quoted.Error.Code != codeInvalidParams {
		t.Fatalf("quoted integer must be refused: %+v", quoted)
	}
	if !strings.Contains(quoted.Error.Message, "count") || !strings.Contains(quoted.Error.Message, "integer") {
		t.Fatalf("error must name the field and the declared type: %q", quoted.Error.Message)
	}

	typed, err := CallStdio(lab, Request{
		JSONRPC: jsonRPCVersion, ID: 21, Method: "tools/call",
		Params: mustMarshal(map[string]any{
			"name": "typed",
			"arguments": map[string]any{
				"count": 42, "flag": true, "meta": map[string]any{"tag": "seed"},
			},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if typed.Error != nil {
		t.Fatalf("typed arguments must be accepted: %v", typed.Error)
	}
	result, _ := typed.Result.(map[string]any)
	structured, _ := result["structuredContent"].(map[string]any)
	if structured["count"] != float64(42) || structured["flag"] != true {
		t.Fatalf("structured content %+v", structured)
	}
	meta, _ := structured["meta"].(map[string]any)
	if meta["tag"] != "seed" {
		t.Fatalf("meta %+v", meta)
	}
}

func TestTypedToolRefusesOtherMismatchedKinds(t *testing.T) {
	lab := startTypedLab(t)

	cases := []struct {
		args  map[string]any
		field string
	}{
		{map[string]any{"count": 42, "flag": "true", "meta": map[string]any{}}, "flag"},
		{map[string]any{"count": 42, "flag": true, "meta": "seed"}, "meta"},
		{map[string]any{"count": 1.5, "flag": true, "meta": map[string]any{}}, "count"},
	}
	for i, tc := range cases {
		resp, err := CallStdio(lab, Request{
			JSONRPC: jsonRPCVersion, ID: 30 + i, Method: "tools/call",
			Params: mustMarshal(map[string]any{"name": "typed", "arguments": tc.args}),
		})
		if err != nil {
			t.Fatal(err)
		}
		if resp.Error == nil || resp.Error.Code != codeInvalidParams {
			t.Fatalf("%s mismatch must be refused: %+v", tc.field, resp)
		}
		if !strings.Contains(resp.Error.Message, tc.field) {
			t.Fatalf("%s error must name the field: %q", tc.field, resp.Error.Message)
		}
	}
}

func startTypedLab(t *testing.T) *StdioLab {
	t.Helper()
	d, err := Named("legacy-stdio")
	if err != nil {
		t.Fatal(err)
	}
	lab, err := StartStdio(d)
	if err != nil {
		t.Fatal(err)
	}
	closeLab(t, lab)
	if hsErr := handshakeStdio(lab); hsErr != nil {
		t.Fatal(hsErr)
	}
	return lab
}
