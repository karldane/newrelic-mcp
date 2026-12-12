package newrelic

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

var serviceLevelEventQueryPattern = regexp.MustCompile(`(?i)^\s*SELECT\s+count\(\*\)\s+FROM\s+([A-Za-z_][A-Za-z0-9_]*)\s*(?:WHERE\s+(.+?))?\s*;?\s*$`)

func serviceLevelEventInput(query string) (map[string]interface{}, error) {
	matches := serviceLevelEventQueryPattern.FindStringSubmatch(strings.TrimSpace(query))
	if len(matches) != 3 {
		return nil, fmt.Errorf("event query must use SELECT count(*) FROM <event> with an optional WHERE clause")
	}
	input := map[string]interface{}{"from": matches[1]}
	if where := strings.TrimSpace(matches[2]); where != "" {
		input["where"] = where
	}
	return input, nil
}

func serviceLevelWindow(value string) (int, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "", "WEEK":
		return 7, nil
	case "MONTH":
		return 30, nil
	default:
		return 0, fmt.Errorf("time_window must be WEEK or MONTH")
	}
}

type ListServiceLevelsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListServiceLevelsTool) Name() string        { return "list_service_levels" }
func (t *ListServiceLevelsTool) Description() string { return "List service levels for an entity" }
func (t *ListServiceLevelsTool) Title() string       { return "Service Levels" }
func (t *ListServiceLevelsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entity_guid": map[string]interface{}{"type": "string", "description": "Entity GUID"},
		},
		Required: []string{"entity_guid"},
	}
}
func (t *ListServiceLevelsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	entityGUID, _ := args["entity_guid"].(string)
	if entityGUID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: entity_guid")
	}
	gql := `query ListServiceLevels($guid: EntityGuid!) {
	  actor {
		entity(guid: $guid) {
		  guid
		  serviceLevel {
			indicators {
				id
				name
				description
				objectives {
				  name
				  description
				  target
				  timeWindow { rolling { count unit } }
				}
			  }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": entityGUID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query service levels: %w", err)
	}
	entity, _ := actor["entity"].(map[string]interface{})
	if entity == nil {
		return framework.TextResult(fmt.Sprintf("Entity '%s' not found", entityGUID)), nil
	}
	sl, _ := entity["serviceLevel"].(map[string]interface{})
	if sl == nil {
		return framework.TextResult("No service levels found"), nil
	}
	rawIndicators, _ := sl["indicators"].([]interface{})
	var indicators []map[string]interface{}
	for _, i := range rawIndicators {
		if m, ok := i.(map[string]interface{}); ok {
			indicators = append(indicators, m)
		}
	}
	if len(indicators) == 0 {
		return framework.TextResult("No service levels found"), nil
	}
	return framework.TextResult(formatResults(indicators)), nil
}
func (t *ListServiceLevelsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *ListServiceLevelsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"indicators": map[string]interface{}{
				"type":        "array",
				"description": "List of service level indicators for the entity",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Unique identifier for the service level indicator",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Name of the service level indicator",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description of the service level indicator",
						},
						"objectives": map[string]interface{}{
							"type":        "array",
							"description": "SLO objectives for the service level indicator",
							"items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
								"name":        map[string]interface{}{"type": "string"},
								"description": map[string]interface{}{"type": "string"},
								"target":      map[string]interface{}{"type": "number"},
								"timeWindow": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
									"rolling": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
										"count": map[string]interface{}{"type": "integer"},
										"unit":  map[string]interface{}{"type": "string"},
									}},
								}},
							}},
						},
					},
				},
			},
		},
	}
	return &schema
}

type CreateServiceLevelTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateServiceLevelTool) Name() string { return "create_service_level" }
func (t *CreateServiceLevelTool) Description() string {
	return "Create a service level indicator with SLO (requires --write-enabled)"
}
func (t *CreateServiceLevelTool) Title() string { return "Create Service Level" }
func (t *CreateServiceLevelTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entity_guid":  map[string]interface{}{"type": "string", "description": "Entity GUID"},
			"name":         map[string]interface{}{"type": "string", "description": "SLI name"},
			"description":  map[string]interface{}{"type": "string", "description": "SLI description (optional)"},
			"valid_events": map[string]interface{}{"type": "string", "description": "NRQL for valid events"},
			"good_events":  map[string]interface{}{"type": "string", "description": "NRQL for good events"},
			"target":       map[string]interface{}{"type": "number", "description": "SLO target percentage (e.g. 99.9)"},
			"time_window":  map[string]interface{}{"type": "string", "description": "WEEK or MONTH", "default": "WEEK"},
			"account_id":   map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"entity_guid", "name", "valid_events", "good_events", "target"},
	}
}
func (t *CreateServiceLevelTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	entityGUID, _ := args["entity_guid"].(string)
	name, _ := args["name"].(string)
	validEvents, _ := args["valid_events"].(string)
	goodEvents, _ := args["good_events"].(string)
	target, _ := args["target"].(float64)
	if strings.TrimSpace(entityGUID) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(validEvents) == "" || strings.TrimSpace(goodEvents) == "" || target <= 0 || target > 100 {
		return framework.TextResult(""), fmt.Errorf("entity_guid, name, valid_events, good_events, and target are required")
	}
	validInput, err := serviceLevelEventInput(validEvents)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("invalid valid_events: %w", err)
	}
	goodInput, err := serviceLevelEventInput(goodEvents)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("invalid good_events: %w", err)
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	timeWindow, _ := args["time_window"].(string)
	windowCount, err := serviceLevelWindow(timeWindow)
	if err != nil {
		return framework.TextResult(""), err
	}
	indicator := map[string]interface{}{
		"name":   strings.TrimSpace(name),
		"events": map[string]interface{}{"accountId": aid, "validEvents": validInput, "goodEvents": goodInput},
		"objectives": []interface{}{map[string]interface{}{
			"target": target, "timeWindow": map[string]interface{}{"rolling": map[string]interface{}{"count": windowCount, "unit": "DAY"}},
		}},
	}
	if description, ok := args["description"].(string); ok && strings.TrimSpace(description) != "" {
		indicator["description"] = description
	}
	gql := `mutation CreateServiceLevel($entityGuid: EntityGuid!, $indicator: ServiceLevelIndicatorCreateInput!) {
	  serviceLevelCreate(entityGuid: $entityGuid, indicator: $indicator) { id name }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"entityGuid": strings.TrimSpace(entityGUID), "indicator": indicator})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to create service level: %w", err)
	}
	result, _ := data["serviceLevelCreate"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	id, _ := result["id"].(string)
	if id == "" {
		return framework.TextResult(""), fmt.Errorf("service level creation returned no indicator ID")
	}
	return framework.TextResult(fmt.Sprintf("Created service level: %s (ID: %s)", name, id)), nil
}
func (t *CreateServiceLevelTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *CreateServiceLevelTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"indicator": map[string]interface{}{
				"type":        "object",
				"description": "The created service level indicator",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Unique identifier for the created SLI",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the created SLI",
					},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "Any errors that occurred during creation",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"type": map[string]interface{}{
							"type":        "string",
							"description": "Error type",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Error description",
						},
					},
				},
			},
		},
	}
	return &schema
}

type UpdateServiceLevelTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateServiceLevelTool) Name() string { return "update_service_level" }
func (t *UpdateServiceLevelTool) Description() string {
	return "Update a service level SLO target (requires --write-enabled)"
}
func (t *UpdateServiceLevelTool) Title() string { return "Update Service Level" }
func (t *UpdateServiceLevelTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entity_guid": map[string]interface{}{"type": "string", "description": "Entity GUID that owns the SLI"},
			"sli_id":      map[string]interface{}{"type": "string", "description": "SLI ID"},
			"target":      map[string]interface{}{"type": "number", "description": "New SLO target percentage"},
			"time_window": map[string]interface{}{"type": "string", "description": "Optional WEEK or MONTH objective selector; required when the SLI has multiple rolling objectives"},
		},
		Required: []string{"entity_guid", "sli_id", "target"},
	}
}
func (t *UpdateServiceLevelTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	entityGUID, _ := args["entity_guid"].(string)
	sliID, _ := args["sli_id"].(string)
	target, _ := args["target"].(float64)
	if strings.TrimSpace(entityGUID) == "" || strings.TrimSpace(sliID) == "" || target <= 0 || target > 100 {
		return framework.TextResult(""), fmt.Errorf("entity_guid, sli_id, and a valid target are required")
	}
	entityGUID, sliID = strings.TrimSpace(entityGUID), strings.TrimSpace(sliID)
	requestedWindow, _ := args["time_window"].(string)
	windowCount := 0
	if strings.TrimSpace(requestedWindow) != "" {
		var err error
		windowCount, err = serviceLevelWindow(requestedWindow)
		if err != nil {
			return framework.TextResult(""), err
		}
	}
	readQuery := `query ReadServiceLevelForUpdate($guid: EntityGuid!) {
	  actor {
		entity(guid: $guid) {
		  serviceLevel {
			indicators {
			  id
			  objectives { name description target timeWindow { rolling { count unit } } }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, readQuery, map[string]interface{}{"guid": entityGUID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query service level: %w", err)
	}
	entity, _ := actor["entity"].(map[string]interface{})
	serviceLevel, _ := entity["serviceLevel"].(map[string]interface{})
	indicators, _ := serviceLevel["indicators"].([]interface{})
	var existing map[string]interface{}
	for _, rawIndicator := range indicators {
		indicator, _ := rawIndicator.(map[string]interface{})
		if indicator["id"] == sliID {
			existing = indicator
			break
		}
	}
	if existing == nil {
		return framework.TextResult(""), fmt.Errorf("service level %q was not found on entity %q", sliID, entityGUID)
	}
	objectives, _ := existing["objectives"].([]interface{})
	if len(objectives) == 0 {
		return framework.TextResult(""), fmt.Errorf("service level %q has no objectives to update", sliID)
	}
	selected := -1
	if windowCount == 0 && len(objectives) == 1 {
		selected = 0
	} else if windowCount == 0 {
		return framework.TextResult(""), fmt.Errorf("time_window is required when the SLI has multiple objectives")
	} else {
		for i, rawObjective := range objectives {
			objective, _ := rawObjective.(map[string]interface{})
			count, unit, ok := serviceLevelObjectiveRollingWindow(objective)
			if ok && count == windowCount && unit == "DAY" {
				if selected >= 0 {
					return framework.TextResult(""), fmt.Errorf("time_window %q matches multiple objectives", requestedWindow)
				}
				selected = i
			}
		}
		if selected < 0 {
			return framework.TextResult(""), fmt.Errorf("service level %q has no objective matching time_window %q", sliID, requestedWindow)
		}
	}
	updatedObjectives := make([]interface{}, 0, len(objectives))
	for i, rawObjective := range objectives {
		objective, _ := rawObjective.(map[string]interface{})
		input := make(map[string]interface{}, 4)
		for _, field := range []string{"name", "description", "target", "timeWindow"} {
			if value, exists := objective[field]; exists {
				input[field] = value
			}
		}
		if input["target"] == nil || input["timeWindow"] == nil {
			return framework.TextResult(""), fmt.Errorf("service level %q contains an objective missing target or timeWindow", sliID)
		}
		if i == selected {
			input["target"] = target
		}
		updatedObjectives = append(updatedObjectives, input)
	}
	indicatorInput := map[string]interface{}{"objectives": updatedObjectives}
	gql := `mutation UpdateServiceLevel($guid: EntityGuid!, $id: ID!, $indicator: ServiceLevelIndicatorUpdateInput!) {
	  serviceLevelUpdate(guid: $guid, id: $id, indicator: $indicator) { id name }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": entityGUID, "id": sliID, "indicator": indicatorInput})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to update service level: %w", err)
	}
	result, _ := data["serviceLevelUpdate"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	id, _ := result["id"].(string)
	if id == "" {
		return framework.TextResult(""), fmt.Errorf("service level update returned no indicator ID")
	}
	return framework.TextResult(fmt.Sprintf("Updated service level: %s", id)), nil
}

func serviceLevelObjectiveRollingWindow(objective map[string]interface{}) (int, string, bool) {
	timeWindow, _ := objective["timeWindow"].(map[string]interface{})
	rolling, _ := timeWindow["rolling"].(map[string]interface{})
	unit, _ := rolling["unit"].(string)
	var count int
	switch value := rolling["count"].(type) {
	case float64:
		count = int(value)
		if float64(count) != value {
			return 0, "", false
		}
	case int:
		count = value
	default:
		return 0, "", false
	}
	return count, strings.ToUpper(unit), count > 0 && unit != ""
}
func (t *UpdateServiceLevelTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *UpdateServiceLevelTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"indicator": map[string]interface{}{
				"type":        "object",
				"description": "The updated service level indicator",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Unique identifier for the updated SLI",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the updated SLI",
					},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "Any errors that occurred during update",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"type": map[string]interface{}{
							"type":        "string",
							"description": "Error type",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Error description",
						},
					},
				},
			},
		},
	}
	return &schema
}
