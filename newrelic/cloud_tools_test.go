package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListCloudProvidersToolReturnsProviders(t *testing.T) {
	var query string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		query = request.Query
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"account": map[string]interface{}{"cloud": map[string]interface{}{
				"providers": []map[string]interface{}{
					{"id": 1, "name": "Amazon Web Services", "slug": "aws"},
					{"id": 2, "name": "Google Cloud Platform", "slug": "gcp"},
				},
			}}},
		}})
	}))
	defer api.Close()

	result, err := NewServerWithEndpoint("test-key", api.URL).ExecuteTool(context.Background(), "list_cloud_providers", map[string]interface{}{"account_id": "123"})
	if err != nil {
		t.Fatalf("list cloud providers failed: %v", err)
	}
	if !strings.Contains(result.RawText, "Amazon Web Services") || !strings.Contains(result.RawText, "gcp") {
		t.Fatalf("expected provider names and slugs, got %q", result.RawText)
	}
	if !strings.Contains(query, "account(id: 123)") || !strings.Contains(query, "cloud") || !strings.Contains(query, "providers") {
		t.Fatalf("query did not select account cloud providers: %q", query)
	}
}

func TestListCloudProvidersToolReturnsStableEmptyResult(t *testing.T) {
	for _, response := range []map[string]interface{}{
		{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{"cloud": nil}}}},
		{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{"cloud": map[string]interface{}{"providers": nil}}}}},
	} {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(response) }))
		result, err := NewServerWithEndpoint("test-key", api.URL).ExecuteTool(context.Background(), "list_cloud_providers", map[string]interface{}{"account_id": "123"})
		api.Close()
		if err != nil || result.RawText != "No cloud providers found" {
			t.Fatalf("expected stable empty result, got %q, %v", result.RawText, err)
		}
	}
}

func TestListCloudProvidersToolAccountDetectionFailure(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"accounts": []interface{}{}}}})
	}))
	defer api.Close()
	_, err := NewServerWithEndpoint("test-key", api.URL).ExecuteTool(context.Background(), "list_cloud_providers", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection error, got %v", err)
	}
}

func TestListCloudProvidersToolRejectsInvalidAccountIDBeforeNetwork(t *testing.T) {
	called := false
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer api.Close()

	for _, accountID := range []string{"12abc", "123) { cloud { providers { id } } }", "-1", "1.5", " 123"} {
		_, err := NewServerWithEndpoint("test-key", api.URL).ExecuteTool(context.Background(), "list_cloud_providers", map[string]interface{}{"account_id": accountID})
		if err == nil || !strings.Contains(err.Error(), "invalid account_id") {
			t.Errorf("account_id %q: expected validation error, got %v", accountID, err)
		}
	}
	if called {
		t.Fatal("invalid account IDs must be rejected before network access")
	}
}

func TestListCloudProvidersToolGraphQLError(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"errors": []map[string]string{{"message": "cloud unavailable"}}})
	}))
	defer api.Close()
	_, err := NewServerWithEndpoint("test-key", api.URL).ExecuteTool(context.Background(), "list_cloud_providers", map[string]interface{}{"account_id": "123"})
	if err == nil || !strings.Contains(err.Error(), "GraphQL error: cloud unavailable") {
		t.Fatalf("expected GraphQL error, got %v", err)
	}
}

func TestListCloudProvidersToolOutputSchema(t *testing.T) {
	tool := &ListCloudProvidersTool{}
	schema := tool.OutputSchema()
	providers, ok := schema.Properties["providers"].(map[string]interface{})
	if !ok || providers["type"] != "array" {
		t.Fatalf("expected providers array output schema: %#v", schema)
	}
}
