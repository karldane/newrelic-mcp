package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteToolsRegistered(t *testing.T) {
	server := NewServer("test-key")

	tools := server.ListTools()

	// Check that write tools are registered
	writeTools := []string{
		"acknowledge_alert_violation",
		"create_alert_condition",
		"add_dashboard_widget",
		"create_ping_monitor",
		"create_private_location",
		"update_private_location",
		"create_simple_browser_monitor",
		"create_scripted_api_monitor",
		"create_scripted_browser_monitor",
		"update_simple_browser_monitor",
		"update_scripted_api_monitor",
		"update_scripted_browser_monitor",
		"delete_synthetic_monitor",
		"create_dashboard",
		"update_dashboard",
		"delete_dashboard",
		"create_alert_policy",
		"update_alert_policy",
		"delete_alert_policy",
		"create_workflow",
		"update_workflow",
		"delete_workflow",
		"test_workflow",
		"create_slack_channel",
		"create_email_channel",
		"create_webhook_channel",
		"delete_notification_channel",
		"create_service_level",
		"update_service_level",
		"add_entity_tags",
		"remove_entity_tags",
		"replace_entity_tags",
		"delete_entity",
		"update_alert_condition",
		"delete_alert_condition",
	}

	for _, toolName := range writeTools {
		found := false
		for _, registeredTool := range tools {
			if registeredTool == toolName {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected write tool '%s' to be registered", toolName)
		}
	}
}

func TestWriteToolsDisabledByDefault(t *testing.T) {
	server := NewServer("test-key") // writeEnabled defaults to false

	ctx := context.Background()

	// Try to execute a write tool
	_, err := server.ExecuteTool(ctx, "acknowledge_alert_violation", map[string]interface{}{
		"violation_id": "12345",
		"comment":      "Test acknowledgment",
	})

	if err == nil {
		t.Fatal("Expected error when executing write tool with writeEnabled=false")
	}

	expectedError := "write tools are disabled in readonly mode; start the server without --readonly to allow mutations"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s', got '%s'", expectedError, err.Error())
	}
}

func TestAcknowledgeViolationIsUnsupportedWhenWritesEnabled(t *testing.T) {
	server := NewServer("test-key", true) // writeEnabled = true
	_, err := server.ExecuteTool(context.Background(), "acknowledge_alert_violation", map[string]interface{}{
		"violation_id": "12345",
		"comment":      "Test acknowledgment",
	})
	if err == nil || !contains(strings.ToLower(err.Error()), "unsupported") {
		t.Fatalf("acknowledge_alert_violation error = %v, want explicit unsupported error", err)
	}
}

func TestCreateAlertConditionWriteDisabled(t *testing.T) {
	server := NewServer("test-key") // writeEnabled defaults to false

	ctx := context.Background()

	_, err := server.ExecuteTool(ctx, "create_alert_condition", map[string]interface{}{
		"policy_id":          "123",
		"name":               "Test Condition",
		"nrql_query":         "SELECT count(*) FROM Transaction",
		"critical_threshold": 10,
	})

	if err == nil {
		t.Fatal("Expected error when executing create_alert_condition with writeEnabled=false")
	}

	expectedError := "write tools are disabled in readonly mode; start the server without --readonly to allow mutations"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s', got '%s'", expectedError, err.Error())
	}
}

func TestCreateAlertConditionWriteEnabled(t *testing.T) {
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
		t.Fatalf("Expected no error when executing create_alert_condition with writeEnabled=true, got: %v", err)
	}

	if !contains(result.RawText, "Created alert condition") {
		t.Errorf("Expected result to contain 'Created alert condition', got: %s", result.RawText)
	}
}

func TestAddDashboardWidgetWriteDisabled(t *testing.T) {
	server := NewServer("test-key") // writeEnabled defaults to false

	ctx := context.Background()

	_, err := server.ExecuteTool(ctx, "add_dashboard_widget", map[string]interface{}{
		"dashboard_guid": "guid-123",
		"widget_title":   "Test Widget",
		"nrql_query":     "SELECT count(*) FROM Transaction",
	})

	if err == nil {
		t.Fatal("Expected error when executing add_dashboard_widget with writeEnabled=false")
	}

	expectedError := "write tools are disabled in readonly mode; start the server without --readonly to allow mutations"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s', got '%s'", expectedError, err.Error())
	}
}

func TestAddDashboardWidgetWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if !contains(request.Query, "dashboardUpdate(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboardFixture()}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"dashboardUpdate": map[string]interface{}{
			"entityResult": map[string]interface{}{"guid": "dashboard-guid", "name": "Original dashboard"}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	server.client.accountID = "12345"
	ctx := context.Background()

	result, err := server.ExecuteTool(ctx, "add_dashboard_widget", map[string]interface{}{
		"dashboard_guid": "dashboard-guid",
		"widget_title":   "Test Widget",
		"nrql_query":     "SELECT count(*) FROM Transaction",
	})

	if err != nil {
		t.Fatalf("Expected no error when executing add_dashboard_widget with writeEnabled=true, got: %v", err)
	}

	if !contains(result.RawText, "Added widget") {
		t.Errorf("Expected result to contain 'Added widget', got: %s", result.RawText)
	}
}

func TestReadToolsStillWorkWithWriteDisabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"accounts": []map[string]interface{}{
						{"id": float64(12345), "name": "Test Account"},
					},
					"entitySearch": map[string]interface{}{
						"results": map[string]interface{}{
							"entities": []map[string]interface{}{
								{"guid": "g1", "name": "App1"},
							},
						},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)

	ctx := context.Background()

	result, err := server.ExecuteTool(ctx, "list_applications", map[string]interface{}{})

	if err != nil {
		t.Fatalf("Read tools should work even when write tools are disabled, got error: %v", err)
	}

	if result.RawText == "" {
		t.Error("Expected non-empty result from read tool")
	}
}

func TestAllToolsWithRegionAndWriteEnabled(t *testing.T) {
	server := NewServerWithRegion("test-key", "eu", true)

	if server == nil {
		t.Fatal("Expected server to be created with region and writeEnabled")
	}

	tools := server.ListTools()
	if len(tools) == 0 {
		t.Error("Expected tools to be registered")
	}

	// Verify writeEnabled is set
	if !server.IsWriteEnabled() {
		t.Error("Expected writeEnabled to be true")
	}
}
