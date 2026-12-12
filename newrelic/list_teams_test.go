package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func teamServer(t *testing.T, response map[string]interface{}, query func(string)) *Server {
	t.Helper()
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		query(body.Query)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	t.Cleanup(mock.Close)
	return NewServerWithEndpoint("test-key", mock.URL)
}
func teamData(entities interface{}) map[string]interface{} {
	return map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{"entityManagement": map[string]interface{}{"entitySearch": map[string]interface{}{"entities": entities}}}}}
}

func TestListTeamsReturnsCapturedFields(t *testing.T) {
	response := teamData([]map[string]interface{}{{"id": "team-1", "name": "Platform", "description": "Core team", "aliases": []interface{}{"platform"}, "hierarchyLevelId": "level-1", "parentId": "parent-1", "type": "TEAM"}})
	server := teamServer(t, response, func(query string) {
		if !strings.Contains(query, "entitySearch(query: $query)") {
			t.Errorf("default entity query is not bound as a variable: %s", query)
		}
	})
	result, err := server.ExecuteTool(context.Background(), "list_teams", nil)
	if err != nil {
		t.Fatalf("list_teams failed: %v", err)
	}
	for _, want := range []string{"team-1", "Platform", "Core team", "platform", "level-1", "parent-1", "TEAM"} {
		if !contains(result.RawText, want) {
			t.Errorf("expected %q in result: %s", want, result.RawText)
		}
	}
}

func TestListTeamsUsesDirectEntitySearchEntities(t *testing.T) {
	response := map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
		"entityManagement": map[string]interface{}{"entitySearch": map[string]interface{}{
			"entities": []interface{}{map[string]interface{}{"id": "team-2", "name": "Observability", "type": "TEAM"}},
		}},
	}}}
	server := teamServer(t, response, func(query string) {
		if !strings.Contains(query, "entities {") || strings.Contains(query, "results {") {
			t.Errorf("team query does not match EntityManagementEntitySearchResult: %s", query)
		}
	})
	result, err := server.ExecuteTool(context.Background(), "list_teams", nil)
	if err != nil {
		t.Fatalf("list_teams failed: %v", err)
	}
	if !strings.Contains(result.RawText, "Observability") {
		t.Fatalf("direct entitySearch entity was not returned: %s", result.RawText)
	}
}
func TestListTeamsEmptyAndNullResults(t *testing.T) {
	for _, response := range []map[string]interface{}{teamData([]interface{}{}), {"data": map[string]interface{}{"actor": map[string]interface{}{"entityManagement": map[string]interface{}{"entitySearch": nil}}}}} {
		server := teamServer(t, response, func(string) {})
		result, err := server.ExecuteTool(context.Background(), "list_teams", map[string]interface{}{})
		if err != nil {
			t.Fatalf("empty teams failed: %v", err)
		}
		if result.RawText != "No teams found" {
			t.Errorf("unexpected empty result: %q", result.RawText)
		}
	}
}
func TestListTeamsGraphQLError(t *testing.T) {
	server := teamServer(t, map[string]interface{}{"errors": []map[string]interface{}{{"message": "forbidden"}}}, func(string) {})
	_, err := server.ExecuteTool(context.Background(), "list_teams", nil)
	if err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("expected GraphQL error, got %v", err)
	}
}
func TestListTeamsCustomQueryEscapes(t *testing.T) {
	server := teamServer(t, teamData([]interface{}{}), func(query string) {
		if !strings.Contains(query, "entitySearch(query: $query)") {
			t.Errorf("custom query is not bound as a variable: %s", query)
		}
	})
	_, err := server.ExecuteTool(context.Background(), "list_teams", map[string]interface{}{"query": `name = 'A"B'`})
	if err != nil {
		t.Fatalf("custom query failed: %v", err)
	}
}

func TestListTeamsBindsCustomQueryAsVariable(t *testing.T) {
	var captured capturedGraphQLRequest
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(teamData([]interface{}{}))
	}))
	defer api.Close()

	query := `name = 'A"B' AND description = 'C\\D'`
	server := NewServerWithEndpoint("test-key", api.URL)
	if _, err := server.ExecuteTool(context.Background(), "list_teams", map[string]interface{}{"query": query}); err != nil {
		t.Fatalf("list_teams failed: %v", err)
	}
	if !strings.Contains(captured.Query, "query ListTeams($query: String!)") || !strings.Contains(captured.Query, "entitySearch(query: $query)") || strings.Contains(captured.Query, query) {
		t.Fatalf("team query did not isolate caller text in variables: %s", captured.Query)
	}
	if captured.Variables["query"] != query {
		t.Fatalf("query variable = %#v, want exact caller filter %q", captured.Variables["query"], query)
	}
}
func TestListTeamsRejectsNonStringQuery(t *testing.T) {
	server := teamServer(t, teamData([]interface{}{}), func(string) {})
	_, err := server.ExecuteTool(context.Background(), "list_teams", map[string]interface{}{"query": 42})
	if err == nil || !strings.Contains(err.Error(), "query") {
		t.Fatalf("expected malformed query error, got %v", err)
	}
}

func TestListTeamsRejectsBlankQuery(t *testing.T) {
	server := teamServer(t, teamData([]interface{}{}), func(string) {})
	_, err := server.ExecuteTool(context.Background(), "list_teams", map[string]interface{}{"query": "  "})
	if err == nil || !strings.Contains(err.Error(), "blank") {
		t.Fatalf("expected blank query error, got %v", err)
	}
}
