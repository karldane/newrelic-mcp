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
