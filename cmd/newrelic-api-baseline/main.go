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
	"net/http"
	"os"
	"path/filepath"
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
	var value any
	if err := json.Unmarshal(responseBody, &value); err != nil {
		return nil, redactError(err, options.APIKey)
	}
	var normalized bytes.Buffer
	encoder := json.NewEncoder(&normalized)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, redactError(err, options.APIKey)
	}
	return normalized.Bytes(), nil
}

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
	if err := os.MkdirAll(filepath.Dir(artifactPath), 0755); err != nil {
		return fmt.Errorf("create schema directory: %w", err)
	}
	if err := os.WriteFile(artifactPath, data, 0600); err != nil {
		return fmt.Errorf("write schema: %w", err)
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
	if err := os.WriteFile(manifestPath, encoded, 0600); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

func main() {
	if len(os.Args) != 2 || os.Args[1] != "capture-schema" {
		fmt.Fprintln(os.Stderr, "usage: newrelic-api-baseline capture-schema")
		os.Exit(2)
	}
	region := strings.ToLower(strings.TrimSpace(os.Getenv("NEWRELIC_REGION")))
	if region == "" {
		region = "us"
	}
	endpoint, err := endpointForRegion(region, os.Getenv("NEWRELIC_ENDPOINT"))
	if err != nil {
		fmt.Fprintln(os.Stderr, redactErrorString(err.Error(), os.Getenv("NEWRELIC_API_KEY")))
		os.Exit(2)
	}
	manifestPath := os.Getenv("NEWRELIC_MANIFEST")
	if manifestPath == "" {
		manifestPath = "docs/newrelic-api/newrelic-api-2026-12-11/manifest.json"
	}
	if err := runCapture(context.Background(), captureOptions{APIKey: os.Getenv("NEWRELIC_API_KEY"), Endpoint: endpoint}, manifestPath, region, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, redactErrorString(err.Error(), os.Getenv("NEWRELIC_API_KEY")))
		os.Exit(1)
	}
}
