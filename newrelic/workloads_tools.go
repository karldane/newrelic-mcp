package newrelic

import (
	"fmt"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

type ListWorkloadsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListWorkloadsTool) Name() string        { return "list_workloads" }
func (t *ListWorkloadsTool) Description() string { return "List workload entities for an account" }
func (t *ListWorkloadsTool) Title() string       { return "Workload List" }
func (t *ListWorkloadsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
			"limit":      map[string]interface{}{"type": "number", "description": "Maximum results (default 50, capped at 200)", "default": 50},
		},
	}
}
func (t *ListWorkloadsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	limit, err := entitySearchLimit(args, 50)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	workloadQuery := fmt.Sprintf("accountId = %d and type = 'WORKLOAD'", aid)
	gql := `query ListWorkloads($query: String!, $limit: Int!) {
	  actor {
		entitySearch(query: $query, options: {limit: $limit}) {
		  results {
			entities {
			  guid name permalink
			  ... on WorkloadEntityOutline {
				workloadStatus { description statusSource statusValue summary }
			  }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"query": workloadQuery, "limit": limit})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query workloads: %w", err)
	}
	entitySearch, _ := actor["entitySearch"].(map[string]interface{})
	if entitySearch == nil {
		return framework.TextResult("No workloads found"), nil
	}
	searchResults, _ := entitySearch["results"].(map[string]interface{})
	if searchResults == nil {
		return framework.TextResult("No workloads found"), nil
	}
	rawEntities, _ := searchResults["entities"].([]interface{})
	entities := make([]map[string]interface{}, 0, len(rawEntities))
	for _, rawEntity := range rawEntities {
		if entity, ok := rawEntity.(map[string]interface{}); ok {
			entities = append(entities, entity)
		}
	}
	if len(entities) == 0 {
		return framework.TextResult("No workloads found"), nil
	}
	return framework.TextResult(formatResults(entities)), nil
}
func (t *ListWorkloadsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *ListWorkloadsTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entities": map[string]interface{}{
				"type":        "array",
				"description": "Workload entities returned by entitySearch",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"guid":      map[string]interface{}{"type": "string"},
						"name":      map[string]interface{}{"type": "string"},
						"permalink": map[string]interface{}{"type": "string"},
						"workloadStatus": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
							"description":  map[string]interface{}{"type": "string"},
							"statusSource": map[string]interface{}{"type": "string"},
							"statusValue":  map[string]interface{}{"type": "string"},
							"summary":      map[string]interface{}{"type": "string"},
						}},
					},
				},
			},
		},
	}
}

type GetWorkloadTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetWorkloadTool) Name() string        { return "get_workload" }
func (t *GetWorkloadTool) Description() string { return "Get a workload by GUID" }
func (t *GetWorkloadTool) Title() string       { return "Workload Details" }
func (t *GetWorkloadTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workload_guid": map[string]interface{}{"type": "string", "description": "Workload GUID"},
		},
		Required: []string{"workload_guid"},
	}
}
func (t *GetWorkloadTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	workloadGUID, _ := args["workload_guid"].(string)
	if workloadGUID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: workload_guid")
	}
	gql := `query GetWorkload($guid: EntityGuid!) {
	  actor {
		entity(guid: $guid) {
		  guid
		  name
		  ... on WorkloadEntity {
			workloadStatus { description statusSource statusValue summary }
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": workloadGUID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query workload: %w", err)
	}
	entity, _ := actor["entity"].(map[string]interface{})
	if entity == nil {
		return framework.TextResult(fmt.Sprintf("Workload '%s' not found", workloadGUID)), nil
	}
	return framework.TextResult(formatSingleResult(entity)), nil
}
func (t *GetWorkloadTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *GetWorkloadTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entity": map[string]interface{}{
				"type":        "object",
				"description": "Workload entity details",
				"properties": map[string]interface{}{
					"guid": map[string]interface{}{
						"type":        "string",
						"description": "Unique identifier for the workload entity",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the workload",
					},
					"workloadStatus": map[string]interface{}{
						"type":        "object",
						"description": "Current workload status",
						"properties": map[string]interface{}{
							"description": map[string]interface{}{
								"type": "string",
							},
							"statusSource": map[string]interface{}{
								"type": "string",
							},
							"statusValue": map[string]interface{}{
								"type":        "string",
								"description": "Current operational status of the workload",
							},
							"summary": map[string]interface{}{
								"type": "string",
							},
						},
					},
				},
			},
		},
	}
}
