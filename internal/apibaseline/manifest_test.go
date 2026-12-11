package apibaseline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishedManifestSchemaDeclaresHardeningContract(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "newrelic-api", "schema", "manifest.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	properties := schema["properties"].(map[string]any)
	if got := properties["region"].(map[string]any)["enum"].([]any); len(got) != 3 {
		t.Fatalf("region enum = %v", got)
	}
	endpoint := properties["schema_endpoint"].(map[string]any)["pattern"].(string)
	if endpoint == "" || !strings.Contains(endpoint, "[^@?#]") {
		t.Fatalf("schema endpoint pattern is not restrictive: %q", endpoint)
	}
	if len(schema["allOf"].([]any)) < 4 {
		t.Fatal("published schema does not declare metadata/artifact conditional rules")
	}
	sourcePattern := properties["source_urls"].(map[string]any)["items"].(map[string]any)["pattern"].(string)
	if !strings.Contains(sourcePattern, "40") {
		t.Fatalf("source URL commit pattern missing: %q", sourcePattern)
	}
}

const validManifest = `{
  "baseline_id": "newrelic-api-2026-12-11",
  "docs_repository": "https://github.com/newrelic/newrelic-api-docs",
  "docs_commit": "0123456789abcdef0123456789abcdef01234567",
  "retrieved_at": "2026-12-11T12:00:00Z",
  "source_urls": ["https://docs.newrelic.com/docs/apis/0123456789abcdef0123456789abcdef01234567"],
  "artifacts": [{"path": "operations.json", "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]
}`

func TestParseManifestReadsRequiredMetadata(t *testing.T) {
	m, err := ParseManifest([]byte(validManifest))
	if err != nil {
		t.Fatalf("ParseManifest() error = %v", err)
	}
	if m.BaselineID != "newrelic-api-2026-12-11" || m.DocsCommit == "" {
		t.Fatalf("manifest metadata not parsed: %+v", m)
	}
	if len(m.Artifacts) != 1 || m.Artifacts[0].Path != "operations.json" {
		t.Fatalf("artifacts not parsed: %+v", m.Artifacts)
	}
}

func TestParseManifestRejectsMissingRequiredFields(t *testing.T) {
	for _, field := range []string{"baseline_id", "docs_repository", "docs_commit", "retrieved_at", "source_urls", "artifacts"} {
		t.Run(field, func(t *testing.T) {
			manifest := strings.Replace(validManifest, `"`+field+`": `, `"removed_`+field+`": `, 1)
			if _, err := ParseManifest([]byte(manifest)); err == nil {
				t.Fatalf("ParseManifest() accepted manifest without %s", field)
			}
		})
	}
}

func TestParseManifestAcceptsOptionalSchemaMetadata(t *testing.T) {
	manifest := strings.TrimSuffix(validManifest, "\n}") + `,
  "artifacts": [{"path":"operations.json","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},{"path":"schema/introspection.json","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}],
  "schema_endpoint": "https://api.newrelic.com/graphql",
  "region": "eu",
  "captured_at": "2026-12-11T12:05:00Z"
}`
	m, err := ParseManifest([]byte(manifest))
	if err != nil {
		t.Fatalf("ParseManifest() error = %v", err)
	}
	if m.SchemaEndpoint == "" || m.Region != "eu" || m.CapturedAt.IsZero() {
		t.Fatalf("optional schema metadata not parsed: %+v", m)
	}
}

func TestParseManifestRequiresCompleteSchemaMetadataAndArtifact(t *testing.T) {
	for _, suffix := range []string{`, "schema_endpoint":"https://api.newrelic.com/graphql"`, `, "region":"us"`, `, "captured_at":"2026-12-11T12:05:00Z"`} {
		if _, err := ParseManifest([]byte(strings.TrimSuffix(validManifest, "\n}") + suffix + "\n}")); err == nil {
			t.Errorf("ParseManifest accepted partial schema metadata %s", suffix)
		}
	}
}

func TestParseManifestRequiresPinnedSourceURLs(t *testing.T) {
	manifest := strings.Replace(validManifest, "https://docs.newrelic.com/docs/apis/0123456789abcdef0123456789abcdef01234567", "https://docs.newrelic.com/docs/apis/", 1)
	if _, err := ParseManifest([]byte(manifest)); err == nil {
		t.Fatal("ParseManifest accepted source URL without docs commit")
	}
}

func TestParseManifestRejectsSymlinkArtifact(t *testing.T) {
	manifest := strings.Replace(validManifest, `"operations.json"`, `"../operations.json"`, 1)
	if _, err := ParseManifest([]byte(manifest)); err == nil {
		t.Fatal("ParseManifest accepted traversing artifact path")
	}
}

func TestVerifyChecksumsValidatesArtifacts(t *testing.T) {
	dir := t.TempDir()
	content := []byte("captured API document\n")
	path := filepath.Join(dir, "operations.json")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	m, err := ParseManifest([]byte(strings.Replace(validManifest,
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"b8e4e6f4f33c5f9a53f13f6e8dfb7d2a35f0fcecb1a1f2cfa0d15f3f5b2c4c0d", 1)))
	if err != nil {
		t.Fatal(err)
	}
	// The verifier must report a useful error when a declared checksum is wrong.
	if err := VerifyChecksums(m, dir); err == nil {
		t.Fatal("VerifyChecksums() accepted an incorrect checksum")
	}
}

func TestVerifyChecksumsAcceptsMatchingArtifact(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "operations.json"), []byte("captured API document\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := ParseManifest([]byte(strings.Replace(validManifest,
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"5389ddd737214a5afbac50d7d69a081e03dc5d0b192f6ed46bdfe3ed25a8e1b2", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyChecksums(m, dir); err != nil {
		t.Fatalf("VerifyChecksums() error = %v", err)
	}
}
