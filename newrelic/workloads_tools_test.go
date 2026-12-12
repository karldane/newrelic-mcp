package newrelic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListWorkloadsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"entitySearch": map[string]interface{}{"results": map[string]interface{}{"entities": []interface{}{map[string]interface{}{
				"guid": "wl-1", "name": "Production Stack", "permalink": "https://example.test/workload/wl-1",
				"workloadStatus": map[string]interface{}{"statusValue": "HEALTHY", "summary": "Operational"},
			}}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_workloads", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_workloads failed: %v", err)
	}
	if !contains(result.RawText, "Production Stack") {
		t.Errorf("Expected 'Production Stack' in result, got: %s", result.RawText)
	}
}

func TestListWorkloadsUsesSupportedEntitySearchOrUnsupported(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"entitySearch": map[string]interface{}{"results": map[string]interface{}{"entities": []interface{}{map[string]interface{}{
				"guid": "workload-1", "name": "Production", "permalink": "https://example.test/workload-1",
			}}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_workloads", map[string]interface{}{"account_id": "12345", "limit": float64(17)})
	if err != nil {
		t.Fatalf("list_workloads failed: %v", err)
	}
	if !contains(result.RawText, "Production") || !contains(captured.Query, "entitySearch(query: $query") || contains(captured.Query, "workload {") {
		t.Fatalf("output=%q query=%s, want supported entitySearch", result.RawText, captured.Query)
	}
	workloadQuery, _ := captured.Variables["query"].(string)
	if !strings.Contains(workloadQuery, "type = 'WORKLOAD'") || captured.Variables["limit"] != float64(17) {
		t.Fatalf("variables = %#v, want bounded workload query", captured.Variables)
	}
}

func TestListWorkloadsAutodetectsAccountAndUsesEntitySearch(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, captured)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(captured.Query, "accounts {") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
				"accounts": []interface{}{map[string]interface{}{"id": float64(12345), "name": "Account"}},
			}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"entitySearch": map[string]interface{}{"results": map[string]interface{}{"entities": []interface{}{map[string]interface{}{"guid": "workload-1", "name": "Production", "permalink": "https://example.test/workload-1"}}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_workloads", map[string]interface{}{"limit": float64(9)})
	if err != nil || !contains(result.RawText, "Production") {
		t.Fatalf("result=%#v error=%v", result, err)
	}
	if len(requests) != 2 || requests[1].Variables["limit"] != float64(9) || !strings.Contains(requests[1].Variables["query"].(string), "accountId = 12345") {
		t.Fatalf("requests=%#v, want account detection then bounded entity search", requests)
	}
}

func TestListWorkloadsToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"workload": map[string]interface{}{
							"collections": []interface{}{},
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
	result, err := server.ExecuteTool(ctx, "list_workloads", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_workloads should not error on empty: %v", err)
	}
	if !contains(result.RawText, "No workloads found") {
		t.Errorf("Expected 'No workloads found', got: %s", result.RawText)
	}
}

func TestListWorkloadsToolUsesSchemaBackedCollections(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"entitySearch": map[string]interface{}{"results": map[string]interface{}{"entities": []interface{}{
				map[string]interface{}{"guid": "wl-1", "name": "Production Stack", "permalink": "https://example.test/wl-1", "workloadStatus": map[string]interface{}{"statusValue": "HEALTHY", "summary": "All systems operational"}},
				map[string]interface{}{"guid": "wl-2", "name": "Staging Stack", "permalink": "https://example.test/wl-2"},
			}}}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_workloads", map[string]interface{}{"account_id": "12345"})
	if err != nil {
		t.Fatalf("list_workloads failed: %v", err)
	}
	if !contains(result.RawText, "Production Stack") || !contains(result.RawText, "HEALTHY") {
		t.Fatalf("expected schema-backed collection fields, got: %s", result.RawText)
	}
	if !contains(captured.Query, "entitySearch(query: $query") || contains(captured.Query, "workload {") {
		t.Fatalf("query does not use supported workload entitySearch: %s", captured.Query)
	}
	if captured.Variables["query"] != "accountId = 12345 and type = 'WORKLOAD'" {
		t.Fatalf("entity search query = %#v", captured.Variables["query"])
	}
}

func TestListWorkloadsOutputSchemaUsesCollections(t *testing.T) {
	properties := (&ListWorkloadsTool{}).OutputSchema().Properties
	if _, ok := properties["collection"]; ok {
		t.Fatal("output schema still advertises deprecated workload collection")
	}
	if _, ok := properties["entities"]; !ok {
		t.Fatal("output schema does not advertise entitySearch workload results")
	}
}

func TestListWorkloadsToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_workloads", map[string]interface{}{})
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected stable account detection error, got %v", err)
	}
}

func TestListWorkloadsToolGraphQLError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data":   map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{}}},
			"errors": []map[string]interface{}{{"message": "workloads unavailable"}},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_workloads", map[string]interface{}{"account_id": "456"})
	if err == nil || !contains(err.Error(), "failed to query workloads: GraphQL error: workloads unavailable") {
		t.Fatalf("expected stable GraphQL handler error, got %v", err)
	}
}

func TestListWorkloadsToolNullNestedContainers(t *testing.T) {
	fixtures := []map[string]interface{}{
		{"workload": nil},
		{"workload": map[string]interface{}{"collection": nil, "collections": nil}},
	}
	for _, fixture := range fixtures {
		t.Run(fmt.Sprintf("%v", fixture), func(t *testing.T) {
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
					"actor": map[string]interface{}{"account": fixture},
				}})
			}))
			defer mockNR.Close()

			server := NewServerWithEndpoint("test-key", mockNR.URL)
			result, err := server.ExecuteTool(context.Background(), "list_workloads", map[string]interface{}{"account_id": "456"})
			if err != nil {
				t.Fatalf("expected null container to be a no-result, got %v", err)
			}
			if result.RawText != "No workloads found" {
				t.Fatalf("expected stable no-result text, got %q", result.RawText)
			}
		})
	}
}

func TestGetWorkloadTool(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entity": map[string]interface{}{
						"guid": "wl-1",
						"name": "Production Stack",
						"workloadStatus": map[string]interface{}{
							"statusValue": "HEALTHY", "summary": "All systems healthy",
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
	result, err := server.ExecuteTool(ctx, "get_workload", map[string]interface{}{
		"workload_guid": "wl-1",
	})

	if err != nil {
		t.Fatalf("get_workload failed: %v", err)
	}
	if !contains(result.RawText, "Production Stack") {
		t.Errorf("Expected 'Production Stack' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "HEALTHY") || !contains(captured.Query, "workloadStatus {") || contains(captured.Query, "workload {") {
		t.Fatalf("workload query/result uses unsupported field: query=%s result=%s", captured.Query, result.RawText)
	}
	entitySchema := (&GetWorkloadTool{}).OutputSchema().Properties["entity"].(map[string]interface{})["properties"].(map[string]interface{})
	if _, exists := entitySchema["workload"]; exists {
		t.Fatalf("output schema advertises unsupported workload field: %#v", entitySchema)
	}
	if _, exists := entitySchema["workloadStatus"]; !exists {
		t.Fatalf("output schema omits workloadStatus: %#v", entitySchema)
	}
}

func TestGetWorkloadToolNotFound(t *testing.T) {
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
	result, err := server.ExecuteTool(ctx, "get_workload", map[string]interface{}{
		"workload_guid": "bad-guid",
	})
	if err != nil {
		t.Fatalf("get_workload should not error on not found: %v", err)
	}
	if !contains(result.RawText, "not found") {
		t.Errorf("Expected 'not found' in result, got: %s", result.RawText)
	}
}

func TestGetWorkloadToolMissingGUID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "get_workload", map[string]interface{}{})
	if err == nil {
		t.Fatal("Expected error for missing workload_guid")
	}
}

func TestListWorkloadsEmptyAccountResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_workloads", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_workloads should not error on empty response: %v", err)
	}
	if !contains(result.RawText, "No workloads found") {
		t.Errorf("Expected 'No workloads found', got: %s", result.RawText)
	}
}
