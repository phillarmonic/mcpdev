package cli_test

import (
	"bytes"
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phillarmonic/mcpdev/internal/cli"
	"github.com/phillarmonic/mcpdev/internal/errclass"
)

func TestLintCleanStdio(t *testing.T) {
	bin := buildLab(t)
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{
		"mcpdev", "--format", "json", "--command", bin, "--env", "MCPDEV_FIXTURE=legacy-stdio",
		"--protocol", "2025-11-25", "lint",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code %d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	var env map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env["ok"] != true {
		t.Fatalf("%v", env)
	}
	result := env["result"].(map[string]any)
	if result["finding_count"] != float64(0) {
		t.Fatalf("result %v", result)
	}
}

func TestLintReplayFindingsJSON(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "replays", "schema-issues.json")
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{
		"mcpdev", "--format", "json", "--replay", path, "lint",
	}, &stdout, &stderr)
	if code != errclass.ExitAssertion {
		t.Fatalf("code %d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	var env map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env["ok"] != false || env["command"] != "lint" {
		t.Fatalf("%v", env)
	}
	result := env["result"].(map[string]any)
	if result["finding_count"] != float64(2) {
		t.Fatalf("result %v", result)
	}
	findings := result["findings"].([]any)
	first := findings[0].(map[string]any)
	second := findings[1].(map[string]any)
	if first["tool"] != "alerts" || first["pointer"] != "/properties/targets" || first["code"] != "array_items_missing" {
		t.Fatalf("first %v", first)
	}
	if second["tool"] != "grpc" || second["pointer"] != "/properties/requests" || second["code"] != "array_items_untyped" {
		t.Fatalf("second %v", second)
	}
	if !strings.Contains(stderr.String(), "2 schema finding(s)") {
		t.Fatalf("stderr %s", stderr.String())
	}
}

func TestLintReplayFindingsHuman(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "replays", "schema-issues.json")
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"mcpdev", "--replay", path, "lint"}, &stdout, &stderr)
	if code != errclass.ExitAssertion {
		t.Fatalf("code %d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"tools: 2  findings: 2",
		"alerts  /properties/targets  array_items_missing",
		"grpc  /properties/requests  array_items_untyped",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("stdout missing %q:\n%s", want, out)
		}
	}
}

func TestLintNameFilter(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "replays", "schema-issues.json")
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{
		"mcpdev", "--format", "json", "--replay", path, "--name", "grpc", "lint",
	}, &stdout, &stderr)
	if code != errclass.ExitAssertion {
		t.Fatalf("code %d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), `"tool":"grpc"`) || strings.Contains(stdout.String(), `"tool":"alerts"`) {
		t.Fatalf("stdout %s", stdout.String())
	}
}

func TestLintUsageRejectsPositional(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"mcpdev", "--command", "./bin/x", "lint", "extra"}, &stdout, &stderr)
	if code != errclass.ExitUsage {
		t.Fatalf("code %d stderr=%s", code, stderr.String())
	}
}

func TestLintJSONFailureEnvelope(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"mcpdev", "--format", "json", "lint"}, &stdout, &stderr)
	if code != errclass.ExitUsage {
		t.Fatalf("code %d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"command":"lint"`) || !strings.Contains(stdout.String(), `"ok":false`) {
		t.Fatalf("stdout %s", stdout.String())
	}
}
