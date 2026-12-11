package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/karldane/newrelic-mcp/internal/apibaseline"
)

func TestEndpointForRegionSupportsAllRegions(t *testing.T) {
	tests := map[string]string{
		"us": "https://api.newrelic.com/graphql",
		"eu": "https://api.eu.newrelic.com/graphql",
		"jp": "https://api.jp.newrelic.com/graphql",
	}
	for region, want := range tests {
		if got, err := endpointForRegion(region, ""); err != nil || got != want {
			t.Errorf("endpointForRegion(%q) = %q, %v; want %q", region, got, err, want)
		}
	}
}

func TestEndpointForRegionRejectsUnknownRegion(t *testing.T) {
	if _, err := endpointForRegion("apac", ""); err == nil {
		t.Fatal("endpointForRegion() accepted unknown region")
	}
}

func TestEndpointForRegionRejectsUnknownRegionBeforeEndpointOverride(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer server.Close()
	if _, err := endpointForRegion("apac", server.URL); err == nil {
		t.Fatal("endpointForRegion() accepted unsupported region with an endpoint override")
	}
	if called {
		t.Fatal("invalid region caused network access despite endpoint override")
	}
}

func TestEndpointForRegionRejectsUnsafeOverrides(t *testing.T) {
	for _, override := range []string{
		"http://example.test/graphql",
		"ftp://127.0.0.1/graphql",
		"http://user:pass@127.0.0.1/graphql",
		"http://127.0.0.1/graphql?api_key=secret",
		"https://127.0.0.1/graphql#secret",
	} {
		if _, err := endpointForRegion("eu", override); err == nil {
			t.Errorf("endpointForRegion accepted unsafe override %q", override)
		}
	}
}

func TestEndpointForRegionAllowsLoopbackOverrides(t *testing.T) {
	for _, override := range []string{"http://localhost:1234/graphql", "https://127.0.0.1/graphql", "http://[::1]:1234/graphql"} {
		if got, err := endpointForRegion("jp", override); err != nil || got != override {
			t.Errorf("endpointForRegion(%q) = %q, %v", override, got, err)
		}
	}
}

func TestCaptureSchemaRejectsMissingKeyBeforeHTTP(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer server.Close()
	_, err := captureSchema(context.Background(), captureOptions{Endpoint: server.URL})
	if err == nil || !strings.Contains(err.Error(), "NEWRELIC_API_KEY") {
		t.Fatalf("captureSchema() error = %v; want missing key error", err)
	}
	if called {
		t.Fatal("captureSchema() made an HTTP request without an API key")
	}
}

func TestCaptureSchemaSendsIntrospectionAndNormalizesJSON(t *testing.T) {
	const key = "secret-api-key"
	var gotKey, gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("API-Key")
		var body struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotQuery = body.Query
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"__schema":{"types":[{"name":"Z"},{"name":"A"}]}}}`))
	}))
	defer server.Close()

	got, err := captureSchema(context.Background(), captureOptions{APIKey: key, Endpoint: server.URL})
	if err != nil {
		t.Fatalf("captureSchema() error = %v", err)
	}
	if gotKey != key || !strings.Contains(gotQuery, "__schema") {
		t.Fatalf("request did not contain introspection credentials/query: key=%q query=%q", gotKey, gotQuery)
	}
	if string(got) != "{\n  \"data\": {\n    \"__schema\": {\n      \"types\": [\n        {\n          \"name\": \"A\"\n        },\n        {\n          \"name\": \"Z\"\n        }\n      ]\n    }\n  }\n}\n" {
		t.Fatalf("captureSchema() was not normalized: %s", got)
	}
}

func TestCaptureSchemaRejectsGraphQLErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"message":"not authorized"}]}`))
	}))
	defer server.Close()
	_, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL})
	if err == nil || !strings.Contains(err.Error(), "not authorized") {
		t.Fatalf("captureSchema() error = %v; want GraphQL error", err)
	}
}

func TestCaptureSchemaRejectsSuccessfulResponseWithoutSchema(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"other":{}}}`))
	}))
	defer server.Close()
	if _, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL}); err == nil {
		t.Fatal("captureSchema accepted response without data.__schema")
	}
}

func TestCaptureSchemaRejectsNonObjectOrEmptySchema(t *testing.T) {
	for _, schema := range []string{`[]`, `"schema"`, `42`, `true`, `{}`} {
		t.Run(schema, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"data":{"__schema":%s}}`, schema)
			}))
			defer server.Close()
			if _, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL}); err == nil {
				t.Fatalf("captureSchema accepted invalid __schema %s", schema)
			}
		})
	}
}

func TestCaptureSchemaCanonicalizesIntrospectionArrays(t *testing.T) {
	responses := []string{
		`{"data":{"__schema":{"types":[{"name":"Z","fields":[{"name":"z"},{"name":"a"}]},{"name":"A"}],"directives":[{"name":"z"},{"name":"a"}]}}}`,
		`{"data":{"__schema":{"directives":[{"name":"a"},{"name":"z"}],"types":[{"name":"A"},{"name":"Z","fields":[{"name":"a"},{"name":"z"}]}]}}}`,
	}
	request := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(responses[request])); request++ }))
	defer server.Close()
	first, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	second, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("reordered introspection arrays differ:\n%s\n%s", first, second)
	}
}

func TestCaptureSchemaNormalizesEquivalentJSONDeterministically(t *testing.T) {
	responses := []string{
		`{"data":{"__schema":{"types":[{"name":"Z"},{"name":"A"}]}}}`,
		`{"data":{"__schema":{"types":[{"name":"A"},{"name":"Z"}]}}}`,
	}
	request := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(responses[request]))
		request++
	}))
	defer server.Close()
	first, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL})
	if err != nil {
		t.Fatalf("first captureSchema() error = %v", err)
	}
	second, err := captureSchema(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL})
	if err != nil {
		t.Fatalf("second captureSchema() error = %v", err)
	}
	var firstObject, secondObject any
	if err := json.Unmarshal(first, &firstObject); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(second, &secondObject); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(firstObject, secondObject) {
		t.Fatalf("equivalent responses decoded differently: %s vs %s", first, second)
	}
	if string(first) != string(second) {
		t.Fatalf("equivalent responses were not normalized identically: %s vs %s", first, second)
	}
}

func TestCaptureSchemaRedactsAPIKeyFromErrors(t *testing.T) {
	const key = "key-that-must-not-leak"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "upstream failed", http.StatusBadGateway) }))
	defer server.Close()
	_, err := captureSchema(context.Background(), captureOptions{APIKey: key, Endpoint: server.URL})
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatalf("captureSchema() leaked API key in error: %v", err)
	}
}

func TestRunCaptureWritesSchemaAndUpdatesManifest(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "manifest.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"data":{"__schema":{"types":[]}}}`)) }))
	defer server.Close()
	manifest := fmt.Sprintf(`{"baseline_id":"baseline","docs_repository":"https://example.test/docs","docs_commit":"0123456789abcdef0123456789abcdef01234567","retrieved_at":"2026-12-11T00:00:00Z","source_urls":["https://example.test/docs/0123456789abcdef0123456789abcdef01234567"],"artifacts":[{"path":"schema/introspection.json","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}],"schema_endpoint":%q,"region":"jp","captured_at":"2026-12-11T11:00:00Z"}`, server.URL)
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	if err := runCapture(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL}, manifestPath, "jp", when); err != nil {
		t.Fatalf("runCapture() error = %v", err)
	}
	updated, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := apibaseline.ParseManifest(updated)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Region != "jp" || parsed.SchemaEndpoint != server.URL || !parsed.CapturedAt.Equal(when) {
		t.Fatalf("manifest metadata not updated: %+v", parsed)
	}
	if _, err := os.Stat(filepath.Join(root, "schema", "introspection.json")); err != nil {
		t.Fatalf("schema artifact missing: %v", err)
	}
	if err := apibaseline.VerifyChecksums(parsed, root); err != nil {
		t.Fatalf("schema checksum not valid: %v", err)
	}
}

func TestRunCaptureRejectsSymlinkedOutputPath(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	manifestPath := filepath.Join(root, "manifest.json")
	manifest := `{"baseline_id":"baseline","docs_repository":"https://example.test/docs","docs_commit":"0123456789abcdef0123456789abcdef01234567","retrieved_at":"2026-12-11T00:00:00Z","source_urls":["https://example.test/docs/0123456789abcdef0123456789abcdef01234567"],"artifacts":[{"path":"operations.json","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "schema")); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"data":{"__schema":{}}}`)) }))
	defer server.Close()
	if err := runCapture(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL}, manifestPath, "eu", time.Now()); err == nil {
		t.Fatal("runCapture followed symlinked schema directory")
	}
}

func TestRunCaptureUsesAtomicPreparationWhenManifestCannotBeReplaced(t *testing.T) {
	// A directory at the manifest location makes the final replacement fail; the schema must not be written first.
	root := t.TempDir()
	manifestPath := filepath.Join(root, "manifest.json")
	if err := os.Mkdir(manifestPath, 0700); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"data":{"__schema":{}}}`)) }))
	defer server.Close()
	if err := runCapture(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL}, manifestPath, "eu", time.Now()); err == nil {
		t.Fatal("runCapture unexpectedly succeeded")
	}
	if _, err := os.Stat(filepath.Join(root, "schema", "introspection.json")); !os.IsNotExist(err) {
		t.Fatalf("schema was written despite manifest failure: %v", err)
	}
}

func TestRunCaptureRestoresSchemaWhenManifestReplacementFails(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "manifest.json")
	schemaDir := filepath.Join(root, "schema")
	if err := os.MkdirAll(schemaDir, 0700); err != nil {
		t.Fatal(err)
	}
	oldSchema := []byte(`{"data":{"__schema":{"types":[{"name":"OLD"}]}}}`)
	if err := os.WriteFile(filepath.Join(schemaDir, "introspection.json"), oldSchema, 0600); err != nil {
		t.Fatal(err)
	}
	oldHash := sha256.Sum256(oldSchema)
	manifest := fmt.Sprintf(`{"baseline_id":"baseline","docs_repository":"https://example.test/docs","docs_commit":"0123456789abcdef0123456789abcdef01234567","retrieved_at":"2026-12-11T00:00:00Z","source_urls":["https://example.test/docs/0123456789abcdef0123456789abcdef01234567"],"artifacts":[{"path":"schema/introspection.json","sha256":"%x"}],"schema_endpoint":"https://api.newrelic.com/graphql","region":"eu","captured_at":"2026-12-11T00:00:00Z"}`, oldHash)
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":{"__schema":{"types":[{"name":"NEW"}]}}}`))
	}))
	defer server.Close()
	oldRename := renameCaptureFile
	defer func() { renameCaptureFile = oldRename }()
	renameCaptureFile = func(old, new string) error {
		if new == manifestPath {
			return errors.New("forced manifest replacement failure")
		}
		return os.Rename(old, new)
	}
	if err := runCapture(context.Background(), captureOptions{APIKey: "key", Endpoint: server.URL}, manifestPath, "eu", time.Now()); err == nil {
		t.Fatal("runCapture unexpectedly succeeded")
	}
	gotSchema, err := os.ReadFile(filepath.Join(schemaDir, "introspection.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotSchema, oldSchema) {
		t.Fatalf("schema was not restored: %s", gotSchema)
	}
	gotManifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotManifest) != manifest {
		t.Fatal("manifest changed after failed replacement")
	}
}
