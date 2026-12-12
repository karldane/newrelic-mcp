package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func asyncNRQLServer(t *testing.T, response map[string]interface{}, requests *int) *Server {
	t.Helper()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	t.Cleanup(api.Close)
	return NewServerWithEndpoint("test-key", api.URL)
}

func asyncResponse(nrql map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{"nrql": nrql}}}}
}

func TestNRQLAsyncQueryReturnsCompleteResults(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, asyncResponse(map[string]interface{}{"results": []map[string]interface{}{{"count": 42}}}), &requests)
	result, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"account_id": "123", "query": "SELECT \"x\" FROM Transaction"})
	if err != nil {
		t.Fatalf("async query failed: %v", err)
	}
	if !strings.Contains(result.RawText, "42") {
		t.Fatalf("result does not contain complete row: %s", result.RawText)
	}
	if requests != 1 {
		t.Fatalf("got %d requests, want 1", requests)
	}
}

func TestNRQLAsyncQueryReturnsPendingProgress(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, asyncResponse(map[string]interface{}{"queryProgress": map[string]interface{}{"queryId": "q-1", "completed": false, "retryAfter": 2.0, "retryDeadline": 120.0, "resultExpiration": 300.0}}), &requests)
	result, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"account_id": "123", "query": "SELECT count(*) FROM Transaction"})
	if err != nil {
		t.Fatalf("async query failed: %v", err)
	}
	if !strings.Contains(result.RawText, "q-1") || !strings.Contains(result.RawText, "completed: false") {
		t.Fatalf("missing progress metadata: %s", result.RawText)
	}
	for _, field := range []string{"retryAfter: 2", "retryDeadline: 120", "resultExpiration: 300"} {
		if !strings.Contains(result.RawText, field) {
			t.Fatalf("missing progress field %q: %s", field, result.RawText)
		}
	}
}

func TestNRQLAsyncQueryOptionsUseGraphQLInputSyntax(t *testing.T) {
	var graphql string
	var variables map[string]interface{}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		graphql, _ = body["query"].(string)
		variables, _ = body["variables"].(map[string]interface{})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(asyncResponse(map[string]interface{}{"results": []map[string]interface{}{{"ok": true}}}))
	}))
	defer api.Close()
	server := NewServerWithEndpoint("test-key", api.URL)
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{
		"account_id": "123", "query": "SELECT count(*) FROM Transaction",
		"options": map[string]interface{}{"eventNamespaces": []interface{}{"Default", "Custom"}},
	})
	if err != nil {
		t.Fatalf("options query failed: %v", err)
	}
	if !strings.Contains(graphql, "options: $options") || strings.Contains(graphql, `eventNamespaces: [`) {
		t.Fatalf("options were not bound as a GraphQL variable: %s", graphql)
	}
	options, _ := variables["options"].(map[string]interface{})
	if !reflect.DeepEqual(options["eventNamespaces"], []interface{}{"Default", "Custom"}) {
		t.Fatalf("options variable = %#v", options)
	}
}

func TestGraphQLInputValueEscapesOnlyGraphQLControlSequences(t *testing.T) {
	got, err := graphqlInputValue(map[string]interface{}{"value": "line\n bell\a vertical\v nul\x00"})
	if err != nil {
		t.Fatalf("graphql input encoding failed: %v", err)
	}
	want := `{value: "line\n bell\u0007 vertical\u000B nul\u0000"}`
	if got != want {
		t.Fatalf("encoded GraphQL input = %q, want %q", got, want)
	}
}

func TestGraphQLInputValueRejectsInvalidUTF8(t *testing.T) {
	_, err := graphqlInputValue(map[string]interface{}{"value": string([]byte{0xff})})
	if err == nil || !strings.Contains(err.Error(), "invalid UTF-8") {
		t.Fatalf("got error %v, want invalid UTF-8 error", err)
	}
}

func TestAsyncNRQLOutputSchemaUsesNumericSeconds(t *testing.T) {
	properties := asyncNRQLOutputSchema().Properties
	progress, ok := properties["queryProgress"].(map[string]interface{})
	if !ok {
		t.Fatal("queryProgress output schema missing")
	}
	fields, ok := progress["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("queryProgress properties missing")
	}
	for _, name := range []string{"retryDeadline", "resultExpiration"} {
		field, ok := fields[name].(map[string]interface{})
		if !ok || field["type"] != "number" {
			t.Fatalf("%s schema = %#v, want numeric Seconds", name, fields[name])
		}
	}
}

func TestNRQLAsyncQueryHandlesEmptyAndNullContainers(t *testing.T) {
	for name, nrql := range map[string]map[string]interface{}{
		"empty": {},
		"null":  {"results": nil, "queryProgress": nil},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			server := asyncNRQLServer(t, asyncResponse(nrql), &requests)
			result, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"account_id": "123", "query": "SELECT count(*) FROM Transaction"})
			if err != nil {
				t.Fatalf("async query failed: %v", err)
			}
			if result.RawText != "No results found" {
				t.Fatalf("got %q, want empty result message", result.RawText)
			}
		})
	}
}

func TestNRQLAsyncQueryRejectsMissingQueryBeforeNetwork(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, asyncResponse(map[string]interface{}{}), &requests)
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"account_id": "123"})
	if err == nil || !strings.Contains(err.Error(), "query") {
		t.Fatalf("got error %v, want missing query", err)
	}
	if requests != 0 {
		t.Fatalf("made %d requests for invalid input", requests)
	}
}

func TestNRQLQueryProgressRejectsMissingQueryIDBeforeNetwork(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, asyncResponse(map[string]interface{}{}), &requests)
	_, err := server.ExecuteTool(context.Background(), "nrql_query_progress", map[string]interface{}{"account_id": "123"})
	if err == nil || !strings.Contains(err.Error(), "query_id") {
		t.Fatalf("got error %v, want missing query_id", err)
	}
	if requests != 0 {
		t.Fatalf("made %d requests for invalid input", requests)
	}
}

func TestNRQLQueryProgressReturnsResults(t *testing.T) {
	requests := 0
	response := map[string]interface{}{
		"data": map[string]interface{}{
			"actor": map[string]interface{}{
				"account": map[string]interface{}{
					"nrqlQueryProgress": map[string]interface{}{
						"results":       []map[string]interface{}{{"count": 7}},
						"queryProgress": map[string]interface{}{"queryId": "q-2", "completed": true},
					},
				},
			},
		},
	}
	server := asyncNRQLServer(t, response, &requests)
	result, err := server.ExecuteTool(context.Background(), "nrql_query_progress", map[string]interface{}{"account_id": "123", "query_id": "q-2"})
	if err != nil {
		t.Fatalf("progress query failed: %v", err)
	}
	if !strings.Contains(result.RawText, "7") {
		t.Fatalf("result does not contain row: %s", result.RawText)
	}
}

func TestNRQLAsyncQueryAutoDetectsAccountAndEscapesQuery(t *testing.T) {
	requests := 0
	response := map[string]interface{}{
		"data": map[string]interface{}{
			"actor": map[string]interface{}{
				"accounts": []map[string]interface{}{{"id": 456}},
				"account":  map[string]interface{}{"nrql": map[string]interface{}{"results": []map[string]interface{}{{"ok": true}}}},
			},
		},
	}
	server := asyncNRQLServer(t, response, &requests)
	result, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"query": `SELECT 'quoted' FROM Transaction`})
	if err != nil {
		t.Fatalf("auto-detected query failed: %v", err)
	}
	if !strings.Contains(result.RawText, "true") {
		t.Fatalf("unexpected result: %s", result.RawText)
	}
	if requests != 2 {
		t.Fatalf("got %d requests, want account detection plus query", requests)
	}
}

func TestNRQLAsyncQueryAccountDetectionFailure(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"accounts": []interface{}{}}}}, &requests)
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"query": "SELECT 1"})
	if err == nil || !strings.Contains(err.Error(), "no accounts found") {
		t.Fatalf("got error %v, want account detection failure", err)
	}
	if requests != 1 {
		t.Fatalf("got %d requests, want only account detection", requests)
	}
}

func TestNRQLAsyncQueryEscapesGraphQLQueryString(t *testing.T) {
	var graphql string
	var variables map[string]interface{}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		graphql, _ = body["query"].(string)
		variables, _ = body["variables"].(map[string]interface{})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(asyncResponse(map[string]interface{}{"results": []map[string]interface{}{{"ok": true}}}))
	}))
	defer api.Close()
	server := NewServerWithEndpoint("test-key", api.URL)
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"account_id": "123", "query": `SELECT "x", 'y' FROM Transaction`})
	if err != nil {
		t.Fatalf("escaped query failed: %v", err)
	}
	query := `SELECT "x", 'y' FROM Transaction`
	if !strings.Contains(graphql, "nrql(query: $query") || strings.Contains(graphql, query) || variables["query"] != query {
		t.Fatalf("GraphQL query was not preserved as a variable: query=%s variables=%#v", graphql, variables)
	}
}

func TestNRQLAsyncQueryPropagatesGraphQLErrors(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, map[string]interface{}{"errors": []map[string]interface{}{{"message": "bad async query"}}}, &requests)
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{"account_id": "123", "query": "SELECT count(*) FROM Transaction"})
	if err == nil || !strings.Contains(err.Error(), "bad async query") {
		t.Fatalf("got error %v, want GraphQL error", err)
	}
}

func TestNRQLAsyncQueryRejectsInvalidOptionsBeforeNetwork(t *testing.T) {
	requests := 0
	server := asyncNRQLServer(t, asyncResponse(map[string]interface{}{}), &requests)
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{
		"account_id": "123", "query": "SELECT 1",
		"options": map[string]interface{}{"invalid-name": true},
	})
	if err == nil || !strings.Contains(err.Error(), "invalid options field") {
		t.Fatalf("got error %v, want invalid options error", err)
	}
	if requests != 0 {
		t.Fatalf("made %d requests for invalid options", requests)
	}
}

func TestGraphQLInputValueRejectsUnsupportedValues(t *testing.T) {
	for name, value := range map[string]interface{}{
		"unsupported type":   map[string]interface{}{"value": struct{}{}},
		"invalid field name": map[string]interface{}{"bad-name": "value"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := graphqlInputValue(value); err == nil {
				t.Fatal("expected GraphQL input encoding to fail")
			}
		})
	}
}

func TestNRQLQueryProgressHandlesEmptyResult(t *testing.T) {
	server := asyncNRQLServer(t, map[string]interface{}{
		"data": map[string]interface{}{
			"actor": map[string]interface{}{
				"account": map[string]interface{}{
					"nrqlQueryProgress": map[string]interface{}{},
				},
			},
		},
	}, new(int))
	result, err := server.ExecuteTool(context.Background(), "nrql_query_progress", map[string]interface{}{
		"account_id": "123", "query_id": "q-empty",
	})
	if err != nil {
		t.Fatalf("progress query failed: %v", err)
	}
	if result.RawText != "No results found" {
		t.Fatalf("got %q, want empty result message", result.RawText)
	}
}

func TestNRQLAsyncQueryPropagatesNRQLError(t *testing.T) {
	server := asyncNRQLServer(t, asyncResponse(map[string]interface{}{"error": "query timed out"}), new(int))
	_, err := server.ExecuteTool(context.Background(), "nrql_async_query", map[string]interface{}{
		"account_id": "123", "query": "SELECT 1",
	})
	if err == nil || !strings.Contains(err.Error(), "NRQL error: query timed out") {
		t.Fatalf("got error %v, want NRQL error", err)
	}
}

func TestNRQLQueryProgressRejectsMissingResultContainer(t *testing.T) {
	server := asyncNRQLServer(t, map[string]interface{}{
		"data": map[string]interface{}{
			"actor": map[string]interface{}{
				"account": map[string]interface{}{},
			},
		},
	}, new(int))
	_, err := server.ExecuteTool(context.Background(), "nrql_query_progress", map[string]interface{}{
		"account_id": "123", "query_id": "q-1",
	})
	if err == nil || !strings.Contains(err.Error(), "no nrql query progress result") {
		t.Fatalf("got error %v, want missing result error", err)
	}
}
