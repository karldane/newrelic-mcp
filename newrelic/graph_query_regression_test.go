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
