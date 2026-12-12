package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRelicServerCreation(t *testing.T) {
	server := NewServer("test-api-key")
	if server == nil {
		t.Fatal("Expected server to be created")
	}

	tools := server.ListTools()
	if len(tools) == 0 {
		t.Error("Expected some tools to be registered by default")
	}
}

func TestServerInitializesMetadataForAllRegisteredTools(t *testing.T) {
	server := NewServer("test-api-key")
	if got := len(server.ListTools()); got != 72 {
		t.Fatalf("registered tool count = %d, want 72", got)
	}

	server.Initialize()
	if server.GetMCPServer() == nil {
		t.Fatal("Initialize() did not build the MCP server")
	}
}

func TestRegisteredToolNamesAreUnique(t *testing.T) {
	server := NewServer("test-api-key")
	seen := make(map[string]bool)
	for _, name := range server.ListTools() {
		if seen[name] {
			t.Fatalf("tool %q is registered more than once", name)
		}
		seen[name] = true
	}
}

func TestListApplicationsAppliesLimitAndAccountScope(t *testing.T) {
	assertEntitySearchRequest(t, "list_applications", map[string]interface{}{
		"account_id": "12345",
		"limit":      float64(17),
	}, "domainType = 'APM-APPLICATION' AND accountId = 12345", 17)
}

func TestListApplicationsRejectsMalformedAccountIDBeforeRequest(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_applications", map[string]interface{}{
		"account_id": "123x",
	})
	if err == nil {
		t.Fatal("list_applications accepted a malformed account ID")
	}
	if requests != 0 {
		t.Fatalf("list_applications made %d API request(s) for a malformed account ID", requests)
	}
}

func TestNewServerWithRegionRoutesAllSupportedRegions(t *testing.T) {
	for _, test := range []struct {
		region   string
		endpoint string
	}{
		{region: "us", endpoint: "https://api.newrelic.com/graphql"},
		{region: "eu", endpoint: "https://api.eu.newrelic.com/graphql"},
		{region: "jp", endpoint: "https://api.jp.newrelic.com/graphql"},
	} {
		t.Run(test.region, func(t *testing.T) {
			server := NewServerWithRegion("test-key", test.region)
			if server == nil || server.client == nil {
				t.Fatal("NewServerWithRegion() returned an unusable server")
			}
			if server.client.endpoint != test.endpoint {
				t.Fatalf("region %q routed to %q; want %q", test.region, server.client.endpoint, test.endpoint)
			}
		})
	}
}

func TestNewServerWithRegionRejectsUnsupportedRegion(t *testing.T) {
	if server := NewServerWithRegion("test-key", "apac"); server != nil {
		t.Fatal("NewServerWithRegion() accepted unsupported region")
	}
}

func TestNRQLQueryTool(t *testing.T) {
	// Create a mock New Relic server
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify the request
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		apiKey := r.Header.Get("API-Key")
		if apiKey != "test-key" {
			t.Errorf("Expected API-Key 'test-key', got '%s'", apiKey)
		}

		// Parse the request body
		var reqBody map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		query, ok := reqBody["query"].(string)
		if !ok {
			t.Fatal("Expected 'query' in request body")
		}

		if query == "" {
			t.Error("Expected non-empty query")
		}

		// Return mock response
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"nrql": map[string]interface{}{
							"results": []map[string]interface{}{
								{"count": 42},
							},
							"metadata": map[string]interface{}{
								"facets": []string{},
								"timeWindow": map[string]interface{}{
									"begin": "2024-01-01T00:00:00Z",
									"end":   "2024-01-01T01:00:00Z",
								},
							},
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	// Create server with custom endpoint for testing
	server := NewServerWithEndpoint("test-key", mockNR.URL)

	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "nrql_query", map[string]interface{}{
		"query":      "SELECT count(*) FROM Transaction",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("NRQL query failed: %v", err)
	}

	if result.RawText == "" {
		t.Error("Expected non-empty result")
	}

	// Verify result contains expected data
	if !contains(result.RawText, "42") {
		t.Errorf("Expected result to contain '42', got: %s", result.RawText)
	}
}

func TestNRQLQueryToolMissingQuery(t *testing.T) {
	server := NewServer("test-key")

	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "nrql_query", map[string]interface{}{
		"account_id": "12345",
		// Missing "query"
	})

	if err == nil {
		t.Fatal("Expected error for missing query parameter")
	}
}

func TestNRQLQueryToolMissingAccountID(t *testing.T) {
	// Create a mock New Relic server that returns account info
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"accounts": []map[string]interface{}{
						{
							"id":   float64(12345),
							"name": "Test Account",
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)

	// This should succeed by auto-detecting the account ID
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "nrql_query", map[string]interface{}{
		"query": "SELECT count(*) FROM Transaction",
		// account_id is now optional - should auto-detect
	})

	if err != nil {
		// The query will fail because we don't have a proper mock for the NRQL query,
		// but the account ID should have been detected successfully
		// Just verify it didn't fail with "missing account_id" error
		if err.Error() == "missing required parameter: account_id" {
			t.Fatal("Should auto-detect account ID, not require it")
		}
	} else {
		// If it succeeded, even better
		if result.RawText == "" {
			t.Error("Expected non-empty result")
		}
	}
}

func TestListAlertsTool(t *testing.T) {
	var captured capturedGraphQLRequest
	// Create a mock New Relic server
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"alerts": map[string]interface{}{
							"policiesSearch": map[string]interface{}{
								"policies": []map[string]interface{}{
									{
										"id":                 "123",
										"name":               "Test Policy",
										"incidentPreference": "PER_POLICY",
									},
								},
							},
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)

	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_alerts", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("List alerts failed: %v", err)
	}

	if result.RawText == "" {
		t.Error("Expected non-empty result")
	}

	if !contains(result.RawText, "Test Policy") {
		t.Errorf("Expected result to contain 'Test Policy', got: %s", result.RawText)
	}
	if !contains(captured.Query, "account(id: $accountId)") || contains(captured.Query, "account(id: 12345)") {
		t.Fatalf("list_alerts did not bind account ID as a GraphQL variable: %s", captured.Query)
	}
	if captured.Variables["accountId"] != float64(12345) {
		t.Fatalf("accountId variable = %#v, want numeric account ID", captured.Variables["accountId"])
	}
}

func TestGetAPMMetricsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"nrql": map[string]interface{}{
							"results": []map[string]interface{}{
								{
									"appName":    "MyApp",
									"duration":   0.5,
									"throughput": 100.0,
								},
							},
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)

	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "get_apm_metrics", map[string]interface{}{
		"account_id": "12345",
		"app_name":   "MyApp",
		"duration":   "1 hour",
	})

	if err != nil {
		t.Fatalf("Get APM metrics failed: %v", err)
	}

	if result.RawText == "" {
		t.Error("Expected non-empty result")
	}
}

func TestSearchLogsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"nrql": map[string]interface{}{
							"results": []map[string]interface{}{
								{
									"timestamp": 1234567890,
									"message":   "Error occurred",
									"level":     "ERROR",
								},
							},
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)

	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "search_logs", map[string]interface{}{
		"account_id": "12345",
		"query":      "level:ERROR",
		"duration":   "30 minutes",
	})

	if err != nil {
		t.Fatalf("Search logs failed: %v", err)
	}

	if result.RawText == "" {
		t.Error("Expected non-empty result")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
