package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListLogParsingRulesDataMinimizesIdentityFields(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		rule := map[string]interface{}{}
		rule["id"], rule["accountId"], rule["attribute"] = "rule-1", 12345, "message"
		rule["description"], rule["enabled"], rule["grok"] = "Parse message", true, "%{WORD:level}"
		rule["lucene"], rule["nrql"], rule["source"] = "message:*", "FROM Log SELECT *", "USER"
		rule["updatedAt"] = "2026-01-01T00:00:00Z"
		rule["createdBy"], rule["updatedBy"] = map[string]interface{}{"email": "private@example.test"}, map[string]interface{}{"email": "private@example.test"}
		configuration := map[string]interface{}{"parsingRules": []interface{}{rule}}
		account := map[string]interface{}{"logConfigurations": configuration}
		actor := map[string]interface{}{"account": account}
		data := map[string]interface{}{"actor": actor}
		response := map[string]interface{}{"data": data}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_log_parsing_rules", map[string]interface{}{"account_id": "12345"})
	if err != nil {
		t.Fatalf("list_log_parsing_rules failed: %v", err)
	}
	if !strings.Contains(result.RawText, "rule-1") || !strings.Contains(captured.Query, "parsingRules") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	if strings.Contains(result.RawText, "private@example.test") {
		t.Fatalf("parsing rule output exposed user identity: %q", result.RawText)
	}
	for _, excluded := range []string{"createdBy", "updatedBy"} {
		if strings.Contains(captured.Query, excluded) {
			t.Fatalf("query includes identity field %q: %s", excluded, captured.Query)
		}
	}
}

func TestListDataPartitionRulesOmitsDeprecatedMatchingCriteria(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		rule := map[string]interface{}{}
		rule["id"], rule["createdAt"], rule["deleted"] = "partition-1", "2026-01-01T00:00:00Z", false
		rule["description"], rule["enabled"], rule["nrql"] = "Archive old logs", true, "FROM Log SELECT *"
		rule["retentionPolicy"], rule["targetDataPartition"] = "ARCHIVE", "Log_Archive"
		rule["updatedAt"] = "2026-01-02T00:00:00Z"
		rule["matchingCriteria"] = []interface{}{map[string]interface{}{"attribute": "message"}}
		rule["createdBy"], rule["updatedBy"] = map[string]interface{}{"email": "private@example.test"}, map[string]interface{}{"email": "private@example.test"}
		configuration := map[string]interface{}{"dataPartitionRules": []interface{}{rule}}
		account := map[string]interface{}{"logConfigurations": configuration}
		actor := map[string]interface{}{"account": account}
		data := map[string]interface{}{"actor": actor}
		response := map[string]interface{}{"data": data}
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_data_partition_rules", map[string]interface{}{"account_id": "12345"})
	if err != nil {
		t.Fatalf("list_data_partition_rules failed: %v", err)
	}
	if !strings.Contains(result.RawText, "partition-1") || !strings.Contains(captured.Query, "dataPartitionRules") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	if strings.Contains(result.RawText, "private@example.test") || strings.Contains(result.RawText, "matchingCriteria") {
		t.Fatalf("partition rule output exposed identity or deprecated matching criteria: %q", result.RawText)
	}
	for _, excluded := range []string{"createdBy", "updatedBy", "matchingCriteria"} {
		if strings.Contains(captured.Query, excluded) {
			t.Fatalf("query includes excluded field %q: %s", excluded, captured.Query)
		}
	}
}

func TestLogConfigurationToolsHandleEmptyContainersAndGraphQLErrors(t *testing.T) {
	tools := []struct {
		name      string
		container string
		emptyText string
	}{
		{"list_log_parsing_rules", "parsingRules", "No log parsing rules found"},
		{"list_data_partition_rules", "dataPartitionRules", "No data partition rules found"},
	}
	for _, tc := range tools {
		t.Run(tc.name+"/empty", func(t *testing.T) {
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				logConfigurations := map[string]interface{}{tc.container: []interface{}{}}
				response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{"logConfigurations": logConfigurations}}}}
				_ = json.NewEncoder(w).Encode(response)
			}))
			defer mockNR.Close()
			server := NewServerWithEndpoint("test-key", mockNR.URL)
			result, err := server.ExecuteTool(context.Background(), tc.name, map[string]interface{}{"account_id": "12345"})
			if err != nil || result.RawText != tc.emptyText {
				t.Fatalf("output=%#v error=%v", result, err)
			}
		})
		t.Run(tc.name+"/null", func(t *testing.T) {
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{"logConfigurations": nil}}}})
			}))
			defer mockNR.Close()
			server := NewServerWithEndpoint("test-key", mockNR.URL)
			result, err := server.ExecuteTool(context.Background(), tc.name, map[string]interface{}{"account_id": "12345"})
			if err != nil || result.RawText != tc.emptyText {
				t.Fatalf("output=%#v error=%v", result, err)
			}
		})
		t.Run(tc.name+"/graphql-error", func(t *testing.T) {
			mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				data := map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{}}}
				response := map[string]interface{}{"data": data, "errors": []interface{}{map[string]interface{}{"message": "log configuration unavailable"}}}
				_ = json.NewEncoder(w).Encode(response)
			}))
			defer mockNR.Close()
			server := NewServerWithEndpoint("test-key", mockNR.URL)
			_, err := server.ExecuteTool(context.Background(), tc.name, map[string]interface{}{"account_id": "12345"})
			if err == nil || !strings.Contains(err.Error(), "log configuration unavailable") {
				t.Fatalf("error = %v, want propagated GraphQL error", err)
			}
		})
	}
}

func TestLogConfigurationToolsAutodetectAccountAndRemainReadOnly(t *testing.T) {
	for _, toolName := range []string{"list_log_parsing_rules", "list_data_partition_rules"} {
		t.Run(toolName, func(t *testing.T) {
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
				field := "parsingRules"
				if toolName == "list_data_partition_rules" {
					field = "dataPartitionRules"
				}
				configuration := map[string]interface{}{field: []interface{}{}}
				response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
					"account": map[string]interface{}{"logConfigurations": configuration},
				}}}
				_ = json.NewEncoder(w).Encode(response)
			}))
			defer mockNR.Close()

			server := NewServerWithEndpoint("test-key", mockNR.URL)
			_, err := server.ExecuteTool(context.Background(), toolName, map[string]interface{}{})
			if err != nil {
				t.Fatalf("%s account autodetection failed: %v", toolName, err)
			}
			if len(requests) != 2 || strings.Contains(strings.ToLower(requests[1].Query), "mutation") {
				t.Fatalf("requests=%#v, want account detection then read-only query", requests)
			}
			if requests[1].Variables["accountId"] != float64(12345) {
				t.Fatalf("accountId variable = %#v", requests[1].Variables["accountId"])
			}
		})
	}
}
