package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestActorGraphQueryNoActor(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{}})
	}))
	defer mockNR.Close()

	client := NewClientWithEndpoint("test-key", mockNR.URL)
	_, err := client.actorGraphQuery(context.Background(), "{ actor { id } }")
	if err == nil || err.Error() != "no actor in response" {
		t.Fatalf("got error %v, want missing actor error", err)
	}
}

func TestActorAndRawGraphQueryWithVariables(t *testing.T) {
	requests := 0
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		if got := request.Variables["value"]; got != `quoted "value"` {
			t.Errorf("variables.value = %#v, want preserved GraphQL variable", got)
		}
		requests++
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(request.Query, "actor") {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"marker": "actor-result"}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"myMutation": map[string]interface{}{"id": "mutation-result"}}})
	}))
	defer mockNR.Close()

	client := NewClientWithEndpoint("test-key", mockNR.URL)
	variables := map[string]interface{}{"value": `quoted "value"`}
	actor, err := client.actorGraphQueryWithVariables(context.Background(), `query($value: String!) { actor { marker(value: $value) } }`, variables)
	if err != nil || actor["marker"] != "actor-result" {
		t.Fatalf("actorGraphQueryWithVariables result = %#v, err=%v", actor, err)
	}
	mutation, err := client.rawGraphQueryWithVariables(context.Background(), `mutation($value: String!) { myMutation(value: $value) { id } }`, variables)
	mutationResult, _ := mutation["myMutation"].(map[string]interface{})
	if err != nil || mutationResult["id"] != "mutation-result" {
		t.Fatalf("rawGraphQueryWithVariables result = %#v, err=%v", mutation, err)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}
}

func TestExecuteNRQLWithVariables(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"account": map[string]interface{}{"nrql": map[string]interface{}{"results": []interface{}{map[string]interface{}{"count": float64(4)}}}}},
		}})
	}))
	defer mockNR.Close()

	client := NewClientWithEndpoint("test-key", mockNR.URL)
	query := `SELECT count(*) FROM Transaction WHERE name = "quoted"`
	results, err := client.executeNRQLWithVariables(context.Background(), "12345", query)
	if err != nil {
		t.Fatalf("executeNRQLWithVariables failed: %v", err)
	}
	if len(results) != 1 || results[0]["count"] != float64(4) {
		t.Fatalf("NRQL results = %#v, want one count row", results)
	}
	if !contains(captured.Query, "nrql(query: $query") || contains(captured.Query, query) {
		t.Fatalf("NRQL query text was not bound as a variable: %s", captured.Query)
	}
	if captured.Variables["query"] != query || captured.Variables["accountId"] != float64(12345) {
		t.Fatalf("GraphQL variables = %#v, want query and numeric account ID", captured.Variables)
	}
}

func TestExecuteNRQLUsesGraphQLVariables(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"account": map[string]interface{}{"nrql": map[string]interface{}{"results": []interface{}{map[string]interface{}{"count": float64(8)}}}}},
		}})
	}))
	defer mockNR.Close()

	client := NewClientWithEndpoint("test-key", mockNR.URL)
	query := `SELECT count(*) FROM Transaction WHERE name = "quoted"`
	if _, err := client.executeNRQL(context.Background(), "12345", query); err != nil {
		t.Fatalf("executeNRQL failed: %v", err)
	}
	if !contains(captured.Query, "account(id: $accountId)") || !contains(captured.Query, "nrql(query: $query") || contains(captured.Query, query) {
		t.Fatalf("NRQL GraphQL document interpolates user input: %s", captured.Query)
	}
	if captured.Variables["query"] != query || captured.Variables["accountId"] != float64(12345) {
		t.Fatalf("variables = %#v, want query and numeric account ID", captured.Variables)
	}
}

func TestRawGraphQueryRejectsPartialDataWithGraphQLErrors(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data":   map[string]interface{}{"myMutation": map[string]interface{}{"id": "created"}},
			"errors": []map[string]string{{"message": "secondary field failed"}},
		})
	}))
	defer mockNR.Close()

	client := NewClientWithEndpoint("test-key", mockNR.URL)
	_, err := client.rawGraphQuery(context.Background(), "mutation { myMutation { id } }")
	if err == nil || !strings.Contains(err.Error(), "mutation outcome is uncertain") {
		t.Fatalf("got error %v, want uncertain mutation outcome", err)
	}
}
