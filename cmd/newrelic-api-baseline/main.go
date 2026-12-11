package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/karldane/newrelic-mcp/internal/apibaseline"
)

const introspectionQuery = `query IntrospectionQuery {
  __schema {
    queryType { name }
    mutationType { name }
    subscriptionType { name }
    types { ...FullType }
    directives {
      name description locations
      args { ...InputValue }
    }
  }
}
fragment FullType on __Type {
  kind name description
  fields(includeDeprecated: true) { name description args { ...InputValue } type { ...TypeRef } isDeprecated deprecationReason }
  inputFields { ...InputValue }
  interfaces { ...TypeRef }
  enumValues(includeDeprecated: true) { name description isDeprecated deprecationReason }
  possibleTypes { ...TypeRef }
}
fragment InputValue on __InputValue { name description type { ...TypeRef } defaultValue }
fragment TypeRef on __Type { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name } } } } } } }`

type captureOptions struct {
	APIKey   string
	Endpoint string
	Client   *http.Client
}

var renameCaptureFile = os.Rename

func endpointForRegion(region, override string) (string, error) {
	var endpoint string
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "", "us":
		endpoint = "https://api.newrelic.com/graphql"
	case "eu":
		endpoint = "https://api.eu.newrelic.com/graphql"
	case "jp":
		endpoint = "https://api.jp.newrelic.com/graphql"
	default:
		return "", fmt.Errorf("unsupported NEWRELIC_REGION %q (want us, eu, or jp)", region)
	}
	if override != "" {
		u, err := url.Parse(override)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Hostname() == "" {
			return "", errors.New("NEWRELIC_ENDPOINT must be an HTTP(S) loopback URL without credentials or query data")
		}
		ip := net.ParseIP(u.Hostname())
		if u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return "", errors.New("NEWRELIC_ENDPOINT must target localhost or loopback")
		}
		return override, nil
	}
	return endpoint, nil
}

func captureSchema(ctx context.Context, options captureOptions) ([]byte, error) {
	if options.APIKey == "" {
		return nil, errors.New("NEWRELIC_API_KEY is required")
	}
	if options.Endpoint == "" {
		return nil, errors.New("schema endpoint is required")
	}
	client := options.Client
	if client == nil {
		client = http.DefaultClient
	}
	body, err := json.Marshal(map[string]string{"query": introspectionQuery})
	if err != nil {
		return nil, redactError(err, options.APIKey)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, options.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, redactError(err, options.APIKey)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("API-Key", options.APIKey)
	resp, err := client.Do(req)
	if err != nil {
		return nil, redactError(err, options.APIKey)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, redactError(err, options.APIKey)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("schema endpoint returned HTTP %s: %s", resp.Status, redactErrorString(string(responseBody), options.APIKey))
	}
	var response struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("decode schema response: %s", redactErrorString(err.Error(), options.APIKey))
	}
	if len(response.Errors) > 0 {
		messages := make([]string, len(response.Errors))
		for i, graphQLError := range response.Errors {
			messages[i] = redactErrorString(graphQLError.Message, options.APIKey)
		}
		return nil, fmt.Errorf("GraphQL errors: %s", strings.Join(messages, "; "))
	}
	if len(response.Data) == 0 || string(response.Data) == "null" {
		return nil, errors.New("schema response did not contain data")
	}
	var envelope struct {
		Data struct {
			Schema json.RawMessage `json:"__schema"`
		} `json:"data"`
	}
	var schemaObject map[string]json.RawMessage
	if err := json.Unmarshal(responseBody, &envelope); err != nil || len(envelope.Data.Schema) == 0 || string(envelope.Data.Schema) == "null" || json.Unmarshal(envelope.Data.Schema, &schemaObject) != nil || len(schemaObject) == 0 {
		return nil, errors.New("schema response did not contain a non-null data.__schema object")
	}
	var value any
	if err := json.Unmarshal(responseBody, &value); err != nil {
		return nil, redactError(err, options.APIKey)
	}
	canonicalizeIntrospection(value)
	var normalized bytes.Buffer
	encoder := json.NewEncoder(&normalized)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, redactError(err, options.APIKey)
	}
	return normalized.Bytes(), nil
}

func canonicalizeIntrospection(value any) {
	root, ok := value.(map[string]any)
	if !ok {
		return
	}
	data, ok := root["data"].(map[string]any)
	if !ok {
		return
	}
	schema, ok := data["__schema"].(map[string]any)
	if !ok {
		return
	}
	var visit func(any)
	visit = func(node any) {
		obj, ok := node.(map[string]any)
		if !ok {
			return
		}
		for key, child := range obj {
			if list, ok := child.([]any); ok {
				for _, item := range list {
					visit(item)
				}
				sort.SliceStable(list, func(i, j int) bool { return canonicalKey(list[i]) < canonicalKey(list[j]) })
			} else {
				visit(child)
			}
			_ = key
		}
	}
	visit(schema)
}
func canonicalKey(v any) string { b, _ := json.Marshal(v); return string(b) }

func redactError(err error, secret string) error {
	return fmt.Errorf("%s", redactErrorString(err.Error(), secret))
}
func redactErrorString(message, secret string) string {
	if secret != "" {
		return strings.ReplaceAll(message, secret, "[REDACTED]")
	}
	return message
}

func runCapture(ctx context.Context, options captureOptions, manifestPath, region string, now time.Time) error {
	data, err := captureSchema(ctx, options)
	if err != nil {
		return err
	}
	manifest, err := apibaseline.LoadManifest(manifestPath)
	if err != nil {
		return err
	}
	root := filepath.Dir(manifestPath)
	artifactPath := filepath.Join(root, "schema", "introspection.json")
	if err := rejectSymlinkComponents(root, filepath.Join(root, "schema")); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(artifactPath), 0755); err != nil {
		return fmt.Errorf("create schema directory: %w", err)
	}
	hash := sha256.Sum256(data)
	relative := "schema/introspection.json"
	found := false
	for i := range manifest.Artifacts {
		if manifest.Artifacts[i].Path == relative {
			manifest.Artifacts[i].SHA256 = hex.EncodeToString(hash[:])
			found = true
			break
		}
	}
	if !found {
		manifest.Artifacts = append(manifest.Artifacts, apibaseline.Artifact{Path: relative, SHA256: hex.EncodeToString(hash[:])})
	}
	manifest.SchemaEndpoint = options.Endpoint
	manifest.Region = region
	manifest.CapturedAt = now.UTC()
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	encoded = append(encoded, '\n')
	manifestTemp, err := os.CreateTemp(filepath.Dir(manifestPath), ".manifest-*.tmp")
	if err != nil {
		return fmt.Errorf("stage manifest: %w", err)
	}
	manifestTempPath := manifestTemp.Name()
	defer os.Remove(manifestTempPath)
	if _, err := manifestTemp.Write(encoded); err != nil {
		manifestTemp.Close()
		return fmt.Errorf("stage manifest: %w", err)
	}
	if err := manifestTemp.Close(); err != nil {
		return fmt.Errorf("stage manifest: %w", err)
	}
	schemaTemp, err := os.CreateTemp(filepath.Dir(artifactPath), ".schema-*.tmp")
	if err != nil {
		return fmt.Errorf("stage schema: %w", err)
	}
	schemaTempPath := schemaTemp.Name()
	defer os.Remove(schemaTempPath)
	if _, err := schemaTemp.Write(data); err != nil {
		schemaTemp.Close()
		return fmt.Errorf("stage schema: %w", err)
	}
	if err := schemaTemp.Close(); err != nil {
		return fmt.Errorf("stage schema: %w", err)
	}
	oldSchema, oldSchemaErr := os.ReadFile(artifactPath)
	oldSchemaExists := oldSchemaErr == nil
	if oldSchemaErr != nil && !os.IsNotExist(oldSchemaErr) {
		return fmt.Errorf("preserve schema: %w", oldSchemaErr)
	}
	if err := renameCaptureFile(schemaTempPath, artifactPath); err != nil {
		return fmt.Errorf("replace schema: %w", err)
	}
	if err := renameCaptureFile(manifestTempPath, manifestPath); err != nil {
		if restoreErr := restoreSchema(artifactPath, oldSchema, oldSchemaExists); restoreErr != nil {
			return fmt.Errorf("replace manifest: %w; restore schema: %v", err, restoreErr)
		}
		return fmt.Errorf("replace manifest: %w", err)
	}
	return nil
}

func restoreSchema(path string, old []byte, existed bool) error {
	if !existed {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".schema-restore-*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if _, err := temp.Write(old); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

func rejectSymlinkComponents(base, target string) error {
	rel, err := filepath.Rel(base, target)
	if err != nil || strings.HasPrefix(rel, "..") {
		return errors.New("capture path escapes manifest directory")
	}
	current := base
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("capture path contains symlink: %s", current)
		}
	}
	return nil
}

func main() {
	if len(os.Args) != 2 || os.Args[1] != "capture-schema" {
		fmt.Fprintln(os.Stderr, "usage: newrelic-api-baseline capture-schema")
		os.Exit(2)
	}
	manifestPath := os.Getenv("NEWRELIC_MANIFEST")
	if manifestPath == "" {
		manifestPath = "docs/newrelic-api/newrelic-api-2026-12-11/manifest.json"
	}
	if err := validateCLIPath(manifestPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	manifest, err := apibaseline.LoadManifest(manifestPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	region := strings.ToLower(strings.TrimSpace(os.Getenv("NEWRELIC_REGION")))
	if region == "" {
		region = manifest.Region
	}
	if region == "" {
		fmt.Fprintln(os.Stderr, "NEWRELIC_REGION is required when manifest has no region")
		os.Exit(2)
	}
	endpoint, err := endpointForRegion(region, os.Getenv("NEWRELIC_ENDPOINT"))
	if err != nil {
		fmt.Fprintln(os.Stderr, redactErrorString(err.Error(), os.Getenv("NEWRELIC_API_KEY")))
		os.Exit(2)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	if err := runCapture(context.Background(), captureOptions{APIKey: os.Getenv("NEWRELIC_API_KEY"), Endpoint: endpoint, Client: client}, manifestPath, region, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, redactErrorString(err.Error(), os.Getenv("NEWRELIC_API_KEY")))
		os.Exit(1)
	}
}

func validateCLIPath(path string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(cwd, absolute)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return errors.New("NEWRELIC_MANIFEST must be beneath the current repository directory")
	}
	return rejectSymlinkComponents(cwd, filepath.Dir(absolute))
}
