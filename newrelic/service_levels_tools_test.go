package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListServiceLevelsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entity": map[string]interface{}{
						"guid": "ENTITY-1",
						"serviceLevel": map[string]interface{}{
							"indicators": []map[string]interface{}{
								{"id": "sli-1", "name": "Error Budget", "objectives": []interface{}{map[string]interface{}{"target": float64(99.9)}}},
								{"id": "sli-2", "name": "Latency SLO", "objectives": []interface{}{map[string]interface{}{"target": float64(95)}}},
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
	result, err := server.ExecuteTool(ctx, "list_service_levels", map[string]interface{}{
		"entity_guid": "ENTITY-1",
	})

	if err != nil {
		t.Fatalf("list_service_levels failed: %v", err)
	}
	if !contains(result.RawText, "Error Budget") {
		t.Errorf("Expected 'Error Budget' in result, got: %s", result.RawText)
	}
}

func TestListServiceLevelsUsesSupportedEntityFields(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
			"serviceLevel": map[string]interface{}{"indicators": []interface{}{map[string]interface{}{
				"id": "sli-1", "name": "Availability", "description": "Monthly objective",
				"objectives": []interface{}{map[string]interface{}{"target": float64(99.9), "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(30), "unit": "DAY"}}}},
			}}},
		}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	if _, err := server.ExecuteTool(context.Background(), "list_service_levels", map[string]interface{}{"entity_guid": "entity-1"}); err != nil {
		t.Fatalf("list_service_levels failed: %v", err)
	}
	if contains(captured.Query, "EntityInterfaceWithServiceLevel") || contains(captured.Query, " sli ") || !contains(captured.Query, "serviceLevel {") || !contains(captured.Query, "objectives {") {
		t.Fatalf("service level query uses unsupported fields/types: %s", captured.Query)
	}
	properties := (&ListServiceLevelsTool{}).OutputSchema().Properties
	serviceLevel := properties["indicators"].(map[string]interface{})
	indicatorProperties := serviceLevel["items"].(map[string]interface{})["properties"].(map[string]interface{})
	if _, exists := indicatorProperties["sli"]; exists {
		t.Fatalf("output schema advertises unsupported sli field: %#v", indicatorProperties)
	}
	if _, exists := indicatorProperties["objectives"]; !exists {
		t.Fatalf("output schema omits supported objectives: %#v", indicatorProperties)
	}
}

func TestListServiceLevelsToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entity": map[string]interface{}{
						"guid":         "ENTITY-1",
						"serviceLevel": nil,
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
	result, err := server.ExecuteTool(ctx, "list_service_levels", map[string]interface{}{
		"entity_guid": "ENTITY-1",
	})
	if err != nil {
		t.Fatalf("list_service_levels failed: %v", err)
	}
	if !contains(result.RawText, "No service levels found") {
		t.Errorf("Expected 'No service levels found', got: %s", result.RawText)
	}
}

func TestListServiceLevelsToolMissingGUID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "list_service_levels", map[string]interface{}{})
	if err == nil {
		t.Fatal("Expected error for missing entity_guid")
	}
}

func TestCreateServiceLevelWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"serviceLevelCreate": map[string]interface{}{
					"id":   "sli-new",
					"name": "Test SLO",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_service_level", map[string]interface{}{
		"entity_guid":  "ENTITY-1",
		"name":         "Test SLO",
		"valid_events": "SELECT count(*) FROM Transaction",
		"good_events":  "SELECT count(*) FROM Transaction WHERE httpResponseCode = '200'",
		"target":       float64(99),
		"time_window":  "WEEK",
		"account_id":   "12345",
	})

	if err != nil {
		t.Fatalf("create_service_level failed: %v", err)
	}
	if !contains(result.RawText, "Created service level") {
		t.Errorf("Expected 'Created service level' in result, got: %s", result.RawText)
	}
}

func TestCreateServiceLevelWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_service_level", map[string]interface{}{
		"entity_guid":  "ENTITY-1",
		"name":         "Test SLO",
		"valid_events": "SELECT count(*) FROM Transaction",
		"good_events":  "SELECT count(*) FROM Transaction WHERE httpResponseCode = '200'",
		"target":       float64(99),
		"account_id":   "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateServiceLevelMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_service_level", map[string]interface{}{
		"entity_guid": "ENTITY-1",
		"account_id":  "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing params")
	}
}

func TestUpdateServiceLevelWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if contains(captured.Query, "ReadServiceLevelForUpdate") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
				"serviceLevel": map[string]interface{}{"indicators": []interface{}{map[string]interface{}{"id": "sli-1", "objectives": []interface{}{map[string]interface{}{
					"target": float64(99), "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(30), "unit": "DAY"}},
				}}}}},
			}}}})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"serviceLevelUpdate": map[string]interface{}{
					"id":   "sli-1",
					"name": "Latency",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "update_service_level", map[string]interface{}{
		"entity_guid": "entity-1", "sli_id": "sli-1", "target": float64(99.9),
	})

	if err != nil {
		t.Fatalf("update_service_level failed: %v", err)
	}
	if !contains(result.RawText, "Updated service level") {
		t.Errorf("Expected 'Updated service level' in result, got: %s", result.RawText)
	}
}

func TestUpdateServiceLevelWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_service_level", map[string]interface{}{
		"sli_id": "sli-1",
		"target": float64(99),
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestUpdateServiceLevelMissingID(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_service_level", map[string]interface{}{
		"target": float64(99),
	})
	if err == nil {
		t.Fatal("Expected error for missing sli_id")
	}
}

func TestCreateServiceLevelUsesEntityGuidAndIndicator(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"serviceLevelCreate": map[string]interface{}{
			"id": "sli-9", "name": "Latency", "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "create_service_level", map[string]interface{}{
		"entity_guid": "entity-guid", "account_id": "12345", "name": "Latency",
		"valid_events": "SELECT count(*) FROM Transaction WHERE entityGuid = 'entity-guid'",
		"good_events":  "SELECT count(*) FROM Transaction WHERE entityGuid = 'entity-guid' AND duration < 0.25",
		"target":       float64(99.9), "time_window": "WEEK",
	})
	if err != nil {
		t.Fatalf("create_service_level failed: %v", err)
	}
	if !contains(result.RawText, "sli-9") || !contains(captured.Query, "serviceLevelCreate(entityGuid: $entityGuid, indicator: $indicator)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	if captured.Variables["entityGuid"] != "entity-guid" || contains(captured.Query, "entity-guid") || contains(captured.Query, "Transaction") {
		t.Fatalf("GraphQL input values were not bound as variables: %#v", captured)
	}
	indicator, _ := captured.Variables["indicator"].(map[string]interface{})
	events, _ := indicator["events"].(map[string]interface{})
	if events["accountId"] != float64(12345) {
		t.Fatalf("events.accountId = %#v, want account scoped in indicator input", events["accountId"])
	}
	valid, _ := events["validEvents"].(map[string]interface{})
	good, _ := events["goodEvents"].(map[string]interface{})
	if valid["from"] != "Transaction" || good["where"] != "entityGuid = 'entity-guid' AND duration < 0.25" {
		t.Fatalf("events input = %#v, want typed from/where definitions", events)
	}
	objectives, _ := indicator["objectives"].([]interface{})
	objective, _ := objectives[0].(map[string]interface{})
	timeWindow, _ := objective["timeWindow"].(map[string]interface{})
	rolling, _ := timeWindow["rolling"].(map[string]interface{})
	if objective["target"] != float64(99.9) || rolling["count"] != float64(7) || rolling["unit"] != "DAY" {
		t.Fatalf("objective input = %#v, want a seven-day 99.9%% objective", objective)
	}
}

func TestUpdateServiceLevelUsesIdAndIndicatorObjectives(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		if contains(request.Query, "ReadServiceLevelForUpdate") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
				"serviceLevel": map[string]interface{}{"indicators": []interface{}{map[string]interface{}{"id": "sli-9", "objectives": []interface{}{map[string]interface{}{
					"name": "Monthly", "description": "Keep this", "target": float64(99),
					"timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(30), "unit": "DAY"}},
				}}}}},
			}}}})
			return
		}
		captured = request
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"serviceLevelUpdate": map[string]interface{}{
			"id": "sli-9", "name": "Latency", "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "update_service_level", map[string]interface{}{
		"entity_guid": "entity-guid", "sli_id": "sli-9", "target": float64(99.95), "time_window": "MONTH",
	})
	if err != nil {
		t.Fatalf("update_service_level failed: %v", err)
	}
	if !contains(result.RawText, "sli-9") || !contains(captured.Query, "serviceLevelUpdate(guid: $guid, id: $id, indicator: $indicator)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	if captured.Variables["id"] != "sli-9" || captured.Variables["guid"] != "entity-guid" || contains(captured.Query, "sli-9") {
		t.Fatalf("SLI ID was not bound as a variable: %#v", captured)
	}
	indicator, _ := captured.Variables["indicator"].(map[string]interface{})
	objectives, _ := indicator["objectives"].([]interface{})
	objective, _ := objectives[0].(map[string]interface{})
	timeWindow, _ := objective["timeWindow"].(map[string]interface{})
	rolling, _ := timeWindow["rolling"].(map[string]interface{})
	if objective["target"] != float64(99.95) || rolling["count"] != float64(30) || rolling["unit"] != "DAY" {
		t.Fatalf("objective input = %#v, want a 30-day objective", objective)
	}
}

func TestUpdateServiceLevelPreservesExistingMonthObjectiveWhenWindowOmitted(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, captured)
		w.Header().Set("Content-Type", "application/json")
		if contains(captured.Query, "serviceLevelUpdate(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"serviceLevelUpdate": map[string]interface{}{"id": "sli-9", "name": "Latency"}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
			"serviceLevel": map[string]interface{}{"indicators": []interface{}{map[string]interface{}{
				"id": "sli-9", "objectives": []interface{}{map[string]interface{}{
					"name": "Monthly objective", "description": "Preserve description", "target": float64(99),
					"timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(30), "unit": "DAY"}},
				}},
			}}},
		}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "update_service_level", map[string]interface{}{
		"entity_guid": "entity-1", "sli_id": "sli-9", "target": float64(99.95),
	})
	if err != nil {
		t.Fatalf("update_service_level failed: %v", err)
	}
	if len(requests) != 2 || !contains(requests[0].Query, "ReadServiceLevelForUpdate") {
		t.Fatalf("requests = %d, want objective read then update", len(requests))
	}
	indicator, _ := requests[1].Variables["indicator"].(map[string]interface{})
	objectives, _ := indicator["objectives"].([]interface{})
	objective, _ := objectives[0].(map[string]interface{})
	timeWindow, _ := objective["timeWindow"].(map[string]interface{})
	rolling, _ := timeWindow["rolling"].(map[string]interface{})
	if objective["name"] != "Monthly objective" || objective["description"] != "Preserve description" || objective["target"] != float64(99.95) || rolling["count"] != float64(30) || rolling["unit"] != "DAY" {
		t.Fatalf("updated objective = %#v, want preserved monthly objective metadata/window and new target", objective)
	}
}

func TestUpdateServiceLevelPreservesOtherObjectives(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, captured)
		w.Header().Set("Content-Type", "application/json")
		if contains(captured.Query, "serviceLevelUpdate(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"serviceLevelUpdate": map[string]interface{}{"id": "sli-9", "name": "Latency"}}})
			return
		}
		monthly := map[string]interface{}{"name": "Monthly", "description": "Month", "target": float64(99), "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(30), "unit": "DAY"}}}
		weekly := map[string]interface{}{"name": "Weekly", "description": "Week", "target": float64(98), "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(7), "unit": "DAY"}}}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
			"serviceLevel": map[string]interface{}{"indicators": []interface{}{map[string]interface{}{"id": "sli-9", "objectives": []interface{}{monthly, weekly}}}},
		}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "update_service_level", map[string]interface{}{
		"entity_guid": "entity-1", "sli_id": "sli-9", "target": float64(99.95), "time_window": "MONTH",
	})
	if err != nil {
		t.Fatalf("update_service_level failed: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("GraphQL requests = %d, want objective read and update", len(requests))
	}
	indicator, _ := requests[1].Variables["indicator"].(map[string]interface{})
	objectives, _ := indicator["objectives"].([]interface{})
	if len(objectives) != 2 {
		t.Fatalf("updated objectives = %#v, want both existing objectives", objectives)
	}
	monthly, _ := objectives[0].(map[string]interface{})
	weekly, _ := objectives[1].(map[string]interface{})
	if monthly["target"] != float64(99.95) || weekly["target"] != float64(98) || weekly["name"] != "Weekly" {
		t.Fatalf("updated objectives = %#v, want selected target changed and other objective preserved", objectives)
	}
}

func TestUpdateServiceLevelRequiresWindowToDisambiguateObjectives(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
			"serviceLevel": map[string]interface{}{"indicators": []interface{}{map[string]interface{}{"id": "sli-9", "objectives": []interface{}{
				map[string]interface{}{"target": float64(99), "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(30), "unit": "DAY"}}},
				map[string]interface{}{"target": float64(98), "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": float64(7), "unit": "DAY"}}},
			}}}},
		}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "update_service_level", map[string]interface{}{
		"entity_guid": "entity-1", "sli_id": "sli-9", "target": float64(99.95),
	})
	if err == nil || !contains(err.Error(), "time_window is required") || requests != 1 {
		t.Fatalf("error=%v requests=%d, want explicit disambiguation before mutation", err, requests)
	}
}

func TestCreateServiceLevelRejectsInvalidTargetAndTimeWindowBeforeRequest(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{}})
	}))
	defer mockNR.Close()

	cases := []struct {
		name string
		args map[string]interface{}
	}{
		{"target above maximum", map[string]interface{}{"entity_guid": "entity", "name": "SLI", "valid_events": "SELECT count(*) FROM Transaction", "good_events": "SELECT count(*) FROM Transaction", "target": float64(100.1), "account_id": "12345"}},
		{"unsupported window", map[string]interface{}{"entity_guid": "entity", "name": "SLI", "valid_events": "SELECT count(*) FROM Transaction", "good_events": "SELECT count(*) FROM Transaction", "target": float64(99), "time_window": "YEAR", "account_id": "12345"}},
		{"invalid query grammar", map[string]interface{}{"entity_guid": "entity", "name": "SLI", "valid_events": "SELECT average(duration) FROM Transaction", "good_events": "SELECT count(*) FROM Transaction", "target": float64(99), "account_id": "12345"}},
	}
	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := server.ExecuteTool(context.Background(), "create_service_level", tc.args)
			if err == nil {
				t.Fatal("expected invalid service-level input to fail")
			}
		})
	}
	if requests != 0 {
		t.Fatalf("GraphQL requests = %d, want validation before network", requests)
	}
}

func TestCreateServiceLevelGraphQLErrorHasUncertainMutationOutcome(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data":   map[string]interface{}{"serviceLevelCreate": map[string]interface{}{"id": "maybe-created"}},
			"errors": []interface{}{map[string]interface{}{"message": "response interrupted"}},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "create_service_level", map[string]interface{}{
		"entity_guid": "entity-guid", "account_id": "12345", "name": "Latency",
		"valid_events": "SELECT count(*) FROM Transaction", "good_events": "SELECT count(*) FROM Transaction WHERE duration < 1", "target": float64(99),
	})
	if err == nil || !contains(err.Error(), "mutation outcome is uncertain") {
		t.Fatalf("create_service_level error = %v, want uncertain mutation outcome", err)
	}
}
