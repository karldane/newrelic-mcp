package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func telemetryNRQLResponse(rows []interface{}) map[string]interface{} {
	return map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
		"account": map[string]interface{}{"nrql": map[string]interface{}{"results": rows}},
	}}}
}

func TestNRQLAsyncQueryUsesGraphQLVariablesForAccountQueryAndOptions(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{map[string]interface{}{"count": float64(3)}}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	query := `SELECT count(*) FROM Transaction WHERE name = "quoted"`
	options := map[string]interface{}{"eventNamespaces": []interface{}{"Default"}}
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{
		"account_id": "12345", "query": query, "timeout": float64(45), "options": options,
	})
	if err != nil {
		t.Fatalf("nrql_async_query failed: %v", err)
	}
	if !strings.Contains(captured.Query, "account(id: $accountId)") || !strings.Contains(captured.Query, "nrql(query: $query") || strings.Contains(captured.Query, query) {
		t.Fatalf("async GraphQL document interpolates account or NRQL: %s", captured.Query)
	}
	if captured.Variables["query"] != query || captured.Variables["accountId"] != float64(12345) || captured.Variables["timeout"] != float64(45) {
		t.Fatalf("async variables = %#v", captured.Variables)
	}
	if _, ok := captured.Variables["options"].(map[string]interface{}); !ok {
		t.Fatalf("options were not bound as a GraphQL variable: %#v", captured.Variables)
	}
}

func TestNRQLQueryProgressUsesGraphQLVariables(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"account": map[string]interface{}{"nrqlQueryProgress": map[string]interface{}{"results": []interface{}{}, "queryProgress": map[string]interface{}{"queryId": "q-1", "completed": true}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	queryID := `query "quoted"`
	_, err := server.ExecuteTool(context.Background(), "nrql_query_progress", map[string]interface{}{"account_id": "12345", "query_id": queryID})
	if err != nil {
		t.Fatalf("nrql_query_progress failed: %v", err)
	}
	if !strings.Contains(captured.Query, "nrqlQueryProgress(queryId: $queryId)") || strings.Contains(captured.Query, queryID) {
		t.Fatalf("progress query does not bind query ID: %s", captured.Query)
	}
	if captured.Variables["accountId"] != float64(12345) || captured.Variables["queryId"] != queryID {
		t.Fatalf("progress variables = %#v", captured.Variables)
	}
}

func TestCrossAccountNRQLUsesVariablesAndValidatesAccountIDs(t *testing.T) {
	requests := 0
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"nrql": map[string]interface{}{
			"results": []interface{}{map[string]interface{}{"count": float64(5)}},
		}}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	query := `SELECT count(*) FROM Transaction WHERE name = "cross"`
	_, err := server.ExecuteTool(context.Background(), "cross_account_nrql", map[string]interface{}{
		"query": query, "account_ids": "12345, 67890", "timeout": float64(20),
	})
	if err != nil {
		t.Fatalf("cross_account_nrql failed: %v", err)
	}
	if !strings.Contains(captured.Query, "nrql(accounts: $accountIds, query: $query") || strings.Contains(captured.Query, query) {
		t.Fatalf("cross-account query interpolates user NRQL: %s", captured.Query)
	}
	if captured.Variables["query"] != query || captured.Variables["accountIds"] == nil {
		t.Fatalf("cross-account variables = %#v", captured.Variables)
	}
	accountIDs, _ := captured.Variables["accountIds"].([]interface{})
	if len(accountIDs) != 2 || accountIDs[0] != float64(12345) || accountIDs[1] != float64(67890) {
		t.Fatalf("accountIds variables = %#v", accountIDs)
	}
	_, err = server.ExecuteTool(context.Background(), "cross_account_nrql", map[string]interface{}{"query": query, "account_ids": "12345, bad"})
	if err == nil || !strings.Contains(err.Error(), "account_ids") {
		t.Fatalf("malformed account IDs error = %v", err)
	}
	if requests != 1 {
		t.Fatalf("GraphQL requests = %d, want invalid IDs rejected before request", requests)
	}
}

func TestGetAPMMetricsOptionalAppAndBoundedDuration(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{map[string]interface{}{"averageDuration": float64(0.5)}}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_apm_metrics", map[string]interface{}{"account_id": "12345", "duration": "30 minutes"})
	if err != nil {
		t.Fatalf("get_apm_metrics failed without app name: %v", err)
	}
	query, _ := captured.Variables["query"].(string)
	if !strings.Contains(query, "FROM Transaction") || !strings.Contains(query, "SINCE 30 minutes ago") || strings.Contains(query, "WHERE appName") {
		t.Fatalf("optional application query = %q", query)
	}
	if strings.Contains(captured.Query, "averageDuration") && strings.Contains(captured.Query, query) {
		t.Fatalf("NRQL query text was not bound as a variable: %s", captured.Query)
	}
}

func TestGetApplicationMetricsRequiresAppNameAndUsesDurationVariable(t *testing.T) {
	appNameRequired := false
	for _, required := range (&GetApplicationMetricsTool{}).Schema().Required {
		if required == "app_name" {
			appNameRequired = true
		}
	}
	if !appNameRequired {
		t.Fatal("get_application_metrics schema must require app_name")
	}
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{map[string]interface{}{"averageDuration": float64(0.2)}}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_application_metrics", map[string]interface{}{"account_id": "12345"})
	if err == nil || !strings.Contains(err.Error(), "app_name") {
		t.Fatalf("missing application name error = %v", err)
	}
	result, err := server.ExecuteTool(context.Background(), "get_application_metrics", map[string]interface{}{
		"account_id": "12345", "app_name": `My "App"`, "duration": "2 hours",
	})
	if err != nil {
		t.Fatalf("get_application_metrics failed: %v", err)
	}
	query, _ := captured.Variables["query"].(string)
	if !strings.Contains(query, `appName = 'My "App"'`) || !strings.Contains(query, "SINCE 2 hours ago") || !strings.Contains(result.RawText, "averageDuration") {
		t.Fatalf("application metrics query=%q output=%q", query, result.RawText)
	}
}

func TestInfrastructureMetricsValidatesMetricAndDuration(t *testing.T) {
	requests := 0
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{map[string]interface{}{"cpuPercent": float64(42)}}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	for _, args := range []map[string]interface{}{
		{"account_id": "12345", "metric_type": "shell"},
		{"account_id": "12345", "metric_type": "cpu", "duration": "forever"},
	} {
		if _, err := server.ExecuteTool(context.Background(), "get_infrastructure_metrics", args); err == nil {
			t.Fatalf("invalid infrastructure metrics args accepted: %#v", args)
		}
	}
	_, err := server.ExecuteTool(context.Background(), "get_infrastructure_metrics", map[string]interface{}{
		"account_id": "12345", "metric_type": "cpu", "duration": "15 minutes", "hostname": `web"01`,
	})
	if err != nil {
		t.Fatalf("valid infrastructure metrics query failed: %v", err)
	}
	query, _ := captured.Variables["query"].(string)
	if !strings.Contains(query, "cpuPercent") || !strings.Contains(query, "SINCE 15 minutes ago") || !strings.Contains(query, `hostname = 'web"01'`) {
		t.Fatalf("infrastructure NRQL = %q", query)
	}
	if requests != 1 {
		t.Fatalf("GraphQL requests = %d, want only valid query", requests)
	}
}

func TestQueryTracesRejectsInvalidDurationBeforeRequest(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{}))
	}))
	defer mockNR.Close()
	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "query_traces", map[string]interface{}{
		"account_id": "12345", "duration": "forever",
	})
	if err == nil || !strings.Contains(err.Error(), "duration") || requests != 0 {
		t.Fatalf("error=%v requests=%d, want duration validation before request", err, requests)
	}
}

func TestTailLogsHonorsTimestampFlagAndCapsLimit(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{map[string]interface{}{"timestamp": float64(123), "message": "hello", "level": "INFO"}}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "tail_logs", map[string]interface{}{
		"account_id": "12345", "limit": float64(10000), "include_timestamp": false,
	})
	if err != nil {
		t.Fatalf("tail_logs failed: %v", err)
	}
	query, _ := captured.Variables["query"].(string)
	if !strings.Contains(query, "LIMIT 200") || strings.Contains(query, "SELECT timestamp") || strings.Contains(result.RawText, "timestamp:") {
		t.Fatalf("tail query=%q output=%q", query, result.RawText)
	}
}

func TestQueryTracesUsesSpanEventAndServiceEntityFilter(t *testing.T) {
	captures := make([]capturedGraphQLRequest, 0, 2)
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var captured capturedGraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		captures = append(captures, captured)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(captured.Query, "entitySearch(") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
				"entitySearch": map[string]interface{}{"results": map[string]interface{}{"entities": []interface{}{map[string]interface{}{"guid": "entity-guid", "name": "service-a"}}}},
			}}})
			return
		}
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{map[string]interface{}{"traceId": "trace-1", "name": "GET /", "entityGuid": "entity-guid"}}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	if _, err := server.ExecuteTool(context.Background(), "query_traces", map[string]interface{}{
		"account_id": "12345", "service_name": "service-a", "duration": "2 hours",
	}); err != nil {
		t.Fatalf("query_traces failed: %v", err)
	}
	if len(captures) != 2 || !strings.Contains(captures[0].Query, "entitySearch(query: $query") {
		t.Fatalf("service lookup requests = %#v", captures)
	}
	nrql, _ := captures[1].Variables["query"].(string)
	if !strings.Contains(nrql, "FROM Span") || !strings.Contains(nrql, "entityGuid = 'entity-guid'") || !strings.Contains(nrql, "SINCE 2 hours ago") || !strings.Contains(nrql, "LIMIT 50") {
		t.Fatalf("trace NRQL = %q", nrql)
	}
}

func TestQueryTracesRejectsUnverifiedErrorFilter(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests++ }))
	defer mockNR.Close()
	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "query_traces", map[string]interface{}{"account_id": "12345", "error_only": true})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "unsupported") || requests != 0 {
		t.Fatalf("error=%v requests=%d, want explicit unsupported filter", err, requests)
	}
}

func TestGetTraceDetailsUsesDistributedTracingSchema(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"distributedTracing": map[string]interface{}{"trace": map[string]interface{}{"id": "trace-1", "durationMs": float64(100), "spans": []interface{}{map[string]interface{}{"id": "span-1", "name": "GET /", "traceId": "trace-1"}}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "get_trace_details", map[string]interface{}{"trace_id": `trace "1`, "timestamp": float64(123456)})
	if err != nil {
		t.Fatalf("get_trace_details failed: %v", err)
	}
	if !strings.Contains(captured.Query, "distributedTracing") || !strings.Contains(captured.Query, "trace(traceId: $traceId") || strings.Contains(captured.Query, `trace "1`) {
		t.Fatalf("trace query does not use schema path and variables: %s", captured.Query)
	}
	if captured.Variables["traceId"] != `trace "1` || captured.Variables["timestamp"] != float64(123456) || !strings.Contains(result.RawText, "span-1") {
		t.Fatalf("trace variables=%#v output=%q", captured.Variables, result.RawText)
	}
}

func TestGetTransactionTracesReportsUnsupportedContract(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(telemetryNRQLResponse([]interface{}{}))
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "get_transaction_traces", map[string]interface{}{"app_name": "my-app"})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "unsupported") || requests != 0 {
		t.Fatalf("get_transaction_traces error=%v requests=%d", err, requests)
	}
}
