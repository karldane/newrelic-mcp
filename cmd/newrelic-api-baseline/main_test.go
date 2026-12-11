package main

import (
	"context"
	"encoding/json"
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
	if string(got) != "{\n  \"data\": {\n    \"__schema\": {\n      \"types\": [\n        {\n          \"name\": \"Z\"\n        },\n        {\n          \"name\": \"A\"\n        }\n      ]\n    }\n  }\n}\n" {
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

func TestCaptureSchemaNormalizesEquivalentJSONDeterministically(t *testing.T) {
	responses := []string{
		`{"data":{"first":"one","second":"two"}}`,
		`{"data":{"second":"two","first":"one"}}`,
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
	manifest := `{"baseline_id":"baseline","docs_repository":"https://example.test/docs","docs_commit":"0123456789abcdef0123456789abcdef01234567","retrieved_at":"2026-12-11T00:00:00Z","source_urls":["https://example.test/docs"],"artifacts":[{"path":"schema/introspection.json","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"data":{"__schema":{"types":[]}}}`)) }))
	defer server.Close()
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
