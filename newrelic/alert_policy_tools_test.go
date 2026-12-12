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

func TestGetAlertPolicyTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"alerts": map[string]interface{}{
							"policy": map[string]interface{}{
								"id":                 "123",
								"name":               "My Policy",
								"incidentPreference": "PER_CONDITION",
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
	result, err := server.ExecuteTool(ctx, "get_alert_policy", map[string]interface{}{
		"policy_id":  "123",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("get_alert_policy failed: %v", err)
	}
	if !contains(result.RawText, "My Policy") {
		t.Errorf("Expected 'My Policy' in result, got: %s", result.RawText)
	}
}

func TestGetAlertPolicyToolMissingPolicyID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "get_alert_policy", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing policy_id")
	}
}

func TestGetAlertPolicyToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_alert_policy", map[string]interface{}{"policy_id": "1"})
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection failure, got %v", err)
	}
}

func TestGetAlertPolicyToolNotFound(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"alerts": map[string]interface{}{},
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
	result, err := server.ExecuteTool(ctx, "get_alert_policy", map[string]interface{}{
		"policy_id":  "999",
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("get_alert_policy should not error on not found: %v", err)
	}
	if !contains(result.RawText, "No alert policy found") {
		t.Errorf("Expected 'No alert policy found', got: %s", result.RawText)
	}
}

func TestGetAlertPolicyToolReturnsGraphQLErrorWhenResponseHasData(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data":   map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{}}},
			"errors": []map[string]interface{}{{"message": "policy failure"}},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_alert_policy", map[string]interface{}{"policy_id": "1", "account_id": "12345"})
	if err == nil || !contains(err.Error(), "policy failure") {
		t.Fatalf("expected GraphQL error, got %v", err)
	}
}

func TestCreateAlertPolicyWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsPolicyCreate": map[string]interface{}{
					"id":                 "456",
					"name":               "New Policy",
					"incidentPreference": "PER_CONDITION",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_alert_policy", map[string]interface{}{
		"name":       "New Policy",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("create_alert_policy failed: %v", err)
	}
	if !contains(result.RawText, "Created alert policy") {
		t.Errorf("Expected 'Created alert policy' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "456") {
		t.Errorf("Expected ID '456' in result, got: %s", result.RawText)
	}
}

func TestCreateAlertPolicyWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_alert_policy", map[string]interface{}{
		"name":       "New Policy",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateAlertPolicyMissingName(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_alert_policy", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing name")
	}
}

func TestCreateAlertPolicyUnexpectedResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsPolicyCreate": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_alert_policy", map[string]interface{}{
		"name":       "New Policy",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for nil response")
	}
}

func TestUpdateAlertPolicyWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsPolicyUpdate": map[string]interface{}{
					"id":                 "123",
					"name":               "Updated Policy",
					"incidentPreference": "PER_POLICY",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "update_alert_policy", map[string]interface{}{
		"policy_id":  "123",
		"name":       "Updated Policy",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("update_alert_policy failed: %v", err)
	}
	if !contains(result.RawText, "Updated alert policy") {
		t.Errorf("Expected 'Updated alert policy' in result, got: %s", result.RawText)
	}
}

func TestUpdateAlertPolicyWithPreference(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsPolicyUpdate": map[string]interface{}{
					"id":                 "123",
					"name":               "Updated Policy",
					"incidentPreference": "PER_POLICY",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "update_alert_policy", map[string]interface{}{
		"policy_id":           "123",
		"name":                "Updated Policy",
		"incident_preference": "PER_POLICY",
		"account_id":          "12345",
	})
	if err != nil {
		t.Fatalf("update_alert_policy failed: %v", err)
	}
	if !contains(result.RawText, "Updated alert policy") {
		t.Errorf("Expected 'Updated alert policy' in result, got: %s", result.RawText)
	}
}

func TestUpdateAlertPolicyWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_alert_policy", map[string]interface{}{
		"policy_id":  "123",
		"name":       "Updated Policy",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestUpdateAlertPolicyMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_alert_policy", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing params")
	}
}

func TestDeleteAlertPolicyWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsPolicyDelete": map[string]interface{}{
					"id": "123",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "delete_alert_policy", map[string]interface{}{
		"policy_id":  "123",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("delete_alert_policy failed: %v", err)
	}
	if !contains(result.RawText, "Deleted alert policy") {
		t.Errorf("Expected 'Deleted alert policy' in result, got: %s", result.RawText)
	}
}

func TestDeleteAlertPolicyWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_alert_policy", map[string]interface{}{
		"policy_id":  "123",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestDeleteAlertPolicyMissingPolicyID(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_alert_policy", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing policy_id")
	}
}

func TestDeleteAlertPolicyUnexpectedResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsPolicyDelete": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_alert_policy", map[string]interface{}{
		"policy_id":  "999",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for nil response")
	}
}

func TestListNRQLAlertConditionsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"alerts": map[string]interface{}{
							"nrqlConditionsSearch": map[string]interface{}{
								"nrqlConditions": []map[string]interface{}{
									{
										"id":      "c1",
										"name":    "High Error Rate",
										"enabled": true,
										"nrql":    map[string]interface{}{"query": "SELECT count(*) FROM Transaction WHERE error IS TRUE"},
										"critical": map[string]interface{}{
											"thresholdDuration": 300,
											"duration":          float64(5),
										},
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
	result, err := server.ExecuteTool(ctx, "list_nrql_alert_conditions", map[string]interface{}{
		"policy_id":  "123",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_nrql_alert_conditions failed: %v", err)
	}
	if !contains(result.RawText, "High Error Rate") {
		t.Errorf("Expected 'High Error Rate' in result, got: %s", result.RawText)
	}
}

func TestListNRQLAlertConditionsToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"alerts": map[string]interface{}{
							"nrqlConditionsSearch": map[string]interface{}{
								"nrqlConditions": []interface{}{},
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
	result, err := server.ExecuteTool(ctx, "list_nrql_alert_conditions", map[string]interface{}{
		"policy_id":  "999",
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_nrql_alert_conditions failed: %v", err)
	}
	if !contains(result.RawText, "No alert conditions found") {
		t.Errorf("Expected 'No alert conditions found', got: %s", result.RawText)
	}
}

func TestListNRQLAlertConditionsToolMissingPolicyID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "list_nrql_alert_conditions", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing policy_id")
	}
}

func TestListNRQLAlertConditionsToolDoesNotRequestCritical(t *testing.T) {
	var query string
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]string
		json.NewDecoder(r.Body).Decode(&request)
		query = request["query"]
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"account": map[string]interface{}{"alerts": map[string]interface{}{
				"nrqlConditionsSearch": map[string]interface{}{"nrqlConditions": []interface{}{}},
			}}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_nrql_alert_conditions", map[string]interface{}{
		"policy_id": "123", "account_id": "456",
	})
	if err != nil {
		t.Fatalf("list_nrql_alert_conditions failed: %v", err)
	}
	if contains(query, "critical") {
		t.Fatalf("schema-invalid critical selection remains in query: %s", query)
	}
}

func TestListNRQLAlertConditionsOutputSchemaOmitsCritical(t *testing.T) {
	properties := (&ListNRQLAlertConditionsTool{}).OutputSchema().Properties
	condition := properties["nrqlConditions"].(map[string]interface{})["items"].(map[string]interface{})
	if _, ok := condition["properties"].(map[string]interface{})["critical"]; ok {
		t.Fatal("output schema still advertises unsupported critical field")
	}
}

func TestListNRQLAlertConditionsToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_nrql_alert_conditions", map[string]interface{}{"policy_id": "123"})
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected stable account detection error, got %v", err)
	}
}

func TestListNRQLAlertConditionsToolGraphQLError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data":   map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{}}},
			"errors": []map[string]interface{}{{"message": "conditions unavailable"}},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_nrql_alert_conditions", map[string]interface{}{"policy_id": "123", "account_id": "456"})
	if err == nil || !contains(err.Error(), "failed to query NRQL conditions: GraphQL error: conditions unavailable") {
		t.Fatalf("expected stable GraphQL handler error, got %v", err)
	}
}

func TestListNRQLAlertConditionsToolNullNestedContainers(t *testing.T) {
	fixtures := []map[string]interface{}{
		{"alerts": nil},
		{"alerts": map[string]interface{}{"nrqlConditionsSearch": nil}},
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
			result, err := server.ExecuteTool(context.Background(), "list_nrql_alert_conditions", map[string]interface{}{"policy_id": "123", "account_id": "456"})
			if err != nil {
				t.Fatalf("expected null container to be a no-result, got %v", err)
			}
			if result.RawText != "No alert conditions found" {
				t.Fatalf("expected stable no-result text, got %q", result.RawText)
			}
		})
	}
}

func TestGetAlertConditionsUsesNrqlConditionsSearch(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"account": map[string]interface{}{"alerts": map[string]interface{}{"nrqlConditionsSearch": map[string]interface{}{
				"nrqlConditions": []interface{}{map[string]interface{}{"id": "condition-1", "name": "High errors", "type": "STATIC", "enabled": true}},
			}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "get_alert_conditions", map[string]interface{}{
		"policy_id": "policy-123", "account_id": "456",
	})
	if err != nil {
		t.Fatalf("get_alert_conditions failed: %v", err)
	}
	if !contains(result.RawText, "High errors") {
		t.Fatalf("result = %q, want condition details", result.RawText)
	}
	if !contains(captured.Query, "nrqlConditionsSearch(searchCriteria: $searchCriteria)") || contains(captured.Query, "alertConditionsSearch") {
		t.Fatalf("query does not use schema-backed nrqlConditionsSearch: %s", captured.Query)
	}
	if captured.Variables["accountId"] != float64(456) {
		t.Fatalf("accountId variable = %#v, want numeric 456", captured.Variables["accountId"])
	}
	criteria, _ := captured.Variables["searchCriteria"].(map[string]interface{})
	if criteria["policyId"] != "policy-123" {
		t.Fatalf("searchCriteria = %#v, want policyId variable", criteria)
	}
}

func TestListNRQLAlertConditionsUsesSearchCriteriaVariables(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"account": map[string]interface{}{"alerts": map[string]interface{}{"nrqlConditionsSearch": map[string]interface{}{
				"nrqlConditions": []interface{}{map[string]interface{}{"id": "condition-1", "name": "High errors", "enabled": true}},
			}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_nrql_alert_conditions", map[string]interface{}{
		"policy_id": `policy "quoted"`, "account_id": "456",
	})
	if err != nil {
		t.Fatalf("list_nrql_alert_conditions failed: %v", err)
	}
	if !contains(captured.Query, "nrqlConditionsSearch(searchCriteria: $searchCriteria)") || contains(captured.Query, `policy "quoted"`) {
		t.Fatalf("query does not bind search criteria as variables: %s", captured.Query)
	}
	criteria, _ := captured.Variables["searchCriteria"].(map[string]interface{})
	if criteria["policyId"] != `policy "quoted"` || captured.Variables["accountId"] != float64(456) {
		t.Fatalf("variables = %#v, want account and quoted policy ID", captured.Variables)
	}
}

func TestCreateAlertConditionDispatchesStaticAndBaseline(t *testing.T) {
	for _, conditionType := range []string{"STATIC", "BASELINE"} {
		t.Run(conditionType, func(t *testing.T) {
			var captured capturedGraphQLRequest
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				root := "alertsNrqlConditionStaticCreate"
				if conditionType == "BASELINE" {
					root = "alertsNrqlConditionBaselineCreate"
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{root: map[string]interface{}{
					"id": "condition-9", "name": "Latency alert", "enabled": true,
				}}})
			}))
			defer mockNR.Close()

			server := NewServerWithEndpoint("test-key", mockNR.URL, true)
			result, err := server.ExecuteTool(context.Background(), "create_alert_condition", map[string]interface{}{
				"policy_id": "policy-1", "account_id": "12345", "condition_type": conditionType,
				"name": `Latency "critical"`, "nrql_query": `SELECT count(*) FROM Transaction WHERE name = "quoted"`,
				"critical_threshold": float64(10), "duration_minutes": float64(5),
			})
			if err != nil {
				t.Fatalf("create_alert_condition failed: %v", err)
			}
			if !contains(result.RawText, "condition-9") {
				t.Fatalf("result = %q, want mutation identity", result.RawText)
			}
			root := "alertsNrqlConditionStaticCreate"
			if conditionType == "BASELINE" {
				root = "alertsNrqlConditionBaselineCreate"
			}
			if !contains(captured.Query, root) || contains(captured.Query, "alertsNrqlConditionCreate(") {
				t.Fatalf("unexpected condition mutation document: %s", captured.Query)
			}
			condition, _ := captured.Variables["condition"].(map[string]interface{})
			nrql, _ := condition["nrql"].(map[string]interface{})
			if condition["name"] != `Latency "critical"` || nrql["query"] != `SELECT count(*) FROM Transaction WHERE name = "quoted"` {
				t.Fatalf("condition variables = %#v, want user values bound outside GraphQL", condition)
			}
			if captured.Variables["accountId"] != float64(12345) || captured.Variables["policyId"] != "policy-1" {
				t.Fatalf("mutation variables = %#v, want account and policy IDs", captured.Variables)
			}
		})
	}
}

func TestUpdateAlertConditionDispatchesStaticAndBaseline(t *testing.T) {
	for _, conditionType := range []string{"STATIC", "BASELINE"} {
		t.Run(conditionType, func(t *testing.T) {
			var captured capturedGraphQLRequest
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				root := "alertsNrqlConditionStaticUpdate"
				if conditionType == "BASELINE" {
					root = "alertsNrqlConditionBaselineUpdate"
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{root: map[string]interface{}{
					"id": "condition-9", "name": "Updated latency", "enabled": false,
				}}})
			}))
			defer mockNR.Close()

			server := NewServerWithEndpoint("test-key", mockNR.URL, true)
			result, err := server.ExecuteTool(context.Background(), "update_alert_condition", map[string]interface{}{
				"condition_id": "condition-9", "account_id": "12345", "condition_type": conditionType,
				"name": "Updated latency", "enabled": false,
			})
			if err != nil {
				t.Fatalf("update_alert_condition failed: %v", err)
			}
			if !contains(result.RawText, "condition-9") {
				t.Fatalf("result = %q, want updated condition identity", result.RawText)
			}
			root := "alertsNrqlConditionStaticUpdate"
			if conditionType == "BASELINE" {
				root = "alertsNrqlConditionBaselineUpdate"
			}
			if !contains(captured.Query, root) || contains(captured.Query, "alertsNrqlConditionUpdate(") {
				t.Fatalf("unexpected condition mutation document: %s", captured.Query)
			}
			condition, _ := captured.Variables["condition"].(map[string]interface{})
			if condition["name"] != "Updated latency" || condition["enabled"] != false || captured.Variables["id"] != "condition-9" {
				t.Fatalf("condition update variables = %#v, want typed partial update", captured.Variables)
			}
		})
	}
}

func TestDeleteAlertConditionUsesAlertsConditionDelete(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"alertsConditionDelete": map[string]interface{}{"id": "condition-9"}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "delete_alert_condition", map[string]interface{}{
		"condition_id": "condition-9", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("delete_alert_condition failed: %v", err)
	}
	if !contains(result.RawText, "condition-9") || !contains(captured.Query, "alertsConditionDelete(accountId: $accountId, id: $id)") {
		t.Fatalf("delete output=%q query=%s", result.RawText, captured.Query)
	}
	if captured.Variables["id"] != "condition-9" || captured.Variables["accountId"] != float64(12345) {
		t.Fatalf("delete variables = %#v", captured.Variables)
	}
}

func TestAcknowledgeViolationReturnsUnsupportedError(t *testing.T) {
	server := NewServer("test-key", true)
	_, err := server.ExecuteTool(context.Background(), "acknowledge_alert_violation", map[string]interface{}{"violation_id": "violation-1"})
	if err == nil || !contains(strings.ToLower(err.Error()), "unsupported") {
		t.Fatalf("acknowledge_alert_violation error = %v, want explicit unsupported error", err)
	}
}

func TestAlertViolationsRequireVerifiedEventContract(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_alert_violations", map[string]interface{}{"account_id": "12345"})
	if err == nil || !contains(strings.ToLower(err.Error()), "unsupported") {
		t.Fatalf("get_alert_violations error = %v, want explicit unsupported error", err)
	}
	if requests != 0 {
		t.Fatalf("GraphQL requests = %d, want no unsupported operation request", requests)
	}
}

func TestRealCreateAlertConditionWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsNrqlConditionStaticCreate": map[string]interface{}{
					"id":      "cond-1",
					"name":    "Test Condition",
					"enabled": true,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_alert_condition", map[string]interface{}{
		"policy_id":          "123",
		"name":               "Test Condition",
		"nrql_query":         "SELECT count(*) FROM Transaction",
		"critical_threshold": float64(10),
		"account_id":         "12345",
	})

	if err != nil {
		t.Fatalf("create_alert_condition failed: %v", err)
	}
	if !contains(result.RawText, "Created alert condition") {
		t.Errorf("Expected 'Created alert condition' in result, got: %s", result.RawText)
	}
}

func TestRealCreateAlertConditionWithWarning(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsNrqlConditionStaticCreate": map[string]interface{}{
					"id":      "cond-2",
					"name":    "Test With Warning",
					"enabled": true,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_alert_condition", map[string]interface{}{
		"policy_id":          "123",
		"name":               "Test With Warning",
		"nrql_query":         "SELECT count(*) FROM Transaction",
		"critical_threshold": float64(10),
		"warning_threshold":  float64(5),
		"duration_minutes":   float64(10),
		"account_id":         "12345",
	})
	if err != nil {
		t.Fatalf("create_alert_condition failed: %v", err)
	}
	if !contains(result.RawText, "Created alert condition") {
		t.Errorf("Expected 'Created alert condition' in result, got: %s", result.RawText)
	}
}

func TestRealCreateAlertConditionWriteDisabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_alert_condition", map[string]interface{}{
		"policy_id":          "123",
		"name":               "Test Condition",
		"nrql_query":         "SELECT count(*) FROM Transaction",
		"critical_threshold": float64(10),
		"account_id":         "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestRealCreateAlertConditionMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_alert_condition", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing params")
	}
}

func TestRealCreateAlertConditionUnexpectedResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"alertsNrqlConditionStaticCreate": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_alert_condition", map[string]interface{}{
		"policy_id":          "123",
		"name":               "Test",
		"nrql_query":         "SELECT count(*) FROM Transaction",
		"critical_threshold": float64(10),
		"account_id":         "12345",
	})
	if err == nil {
		t.Fatal("Expected error for nil response")
	}
}
