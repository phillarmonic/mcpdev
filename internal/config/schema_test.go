package config

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
)

// The published editor schema is part of the public surface: an editor flags
// what mcpdev accepts, and mcpdev accepts what the schema documents. These
// tests hold the two together, using the parser's own switch statements as the
// source of truth for key names.

func loadSchema(t *testing.T) (*jsonschema.Schema, *jsonschema.Resolved) {
	t.Helper()
	path := filepath.Join("..", "..", "docs", "schema", "mcpdev.v1.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var root jsonschema.Schema
	if uerr := json.Unmarshal(data, &root); uerr != nil {
		t.Fatalf("%s: %v", path, uerr)
	}
	resolved, rerr := root.Resolve(&jsonschema.ResolveOptions{ValidateDefaults: true})
	if rerr != nil {
		t.Fatalf("%s: %v", path, rerr)
	}
	return &root, resolved
}

// parserKeys reads the string constants of every case clause in one function
// of toml.go. A key added to the parser without a schema entry fails here.
func parserKeys(t *testing.T, fn string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "toml.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Name.Name != fn {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			cc, ok := n.(*ast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range cc.List {
				lit, ok := expr.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				key, uerr := strconv.Unquote(lit.Value)
				if uerr != nil {
					t.Fatalf("%s: %v", fn, uerr)
				}
				if key != "" {
					keys = append(keys, key)
				}
			}
			return true
		})
		return keys
	}
	t.Fatalf("%s not found in toml.go", fn)
	return nil
}

func schemaKeys(props map[string]*jsonschema.Schema) []string {
	keys := make([]string, 0, len(props))
	for key := range props {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func assertSameKeys(t *testing.T, label string, want, got []string) {
	t.Helper()
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("%s: parser accepts %v, schema documents %v", label, want, got)
	}
}

func TestSchemaMatchesParserKeys(t *testing.T) {
	root, _ := loadSchema(t)

	// "profiles" is a table prefix handled by parseTable, not a key in
	// applyTop; every other top-level property is a key there.
	top := dropKey(schemaKeys(root.Properties), "profiles")
	assertSameKeys(t, "top level", parserKeys(t, "applyTop"), top)

	profile, ok := root.Defs["profile"]
	if !ok {
		t.Fatal("schema has no $defs.profile")
	}
	sections := parserKeys(t, "applyProfile")
	var rootKeys, sectionKeys []string
	for _, key := range schemaKeys(profile.Properties) {
		if slices.Contains(sections, key) {
			sectionKeys = append(sectionKeys, key)
			continue
		}
		rootKeys = append(rootKeys, key)
	}
	assertSameKeys(t, "profile", parserKeys(t, "applyProfileRoot"), rootKeys)
	assertSameKeys(t, "profile sections", sections, sectionKeys)

	tls, ok := root.Defs["tls"]
	if !ok {
		t.Fatal("schema has no $defs.tls")
	}
	assertSameKeys(t, "tls", parserKeys(t, "applyTLS"), schemaKeys(tls.Properties))
}

func dropKey(keys []string, drop string) []string {
	return slices.DeleteFunc(slices.Clone(keys), func(key string) bool { return key == drop })
}

// TestSchemaMatchesShippedConfigs proves the schema accepts the documents the
// loader accepts for structural reasons, and rejects the ones it rejects for
// reasons the schema can express. Validation the schema cannot express
// (inline secrets, interpolation, URL policy) is left to the loader.
func TestSchemaMatchesShippedConfigs(t *testing.T) {
	_, resolved := loadSchema(t)
	configs := filepath.Join("..", "..", "testdata", "config")
	tests := []struct {
		path      string
		why       string
		parses    bool
		validates bool
	}{
		{filepath.Join(configs, "ok.toml"), "a complete document", true, true},
		{filepath.Join("..", "..", "testdata", "integration", "mcpdev.toml"), "the in-repo lab profiles", true, true},
		{filepath.Join(configs, "insecure-http.toml"), "insecure is a boolean, checked at load time", true, true},
		{filepath.Join(configs, "inline-secret.toml"), "secret refusal is a load-time check", true, true},
		{filepath.Join(configs, "missing-interp.toml"), "interpolation is a load-time check", true, true},
		{filepath.Join(configs, "unknown-version.toml"), "version 2 is outside version 1", true, false},
		{filepath.Join(configs, "conflict.toml"), "command and url are mutually exclusive", true, false},
		{filepath.Join(configs, "shell-command.toml"), "command must be an argv array", false, false},
	}
	for _, tc := range tests {
		data, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		file, perr := parseTOML(string(data))
		if (perr == nil) != tc.parses {
			t.Fatalf("%s: parses=%v, want %v (%s): %v", tc.path, perr == nil, tc.parses, tc.why, perr)
		}
		if perr != nil {
			continue
		}
		verr := resolved.Validate(instanceOf(file))
		if (verr == nil) != tc.validates {
			t.Fatalf("%s: validates=%v, want %v (%s): %v", tc.path, verr == nil, tc.validates, tc.why, verr)
		}
	}
}

func TestSchemaAcceptsSchemaHintKey(t *testing.T) {
	_, resolved := loadSchema(t)
	doc := `"$schema" = "https://phillarmonic.github.io/mcpdev/schema/mcpdev.v1.json"` + "\nversion = 1\n"
	file, err := parseTOML(doc)
	if err != nil {
		t.Fatal(err)
	}
	instance := instanceOf(file)
	instance["$schema"] = "https://phillarmonic.github.io/mcpdev/schema/mcpdev.v1.json"
	if verr := resolved.Validate(instance); verr != nil {
		t.Fatalf("schema rejects its own hint key: %v", verr)
	}
}

func TestSchemaRejectsUnknownKeys(t *testing.T) {
	_, resolved := loadSchema(t)
	for name, doc := range map[string]string{
		"top level": "version = 1\nbogus = true\n",
		"profile":   "[profiles.p]\ncommand = [\"go\"]\nbogus = true\n",
		"tls":       "[profiles.p]\ncommand = [\"go\"]\n[profiles.p.tls]\nbogus = true\n",
	} {
		if _, err := parseTOML(doc); err == nil {
			t.Fatalf("%s: parser accepted an unknown key", name)
		}
		instance := map[string]any{}
		switch name {
		case "top level":
			instance = map[string]any{"version": 1, "bogus": true}
		case "profile":
			instance = map[string]any{"profiles": map[string]any{"p": map[string]any{"command": []any{"go"}, "bogus": true}}}
		case "tls":
			instance = map[string]any{"profiles": map[string]any{"p": map[string]any{
				"command": []any{"go"},
				"tls":     map[string]any{"bogus": true},
			}}}
		}
		if verr := resolved.Validate(instance); verr == nil {
			t.Fatalf("%s: schema accepted an unknown key", name)
		}
	}
}

// TestSchemaDurationPatternMatchesGo keeps the editor pattern honest about
// what time.ParseDuration actually accepts.
func TestSchemaDurationPatternMatchesGo(t *testing.T) {
	root, _ := loadSchema(t)
	pattern, ok := root.Defs["duration"]
	if !ok || pattern.Pattern == "" {
		t.Fatal("schema has no duration pattern")
	}
	re, err := regexp.Compile(pattern.Pattern)
	if err != nil {
		t.Fatal(err)
	}
	values := []string{
		"0", "30s", "1m30s", "500ms", "1.5h", "250us", "250µs", "-5s", "+5s", "0s",
		"10", "s", "1x", "1h 30m", "1d", "",
	}
	for _, v := range values {
		_, goErr := time.ParseDuration(v)
		if match := re.MatchString(v); match != (goErr == nil) {
			t.Fatalf("%q: schema match=%v, time.ParseDuration err=%v", v, match, goErr)
		}
	}
}

// TestSchemaFormatEnumParses keeps the editor choices to values the loader
// actually accepts.
func TestSchemaFormatEnumParses(t *testing.T) {
	root, _ := loadSchema(t)
	format, ok := root.Properties["format"]
	if !ok || len(format.Enum) == 0 {
		t.Fatal("schema has no format enum")
	}
	for _, raw := range format.Enum {
		name, ok := raw.(string)
		if !ok {
			t.Fatalf("format enum holds %T", raw)
		}
		if _, err := parseFormat(name); err != nil {
			t.Fatalf("schema offers %q: %v", name, err)
		}
	}
}

// instanceOf lowers a parsed document to the JSON value the schema sees.
func instanceOf(f File) map[string]any {
	out := map[string]any{}
	if f.VersionSet {
		out["version"] = f.Version
	}
	putString(out, "protocol", f.Protocol)
	putString(out, "timeout", f.Timeout)
	putString(out, "connect_timeout", f.ConnectTimeout)
	putString(out, "format", f.Format)
	if f.InsecureSet {
		out["insecure"] = f.Insecure
	}
	if f.AllowHTTPSSESet {
		out["allow_http_sse"] = f.AllowHTTPSSE
	}
	if f.Sensitive != nil {
		out["sensitive"] = stringsToAny(f.Sensitive)
	}
	if len(f.Profiles) > 0 {
		profiles := make(map[string]any, len(f.Profiles))
		for name, p := range f.Profiles {
			profiles[name] = profileInstance(p)
		}
		out["profiles"] = profiles
	}
	return out
}

func profileInstance(p Profile) map[string]any {
	out := map[string]any{}
	putString(out, "url", p.URL)
	if len(p.Command) > 0 {
		out["command"] = stringsToAny(p.Command)
	}
	putString(out, "connector", p.Connector)
	putString(out, "cwd", p.Dir)
	putString(out, "origin", p.Origin)
	putString(out, "protocol", p.Protocol)
	if p.InsecureSet {
		out["insecure"] = p.Insecure
	}
	putStringMap(out, "headers", p.Headers)
	putStringMap(out, "header_env", p.HeaderEnv)
	putStringMap(out, "env", p.Env)
	if tls := p.TLS; tls.CAFile != "" || tls.CertFile != "" || tls.KeyFile != "" || tls.InsecureSet {
		section := map[string]any{}
		putString(section, "ca_file", tls.CAFile)
		putString(section, "cert_file", tls.CertFile)
		putString(section, "key_file", tls.KeyFile)
		if tls.InsecureSet {
			section["insecure"] = tls.Insecure
		}
		out["tls"] = section
	}
	return out
}

func putString(out map[string]any, key, val string) {
	if val != "" {
		out[key] = val
	}
}

func putStringMap(out map[string]any, key string, val map[string]string) {
	if len(val) == 0 {
		return
	}
	m := make(map[string]any, len(val))
	for k, v := range val {
		m[k] = v
	}
	out[key] = m
}

func stringsToAny(vals []string) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = v
	}
	return out
}
