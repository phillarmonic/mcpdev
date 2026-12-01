// Package jsonlit decodes JSON into the same tree encoding/json/v2 builds,
// except that every number keeps the literal text it was written with. A
// float64 cannot hold a whole number above 2^53, so decoding and re-encoding a
// document would round it. A scenario capture re-sends the value it read, so
// the runner decodes a tool result with this package instead.
package jsonlit

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"math/big"
)

// Number is a JSON number held as its source text. It marshals back to the
// exact bytes it was decoded from, and String returns that text unchanged.
type Number string

// String returns the literal text.
func (n Number) String() string { return string(n) }

// MarshalJSON writes the literal exactly as it was read.
func (n Number) MarshalJSON() ([]byte, error) {
	if !validNumber(string(n)) {
		return nil, fmt.Errorf("jsonlit: %q is not a JSON number", string(n))
	}
	return []byte(n), nil
}

// IsInt reports whether the literal denotes a whole number, the test a JSON
// Schema integer check needs. An exponent form is whole when its value is.
func (n Number) IsInt() bool {
	r, ok := new(big.Rat).SetString(string(n))
	return ok && r.IsInt()
}

// Decode builds the tree json.Unmarshal would build for v any, keeping every
// number as a Number literal. Strings, booleans, null, objects and arrays
// decode to the types they always do.
func Decode(data []byte) (any, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("jsonlit: trailing data after the value")
		}
		return nil, err
	}
	return v, nil
}

func decodeValue(dec *jsontext.Decoder) (any, error) {
	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	return decodeToken(dec, tok)
}

func decodeToken(dec *jsontext.Decoder, tok jsontext.Token) (any, error) {
	switch tok.Kind() {
	case jsontext.KindNull:
		// A decoded JSON null is a real value, not an absent one.
		return nil, nil //nolint:nilnil
	case jsontext.KindFalse:
		return false, nil
	case jsontext.KindTrue:
		return true, nil
	case jsontext.KindString:
		return tok.String(), nil
	case jsontext.KindNumber:
		return Number(tok.String()), nil
	case jsontext.KindBeginArray:
		return decodeArray(dec)
	case jsontext.KindBeginObject:
		return decodeObject(dec)
	default:
		return nil, fmt.Errorf("jsonlit: unexpected token %s", tok.Kind())
	}
}

func decodeArray(dec *jsontext.Decoder) (any, error) {
	out := []any{}
	for {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		if tok.Kind() == jsontext.KindEndArray {
			return out, nil
		}
		v, err := decodeToken(dec, tok)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
}

func decodeObject(dec *jsontext.Decoder) (any, error) {
	out := map[string]any{}
	for {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		if tok.Kind() == jsontext.KindEndObject {
			return out, nil
		}
		if tok.Kind() != jsontext.KindString {
			return nil, fmt.Errorf("jsonlit: object member name is %s", tok.Kind())
		}
		key := tok.String()
		val, err := decodeValue(dec)
		if err != nil {
			return nil, err
		}
		out[key] = val
	}
}

// validNumber reports whether s matches the JSON number grammar.
func validNumber(s string) bool {
	i := 0
	if i < len(s) && s[i] == '-' {
		i++
	}
	switch {
	case i < len(s) && s[i] == '0':
		i++
	case i < len(s) && s[i] >= '1' && s[i] <= '9':
		for i < len(s) && isDigit(s[i]) {
			i++
		}
	default:
		return false
	}
	if i < len(s) && s[i] == '.' {
		i++
		start := i
		for i < len(s) && isDigit(s[i]) {
			i++
		}
		if i == start {
			return false
		}
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < len(s) && isDigit(s[i]) {
			i++
		}
		if i == start {
			return false
		}
	}
	return i == len(s)
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
