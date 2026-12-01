package schema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestPublishedCopyMatchesEmbeddedSchema guards the site copy editors fetch.
// Two files exist because go:embed cannot reach outside the package, so a
// silent drift would let an editor validate against a different document than
// the one mcpdev ships.
func TestPublishedCopyMatchesEmbeddedSchema(t *testing.T) {
	published, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "schema", "suite.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(published, FormalJSON) {
		t.Fatal("docs/schema/suite.v1.json differs from internal/scenario/schema/suite.v1.json")
	}
}

// TestEmbeddedSchemaIsValidJSON keeps the published document parseable. Before
// this test the pattern for jsonPath carried a bare \$ escape, which made the
// whole file invalid JSON while the hand-written loader kept working.
func TestEmbeddedSchemaIsValidJSON(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(FormalJSON, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["$id"] != "https://phillarmonic.github.io/mcpdev/schema/suite.v1.json" {
		t.Fatalf("$id %v does not name the published URL", doc["$id"])
	}
}
