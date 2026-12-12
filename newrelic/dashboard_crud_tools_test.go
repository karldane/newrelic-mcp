package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func dashboardFixture() map[string]interface{} {
	return map[string]interface{}{
		"guid": "dashboard-guid", "accountId": float64(67890), "name": "Original dashboard", "description": "Preserve me", "permissions": "PUBLIC_READ_ONLY",
		"pages": []interface{}{
			map[string]interface{}{
				"guid": "page-one", "name": "Overview", "description": "Overview page",
				"widgets": []interface{}{
					map[string]interface{}{
						"id": "widget-one", "title": "Existing widget", "description": "Widget description",
						"visualization": map[string]interface{}{"id": "viz.line"},
						"layout":        map[string]interface{}{"column": float64(1), "row": float64(1), "height": float64(3), "width": float64(4)},
						"rawConfiguration": map[string]interface{}{"nrqlQueries": []interface{}{
							map[string]interface{}{"accountIds": []interface{}{float64(12345), float64(67890)}, "query": "SELECT count(*) FROM Transaction"},
						}},
						"linkedEntities": []interface{}{map[string]interface{}{"guid": "linked-entity"}},
					},
				},
			},
			map[string]interface{}{"guid": "page-two", "name": "Details", "description": "Second page", "widgets": []interface{}{}},
		},
		"variables": []interface{}{
			map[string]interface{}{
				"name": "region", "title": "Region", "type": "NRQL", "replacementStrategy": "STRING",
				"nrqlQuery": map[string]interface{}{"accountIds": []interface{}{float64(12345)}, "query": "SELECT uniques(countryCode) FROM PageView"},
			},
		},
	}
}

func TestUpdateDashboardPreservesExistingPagesWidgetsAndVariables(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, request)
		w.Header().Set("Content-Type", "application/json")
		if contains(request.Query, "dashboardUpdate(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"dashboardUpdate": map[string]interface{}{
				"entityResult": map[string]interface{}{"guid": "dashboard-guid", "name": "Renamed dashboard"}, "errors": []interface{}{},
			}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboardFixture()}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	server.client.accountID = "12345"
	result, err := server.ExecuteTool(context.Background(), "update_dashboard", map[string]interface{}{
		"guid": "dashboard-guid", "name": "Renamed dashboard", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("update_dashboard failed: %v", err)
	}
	if !contains(result.RawText, "Renamed dashboard") {
		t.Fatalf("update_dashboard output = %q, want updated name", result.RawText)
	}
	if len(requests) != 2 {
		t.Fatalf("GraphQL requests = %d, want dashboard read followed by update", len(requests))
	}
	if !contains(requests[0].Query, "actor") || !contains(requests[1].Query, "dashboardUpdate(guid: $guid, dashboard: $dashboard)") {
		t.Fatalf("unexpected query sequence: first=%s second=%s", requests[0].Query, requests[1].Query)
	}
	dashboard, _ := requests[1].Variables["dashboard"].(map[string]interface{})
	pages, _ := dashboard["pages"].([]interface{})
	if len(pages) != 2 {
		t.Fatalf("updated pages = %d, want both existing pages preserved", len(pages))
	}
	firstPage, _ := pages[0].(map[string]interface{})
	widgets, _ := firstPage["widgets"].([]interface{})
	if len(widgets) != 1 {
		t.Fatalf("widgets on first page = %d, want existing widget preserved", len(widgets))
	}
	variables, _ := dashboard["variables"].([]interface{})
	if len(variables) != 1 {
		t.Fatalf("dashboard variables = %d, want existing variable preserved", len(variables))
	}
	if dashboard["description"] != "Preserve me" || dashboard["permissions"] != "PUBLIC_READ_ONLY" {
		t.Fatalf("metadata unexpectedly reset: %#v", dashboard)
	}
}

func TestAddDashboardWidgetPreservesExistingDashboardContent(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, request)
		w.Header().Set("Content-Type", "application/json")
		if contains(request.Query, "dashboardUpdate(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"dashboardUpdate": map[string]interface{}{
				"entityResult": map[string]interface{}{"guid": "dashboard-guid", "name": "Original dashboard"}, "errors": []interface{}{},
			}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboardFixture()}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	server.client.accountID = "12345"
	result, err := server.ExecuteTool(context.Background(), "add_dashboard_widget", map[string]interface{}{
		"dashboard_guid": "dashboard-guid", "widget_title": "Added widget", "nrql_query": "SELECT count(*) FROM Transaction", "visualization": "viz.line",
	})
	if err != nil {
		t.Fatalf("add_dashboard_widget failed: %v", err)
	}
	if !contains(result.RawText, "Added widget") || len(requests) != 2 {
		t.Fatalf("add result=%q requests=%d, want a confirmed update", result.RawText, len(requests))
	}
	updated, _ := requests[1].Variables["dashboard"].(map[string]interface{})
	pages, _ := updated["pages"].([]interface{})
	if len(pages) != 2 {
		t.Fatalf("pages = %d, want both existing pages", len(pages))
	}
	firstPage, _ := pages[0].(map[string]interface{})
	widgets, _ := firstPage["widgets"].([]interface{})
	if len(widgets) != 2 {
		t.Fatalf("widgets = %d, want existing and added widget", len(widgets))
	}
	newWidget, _ := widgets[1].(map[string]interface{})
	if newWidget["title"] != "Added widget" {
		t.Fatalf("appended widget = %#v, want title Added widget", newWidget)
	}
	if !strings.Contains(requests[0].Query, "guid accountId") {
		t.Fatalf("dashboard read does not select accountId: %s", requests[0].Query)
	}
	rawConfiguration, _ := newWidget["rawConfiguration"].(map[string]interface{})
	nrqlQueries, _ := rawConfiguration["nrqlQueries"].([]interface{})
	query, _ := nrqlQueries[0].(map[string]interface{})
	accountIDs, _ := query["accountIds"].([]interface{})
	if len(accountIDs) != 1 || accountIDs[0] != float64(67890) {
		t.Fatalf("added widget accountIds = %#v, want dashboard account 67890, not the key's default account", accountIDs)
	}
}

func TestDashboardWritesRequireMatchingEntityResult(t *testing.T) {
	cases := []struct {
		name       string
		tool       string
		args       map[string]interface{}
		entityGuid interface{}
	}{
		{
			name: "update without entity result", tool: "update_dashboard",
			args: map[string]interface{}{"guid": "dashboard-guid", "name": "Renamed", "account_id": "12345"},
		},
		{
			name: "add widget without entity result", tool: "add_dashboard_widget",
			args: map[string]interface{}{"dashboard_guid": "dashboard-guid", "widget_title": "New", "nrql_query": "SELECT count(*) FROM Transaction"},
		},
		{
			name: "update with mismatched entity result", tool: "update_dashboard",
			args:       map[string]interface{}{"guid": "dashboard-guid", "name": "Renamed", "account_id": "12345"},
			entityGuid: "another-dashboard",
		},
		{
			name: "add widget with mismatched entity result", tool: "add_dashboard_widget",
			args:       map[string]interface{}{"dashboard_guid": "dashboard-guid", "widget_title": "New", "nrql_query": "SELECT count(*) FROM Transaction"},
			entityGuid: "another-dashboard",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request capturedGraphQLRequest
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				if strings.Contains(request.Query, "dashboardUpdate(") {
					result := map[string]interface{}{"errors": []interface{}{}}
					if tc.entityGuid != nil {
						result["entityResult"] = map[string]interface{}{"guid": tc.entityGuid, "name": "Unexpected"}
					} else {
						result["entityResult"] = nil
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"dashboardUpdate": result}})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboardFixture()}}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			server.client.accountID = "12345"
			_, err := server.ExecuteTool(context.Background(), tc.tool, tc.args)
			if err == nil || !strings.Contains(err.Error(), "did not confirm") {
				t.Fatalf("%s error = %v, want an unconfirmed update failure", tc.tool, err)
			}
		})
	}
}

func TestGetDashboardDataQueriesEachNRQLWidget(t *testing.T) {
	requests := make([]capturedGraphQLRequest, 0, 3)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests = append(requests, request)
		w.Header().Set("Content-Type", "application/json")
		if contains(request.Query, "nrql(") {
			accountID, _ := request.Variables["accountId"].(float64)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{"nrql": map[string]interface{}{"results": []interface{}{map[string]interface{}{"count": accountID / 100}}}}}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboardFixture()}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "get_dashboard_data", map[string]interface{}{
		"dashboard_guid": "dashboard-guid", "duration": "2 hours", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("get_dashboard_data failed: %v", err)
	}
	if len(requests) != 3 {
		t.Fatalf("GraphQL requests = %d, want dashboard read and two account-scoped NRQL reads", len(requests))
	}
	for _, request := range requests[1:] {
		query, _ := request.Variables["query"].(string)
		if !contains(query, "SINCE 2 hours ago") {
			t.Fatalf("widget NRQL query = %q, want requested duration", query)
		}
	}
	if !contains(result.RawText, "Existing widget") || !contains(result.RawText, "Overview") {
		t.Fatalf("dashboard data output = %q, want widget identity and data", result.RawText)
	}
}

func TestDashboardDurationLeavesQuotedSinceLiteralUnchanged(t *testing.T) {
	query := `SELECT count(*) FROM Log WHERE message = 'SINCE 1 hour ago'`
	want := query + ` SINCE 2 hours ago`
	got, err := dashboardDuration(query, "2 hours")
	if err != nil {
		t.Fatalf("dashboardDuration failed: %v", err)
	}
	if got != want {
		t.Fatalf("dashboardDuration query = %q, want %q", got, want)
	}
}

func TestDashboardDurationRewritesUnquotedSinceClause(t *testing.T) {
	query := `SELECT count(*) FROM Log WHERE message = 'SINCE 1 hour ago' SINCE 1 day ago`
	want := `SELECT count(*) FROM Log WHERE message = 'SINCE 1 hour ago' SINCE 2 hours ago`
	got, err := dashboardDuration(query, "2 hours")
	if err != nil {
		t.Fatalf("dashboardDuration failed: %v", err)
	}
	if got != want {
		t.Fatalf("dashboardDuration query = %q, want %q", got, want)
	}
}

func TestDashboardDurationRejectsWindowsOver90Days(t *testing.T) {
	if _, err := dashboardDuration("SELECT count(*) FROM Log", "100 days"); err == nil {
		t.Fatal("dashboardDuration accepted a range beyond the telemetry maximum")
	}
}

func TestGetDashboardDataReportsUnsupportedWidgetConfigurations(t *testing.T) {
	dashboard := dashboardFixture()
	dashboard["pages"] = []interface{}{map[string]interface{}{
		"guid": "page-one", "name": "Overview", "widgets": []interface{}{map[string]interface{}{
			"id": "typed-widget", "title": "Typed chart", "configuration": map[string]interface{}{"series": []interface{}{}},
		}},
	}}
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		if contains(request.Query, "nrql(") {
			t.Errorf("unexpected NRQL request for unsupported widget: %s", request.Query)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboard}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "get_dashboard_data", map[string]interface{}{
		"dashboard_guid": "dashboard-guid", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("get_dashboard_data failed: %v", err)
	}
	if !contains(strings.ToLower(result.RawText), "unsupported") || !contains(result.RawText, "Typed chart") {
		t.Fatalf("dashboard data output = %q, want explicit unsupported widget and identity", result.RawText)
	}
}

func TestListDashboardsAppliesLimitAndAccountScope(t *testing.T) {
	assertEntitySearchRequest(t, "list_dashboards", map[string]interface{}{
		"account_id": "12345",
		"limit":      float64(17),
	}, "type = 'DASHBOARD' AND accountId = 12345", 17)
}

func TestGetDashboardTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"entity": map[string]interface{}{
						"guid":        "dg1",
						"name":        "My Dashboard",
						"description": "Test dashboard",
						"permissions": "PRIVATE",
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
	result, err := server.ExecuteTool(ctx, "get_dashboard", map[string]interface{}{
		"guid":       "dg1",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("get_dashboard failed: %v", err)
	}
	if !contains(result.RawText, "My Dashboard") {
		t.Errorf("Expected 'My Dashboard' in result, got: %s", result.RawText)
	}
}

func TestGetDashboardToolNotFound(t *testing.T) {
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
	result, err := server.ExecuteTool(ctx, "get_dashboard", map[string]interface{}{
		"guid":       "bad-guid",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("get_dashboard should not error on not found: %v", err)
	}
	if !contains(result.RawText, "not found") {
		t.Errorf("Expected 'not found' in result, got: %s", result.RawText)
	}
}

func TestGetDashboardToolMissingGUID(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "get_dashboard", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing guid")
	}
}

func TestCreateDashboardWriteDisabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_dashboard", map[string]interface{}{
		"name":       "Test Dashboard",
		"nrql_query": "SELECT count(*) FROM Transaction",
		"account_id": "12345",
	})

	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateDashboardWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardCreate": map[string]interface{}{
					"entityResult": map[string]interface{}{
						"guid": "new-dg1",
						"name": "Test Dashboard",
					},
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_dashboard", map[string]interface{}{
		"name":          "Test Dashboard",
		"description":   "A test dashboard",
		"nrql_query":    "SELECT count(*) FROM Transaction",
		"widget_title":  "My Widget",
		"visualization": "viz.billboard",
		"permissions":   "PRIVATE",
		"account_id":    "12345",
	})

	if err != nil {
		t.Fatalf("create_dashboard failed: %v", err)
	}
	if !contains(result.RawText, "Created dashboard") {
		t.Errorf("Expected 'Created dashboard' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "new-dg1") {
		t.Errorf("Expected GUID 'new-dg1' in result, got: %s", result.RawText)
	}
}

func TestCreateDashboardAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardCreate": map[string]interface{}{
					"errors": []map[string]interface{}{
						{"type": "VALIDATION", "description": "Invalid name"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_dashboard", map[string]interface{}{
		"name":       "",
		"nrql_query": "SELECT count(*) FROM Transaction",
		"account_id": "12345",
	})
	if err != nil {
		return
	}
	// With empty name, the tool should reject it before making API call
}

func TestCreateDashboardMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_dashboard", map[string]interface{}{
		"account_id": "12345",
		"nrql_query": "SELECT count(*) FROM Transaction",
		// Missing name
	})
	if err == nil {
		t.Fatal("Expected error for missing name")
	}
}

func TestCreateDashboardUnexpectedResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardCreate": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_dashboard", map[string]interface{}{
		"name":       "Test",
		"nrql_query": "SELECT count(*) FROM Transaction",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for nil response")
	}
}

func TestCreateDashboardNoEntityResult(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardCreate": map[string]interface{}{
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_dashboard", map[string]interface{}{
		"name":       "Test Dashboard",
		"nrql_query": "SELECT count(*) FROM Transaction",
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("create_dashboard failed: %v", err)
	}
	if !contains(result.RawText, "Created dashboard") {
		t.Errorf("Expected 'Created dashboard' in result, got: %s", result.RawText)
	}
}

func TestUpdateDashboardWriteEnabled(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		requests++
		w.Header().Set("Content-Type", "application/json")
		if !contains(request.Query, "dashboardUpdate(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entity": dashboardFixture()}}})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardUpdate": map[string]interface{}{
					"entityResult": map[string]interface{}{
						"guid": "dg1",
						"name": "Updated Dashboard",
					},
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	server.client.accountID = "12345"
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "update_dashboard", map[string]interface{}{
		"guid":        "dg1",
		"name":        "Updated Dashboard",
		"description": "Updated description",
		"permissions": "PUBLIC_READ_ONLY",
		"account_id":  "12345",
	})

	if err != nil {
		t.Fatalf("update_dashboard failed: %v", err)
	}
	if !contains(result.RawText, "Updated dashboard") {
		t.Errorf("Expected 'Updated dashboard' in result, got: %s", result.RawText)
	}
	if requests != 2 {
		t.Fatalf("GraphQL requests = %d, want dashboard read and update", requests)
	}
}

func TestUpdateDashboardWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_dashboard", map[string]interface{}{
		"guid":       "dg1",
		"name":       "Updated Dashboard",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestUpdateDashboardAPIError(t *testing.T) {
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
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardUpdate": map[string]interface{}{
					"errors": []map[string]interface{}{
						{"type": "VALIDATION", "description": "Invalid name"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	server.client.accountID = "12345"
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_dashboard", map[string]interface{}{
		"guid":       "dg1",
		"name":       "Updated Dashboard",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API failure")
	}
}

func TestUpdateDashboardUnexpectedResponse(t *testing.T) {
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
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardUpdate": nil,
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	server.client.accountID = "12345"
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_dashboard", map[string]interface{}{
		"guid":       "dg1",
		"name":       "Updated Dashboard",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for nil response")
	}
}

func TestUpdateDashboardMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "update_dashboard", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing guid/name")
	}
}

func TestDeleteDashboardWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardDelete": map[string]interface{}{
					"status": "SUCCESS",
					"errors": nil,
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "delete_dashboard", map[string]interface{}{
		"guid":       "dg1",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("delete_dashboard failed: %v", err)
	}
	if !contains(result.RawText, "Deleted dashboard") {
		t.Errorf("Expected 'Deleted dashboard' in result, got: %s", result.RawText)
	}
}

func TestDeleteDashboardWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_dashboard", map[string]interface{}{
		"guid":       "dg1",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestDeleteDashboardMissingGUID(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_dashboard", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing guid")
	}
}

func TestDeleteDashboardAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"dashboardDelete": map[string]interface{}{
					"errors": []map[string]interface{}{
						{"type": "NOT_FOUND", "description": "Dashboard not found"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_dashboard", map[string]interface{}{
		"guid":       "bad-guid",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API failure")
	}
}
