package jsonlit

import (
	json "encoding/json/v2"
	"reflect"
	"testing"
)

func TestNumberLiteralsRoundTripUnchanged(t *testing.T) {
	literals := []string{
		"18014398509481985",
		"1.5",
		"1e3",
		"-0",
		"0.000000000000000000001",
		"1E+400",
	}
	for _, lit := range literals {
		t.Run(lit, func(t *testing.T) {
			v, err := Decode([]byte(lit))
			if err != nil {
				t.Fatal(err)
			}
			n, ok := v.(Number)
			if !ok {
				t.Fatalf("decoded %T, want Number", v)
			}
			if string(n) != lit {
				t.Fatalf("literal %q, want %q", string(n), lit)
			}
			got, err := json.Marshal(n, json.Deterministic(true))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != lit {
				t.Fatalf("marshaled %s, want %s", got, lit)
			}
		})
	}
}

func TestWholeNumberAboveFloatPrecisionRoundTrips(t *testing.T) {
	const lit = "18014398509481985" // 2^54 + 1: not representable as float64
	doc, err := Decode([]byte(`{"count":` + lit + `}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(doc, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"count":` + lit + `}`
	if string(got) != want {
		t.Fatalf("marshaled %s, want %s", got, want)
	}
}

func TestOtherKindsDecodeAsBefore(t *testing.T) {
	doc, err := Decode([]byte(`{"s":"x","b":true,"n":null,"o":{"k":[1,"y"]},"a":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	obj, ok := doc.(map[string]any)
	if !ok {
		t.Fatalf("decoded %T, want map", doc)
	}
	if obj["s"] != "x" || obj["b"] != true || obj["n"] != nil {
		t.Fatalf("scalars %+v", obj)
	}
	nested, ok := obj["o"].(map[string]any)
	if !ok {
		t.Fatalf("nested %T, want map", obj["o"])
	}
	arr, ok := nested["k"].([]any)
	if !ok || len(arr) != 2 || arr[0] != Number("1") || arr[1] != "y" {
		t.Fatalf("nested array %+v", nested["k"])
	}
	if empty, ok := obj["a"].([]any); !ok || len(empty) != 0 {
		t.Fatalf("empty array %+v", obj["a"])
	}
}

func TestIsIntReadsTheLiteral(t *testing.T) {
	cases := map[Number]bool{
		"7":                 true,
		"1.0":               true,
		"1e3":               true,
		"1.5":               false,
		"18014398509481985": true,
	}
	for n, want := range cases {
		if got := n.IsInt(); got != want {
			t.Errorf("%s IsInt = %v, want %v", n, got, want)
		}
	}
}

func TestMarshalNumberRejectsNonNumber(t *testing.T) {
	if _, err := json.Marshal(Number(`{"a":1}`)); err == nil {
		t.Fatal("a non-number literal must be refused")
	}
}

func TestDecodeRejectsMalformedInput(t *testing.T) {
	for _, data := range []string{`{`, `{"a":}`, `1 2`, `nul`} {
		if v, err := Decode([]byte(data)); err == nil {
			t.Errorf("%q decoded to %#v, want an error", data, v)
		}
	}
}

func TestDecodeMatchesEncodingJSONShape(t *testing.T) {
	data := []byte(`{"a":[true,false,null],"b":{"c":"d"}}`)
	got, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var plain any
	if err := json.Unmarshal(data, &plain); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(shape(got), shape(plain)) {
		t.Fatalf("shapes differ: %#v vs %#v", shape(got), shape(plain))
	}
}

// shape replaces every scalar with its JSON type name, so the comparison
// checks structure without caring that numbers keep their literal text.
func shape(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = shape(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = shape(val)
		}
		return out
	case Number:
		return "number"
	case float64:
		return "number"
	default:
		return t
	}
}
