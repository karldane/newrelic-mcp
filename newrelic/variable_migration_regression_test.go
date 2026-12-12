package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestRemainingEntityIdentifierReadsUseGraphQLVariables(t *testing.T) {
	hostileID := "opaque \"id\"\\slash\nline"
	account := map[string]interface{}{
		"alerts":      map[string]interface{}{"policy": map[string]interface{}{"id": hostileID, "name": "Policy", "incidentPreference": "PER_POLICY"}},
		"aiWorkflows": map[string]interface{}{"workflows": map[string]interface{}{"entities": []interface{}{map[string]interface{}{"id": hostileID, "name": "Workflow", "workflowEnabled": true}}}},
	}
	entity := map[string]interface{}{
		"guid": hostileID, "name": "Entity", "permissions": "PRIVATE", "pages": []interface{}{}, "variables": []interface{}{},
		"tags": []interface{}{}, "serviceLevel": map[string]interface{}{"indicators": []interface{}{}},
		"workload": map[string]interface{}{"status": "HEALTHY"},
	}
	response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": account, "entity": entity}}}
	cases := []struct {
		tool     string
		args     map[string]interface{}
		usesAcct bool
	}{
		{"get_alert_policy", map[string]interface{}{"policy_id": hostileID, "account_id": "12345"}, true},
		{"get_workflow", map[string]interface{}{"workflow_id": hostileID, "account_id": "12345"}, true},
		{"get_synthetic_monitor", map[string]interface{}{"monitor_guid": hostileID, "account_id": "12345"}, false},
		{"get_dashboard", map[string]interface{}{"guid": hostileID, "account_id": "12345"}, false},
		{"get_entity_tags", map[string]interface{}{"entity_guid": hostileID}, false},
		{"list_service_levels", map[string]interface{}{"entity_guid": hostileID}, false},
		{"get_workload", map[string]interface{}{"workload_guid": hostileID}, false},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(response)
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL)
			if _, err := server.ExecuteTool(context.Background(), tc.tool, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.tool, err)
			}
			if strings.Contains(captured.Query, hostileID) {
				t.Fatalf("%s interpolated opaque identifier into GraphQL: %s", tc.tool, captured.Query)
			}
			if !containsVariableValue(captured.Variables, hostileID) {
				t.Fatalf("%s did not bind opaque identifier as a variable: %#v", tc.tool, captured.Variables)
			}
			if tc.usesAcct {
				if strings.Contains(captured.Query, "12345") || captured.Variables["accountId"] != float64(12345) {
					t.Fatalf("%s account ID was not bound numerically: query=%s variables=%#v", tc.tool, captured.Query, captured.Variables)
				}
			}
		})
	}
}

func TestCreateDashboardBindsUserStringsAndNRQL(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"dashboardCreate": map[string]interface{}{
			"entityResult": map[string]interface{}{"guid": "dashboard-guid", "name": "Quoted dashboard"}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	query := `SELECT count(*) FROM Transaction WHERE name = "quoted"`
	_, err := server.ExecuteTool(context.Background(), "create_dashboard", map[string]interface{}{
		"account_id": "12345", "name": `Dashboard "quoted"`, "description": `Description with "quotes"`,
		"permissions": "PRIVATE", "widget_title": `Widget "quoted"`, "visualization": "viz.line", "nrql_query": query,
	})
	if err != nil {
		t.Fatalf("create_dashboard failed: %v", err)
	}
	if !strings.Contains(captured.Query, "mutation CreateDashboard($accountId: Int!, $dashboard: DashboardInput!)") || !strings.Contains(captured.Query, "dashboard: $dashboard") {
		t.Fatalf("dashboard create document shape changed: %s", captured.Query)
	}
	for _, external := range []string{query, `Dashboard "quoted"`, `Description with "quotes"`, `Widget "quoted"`} {
		if strings.Contains(captured.Query, external) {
			t.Fatalf("dashboard document interpolates caller value %q: %s", external, captured.Query)
		}
	}
	dashboard, _ := captured.Variables["dashboard"].(map[string]interface{})
	if dashboard["name"] != `Dashboard "quoted"` || dashboard["description"] != `Description with "quotes"` {
		t.Fatalf("dashboard variables = %#v", dashboard)
	}
	pages, _ := dashboard["pages"].([]interface{})
	page, _ := pages[0].(map[string]interface{})
	widgets, _ := page["widgets"].([]interface{})
	widget, _ := widgets[0].(map[string]interface{})
	configuration, _ := widget["rawConfiguration"].(map[string]interface{})
	queries, _ := configuration["nrqlQueries"].([]interface{})
	queryConfig, _ := queries[0].(map[string]interface{})
	if widget["title"] != `Widget "quoted"` || queryConfig["query"] != query {
		t.Fatalf("widget input = %#v", widget)
	}
}

func TestDeleteDashboardBindsGUIDAsVariable(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"dashboardDelete": map[string]interface{}{"status": "DELETED", "errors": []interface{}{}}}})
	}))
	defer mockNR.Close()

	guid := `dashboard "quoted"\\id`
	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	if _, err := server.ExecuteTool(context.Background(), "delete_dashboard", map[string]interface{}{"guid": guid, "account_id": "12345"}); err != nil {
		t.Fatalf("delete_dashboard failed: %v", err)
	}
	if strings.Contains(captured.Query, guid) || captured.Variables["guid"] != guid {
		t.Fatalf("dashboard GUID was not bound as a variable: query=%s variables=%#v", captured.Query, captured.Variables)
	}
}

func TestTagMutationsBindEntityGUIDAndTagValues(t *testing.T) {
	cases := []struct {
		name      string
		tool      string
		args      map[string]interface{}
		operation string
		expected  []string
	}{
		{
			name: "add", tool: "add_entity_tags", operation: "taggingAddTagsToEntity",
			args:     map[string]interface{}{"entity_guid": `entity "quoted"\\id`, "tags": `tag"key=value\line`, "account_id": "12345"},
			expected: []string{`tag"key`, `value\line`},
		},
		{
			name: "remove", tool: "remove_entity_tags", operation: "taggingDeleteTagFromEntity",
			args:     map[string]interface{}{"entity_guid": `entity "quoted"\\id`, "tag_keys": `tag"key\\name`, "account_id": "12345"},
			expected: []string{`tag"key\\name`},
		},
		{
			name: "replace", tool: "replace_entity_tags", operation: "taggingReplaceTagsOnEntity",
			args:     map[string]interface{}{"entity_guid": `entity "quoted"\\id`, "tags": `tag"key=value\line`, "account_id": "12345"},
			expected: []string{`tag"key`, `value\line`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.operation: map[string]interface{}{"errors": []interface{}{}}}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.tool, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.tool, err)
			}
			guid := tc.args["entity_guid"].(string)
			if strings.Contains(captured.Query, guid) || captured.Variables["guid"] != guid {
				t.Fatalf("%s GUID was not bound as a variable: query=%s variables=%#v", tc.tool, captured.Query, captured.Variables)
			}
			if !strings.Contains(captured.Query, tc.operation) {
				t.Fatalf("%s document operation changed: %s", tc.tool, captured.Query)
			}
			for _, input := range tc.expected {
				if !containsVariableValue(captured.Variables, input) {
					t.Fatalf("%s did not bind tag input %q in variables: %#v", tc.tool, input, captured.Variables)
				}
			}
		})
	}
}

func TestAlertPolicyMutationsBindCallerValues(t *testing.T) {
	cases := []struct {
		name      string
		tool      string
		args      map[string]interface{}
		operation string
	}{
		{
			name: "create", tool: "create_alert_policy", operation: "alertsPolicyCreate",
			args: map[string]interface{}{"account_id": "12345", "name": `Policy "quoted"\\name`, "incident_preference": "PER_POLICY"},
		},
		{
			name: "update", tool: "update_alert_policy", operation: "alertsPolicyUpdate",
			args: map[string]interface{}{"account_id": "12345", "policy_id": `policy "quoted"\\id`, "name": `Policy "updated"\\name`, "incident_preference": "PER_CONDITION"},
		},
		{
			name: "delete", tool: "delete_alert_policy", operation: "alertsPolicyDelete",
			args: map[string]interface{}{"account_id": "12345", "policy_id": `policy "quoted"\\id`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				payload := map[string]interface{}{"id": "policy-id", "name": "Policy", "incidentPreference": "PER_POLICY"}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.operation: payload}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.tool, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.tool, err)
			}
			if !strings.Contains(captured.Query, tc.operation) {
				t.Fatalf("%s document operation changed: %s", tc.tool, captured.Query)
			}
			for _, key := range []string{"policy_id", "name"} {
				if value, ok := tc.args[key].(string); ok && (strings.Contains(captured.Query, value) || !containsVariableValue(captured.Variables, value)) {
					t.Fatalf("%s input %q was not bound as a variable: query=%s variables=%#v", tc.tool, key, captured.Query, captured.Variables)
				}
			}
			if captured.Variables["accountId"] != float64(12345) {
				t.Fatalf("%s account ID was not bound numerically: %#v", tc.tool, captured.Variables)
			}
		})
	}
}

func TestSyntheticMonitorVariablePayloadShapes(t *testing.T) {
	cases := []struct {
		name      string
		tool      string
		args      map[string]interface{}
		operation string
	}{
		{
			name: "create", tool: "create_ping_monitor", operation: "syntheticsCreateSimpleMonitor",
			args: map[string]interface{}{
				"account_id": "12345", "name": `Monitor "quoted"\\name`, "uri": `https://example.test/"path`,
				"locations": "US_EAST_1,US_WEST_1", "period": "EVERY_5_MINUTES", "status": "ENABLED",
			},
		},
		{
			name: "delete", tool: "delete_synthetic_monitor", operation: "syntheticsDeleteMonitor",
			args: map[string]interface{}{"monitor_guid": `monitor "quoted"\\id`, "account_id": "12345"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				payload := map[string]interface{}{"errors": []interface{}{}}
				if tc.name == "delete" {
					payload = map[string]interface{}{"deletedGuid": tc.args["monitor_guid"]}
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.operation: payload}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.tool, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.tool, err)
			}
			if !strings.Contains(captured.Query, tc.operation) {
				t.Fatalf("%s document operation changed: %s", tc.tool, captured.Query)
			}
			for key, value := range tc.args {
				if key == "account_id" || key == "locations" || key == "period" || key == "status" {
					continue
				}
				text := value.(string)
				if strings.Contains(captured.Query, text) || !containsVariableValue(captured.Variables, text) {
					t.Fatalf("%s input %q was not bound as a variable: query=%s variables=%#v", tc.tool, key, captured.Query, captured.Variables)
				}
			}
			if tc.name == "create" && captured.Variables["accountId"] != float64(12345) {
				t.Fatalf("create account ID was not bound numerically: %#v", captured.Variables)
			}
		})
	}
}

func TestMutationEnumInputsAreValidatedBeforeRequests(t *testing.T) {
	cases := []struct {
		name string
		tool string
		args map[string]interface{}
	}{
		{"alert policy preference", "create_alert_policy", map[string]interface{}{"account_id": "12345", "name": "Policy", "incident_preference": "NOT_A_PREFERENCE"}},
		{"dashboard permission", "create_dashboard", map[string]interface{}{"account_id": "12345", "name": "Dashboard", "nrql_query": "SELECT count(*) FROM Transaction", "permissions": "NOT_A_PERMISSION"}},
		{"synthetic period", "create_ping_monitor", map[string]interface{}{"account_id": "12345", "name": "Monitor", "uri": "https://example.test", "period": "NOT_A_PERIOD"}},
		{"synthetic status", "create_ping_monitor", map[string]interface{}{"account_id": "12345", "name": "Monitor", "uri": "https://example.test", "status": "NOT_A_STATUS"}},
		{"synthetic muted status is unsupported by the pinned creation docs", "create_ping_monitor", map[string]interface{}{"account_id": "12345", "name": "Monitor", "uri": "https://example.test", "status": "MUTED"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"data":{}}`))
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.tool, tc.args); err == nil {
				t.Fatalf("%s accepted an unsupported enum token", tc.name)
			}
			if requests != 0 {
				t.Fatalf("%s issued %d request(s) before rejecting the enum", tc.name, requests)
			}
		})
	}
}

func TestAlertPolicyInputSchemasListEveryAcceptedPreference(t *testing.T) {
	for _, tool := range []interface{ Schema() mcp.ToolInputSchema }{&CreateAlertPolicyTool{}, &UpdateAlertPolicyTool{}} {
		preference, ok := tool.Schema().Properties["incident_preference"].(map[string]interface{})
		if !ok {
			t.Fatalf("%T incident_preference schema is missing", tool)
		}
		description, _ := preference["description"].(string)
		if !strings.Contains(description, "CUSTOM") {
			t.Fatalf("%T does not describe the accepted CUSTOM preference: %q", tool, description)
		}
	}
	output := (&GetAlertPolicyTool{}).OutputSchema().Properties["policy"].(map[string]interface{})["properties"].(map[string]interface{})["incidentPreference"].(map[string]interface{})
	if description, _ := output["description"].(string); !strings.Contains(description, "CUSTOM") {
		t.Fatalf("get_alert_policy output schema omits CUSTOM incident preference: %q", description)
	}
}

func TestTagMutationsBindEntityGUIDAndTagData(t *testing.T) {
	guid := `entity "quoted"\\guid`
	key := `key "quoted"`
	value := `value \\ quoted`
	cases := []struct {
		name       string
		args       map[string]interface{}
		field      string
		wantInputs []string
	}{
		{"add_entity_tags", map[string]interface{}{"entity_guid": guid, "tags": key + "=" + value, "account_id": "12345"}, "taggingAddTagsToEntity", []string{key, value}},
		{"replace_entity_tags", map[string]interface{}{"entity_guid": guid, "tags": key + "=" + value, "account_id": "12345"}, "taggingReplaceTagsOnEntity", []string{key, value}},
		{"remove_entity_tags", map[string]interface{}{"entity_guid": guid, "tag_keys": key, "account_id": "12345"}, "taggingDeleteTagFromEntity", []string{key}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.field: map[string]interface{}{"errors": []interface{}{}}}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.name, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.name, err)
			}
			if strings.Contains(captured.Query, guid) {
				t.Fatalf("%s interpolated entity GUID into GraphQL: %s", tc.name, captured.Query)
			}
			for _, input := range tc.wantInputs {
				if strings.Contains(captured.Query, input) {
					t.Fatalf("%s interpolated tag data %q into GraphQL: %s", tc.name, input, captured.Query)
				}
			}
			if captured.Variables["guid"] != guid {
				t.Fatalf("%s guid variable = %#v, want %q", tc.name, captured.Variables["guid"], guid)
			}
			for _, input := range tc.wantInputs {
				if !containsVariableValue(captured.Variables, input) {
					t.Fatalf("%s variables %#v do not contain tag data %q", tc.name, captured.Variables, input)
				}
			}
		})
	}
}

func TestAlertPolicyMutationsBindIDsAndPolicyText(t *testing.T) {
	policyID := `policy "quoted"\\id`
	name := `policy name "quoted"`
	cases := []struct {
		name      string
		args      map[string]interface{}
		field     string
		variables map[string]interface{}
	}{
		{"create_alert_policy", map[string]interface{}{"account_id": "12345", "name": name, "incident_preference": "PER_POLICY"}, "alertsPolicyCreate", map[string]interface{}{"accountId": float64(12345), "policy": map[string]interface{}{"name": name, "incidentPreference": "PER_POLICY"}}},
		{"update_alert_policy", map[string]interface{}{"account_id": "12345", "policy_id": policyID, "name": name, "incident_preference": "PER_CONDITION"}, "alertsPolicyUpdate", map[string]interface{}{"accountId": float64(12345), "id": policyID, "policy": map[string]interface{}{"name": name, "incidentPreference": "PER_CONDITION"}}},
		{"delete_alert_policy", map[string]interface{}{"account_id": "12345", "policy_id": policyID}, "alertsPolicyDelete", map[string]interface{}{"accountId": float64(12345), "id": policyID}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.field: map[string]interface{}{"id": "returned-id", "errors": []interface{}{}}}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.name, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.name, err)
			}
			for _, external := range []string{policyID, name} {
				if external != "" && strings.Contains(captured.Query, external) {
					t.Fatalf("%s interpolated caller data %q into GraphQL: %s", tc.name, external, captured.Query)
				}
			}
			for key, want := range tc.variables {
				if got := captured.Variables[key]; !jsonValuesEqual(got, want) {
					t.Fatalf("%s variable %q = %#v, want %#v", tc.name, key, got, want)
				}
			}
		})
	}
}

func jsonValuesEqual(got, want interface{}) bool {
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	return string(gotJSON) == string(wantJSON)
}

func containsVariableValue(value interface{}, expected string) bool {
	switch typed := value.(type) {
	case string:
		return typed == expected
	case []interface{}:
		for _, item := range typed {
			if containsVariableValue(item, expected) {
				return true
			}
		}
	case map[string]interface{}:
		for _, item := range typed {
			if containsVariableValue(item, expected) {
				return true
			}
		}
	}
	return false
}

func TestSyntheticMonitorMutationsBindGraphQLVariables(t *testing.T) {
	monitorGUID := `monitor "quoted"\\guid`
	monitorName := `monitor "quoted"`
	uri := `https://example.test/a?value="quoted"&path=\\x`
	cases := []struct {
		name      string
		args      map[string]interface{}
		field     string
		variables map[string]interface{}
	}{
		{"create_ping_monitor", map[string]interface{}{"account_id": "12345", "name": monitorName, "uri": uri, "locations": "US_EAST_1,US_WEST_1", "period": "EVERY_5_MINUTES", "status": "ENABLED"}, "syntheticsCreateSimpleMonitor", map[string]interface{}{"accountId": float64(12345), "monitor": map[string]interface{}{"name": monitorName, "uri": uri, "locations": map[string]interface{}{"public": []interface{}{"US_EAST_1", "US_WEST_1"}}, "period": "EVERY_5_MINUTES", "status": "ENABLED"}}},
		{"delete_synthetic_monitor", map[string]interface{}{"account_id": "12345", "monitor_guid": monitorGUID}, "syntheticsDeleteMonitor", map[string]interface{}{"guid": monitorGUID}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var captured capturedGraphQLRequest
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
					t.Errorf("decode GraphQL request: %v", err)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{tc.field: map[string]interface{}{"errors": []interface{}{}, "deletedGuid": monitorGUID}}})
			}))
			defer api.Close()

			server := NewServerWithEndpoint("test-key", api.URL, true)
			if _, err := server.ExecuteTool(context.Background(), tc.name, tc.args); err != nil {
				t.Fatalf("%s failed: %v", tc.name, err)
			}
			for _, external := range []string{monitorGUID, monitorName, uri} {
				if external != "" && strings.Contains(captured.Query, external) {
					t.Fatalf("%s interpolated caller data %q into GraphQL: %s", tc.name, external, captured.Query)
				}
			}
			for key, want := range tc.variables {
				if got := captured.Variables[key]; !jsonValuesEqual(got, want) {
					t.Fatalf("%s variable %q = %#v, want %#v", tc.name, key, got, want)
				}
			}
		})
	}
}
