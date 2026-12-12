package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestListSyntheticMonitorsAppliesLimit(t *testing.T) {
	assertEntitySearchRequest(t, "list_synthetic_monitors", map[string]interface{}{
		"account_id": "12345",
		"limit":      float64(17),
	}, "domain = 'SYNTH' AND type = 'MONITOR' AND accountId = 12345", 17)
}

func TestListPrivateLocationsAppliesLimitAndAccountScope(t *testing.T) {
	assertEntitySearchRequest(t, "list_private_locations", map[string]interface{}{
		"account_id": "12345",
		"limit":      float64(17),
	}, "domain = 'SYNTH' AND type = 'PRIVATE_LOCATION' AND accountId = 12345", 17)
}

func TestListSyntheticMonitorsTool(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []map[string]interface{}{
								{
									"guid":        "g1",
									"name":        "Ping Monitor",
									"accountId":   float64(12345),
									"monitorType": "SIMPLE",
								},
								{
									"guid":        "g2",
									"name":        "API Monitor",
									"accountId":   float64(12345),
									"monitorType": "SCRIPTED_API",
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
	result, err := server.ExecuteTool(ctx, "list_synthetic_monitors", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_synthetic_monitors failed: %v", err)
	}
	if !contains(result.RawText, "Ping Monitor") {
		t.Errorf("Expected 'Ping Monitor' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "API Monitor") {
		t.Errorf("Expected 'API Monitor' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "SIMPLE") {
		t.Errorf("Expected 'SIMPLE' in result, got: %s", result.RawText)
	}
	if !contains(captured.Query, "... on SyntheticMonitorEntityOutline {") {
		t.Fatalf("entitySearch must use the EntityOutline implementation type: %s", captured.Query)
	}
}

func TestListSyntheticMonitorsToolNoResults(t *testing.T) {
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
	result, err := server.ExecuteTool(ctx, "list_synthetic_monitors", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_synthetic_monitors failed: %v", err)
	}
	if !contains(result.RawText, "No synthetic monitors found") {
		t.Errorf("Expected 'No synthetic monitors found', got: %s", result.RawText)
	}
}

func TestListSyntheticMonitorsToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_synthetic_monitors", nil)
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection failure, got %v", err)
	}
}

func TestGetSyntheticMonitorTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entity": map[string]interface{}{
						"guid":        "g1",
						"name":        "My Monitor",
						"accountId":   float64(12345),
						"monitorType": "SIMPLE",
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
	result, err := server.ExecuteTool(ctx, "get_synthetic_monitor", map[string]interface{}{
		"monitor_guid": "g1",
		"account_id":   "12345",
	})

	if err != nil {
		t.Fatalf("get_synthetic_monitor failed: %v", err)
	}
	if !contains(result.RawText, "My Monitor") {
		t.Errorf("Expected 'My Monitor' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "SIMPLE") {
		t.Errorf("Expected 'SIMPLE' in result, got: %s", result.RawText)
	}
}

func TestGetSyntheticMonitorUsesPossibleSchemaType(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": map[string]interface{}{
			"guid": "monitor-guid", "name": "Browser", "accountId": 12345, "monitorType": "SIMPLE",
		}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	if _, err := server.ExecuteTool(context.Background(), "get_synthetic_monitor", map[string]interface{}{
		"monitor_guid": "monitor-guid", "account_id": "12345",
	}); err != nil {
		t.Fatalf("get_synthetic_monitor failed: %v", err)
	}
	if !contains(captured.Query, "... on SyntheticMonitorEntity {") || contains(captured.Query, "SyntheticMonitorEntityOutline") {
		t.Fatalf("synthetic monitor query uses an impossible Entity fragment: %s", captured.Query)
	}
}

func TestGetSyntheticMonitorToolNotFound(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entity": nil,
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "get_synthetic_monitor", map[string]interface{}{
		"monitor_guid": "bad-guid",
		"account_id":   "12345",
	})

	if err != nil {
		t.Fatalf("get_synthetic_monitor should not error on not found: %v", err)
	}
	if !contains(result.RawText, "not found") {
		t.Errorf("Expected 'not found' in result, got: %s", result.RawText)
	}
}

func TestGetSyntheticMonitorToolMissingGUID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "get_synthetic_monitor", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing monitor_guid")
	}
}

func TestGetSyntheticMonitorToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_synthetic_monitor", map[string]interface{}{"monitor_guid": "g1"})
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection failure, got %v", err)
	}
}

func TestListPrivateLocationsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []map[string]interface{}{
								{
									"guid":      "pl1",
									"name":      "My Private Location",
									"accountId": float64(12345),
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
	result, err := server.ExecuteTool(ctx, "list_private_locations", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_private_locations failed: %v", err)
	}
	if !contains(result.RawText, "My Private Location") {
		t.Errorf("Expected 'My Private Location' in result, got: %s", result.RawText)
	}
}

func TestCreatePingMonitorAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"syntheticsCreateSimpleMonitor": map[string]interface{}{
					"errors": []map[string]interface{}{
						{"type": "VALIDATION_ERROR", "description": "Invalid location"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"name":       "Test Monitor",
		"uri":        "https://example.com",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API failure")
	}
	if !contains(err.Error(), "Invalid location") {
		t.Errorf("Expected 'Invalid location', got: %v", err)
	}
}

func TestCreatePingMonitorDefaultLocationsArray(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"syntheticsCreateSimpleMonitor": map[string]interface{}{
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"name":       "Test Monitor",
		"uri":        "https://example.com",
		"account_id": "12345",
		// No locations specified - should use defaults
	})
	if err != nil {
		t.Fatalf("create_ping_monitor failed: %v", err)
	}
	if !contains(result.RawText, "Created ping monitor") {
		t.Errorf("Expected 'Created ping monitor' in result, got: %s", result.RawText)
	}
}

func TestCreatePingMonitorMultipleLocations(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"syntheticsCreateSimpleMonitor": map[string]interface{}{
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"name":       "Test Monitor",
		"uri":        "https://example.com",
		"locations":  "US_EAST_1, US_WEST_1, EU_WEST_1",
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("create_ping_monitor failed: %v", err)
	}
	if !contains(result.RawText, "Created ping monitor") {
		t.Errorf("Expected 'Created ping monitor' in result, got: %s", result.RawText)
	}
}

func TestCreatePingMonitorWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"syntheticsCreateSimpleMonitor": map[string]interface{}{
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"name":       "Test Monitor",
		"uri":        "https://example.com",
		"period":     "EVERY_5_MINUTES",
		"status":     "ENABLED",
		"locations":  "US_EAST_1",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("create_ping_monitor failed: %v", err)
	}
	if !contains(result.RawText, "Created ping monitor") {
		t.Errorf("Expected 'Created ping monitor' in result, got: %s", result.RawText)
	}
}

func TestCreatePingMonitorWriteDisabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"name":       "Test Monitor",
		"uri":        "https://example.com",
		"account_id": "12345",
	})

	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
	expected := "write tools are disabled"
	if !contains(err.Error(), expected) {
		t.Errorf("Expected error containing '%s', got: %v", expected, err)
	}
}

func TestCreatePingMonitorMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing name/uri")
	}
}

func TestListPrivateLocationsToolNoResults(t *testing.T) {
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
	result, err := server.ExecuteTool(ctx, "list_private_locations", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_private_locations failed: %v", err)
	}
	if !contains(result.RawText, "No private locations found") {
		t.Errorf("Expected 'No private locations found', got: %s", result.RawText)
	}
}

func TestListSyntheticMonitorsEmptyEntitySearch(t *testing.T) {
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
	result, err := server.ExecuteTool(ctx, "list_synthetic_monitors", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_synthetic_monitors failed: %v", err)
	}
	if !contains(result.RawText, "No synthetic monitors found") {
		t.Errorf("Expected 'No synthetic monitors found', got: %s", result.RawText)
	}
}

func TestListSyntheticMonitorsWithLimit(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []map[string]interface{}{
								{
									"guid":        "g1",
									"name":        "Monitor 1",
									"accountId":   float64(12345),
									"monitorType": "SIMPLE",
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
	result, err := server.ExecuteTool(ctx, "list_synthetic_monitors", map[string]interface{}{
		"account_id": "12345",
		"limit":      float64(10),
	})
	if err != nil {
		t.Fatalf("list_synthetic_monitors failed: %v", err)
	}
	if !contains(result.RawText, "Monitor 1") {
		t.Errorf("Expected 'Monitor 1' in result, got: %s", result.RawText)
	}
}

func TestListSyntheticMonitorsUsesSupportedLimitOption(t *testing.T) {
	var request capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"entitySearch": map[string]interface{}{"results": map[string]interface{}{"entities": []interface{}{}}}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	if _, err := server.ExecuteTool(context.Background(), "list_synthetic_monitors", map[string]interface{}{
		"account_id": "12345",
		"limit":      float64(10),
	}); err != nil {
		t.Fatalf("list_synthetic_monitors failed: %v", err)
	}
	if !contains(request.Query, "entitySearch(query: $query, options: {limit: $limit})") {
		t.Fatalf("entitySearch query does not use schema-supported options.limit: %s", request.Query)
	}
	if request.Variables["query"] != "domain = 'SYNTH' AND type = 'MONITOR' AND accountId = 12345" || request.Variables["limit"] != float64(10) {
		t.Fatalf("entitySearch variables = %#v, want scoped query and limit 10", request.Variables)
	}
}

func TestSelectedReadToolsReturnGraphQLErrorsWhenResponseHasData(t *testing.T) {
	tests := []struct {
		name string
		tool string
		args map[string]interface{}
	}{
		{"synthetic list", "list_synthetic_monitors", map[string]interface{}{"account_id": "12345"}},
		{"synthetic get", "get_synthetic_monitor", map[string]interface{}{"monitor_guid": "g1", "account_id": "12345"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"data":   map[string]interface{}{"actor": map[string]interface{}{}},
					"errors": []map[string]interface{}{{"message": "synthetic failure"}},
				})
			}))
			defer mockNR.Close()
			server := NewServerWithEndpoint("test-key", mockNR.URL)
			_, err := server.ExecuteTool(context.Background(), tt.tool, tt.args)
			if err == nil || !contains(err.Error(), "synthetic failure") {
				t.Fatalf("expected GraphQL error, got %v", err)
			}
		})
	}
}

func TestDeleteSyntheticMonitorWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"syntheticsDeleteMonitor": map[string]interface{}{
					"deletedGuid": "g1",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "delete_synthetic_monitor", map[string]interface{}{
		"monitor_guid": "g1",
		"account_id":   "12345",
	})

	if err != nil {
		t.Fatalf("delete_synthetic_monitor failed: %v", err)
	}
	if !contains(result.RawText, "Deleted monitor") {
		t.Errorf("Expected 'Deleted monitor' in result, got: %s", result.RawText)
	}
}

func TestDeleteSyntheticMonitorWriteDisabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_synthetic_monitor", map[string]interface{}{
		"monitor_guid": "g1",
		"account_id":   "12345",
	})

	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestDeleteSyntheticMonitorAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"syntheticsDeleteMonitor": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_synthetic_monitor", map[string]interface{}{
		"monitor_guid": "g1",
		"account_id":   "12345",
	})
	if err == nil {
		t.Fatal("Expected error for nil response")
	}
}

func TestCreatePingMonitorUnexpectedResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"someOtherField": "value",
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_ping_monitor", map[string]interface{}{
		"name":       "Test",
		"uri":        "https://example.com",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for unexpected response")
	}
}

func TestTypedSyntheticMonitorCreateMutations(t *testing.T) {
	cases := []struct {
		name       string
		tool       string
		root       string
		args       map[string]interface{}
		inputKey   string
		checkInput func(*testing.T, map[string]interface{})
	}{
		{
			name: "private location", tool: "create_private_location", root: "syntheticsCreatePrivateLocation", inputKey: "variables",
			args: map[string]interface{}{"name": "Private location", "description": "Runner", "account_id": "12345"},
			checkInput: func(t *testing.T, variables map[string]interface{}) {
				if variables["accountId"] != float64(12345) || variables["name"] != "Private location" || variables["verifiedScriptExecution"] != false {
					t.Fatalf("private location variables = %#v", variables)
				}
			},
		},
		{
			name: "simple browser", tool: "create_simple_browser_monitor", root: "syntheticsCreateSimpleBrowserMonitor", inputKey: "monitor",
			args: map[string]interface{}{"name": "Browser", "uri": "https://example.test", "locations": "US_EAST_1", "account_id": "12345"},
			checkInput: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				locations, _ := monitor["locations"].(map[string]interface{})
				public, _ := locations["public"].([]interface{})
				browsers, _ := monitor["browsers"].([]interface{})
				devices, _ := monitor["devices"].([]interface{})
				if variables["accountId"] != float64(12345) || monitor["uri"] != "https://example.test" || len(public) != 1 || len(browsers) == 0 || len(devices) == 0 || monitor["period"] != "EVERY_5_MINUTES" {
					t.Fatalf("simple browser monitor = %#v", monitor)
				}
			},
		},
		{
			name: "simple browser normalizes browser and device enums", tool: "create_simple_browser_monitor", root: "syntheticsCreateSimpleBrowserMonitor", inputKey: "monitor",
			args: map[string]interface{}{"name": "Browser", "uri": "https://example.test", "browsers": "chrome,edge", "devices": "desktop,mobile_portrait", "account_id": "12345"},
			checkInput: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				browsers, _ := monitor["browsers"].([]interface{})
				devices, _ := monitor["devices"].([]interface{})
				if len(browsers) != 2 || browsers[0] != "CHROME" || browsers[1] != "EDGE" {
					t.Fatalf("browser enum values = %#v, want normalized uppercase values", browsers)
				}
				if len(devices) != 2 || devices[0] != "DESKTOP" || devices[1] != "MOBILE_PORTRAIT" {
					t.Fatalf("device enum values = %#v, want normalized uppercase values", devices)
				}
			},
		},
		{
			name: "scripted API", tool: "create_scripted_api_monitor", root: "syntheticsCreateScriptApiMonitor", inputKey: "monitor",
			args: map[string]interface{}{"name": "API", "script": `const response = await fetch("https://example.test");`, "locations": "US_EAST_1", "account_id": "12345"},
			checkInput: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				if monitor["script"] != `const response = await fetch("https://example.test");` || monitor["status"] != "ENABLED" {
					t.Fatalf("scripted API monitor = %#v", monitor)
				}
			},
		},
		{
			name: "scripted browser", tool: "create_scripted_browser_monitor", root: "syntheticsCreateScriptBrowserMonitor", inputKey: "monitor",
			args: map[string]interface{}{"name": "Browser script", "script": `await $webDriver.get("https://example.test");`, "locations": "US_EAST_1", "account_id": "12345"},
			checkInput: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				if monitor["script"] != `await $webDriver.get("https://example.test");` || monitor["scriptType"] != "SCRIPTED_BROWSER" {
					t.Fatalf("scripted browser monitor = %#v", monitor)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{"errors": []interface{}{}}
				if tc.root == "syntheticsCreatePrivateLocation" {
					response["guid"], response["name"] = "private-guid", "Private location"
				} else {
					response["monitor"] = map[string]interface{}{"guid": "monitor-guid", "name": "monitor"}
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.root: response}})
			}))
			defer mockNR.Close()

			server := NewServerWithEndpoint("test-key", mockNR.URL, true)
			result, err := server.ExecuteTool(context.Background(), tc.tool, tc.args)
			if err != nil {
				t.Fatalf("%s failed: %v", tc.tool, err)
			}
			if !contains(captured.Query, tc.root) || !contains(result.RawText, "guid") {
				t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
			}
			if script, ok := tc.args["script"].(string); ok && contains(result.RawText, script) {
				t.Fatalf("script source was exposed in the tool result: %q", result.RawText)
			}
			tc.checkInput(t, captured.Variables)
		})
	}
}

func TestTypedSyntheticMonitorToolsRemainWriteGated(t *testing.T) {
	cases := []struct {
		tool string
		args map[string]interface{}
	}{
		{"create_private_location", map[string]interface{}{"name": "Private location", "account_id": "12345"}},
		{"create_simple_browser_monitor", map[string]interface{}{"name": "Browser", "uri": "https://example.test", "account_id": "12345"}},
		{"create_scripted_api_monitor", map[string]interface{}{"name": "API", "script": "return true", "account_id": "12345"}},
		{"create_scripted_browser_monitor", map[string]interface{}{"name": "Browser script", "script": "return true", "account_id": "12345"}},
		{"update_private_location", map[string]interface{}{"monitor_guid": "private-guid", "description": "Updated"}},
		{"update_simple_browser_monitor", map[string]interface{}{"monitor_guid": "monitor-guid", "name": "Updated"}},
		{"update_scripted_api_monitor", map[string]interface{}{"monitor_guid": "monitor-guid", "name": "Updated"}},
		{"update_scripted_browser_monitor", map[string]interface{}{"monitor_guid": "monitor-guid", "name": "Updated"}},
	}
	server := NewServer("test-key")
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			_, err := server.ExecuteTool(context.Background(), tc.tool, tc.args)
			if err == nil || !contains(err.Error(), "write tools are disabled") {
				t.Fatalf("%s error = %v, want readonly write-gate error", tc.tool, err)
			}
		})
	}
}

func TestTypedSyntheticMonitorMutationErrorsAreReturned(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"syntheticsCreateSimpleBrowserMonitor": map[string]interface{}{
			"monitor": nil, "errors": []interface{}{map[string]interface{}{"type": "VALIDATION_ERROR", "description": "invalid browser configuration"}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "create_simple_browser_monitor", map[string]interface{}{
		"name": "Browser", "uri": "https://example.test", "account_id": "12345",
	})
	if err == nil || !contains(err.Error(), "invalid browser configuration") {
		t.Fatalf("create_simple_browser_monitor error = %v, want API error", err)
	}
}

func TestTypedSyntheticMonitorRejectsApplicationErrorWithoutDescription(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"syntheticsCreateSimpleBrowserMonitor": map[string]interface{}{
			"monitor": map[string]interface{}{"guid": "monitor-1", "name": "Browser"},
			"errors":  []interface{}{map[string]interface{}{"type": "VALIDATION_ERROR", "description": ""}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "create_simple_browser_monitor", map[string]interface{}{
		"name": "Browser", "uri": "https://example.test", "account_id": "12345",
	})
	if err == nil {
		t.Fatal("create_simple_browser_monitor reported success despite an application error with an empty description")
	}
	if !contains(err.Error(), "API error") {
		t.Fatalf("create_simple_browser_monitor error = %v, want explicit application-error failure", err)
	}
}

func TestScriptedMonitorSchemasDoNotExposeCredentialFields(t *testing.T) {
	schemas := []mcp.ToolInputSchema{
		(&CreateScriptedAPIMonitorTool{}).Schema(),
		(&CreateScriptedBrowserMonitorTool{}).Schema(),
		(&UpdateScriptedAPIMonitorTool{}).Schema(),
		(&UpdateScriptedBrowserMonitorTool{}).Schema(),
	}
	for _, schema := range schemas {
		for _, field := range []string{"password", "api_key", "token", "credential_value", "vse_password"} {
			if _, present := schema.Properties[field]; present {
				t.Fatalf("scripted monitor schema exposes raw credential field %q", field)
			}
		}
	}
}

func TestSyntheticMonitorFieldsRejectFieldsForWrongMonitorType(t *testing.T) {
	cases := []struct {
		name     string
		typeName string
		args     map[string]interface{}
	}{
		{"script on simple browser", "SIMPLE_BROWSER", map[string]interface{}{"script": "return true"}},
		{"uri on scripted API", "SCRIPT_API", map[string]interface{}{"uri": "https://example.test"}},
		{"script type on scripted API", "SCRIPT_API", map[string]interface{}{"script_type": "SCRIPTED_BROWSER"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := syntheticMonitorFields(tc.args, tc.typeName, false); err == nil {
				t.Fatalf("expected mismatched %s input to be rejected", tc.name)
			}
		})
	}
}

func TestTypedSyntheticMonitorUpdateMutations(t *testing.T) {
	schemas := []struct {
		name       string
		properties map[string]interface{}
	}{
		{"update_simple_browser_monitor", (&UpdateSimpleBrowserMonitorTool{}).Schema().Properties},
		{"update_scripted_api_monitor", (&UpdateScriptedAPIMonitorTool{}).Schema().Properties},
		{"update_scripted_browser_monitor", (&UpdateScriptedBrowserMonitorTool{}).Schema().Properties},
	}
	for _, schema := range schemas {
		for _, field := range []string{"period", "status"} {
			property, _ := schema.properties[field].(map[string]interface{})
			if _, hasDefault := property["default"]; hasDefault {
				t.Errorf("%s %s schema has an implicit update default: %#v", schema.name, field, property["default"])
			}
		}
	}
	cases := []struct {
		name  string
		tool  string
		root  string
		args  map[string]interface{}
		check func(*testing.T, map[string]interface{})
	}{
		{
			name: "private location", tool: "update_private_location", root: "syntheticsUpdatePrivateLocation",
			args: map[string]interface{}{"monitor_guid": "private-guid", "description": "Updated"},
			check: func(t *testing.T, variables map[string]interface{}) {
				if variables["guid"] != "private-guid" || variables["description"] != "Updated" {
					t.Fatalf("private location update variables = %#v", variables)
				}
			},
		},
		{
			name: "simple browser", tool: "update_simple_browser_monitor", root: "syntheticsUpdateSimpleBrowserMonitor",
			args: map[string]interface{}{"monitor_guid": "monitor-guid", "name": "Updated", "status": "DISABLED"},
			check: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				if variables["guid"] != "monitor-guid" || monitor["name"] != "Updated" || monitor["status"] != "DISABLED" {
					t.Fatalf("simple browser update variables = %#v", variables)
				}
			},
		},
		{
			name: "scripted API", tool: "update_scripted_api_monitor", root: "syntheticsUpdateScriptApiMonitor",
			args: map[string]interface{}{"monitor_guid": "monitor-guid", "script": `return await fetch("https://example.test");`},
			check: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				if monitor["script"] != `return await fetch("https://example.test");` {
					t.Fatalf("scripted API update variables = %#v", variables)
				}
			},
		},
		{
			name: "scripted browser", tool: "update_scripted_browser_monitor", root: "syntheticsUpdateScriptBrowserMonitor",
			args: map[string]interface{}{"monitor_guid": "monitor-guid", "name": "Updated script"},
			check: func(t *testing.T, variables map[string]interface{}) {
				monitor, _ := variables["monitor"].(map[string]interface{})
				if monitor["name"] != "Updated script" || variables["guid"] != "monitor-guid" {
					t.Fatalf("scripted browser update variables = %#v", variables)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				response := map[string]interface{}{"errors": []interface{}{}}
				if tc.root == "syntheticsUpdatePrivateLocation" {
					response["guid"], response["name"] = "private-guid", "Updated"
				} else {
					response["monitor"] = map[string]interface{}{"guid": "monitor-guid", "name": "Updated"}
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.root: response}})
			}))
			defer mockNR.Close()

			server := NewServerWithEndpoint("test-key", mockNR.URL, true)
			result, err := server.ExecuteTool(context.Background(), tc.tool, tc.args)
			if err != nil {
				t.Fatalf("%s failed: %v", tc.tool, err)
			}
			if !contains(captured.Query, tc.root) || !contains(result.RawText, "Updated") {
				t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
			}
			tc.check(t, captured.Variables)
		})
	}
}

func TestDeleteSyntheticMonitorMissingGUID(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_synthetic_monitor", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing monitor_guid")
	}
}
