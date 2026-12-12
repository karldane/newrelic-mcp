package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListWorkflowsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiWorkflows": map[string]interface{}{
							"workflows": map[string]interface{}{
								"entities": []map[string]interface{}{
									{"id": "w1", "name": "On-Call Workflow", "workflowEnabled": true},
									{"id": "w2", "name": "Slack Notify", "workflowEnabled": false},
								},
								"totalCount": float64(2),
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
	result, err := server.ExecuteTool(ctx, "list_workflows", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_workflows failed: %v", err)
	}
	if !contains(result.RawText, "On-Call Workflow") {
		t.Errorf("Expected 'On-Call Workflow' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "Slack Notify") {
		t.Errorf("Expected 'Slack Notify' in result, got: %s", result.RawText)
	}
}

func TestListWorkflowsToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiWorkflows": map[string]interface{}{
							"workflows": map[string]interface{}{
								"entities": []interface{}{},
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
	result, err := server.ExecuteTool(ctx, "list_workflows", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_workflows failed: %v", err)
	}
	if !contains(result.RawText, "No workflows found") {
		t.Errorf("Expected 'No workflows found', got: %s", result.RawText)
	}
}

func TestListWorkflowsToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_workflows", nil)
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection failure, got %v", err)
	}
}

func TestGetWorkflowTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiWorkflows": map[string]interface{}{
							"workflows": map[string]interface{}{
								"entities": []map[string]interface{}{
									{"id": "w1", "name": "My Workflow", "workflowEnabled": true},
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
	result, err := server.ExecuteTool(ctx, "get_workflow", map[string]interface{}{
		"workflow_id": "w1",
		"account_id":  "12345",
	})

	if err != nil {
		t.Fatalf("get_workflow failed: %v", err)
	}
	if !contains(result.RawText, "My Workflow") {
		t.Errorf("Expected 'My Workflow' in result, got: %s", result.RawText)
	}
}

func TestGetWorkflowToolNotFound(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiWorkflows": map[string]interface{}{
							"workflows": map[string]interface{}{
								"entities": []interface{}{},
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
	result, err := server.ExecuteTool(ctx, "get_workflow", map[string]interface{}{
		"workflow_id": "bad-id",
		"account_id":  "12345",
	})
	if err != nil {
		t.Fatalf("get_workflow should not error on not found: %v", err)
	}
	if !contains(result.RawText, "not found") {
		t.Errorf("Expected 'not found' in result, got: %s", result.RawText)
	}
}

func TestSelectedWorkflowToolsReturnGraphQLErrorsWhenResponseHasData(t *testing.T) {
	tests := []struct {
		name string
		tool string
		args map[string]interface{}
	}{
		{"list", "list_workflows", map[string]interface{}{"account_id": "12345"}},
		{"get", "get_workflow", map[string]interface{}{"workflow_id": "w1", "account_id": "12345"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"data":   map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{}}},
					"errors": []map[string]interface{}{{"message": "workflow failure"}},
				})
			}))
			defer mockNR.Close()
			server := NewServerWithEndpoint("test-key", mockNR.URL)
			_, err := server.ExecuteTool(context.Background(), tt.tool, tt.args)
			if err == nil || !contains(err.Error(), "workflow failure") {
				t.Fatalf("expected GraphQL error, got %v", err)
			}
		})
	}
}

func TestGetWorkflowToolMissingID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "get_workflow", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing workflow_id")
	}
}

func TestGetWorkflowToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_workflow", map[string]interface{}{"workflow_id": "w1"})
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection failure, got %v", err)
	}
}

func TestCreateWorkflowWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiWorkflowsCreateWorkflow": map[string]interface{}{
					"workflow": map[string]interface{}{
						"id":   "w-new",
						"name": "API Workflow",
					},
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_workflow", map[string]interface{}{
		"name":        "API Workflow",
		"channel_ids": "chan-1",
		"account_id":  "12345",
	})

	if err != nil {
		t.Fatalf("create_workflow failed: %v", err)
	}
	if !contains(result.RawText, "Created workflow") {
		t.Errorf("Expected 'Created workflow' in result, got: %s", result.RawText)
	}
}

func TestCreateWorkflowWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_workflow", map[string]interface{}{
		"name":        "API Workflow",
		"channel_ids": "chan-1",
		"account_id":  "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateWorkflowMissingName(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_workflow", map[string]interface{}{
		"channel_ids": "chan-1",
		"account_id":  "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing name")
	}
}

func TestUpdateWorkflowWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(captured.Query, "aiWorkflowsUpdateWorkflow(") {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": map[string]interface{}{
					"aiWorkflowsUpdateWorkflow": map[string]interface{}{
						"workflow": map[string]interface{}{
							"id":   "w1",
							"name": "Updated Workflow",
						},
					},
				},
			})
			return
		}
		entity := map[string]interface{}{
			"id": "w1", "name": "Original",
			"destinationConfigurations": []interface{}{map[string]interface{}{
				"channelId": "channel-1", "notificationTriggers": []interface{}{"ACTIVATED"}, "updateOriginalMessage": false,
			}},
		}
		response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{
			"aiWorkflows": map[string]interface{}{"workflows": map[string]interface{}{"entities": []interface{}{entity}}},
		}}}}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "update_workflow", map[string]interface{}{
		"workflow_id": "w1",
		"name":        "Updated Workflow",
		"account_id":  "12345",
	})

	if err != nil {
		t.Fatalf("update_workflow failed: %v", err)
	}
	if !contains(result.RawText, "Updated workflow") {
		t.Errorf("Expected 'Updated workflow' in result, got: %s", result.RawText)
	}
}

func TestUpdateWorkflowWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_workflow", map[string]interface{}{
		"workflow_id": "w1",
		"name":        "Updated Workflow",
		"account_id":  "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestUpdateWorkflowMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_workflow", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing params")
	}
}

func TestDeleteWorkflowWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiWorkflowsDeleteWorkflow": map[string]interface{}{
					"id": "w1",
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "delete_workflow", map[string]interface{}{
		"workflow_id":     "w1",
		"account_id":      "12345",
		"delete_channels": false,
	})

	if err != nil {
		t.Fatalf("delete_workflow failed: %v", err)
	}
	if !contains(result.RawText, "Deleted workflow") {
		t.Errorf("Expected 'Deleted workflow' in result, got: %s", result.RawText)
	}
}

func TestDeleteWorkflowWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_workflow", map[string]interface{}{
		"workflow_id":     "w1",
		"account_id":      "12345",
		"delete_channels": false,
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateWorkflowAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiWorkflowsCreateWorkflow": map[string]interface{}{
					"workflow": nil,
					"errors": []map[string]interface{}{
						{"type": "VALIDATION_ERROR", "description": "Invalid workflow config"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_workflow", map[string]interface{}{
		"name":        "Bad Workflow",
		"channel_ids": "chan-1",
		"account_id":  "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API error response")
	}
}

func TestUpdateWorkflowAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if !strings.Contains(captured.Query, "aiWorkflowsUpdateWorkflow(") {
			entity := map[string]interface{}{"id": "bad-id", "name": "Existing", "destinationConfigurations": []interface{}{}}
			response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{
				"aiWorkflows": map[string]interface{}{"workflows": map[string]interface{}{"entities": []interface{}{entity}}},
			}}}}
			_ = json.NewEncoder(w).Encode(response)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiWorkflowsUpdateWorkflow": map[string]interface{}{
					"workflow": nil,
					"errors": []map[string]interface{}{
						{"type": "NOT_FOUND", "description": "Workflow not found"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_workflow", map[string]interface{}{
		"workflow_id": "bad-id",
		"name":        "Updated",
		"account_id":  "12345",
	})
	if err == nil || !strings.Contains(err.Error(), "API error: Workflow not found") {
		t.Fatalf("Expected workflow API error, got %v", err)
	}
}

func TestDeleteWorkflowAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiWorkflowsDeleteWorkflow": map[string]interface{}{
					"id": nil,
					"errors": []map[string]interface{}{
						{"type": "NOT_FOUND", "description": "Workflow not found"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_workflow", map[string]interface{}{
		"workflow_id":     "bad-id",
		"account_id":      "12345",
		"delete_channels": false,
	})
	if err == nil {
		t.Fatal("Expected error for API error response")
	}
}

func TestCreateWorkflowUnexpectedResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiWorkflowsCreateWorkflow": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_workflow", map[string]interface{}{
		"name":        "Test",
		"channel_ids": "chan-1",
		"account_id":  "12345",
	})
	if err == nil {
		t.Fatal("Expected error for unexpected response")
	}
}

func TestDeleteWorkflowMissingID(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_workflow", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing workflow_id")
	}
}

func TestCreateWorkflowUsesRealDestinationsAndMutingHandling(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiWorkflowsCreateWorkflow": map[string]interface{}{
			"workflow": map[string]interface{}{"id": "workflow-1", "name": "Escalations"}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "create_workflow", map[string]interface{}{
		"name": "Escalations", "channel_ids": "channel-1, channel-2", "account_id": "12345",
		"muting_rules_handling": "NOTIFY_ALL_ISSUES",
	})
	if err != nil {
		t.Fatalf("create_workflow failed: %v", err)
	}
	if !contains(result.RawText, "workflow-1") || !contains(captured.Query, "aiWorkflowsCreateWorkflow(accountId: $accountId, createWorkflowData: $createWorkflowData)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	workflow, _ := captured.Variables["createWorkflowData"].(map[string]interface{})
	destinations, _ := workflow["destinationConfigurations"].([]interface{})
	if len(destinations) != 2 || workflow["mutingRulesHandling"] != "NOTIFY_ALL_ISSUES" {
		t.Fatalf("createWorkflowData = %#v, want real destinations and muting handling", workflow)
	}
	first, _ := destinations[0].(map[string]interface{})
	if first["channelId"] != "channel-1" {
		t.Fatalf("destination configuration = %#v", first)
	}
}

func TestCreateWorkflowRejectsApplicationErrorWithoutDescription(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"aiWorkflowsCreateWorkflow": map[string]interface{}{
				"workflow": map[string]interface{}{"id": "workflow-1", "name": "Escalations"},
				"errors":   []interface{}{map[string]interface{}{"type": "VALIDATION_ERROR", "description": ""}},
			},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "create_workflow", map[string]interface{}{
		"name": "Escalations", "channel_ids": "channel-1", "account_id": "12345",
	})
	if err == nil {
		t.Fatal("create_workflow reported success despite an application error with an empty description")
	}
	if !contains(err.Error(), "API error") {
		t.Fatalf("create_workflow error = %v, want explicit application-error failure", err)
	}
}

func TestUpdateWorkflowPreservesDestinations(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, captured)
		w.Header().Set("Content-Type", "application/json")
		if contains(captured.Query, "aiWorkflowsUpdateWorkflow(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiWorkflowsUpdateWorkflow": map[string]interface{}{
				"workflow": map[string]interface{}{"id": "workflow-1", "name": "Renamed"}, "errors": []interface{}{},
			}}})
			return
		}
		entity := map[string]interface{}{
			"id": "workflow-1", "name": "Original",
			"destinationConfigurations": []interface{}{
				map[string]interface{}{"channelId": "channel-1", "notificationTriggers": []interface{}{"ACTIVATED", "CLOSED"}, "updateOriginalMessage": true},
				map[string]interface{}{"channelId": "channel-2", "notificationTriggers": []interface{}{"ACKNOWLEDGED"}, "updateOriginalMessage": false},
			},
		}
		response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{
			"aiWorkflows": map[string]interface{}{"workflows": map[string]interface{}{"entities": []interface{}{entity}}},
		}}}}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "update_workflow", map[string]interface{}{
		"workflow_id": "workflow-1", "name": "Renamed", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("update_workflow failed: %v", err)
	}
	if len(requests) != 1 || !contains(result.RawText, "workflow-1") {
		t.Fatalf("requests=%d output=%q, want one partial rename mutation and identity", len(requests), result.RawText)
	}
	if !contains(requests[0].Query, "aiWorkflowsUpdateWorkflow(accountId: $accountId, deleteUnusedChannels: $deleteUnusedChannels, updateWorkflowData: $updateWorkflowData)") {
		t.Fatalf("update query = %s", requests[0].Query)
	}
	update, _ := requests[0].Variables["updateWorkflowData"].(map[string]interface{})
	if update["name"] != "Renamed" || update["id"] != "workflow-1" {
		t.Fatalf("updateWorkflowData = %#v, want renamed workflow identity", update)
	}
	if _, exists := update["destinationConfigurations"]; exists {
		t.Fatalf("name-only update replaced destinations: %#v", update)
	}
}

func TestUpdateWorkflowUsesPartialRenameWithoutReplacingDestinations(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, captured)
		w.Header().Set("Content-Type", "application/json")
		if contains(captured.Query, "aiWorkflowsUpdateWorkflow(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiWorkflowsUpdateWorkflow": map[string]interface{}{
				"workflow": map[string]interface{}{"id": "workflow-1", "name": "Renamed"}, "errors": []interface{}{},
			}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"account": map[string]interface{}{"aiWorkflows": map[string]interface{}{"workflows": map[string]interface{}{"entities": []interface{}{
				map[string]interface{}{"id": "workflow-1", "destinationConfigurations": []interface{}{map[string]interface{}{"channelId": "channel-1"}}},
			}}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "update_workflow", map[string]interface{}{
		"workflow_id": "workflow-1", "name": "Renamed", "account_id": "12345", "delete_unused_channels": false,
	})
	if err != nil {
		t.Fatalf("update_workflow failed: %v", err)
	}
	if len(requests) != 1 || !contains(result.RawText, "Renamed") {
		t.Fatalf("requests=%d output=%q, want one partial rename mutation", len(requests), result.RawText)
	}
	updateData, _ := requests[0].Variables["updateWorkflowData"].(map[string]interface{})
	if updateData["id"] != "workflow-1" || updateData["name"] != "Renamed" {
		t.Fatalf("updateWorkflowData = %#v, want only the requested workflow identity/name", updateData)
	}
	if _, exists := updateData["destinationConfigurations"]; exists {
		t.Fatalf("name-only update replaced destinations: %#v", updateData)
	}
}

func TestDeleteWorkflowRequiresDeleteChannelsDecision(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiWorkflowsDeleteWorkflow": map[string]interface{}{"id": "workflow-1", "errors": []interface{}{}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "delete_workflow", map[string]interface{}{"workflow_id": "workflow-1", "account_id": "12345"})
	if err == nil || !contains(err.Error(), "delete_channels") || requests != 0 {
		t.Fatalf("missing delete decision error=%v requests=%d", err, requests)
	}
	result, err := server.ExecuteTool(context.Background(), "delete_workflow", map[string]interface{}{
		"workflow_id": "workflow-1", "account_id": "12345", "delete_channels": false,
	})
	if err != nil {
		t.Fatalf("delete_workflow with explicit decision failed: %v", err)
	}
	if !contains(result.RawText, "workflow-1") || requests != 1 {
		t.Fatalf("output=%q requests=%d", result.RawText, requests)
	}
}

func TestTestWorkflowUsesTestWorkflowData(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiWorkflowsTestWorkflow": map[string]interface{}{
			"status": "SUCCESS", "notificationResponses": []interface{}{map[string]interface{}{"status": "SUCCESS", "channelId": "channel-1", "evidence": "matched"}}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "test_workflow", map[string]interface{}{
		"account_id": "12345", "channel_id": "channel-1",
	})
	if err != nil {
		t.Fatalf("test_workflow failed: %v", err)
	}
	if !contains(result.RawText, "SUCCESS") || !contains(captured.Query, "aiWorkflowsTestWorkflow(accountId: $accountId, testWorkflowData: $testWorkflowData)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	testData, _ := captured.Variables["testWorkflowData"].(map[string]interface{})
	destinations, _ := testData["destinationConfigurations"].([]interface{})
	if len(destinations) != 1 {
		t.Fatalf("testWorkflowData = %#v, want one test destination", testData)
	}
	destination, _ := destinations[0].(map[string]interface{})
	if destination["channelId"] != "channel-1" {
		t.Fatalf("destination config = %#v", destination)
	}
}

func TestListWorkflowsExposesTotalCount(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"account": map[string]interface{}{"aiWorkflows": map[string]interface{}{"workflows": map[string]interface{}{
				"entities": []interface{}{map[string]interface{}{"id": "workflow-1", "name": "Escalations", "workflowEnabled": true}}, "totalCount": float64(5),
			}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_workflows", map[string]interface{}{"account_id": "12345"})
	if err != nil {
		t.Fatalf("list_workflows failed: %v", err)
	}
	if !contains(result.RawText, "Total count: 5") {
		t.Fatalf("output = %q, want advertised total count", result.RawText)
	}
}
