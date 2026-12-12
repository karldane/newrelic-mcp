package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type capturedGraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

func assertEntitySearchRequest(t *testing.T, toolName string, args map[string]interface{}, expectedFilter string, expectedLimit float64) {
	t.Helper()
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []interface{}{map[string]interface{}{
								"guid": "entity-guid", "name": "fixture", "language": "go",
								"accountId": float64(12345), "monitorType": "SIMPLE", "entityType": "APPLICATION", "reporting": true,
							}},
						},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	if _, err := server.ExecuteTool(context.Background(), toolName, args); err != nil {
		t.Fatalf("%s failed: %v", toolName, err)
	}
	if contains(captured.Query, "queryBuilder: {query:") || !contains(captured.Query, "entitySearch(query: $query, options: {limit: $limit})") {
		t.Fatalf("%s emitted a schema-invalid or unbounded entitySearch query: %s", toolName, captured.Query)
	}
	if got := captured.Variables["query"]; got != expectedFilter {
		t.Fatalf("%s query variable = %#v, want %q", toolName, got, expectedFilter)
	}
	if got := captured.Variables["limit"]; got != expectedLimit {
		t.Fatalf("%s limit variable = %#v, want %v", toolName, got, expectedLimit)
	}
}

func TestSearchEntitiesUsesQueryAndOptions(t *testing.T) {
	assertEntitySearchRequest(t, "search_entities", map[string]interface{}{
		"query": "name = 'My App'",
		"limit": float64(25),
	}, "name = 'My App'", 25)
}

func TestSearchEntitiesCapsLimitAtEntitySearchMaximum(t *testing.T) {
	assertEntitySearchRequest(t, "search_entities", map[string]interface{}{
		"query": "name = 'My App'",
		"limit": float64(500),
	}, "name = 'My App'", 200)
}

func TestSearchEntitiesRejectsNonPositiveLimit(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entitySearch": map[string]interface{}{}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "search_entities", map[string]interface{}{
		"query": "name = 'My App'", "limit": float64(0),
	})
	if err == nil {
		t.Fatal("search_entities accepted a zero limit")
	}
	if requests != 0 {
		t.Fatalf("search_entities made %d API request(s) for a zero limit", requests)
	}
}

func TestDeleteEntityRequiresExplicitForceDelete(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"entityDelete": map[string]interface{}{"deletedEntities": []interface{}{"entity-guid"}, "failures": []interface{}{}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "delete_entity", map[string]interface{}{
		"guids": "entity-guid",
	})
	if err == nil {
		t.Fatal("delete_entity accepted an unspecified force_delete decision")
	}
	if requests != 0 {
		t.Fatalf("delete_entity made %d API request(s) without force_delete", requests)
	}
}

func TestDeleteEntityRejectsUnusedAccountID(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"entityDelete": map[string]interface{}{"deletedEntities": []interface{}{"entity-guid"}, "failures": []interface{}{}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "delete_entity", map[string]interface{}{
		"guids": "entity-guid", "force_delete": false, "account_id": "12345",
	})
	if err == nil {
		t.Fatal("delete_entity accepted an account_id that is not part of its GraphQL scope")
	}
	if requests != 0 {
		t.Fatalf("delete_entity made %d API request(s) for an unsupported account_id", requests)
	}
}

func TestDeleteEntityPassesExplicitForceDelete(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"entityDelete": map[string]interface{}{"deletedEntities": []interface{}{"entity-guid"}, "failures": []interface{}{}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "delete_entity", map[string]interface{}{
		"guids": "entity-guid", "force_delete": false,
	})
	if err != nil {
		t.Fatalf("delete_entity failed: %v", err)
	}
	if !contains(captured.Query, "entityDelete(guids: $guids, forceDelete: $forceDelete)") {
		t.Fatalf("entityDelete arguments are not schema-bound: %s", captured.Query)
	}
	if captured.Variables["forceDelete"] != false {
		t.Fatalf("forceDelete variable = %#v, want explicit false", captured.Variables["forceDelete"])
	}
	if got := captured.Variables["guids"]; got == nil {
		t.Fatal("entityDelete did not bind the GUID list as a GraphQL variable")
	}
}

func TestDeleteEntityReportsPerEntityFailures(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"entityDelete": map[string]interface{}{
			"deletedEntities": []interface{}{"entity-one"},
			"failures": []interface{}{map[string]interface{}{
				"guid": "entity-two", "message": "permission denied", "type": "FORBIDDEN",
			}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "delete_entity", map[string]interface{}{
		"guids": "entity-one,entity-two", "force_delete": false,
	})
	if err == nil || !contains(err.Error(), "permission denied") || !contains(err.Error(), "entity-two") {
		t.Fatalf("delete_entity error = %v, want per-entity failure details", err)
	}
}

func TestSearchEntitiesTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []map[string]interface{}{
								{"guid": "e1", "name": "My App", "entityType": "APM_APPLICATION"},
								{"guid": "e2", "name": "My DB", "entityType": "INFRASTRUCTURE_HOST"},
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
	result, err := server.ExecuteTool(ctx, "search_entities", map[string]interface{}{
		"query": "name = 'My App'",
	})

	if err != nil {
		t.Fatalf("search_entities failed: %v", err)
	}
	if !contains(result.RawText, "My App") {
		t.Errorf("Expected 'My App' in result, got: %s", result.RawText)
	}
}

func TestSearchEntitiesToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []interface{}{},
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
	result, err := server.ExecuteTool(ctx, "search_entities", map[string]interface{}{
		"query": "name = 'Nothing'",
	})
	if err != nil {
		t.Fatalf("search_entities should not error on empty: %v", err)
	}
	if !contains(result.RawText, "No entities found") {
		t.Errorf("Expected 'No entities found', got: %s", result.RawText)
	}
}

func TestSearchEntitiesToolMissingQuery(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "search_entities", map[string]interface{}{})
	if err == nil {
		t.Fatal("Expected error for missing query")
	}
}

func TestDeleteEntityWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"entityDelete": map[string]interface{}{
					"deletedEntities": []interface{}{"e1", "e2"},
					"failures":        []interface{}{},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "delete_entity", map[string]interface{}{
		"guids":        "e1,e2",
		"force_delete": false,
	})

	if err != nil {
		t.Fatalf("delete_entity failed: %v", err)
	}
	if !contains(result.RawText, "Deleted entities") {
		t.Errorf("Expected 'Deleted entities' in result, got: %s", result.RawText)
	}
}

func TestDeleteEntityWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_entity", map[string]interface{}{
		"guids": "e1",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestDeleteEntityMissingGUIDs(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_entity", map[string]interface{}{})
	if err == nil {
		t.Fatal("Expected error for missing guids")
	}
}

func TestGetEntityTagsToolEntityNotFound(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "get_entity_tags", map[string]interface{}{
		"entity_guid": "bad-guid",
	})
	if err != nil {
		t.Fatalf("get_entity_tags should not error on not found: %v", err)
	}
	if !contains(result.RawText, "not found") {
		t.Errorf("Expected 'not found' in result, got: %s", result.RawText)
	}
}
