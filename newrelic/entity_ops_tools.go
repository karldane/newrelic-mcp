package newrelic

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

const entitySearchMaximumLimit = 200

func entitySearchLimit(args map[string]interface{}, defaultLimit int) (int, error) {
	raw, exists := args["limit"]
	if !exists || raw == nil {
		return defaultLimit, nil
	}
	var limit float64
	switch value := raw.(type) {
	case float64:
		limit = value
	case int:
		limit = float64(value)
	case int64:
		limit = float64(value)
	default:
		return 0, fmt.Errorf("limit must be a positive integer")
	}
	if math.IsNaN(limit) || math.IsInf(limit, 0) || limit < 1 || math.Trunc(limit) != limit {
		return 0, fmt.Errorf("limit must be a positive integer")
	}
	if limit > entitySearchMaximumLimit {
		return entitySearchMaximumLimit, nil
	}
	return int(limit), nil
}

func resolveEntitySearchAccountID(ctx framework.CallContext, client *Client, providedID string) (string, error) {
	accountID, err := client.getOrDetectAccountID(ctx, providedID)
	if err != nil {
		return "", err
	}
	parsed, err := strconv.ParseUint(accountID, 10, 64)
	if err != nil || parsed == 0 {
		return "", fmt.Errorf("invalid account_id: must be a positive decimal integer")
	}
	return strconv.FormatUint(parsed, 10), nil
}

func resolveAccountIDInt32(ctx framework.CallContext, client *Client, providedID string) (int64, error) {
	accountID, err := resolveEntitySearchAccountID(ctx, client, providedID)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseInt(accountID, 10, 32)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid account_id: must be a positive 32-bit integer")
	}
	return parsed, nil
}

func scopedEntitySearchQuery(filter, accountID string) string {
	return filter + " AND accountId = " + accountID
}

type SearchEntitiesTool struct {
	framework.BaseTool
	client *Client
}

func (t *SearchEntitiesTool) Name() string        { return "search_entities" }
func (t *SearchEntitiesTool) Description() string { return "Search entities with freeform NRQL query" }
func (t *SearchEntitiesTool) Title() string       { return "Entity Search" }
func (t *SearchEntitiesTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"query": map[string]interface{}{"type": "string", "description": "Entity search query (e.g. name = 'My App')"},
			"limit": map[string]interface{}{"type": "number", "description": "Max results (default 50, capped at 200)", "default": 50},
		},
		Required: []string{"query"},
	}
}
func (t *SearchEntitiesTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query, _ := args["query"].(string)
	if strings.TrimSpace(query) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: query")
	}
	query = strings.TrimSpace(query)
	limit, err := entitySearchLimit(args, 50)
	if err != nil {
		return framework.TextResult(""), err
	}
	gql := `query SearchEntities($query: String!, $limit: Int!) {
	  actor {
		entitySearch(query: $query, options: {limit: $limit}) {
		  results {
			entities {
			  guid
			  name
			  entityType
			  reporting
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"query": query, "limit": limit})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to search entities: %w", err)
	}
	entitySearch, _ := actor["entitySearch"].(map[string]interface{})
	if entitySearch == nil {
		return framework.TextResult("No entities found"), nil
	}
	results, _ := entitySearch["results"].(map[string]interface{})
	if results == nil {
		return framework.TextResult("No entities found"), nil
	}
	rawEntities, _ := results["entities"].([]interface{})
	var entities []map[string]interface{}
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			entities = append(entities, m)
		}
	}
	if len(entities) == 0 {
		return framework.TextResult("No entities found"), nil
	}
	return framework.TextResult(formatResults(entities)), nil
}
func (t *SearchEntitiesTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(3),
		framework.WithPII(false),
	)
}
func (t *SearchEntitiesTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entities": map[string]interface{}{
				"type":        "array",
				"description": "List of entities matching the search query",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"guid": map[string]interface{}{
							"type":        "string",
							"description": "Unique identifier for the entity",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Name of the entity",
						},
						"entityType": map[string]interface{}{
							"type":        "string",
							"description": "Type of the entity (e.g., APPLICATION, HOST)",
						},
						"reporting": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the entity is currently reporting data",
						},
					},
				},
			},
		},
	}
	return &schema
}

type DeleteEntityTool struct {
	framework.BaseTool
	client *Client
}

func (t *DeleteEntityTool) Name() string { return "delete_entity" }
func (t *DeleteEntityTool) Description() string {
	return "Delete entities by GUID (requires --write-enabled)"
}
func (t *DeleteEntityTool) Title() string { return "Delete Entity" }
func (t *DeleteEntityTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"guids":        map[string]interface{}{"type": "string", "description": "Comma-separated entity GUIDs to delete"},
			"force_delete": map[string]interface{}{"type": "boolean", "description": "Explicitly force deletion instead of relying on the API default"},
		},
		Required:             []string{"guids", "force_delete"},
		AdditionalProperties: false,
	}
}
func (t *DeleteEntityTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	guids, _ := args["guids"].(string)
	if strings.TrimSpace(guids) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: guids")
	}
	forceDelete, ok := args["force_delete"].(bool)
	if !ok {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: force_delete")
	}
	parts := strings.Split(guids, ",")
	cleanGUIDs := make([]string, 0, len(parts))
	for _, p := range parts {
		guid := strings.TrimSpace(p)
		if guid == "" {
			return framework.TextResult(""), fmt.Errorf("guids must not contain empty values")
		}
		cleanGUIDs = append(cleanGUIDs, guid)
	}
	gql := `mutation DeleteEntities($guids: [EntityGuid!]!, $forceDelete: Boolean!) {
	  entityDelete(guids: $guids, forceDelete: $forceDelete) {
		deletedEntities
		failures {
		  guid
		  message
		  type
		}
	  }
	}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"guids": cleanGUIDs, "forceDelete": forceDelete,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to delete entities: %w", err)
	}
	result, _ := data["entityDelete"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	deleted, _ := result["deletedEntities"].([]interface{})
	failures, _ := result["failures"].([]interface{})
	if len(failures) > 0 {
		failureRows := make([]map[string]interface{}, 0, len(failures))
		for _, failure := range failures {
			if row, ok := failure.(map[string]interface{}); ok {
				failureRows = append(failureRows, row)
			}
		}
		return framework.TextResult(formatResults(failureRows)), fmt.Errorf("entity delete partially failed: %s", formatResults(failureRows))
	}
	if len(deleted) == 0 {
		return framework.TextResult("No entities were deleted"), nil
	}
	return framework.TextResult(fmt.Sprintf("Deleted entities: %s", formatValue(deleted))), nil
}
func (t *DeleteEntityTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskHigh),
		framework.WithImpact(framework.ImpactDelete),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(true),
	)
}
func (t *DeleteEntityTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"deletedEntities": map[string]interface{}{
				"type":        "array",
				"description": "List of entity GUIDs that were successfully deleted",
				"items": map[string]interface{}{
					"type": "string",
				},
			},
			"failures": map[string]interface{}{
				"type":        "array",
				"description": "Per-entity deletion failures",
				"items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"guid":    map[string]interface{}{"type": "string"},
					"message": map[string]interface{}{"type": "string"},
					"type":    map[string]interface{}{"type": "string"},
				}},
			},
			"message": map[string]interface{}{
				"type":        "string",
				"description": "Confirmation message indicating which entities were deleted",
			},
		},
	}
	return &schema
}
