package newrelic

import (
	"fmt"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

type ListTeamsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListTeamsTool) Name() string        { return "list_teams" }
func (t *ListTeamsTool) Description() string { return "List New Relic teams" }
func (t *ListTeamsTool) Title() string       { return "Teams" }
func (t *ListTeamsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"query": map[string]interface{}{"type": "string", "description": "Entity search query (defaults to type = 'TEAM')"},
	}}
}

func (t *ListTeamsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query := "type = 'TEAM'"
	if raw, ok := args["query"]; ok {
		var valid bool
		query, valid = raw.(string)
		if !valid {
			return framework.TextResult(""), fmt.Errorf("query must be a string")
		}
		if strings.TrimSpace(query) == "" {
			return framework.TextResult(""), fmt.Errorf("query must not be blank")
		}
	}
	// escapeString applies NRQL escaping; the additional GraphQL escaping protects
	// the enclosing quoted GraphQL argument.
	safeQuery := strings.ReplaceAll(escapeString(query), `\`, `\\`)
	safeQuery = strings.ReplaceAll(safeQuery, `"`, `\"`)
	gql := fmt.Sprintf(`{
  actor {
    entityManagement {
      entitySearch(query: "%s") {
        results {
          entities {
            ... on EntityManagementTeamEntity {
              id
              name
              description
              aliases
              hierarchyLevelId
              parentId
              type
            }
          }
        }
      }
    }
  }
}`, safeQuery)
	actor, err := t.client.actorGraphQuery(ctx, gql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query teams: %w", err)
	}
	management, _ := actor["entityManagement"].(map[string]interface{})
	search, _ := management["entitySearch"].(map[string]interface{})
	results, _ := search["results"].(map[string]interface{})
	raw, _ := results["entities"].([]interface{})
	var teams []map[string]interface{}
	for _, item := range raw {
		if team, ok := item.(map[string]interface{}); ok {
			teams = append(teams, team)
		}
	}
	if len(teams) == 0 {
		return framework.TextResult("No teams found"), nil
	}
	return framework.TextResult(formatResults(teams)), nil
}

func (t *ListTeamsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"teams": map[string]interface{}{"type": "array", "description": "List of teams", "items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
			"id": map[string]interface{}{"type": "string"}, "name": map[string]interface{}{"type": "string"}, "description": map[string]interface{}{"type": "string"},
			"aliases": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}}, "hierarchyLevelId": map[string]interface{}{"type": "string"},
			"parentId": map[string]interface{}{"type": "string"}, "type": map[string]interface{}{"type": "string"},
		}}},
	}}
	return &schema
}

func (t *ListTeamsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(framework.WithRisk(framework.RiskLow), framework.WithImpact(framework.ImpactRead), framework.WithResourceCost(2), framework.WithPII(false))
}
