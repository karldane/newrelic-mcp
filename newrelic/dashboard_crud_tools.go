package newrelic

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

const maxDashboardNRQLQueries = 50

var dashboardSinceClausePattern = regexp.MustCompile(`(?i)^SINCE\s+[1-9][0-9]*\s+(minutes?|hours?|days?|weeks?)\s+ago\b`)

const dashboardReadForUpdateQuery = `query ReadDashboardForUpdate($guid: EntityGuid!) {
	actor {
		entity(guid: $guid) {
			... on DashboardEntity {
				guid accountId name description permissions
				pages {
					guid name description
					widgets {
						id description title
						visualization { id }
						layout { column row height width }
						link { url }
						linkedEntities { guid }
						rawConfiguration
					}
				}
				variables {
					name title type isMultiSelection replacementStrategy
					defaultValue { string }
					defaultValues { value { string } }
					items { title value }
					nrqlQuery { accountIds query }
					options { excluded ignoreTimeRange showApplyAction hiddenOnVariablesBar }
				}
			}
		}
	}
}`

func readDashboardForUpdate(ctx framework.CallContext, client *Client, guid string) (map[string]interface{}, error) {
	actor, err := client.actorGraphQueryWithVariables(ctx, dashboardReadForUpdateQuery, map[string]interface{}{"guid": guid})
	if err != nil {
		return nil, fmt.Errorf("failed to query dashboard: %w", err)
	}
	dashboard, _ := actor["entity"].(map[string]interface{})
	return dashboard, nil
}

func dashboardInputFromEntity(entity map[string]interface{}) (map[string]interface{}, error) {
	name, _ := entity["name"].(string)
	permissions, _ := entity["permissions"].(string)
	if name == "" || permissions == "" {
		return nil, fmt.Errorf("dashboard response is missing required name or permissions")
	}
	input := map[string]interface{}{"name": name, "permissions": permissions}
	if value, exists := entity["description"]; exists {
		input["description"] = value
	}
	pages, ok := entity["pages"].([]interface{})
	if !ok || len(pages) == 0 {
		return nil, fmt.Errorf("dashboard response has no pages to preserve")
	}
	pageInputs := make([]interface{}, 0, len(pages))
	for _, rawPage := range pages {
		page, ok := rawPage.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("dashboard response contains an invalid page")
		}
		pageInput := dashboardInputFields(page, "guid", "name", "description")
		pageName, _ := pageInput["name"].(string)
		if pageName == "" {
			return nil, fmt.Errorf("dashboard response contains a page without a name")
		}
		rawWidgets, ok := page["widgets"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("dashboard page %q has no widget list to preserve", pageName)
		}
		widgetInputs := make([]interface{}, 0, len(rawWidgets))
		for _, rawWidget := range rawWidgets {
			widget, ok := rawWidget.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("dashboard page %q contains an invalid widget", pageName)
			}
			widgetInput := dashboardInputFields(widget, "id", "description", "title", "visualization", "layout", "link", "rawConfiguration")
			if linkedEntities, ok := widget["linkedEntities"].([]interface{}); ok {
				linkedGUIDs := make([]interface{}, 0, len(linkedEntities))
				for _, rawEntity := range linkedEntities {
					linkedEntity, ok := rawEntity.(map[string]interface{})
					if !ok {
						return nil, fmt.Errorf("dashboard widget %q contains an invalid linked entity", widget["id"])
					}
					if linkedGUID, ok := linkedEntity["guid"].(string); ok && linkedGUID != "" {
						linkedGUIDs = append(linkedGUIDs, linkedGUID)
					}
				}
				widgetInput["linkedEntityGuids"] = linkedGUIDs
			}
			widgetInputs = append(widgetInputs, widgetInput)
		}
		pageInput["widgets"] = widgetInputs
		pageInputs = append(pageInputs, pageInput)
	}
	input["pages"] = pageInputs
	if rawVariables, ok := entity["variables"].([]interface{}); ok {
		variableInputs := make([]interface{}, 0, len(rawVariables))
		for _, rawVariable := range rawVariables {
			variable, ok := rawVariable.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("dashboard response contains an invalid variable")
			}
			variableInput := dashboardInputFields(variable, "name", "title", "type", "isMultiSelection", "replacementStrategy", "defaultValue", "defaultValues", "items", "nrqlQuery", "options")
			if variableInput["name"] == nil || variableInput["type"] == nil {
				return nil, fmt.Errorf("dashboard response contains a variable missing name or type")
			}
			variableInputs = append(variableInputs, variableInput)
		}
		input["variables"] = variableInputs
	} else {
		input["variables"] = []interface{}{}
	}
	return input, nil
}

func dashboardInputFields(source map[string]interface{}, fields ...string) map[string]interface{} {
	result := make(map[string]interface{}, len(fields))
	for _, field := range fields {
		if value, exists := source[field]; exists {
			result[field] = value
		}
	}
	return result
}

type dashboardNRQLRequest struct {
	pageName          string
	widgetID          string
	widgetName        string
	accountID         string
	query             string
	unsupportedReason string
}

func dashboardAccountID(value interface{}) (string, error) {
	switch accountID := value.(type) {
	case float64:
		if math.IsNaN(accountID) || math.IsInf(accountID, 0) || accountID < 1 || math.Trunc(accountID) != accountID || accountID > math.MaxInt32 {
			return "", fmt.Errorf("account ID must be a positive 32-bit integer")
		}
		return strconv.FormatInt(int64(accountID), 10), nil
	case int:
		if accountID < 1 || accountID > math.MaxInt32 {
			return "", fmt.Errorf("account ID must be a positive 32-bit integer")
		}
		return strconv.Itoa(accountID), nil
	case string:
		parsed, err := strconv.ParseInt(accountID, 10, 32)
		if err != nil || parsed <= 0 {
			return "", fmt.Errorf("account ID must be a positive 32-bit integer")
		}
		return strconv.FormatInt(parsed, 10), nil
	default:
		return "", fmt.Errorf("account ID must be a positive 32-bit integer")
	}
}

func updateDashboardWithVariables(ctx framework.CallContext, client *Client, guid string, dashboard map[string]interface{}) (map[string]interface{}, error) {
	gql := `mutation UpdateDashboard($guid: EntityGuid!, $dashboard: DashboardInput!) {
	  dashboardUpdate(guid: $guid, dashboard: $dashboard) {
	    entityResult { guid name }
	    errors { type description }
	  }
}`
	data, err := client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": guid, "dashboard": dashboard})
	if err != nil {
		return nil, err
	}
	result, _ := data["dashboardUpdate"].(map[string]interface{})
	if result == nil {
		return nil, fmt.Errorf("unexpected dashboard update response")
	}
	errors, _ := result["errors"].([]interface{})
	if len(errors) > 0 {
		messages := make([]string, 0, len(errors))
		for _, rawError := range errors {
			if apiError, ok := rawError.(map[string]interface{}); ok {
				if message, ok := apiError["description"].(string); ok && message != "" {
					messages = append(messages, message)
				}
			}
		}
		return nil, fmt.Errorf("dashboard update failed: %s", strings.Join(messages, "; "))
	}
	entityResult, _ := result["entityResult"].(map[string]interface{})
	confirmedGUID, _ := entityResult["guid"].(string)
	if confirmedGUID != guid {
		return nil, fmt.Errorf("dashboard update response did not confirm dashboard %q", guid)
	}
	return result, nil
}

func dashboardDuration(query, duration string) (string, error) {
	duration, err := telemetryDuration(duration, "")
	if err != nil {
		return "", err
	}
	position, found, err := dashboardSincePosition(query)
	if err != nil {
		return "", err
	}
	if found {
		match := dashboardSinceClausePattern.FindStringIndex(query[position:])
		if match == nil {
			return "", fmt.Errorf("widget NRQL has an unsupported SINCE clause")
		}
		end := position + match[1]
		return query[:position] + "SINCE " + duration + " ago" + query[end:], nil
	}
	return strings.TrimSpace(query) + " SINCE " + duration + " ago", nil
}

func dashboardSincePosition(query string) (int, bool, error) {
	quote := byte(0)
	position := -1
	for i := 0; i < len(query); {
		current := query[i]
		if quote != 0 {
			if current == '\\' && i+1 < len(query) {
				i += 2
				continue
			}
			if current == quote {
				quote = 0
			}
			i++
			continue
		}
		if current == '\'' || current == '"' {
			quote = current
			i++
			continue
		}
		if i+len("SINCE") <= len(query) && strings.EqualFold(query[i:i+len("SINCE")], "SINCE") &&
			(i == 0 || !dashboardNRQLWordByte(query[i-1])) &&
			(i+len("SINCE") == len(query) || !dashboardNRQLWordByte(query[i+len("SINCE")])) {
			if position >= 0 {
				return 0, false, fmt.Errorf("widget NRQL contains multiple SINCE clauses")
			}
			position = i
			i += len("SINCE")
			continue
		}
		i++
	}
	return position, position >= 0, nil
}

func dashboardNRQLWordByte(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9'
}

func dashboardWidgetNRQLQueries(dashboard map[string]interface{}, fallbackAccountID, duration string) ([]dashboardNRQLRequest, error) {
	pages, _ := dashboard["pages"].([]interface{})
	requests := make([]dashboardNRQLRequest, 0)
	for _, rawPage := range pages {
		page, _ := rawPage.(map[string]interface{})
		widgets, _ := page["widgets"].([]interface{})
		for _, rawWidget := range widgets {
			widget, _ := rawWidget.(map[string]interface{})
			rawConfiguration := widget["rawConfiguration"]
			if text, ok := rawConfiguration.(string); ok {
				var decoded map[string]interface{}
				if err := json.Unmarshal([]byte(text), &decoded); err != nil {
					return nil, fmt.Errorf("widget %q has invalid rawConfiguration: %w", widget["id"], err)
				}
				rawConfiguration = decoded
			}
			configuration, ok := rawConfiguration.(map[string]interface{})
			if !ok {
				requests = append(requests, dashboardNRQLRequest{
					pageName: fmt.Sprint(page["name"]), widgetID: fmt.Sprint(widget["id"]),
					widgetName: fmt.Sprint(widget["title"]), unsupportedReason: "widget does not expose raw NRQL configuration",
				})
				continue
			}
			rawQueries, _ := configuration["nrqlQueries"].([]interface{})
			if len(rawQueries) == 0 {
				requests = append(requests, dashboardNRQLRequest{
					pageName: fmt.Sprint(page["name"]), widgetID: fmt.Sprint(widget["id"]),
					widgetName: fmt.Sprint(widget["title"]), unsupportedReason: "widget has no raw NRQL queries",
				})
				continue
			}
			for _, rawQuery := range rawQueries {
				queryConfig, ok := rawQuery.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("widget %q contains an invalid NRQL query", widget["id"])
				}
				query, _ := queryConfig["query"].(string)
				if strings.TrimSpace(query) == "" {
					return nil, fmt.Errorf("widget %q contains an empty NRQL query", widget["id"])
				}
				query, err := dashboardDuration(query, duration)
				if err != nil {
					return nil, fmt.Errorf("widget %q: %w", widget["id"], err)
				}
				accountIDs, ok := queryConfig["accountIds"].([]interface{})
				if !ok || len(accountIDs) == 0 {
					accountIDs = []interface{}{fallbackAccountID}
				}
				for _, rawAccountID := range accountIDs {
					accountID, err := dashboardAccountID(rawAccountID)
					if err != nil {
						return nil, fmt.Errorf("widget %q has invalid accountIds: %w", widget["id"], err)
					}
					requests = append(requests, dashboardNRQLRequest{
						pageName: fmt.Sprint(page["name"]), widgetID: fmt.Sprint(widget["id"]),
						widgetName: fmt.Sprint(widget["title"]), accountID: accountID, query: query,
					})
					if len(requests) > maxDashboardNRQLQueries {
						return nil, fmt.Errorf("dashboard exceeds maximum of %d NRQL widget queries", maxDashboardNRQLQueries)
					}
				}
			}
		}
	}
	return requests, nil
}

func dashboardVisualizationID(value string) (string, error) {
	visualization := strings.TrimSpace(value)
	if visualization == "" {
		return "viz.line", nil
	}
	aliases := map[string]string{"line": "viz.line", "bar": "viz.bar", "table": "viz.table", "billboard": "viz.billboard"}
	if normalized, ok := aliases[strings.ToLower(visualization)]; ok {
		return normalized, nil
	}
	if !strings.HasPrefix(visualization, "viz.") {
		return "", fmt.Errorf("visualization must be a known short name or a viz.* ID")
	}
	return visualization, nil
}

type GetDashboardTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetDashboardTool) Name() string        { return "get_dashboard" }
func (t *GetDashboardTool) Description() string { return "Get full dashboard configuration by GUID" }
func (t *GetDashboardTool) Title() string       { return "Dashboard Details" }
func (t *GetDashboardTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"guid":       map[string]interface{}{"type": "string", "description": "Dashboard GUID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"guid"},
	}
}
func (t *GetDashboardTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	guid, _ := args["guid"].(string)
	if guid == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: guid")
	}
	accountID, _ := args["account_id"].(string)
	_, err := t.client.getOrDetectAccountID(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query GetDashboard($guid: EntityGuid!) {
	  actor {
		entity(guid: $guid) {
		  ... on DashboardEntity {
			guid
			name
			description
			permissions
			pages {
			  guid
			  name
			  widgets {
				id
				title
				visualization { id }
			  }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": guid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query dashboard: %w", err)
	}
	entity, _ := actor["entity"].(map[string]interface{})
	if entity == nil {
		return framework.TextResult(fmt.Sprintf("Dashboard with GUID '%s' not found", guid)), nil
	}
	return framework.TextResult(formatSingleResult(entity)), nil
}
func (t *GetDashboardTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *GetDashboardTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"guid": map[string]interface{}{
				"type":        "string",
				"description": "Dashboard GUID",
			},
			"name": map[string]interface{}{
				"type":        "string",
				"description": "Dashboard name",
			},
			"description": map[string]interface{}{
				"type":        "string",
				"description": "Dashboard description",
			},
			"permissions": map[string]interface{}{
				"type":        "string",
				"description": "Dashboard permissions (PRIVATE, PUBLIC_READ_ONLY, PUBLIC_READ_WRITE)",
			},
			"pages": map[string]interface{}{
				"type":        "array",
				"description": "Dashboard pages",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"guid": map[string]interface{}{
							"type":        "string",
							"description": "Page GUID",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Page name",
						},
						"widgets": map[string]interface{}{
							"type":        "array",
							"description": "Widgets on this page",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"id": map[string]interface{}{
										"type":        "string",
										"description": "Widget ID",
									},
									"title": map[string]interface{}{
										"type":        "string",
										"description": "Widget title",
									},
									"visualization": map[string]interface{}{
										"type":        "object",
										"description": "Visualization configuration",
										"properties": map[string]interface{}{
											"id": map[string]interface{}{
												"type":        "string",
												"description": "Visualization type (e.g., viz.billboard, viz.line)",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

type CreateDashboardTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateDashboardTool) Name() string { return "create_dashboard" }
func (t *CreateDashboardTool) Description() string {
	return "Create a new dashboard (requires --write-enabled)"
}
func (t *CreateDashboardTool) Title() string { return "Create Dashboard" }
func (t *CreateDashboardTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"name":          map[string]interface{}{"type": "string", "description": "Dashboard name"},
			"description":   map[string]interface{}{"type": "string", "description": "Dashboard description"},
			"permissions":   map[string]interface{}{"type": "string", "description": "PUBLIC_READ_WRITE, PUBLIC_READ_ONLY, or PRIVATE", "default": "PRIVATE"},
			"nrql_query":    map[string]interface{}{"type": "string", "description": "NRQL query for the first widget"},
			"widget_title":  map[string]interface{}{"type": "string", "description": "Title for the first widget", "default": "Query"},
			"visualization": map[string]interface{}{"type": "string", "description": "viz.billboard, viz.line, viz.table, etc.", "default": "viz.billboard"},
			"account_id":    map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"name", "nrql_query"},
	}
}
func (t *CreateDashboardTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	nrqlQuery, _ := args["nrql_query"].(string)
	if name == "" || nrqlQuery == "" {
		return framework.TextResult(""), fmt.Errorf("name and nrql_query are required")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	desc, _ := args["description"].(string)
	permissions, _ := args["permissions"].(string)
	if permissions == "" {
		permissions = "PRIVATE"
	}
	switch permissions {
	case "PRIVATE", "PUBLIC_READ_ONLY", "PUBLIC_READ_WRITE":
	default:
		return framework.TextResult(""), fmt.Errorf("invalid permissions: unsupported dashboard permission")
	}
	widgetTitle, _ := args["widget_title"].(string)
	if widgetTitle == "" {
		widgetTitle = "Query"
	}
	vis, _ := args["visualization"].(string)
	if vis == "" {
		vis = "viz.billboard"
	}
	dashboard := map[string]interface{}{
		"name":        name,
		"description": desc,
		"permissions": permissions,
		"pages": []interface{}{map[string]interface{}{
			"name": "Page 1",
			"widgets": []interface{}{map[string]interface{}{
				"visualization": map[string]interface{}{"id": vis},
				"layout":        map[string]interface{}{"column": 1, "row": 1, "height": 3, "width": 4},
				"title":         widgetTitle,
				"rawConfiguration": map[string]interface{}{
					"nrqlQueries": []interface{}{map[string]interface{}{"accountIds": []int64{aid}, "query": nrqlQuery}},
				},
			}},
		}},
	}
	gql := `mutation CreateDashboard($accountId: Int!, $dashboard: DashboardInput!) {
	  dashboardCreate(
		accountId: $accountId
		dashboard: $dashboard
	  ) {
		entityResult {
		  guid
		  name
		}
		errors { type description }
	  }
	}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "dashboard": dashboard})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to create dashboard: %w", err)
	}
	result, _ := data["dashboardCreate"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	errs, _ := result["errors"].([]interface{})
	if len(errs) > 0 {
		if errObj, ok := errs[0].(map[string]interface{}); ok {
			desc, _ := errObj["description"].(string)
			return framework.TextResult(""), fmt.Errorf("API error: %s", desc)
		}
		return framework.TextResult(""), fmt.Errorf("API error creating dashboard")
	}
	entityResult, _ := result["entityResult"].(map[string]interface{})
	if entityResult != nil {
		if g, ok := entityResult["guid"].(string); ok {
			return framework.TextResult(fmt.Sprintf("Created dashboard '%s' with GUID: %s", name, g)), nil
		}
	}
	return framework.TextResult(fmt.Sprintf("Created dashboard: %s", name)), nil
}
func (t *CreateDashboardTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(4),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *CreateDashboardTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entityResult": map[string]interface{}{
				"type":        "object",
				"description": "The created dashboard entity",
				"properties": map[string]interface{}{
					"guid": map[string]interface{}{
						"type":        "string",
						"description": "Dashboard GUID",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Dashboard name",
					},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "API errors, if any",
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
}

type UpdateDashboardTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateDashboardTool) Name() string { return "update_dashboard" }
func (t *UpdateDashboardTool) Description() string {
	return "Update a dashboard (requires --write-enabled)"
}
func (t *UpdateDashboardTool) Title() string { return "Update Dashboard" }
func (t *UpdateDashboardTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"guid":        map[string]interface{}{"type": "string", "description": "Dashboard GUID"},
			"name":        map[string]interface{}{"type": "string", "description": "New dashboard name"},
			"description": map[string]interface{}{"type": "string", "description": "New dashboard description"},
			"permissions": map[string]interface{}{"type": "string", "description": "PUBLIC_READ_WRITE, PUBLIC_READ_ONLY, or PRIVATE"},
			"account_id":  map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"guid", "name"},
	}
}
func (t *UpdateDashboardTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	guid, _ := args["guid"].(string)
	name, _ := args["name"].(string)
	if strings.TrimSpace(guid) == "" || strings.TrimSpace(name) == "" {
		return framework.TextResult(""), fmt.Errorf("guid and name are required")
	}
	guid = strings.TrimSpace(guid)
	name = strings.TrimSpace(name)
	accountID, _ := args["account_id"].(string)
	if _, err := resolveEntitySearchAccountID(ctx, t.client, accountID); err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	existing, err := readDashboardForUpdate(ctx, t.client, guid)
	if err != nil {
		return framework.TextResult(""), err
	}
	if existing == nil {
		return framework.TextResult(fmt.Sprintf("Dashboard with GUID '%s' not found", guid)), nil
	}
	dashboard, err := dashboardInputFromEntity(existing)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to preserve existing dashboard: %w", err)
	}
	dashboard["name"] = name
	if description, ok := args["description"].(string); ok {
		dashboard["description"] = description
	}
	if permissions, ok := args["permissions"].(string); ok && permissions != "" {
		dashboard["permissions"] = permissions
	}
	if _, err := updateDashboardWithVariables(ctx, t.client, guid, dashboard); err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to update dashboard: %w", err)
	}
	return framework.TextResult(fmt.Sprintf("Updated dashboard: %s", name)), nil
}
func (t *UpdateDashboardTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *UpdateDashboardTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entityResult": map[string]interface{}{
				"type":        "object",
				"description": "The updated dashboard entity",
				"properties": map[string]interface{}{
					"guid": map[string]interface{}{
						"type":        "string",
						"description": "Dashboard GUID",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Dashboard name",
					},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "API errors, if any",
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
}

type DeleteDashboardTool struct {
	framework.BaseTool
	client *Client
}

func (t *DeleteDashboardTool) Name() string { return "delete_dashboard" }
func (t *DeleteDashboardTool) Description() string {
	return "Delete a dashboard (requires --write-enabled)"
}
func (t *DeleteDashboardTool) Title() string { return "Delete Dashboard" }
func (t *DeleteDashboardTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"guid":       map[string]interface{}{"type": "string", "description": "Dashboard GUID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"guid"},
	}
}
func (t *DeleteDashboardTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	guid, _ := args["guid"].(string)
	if guid == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: guid")
	}
	accountID, _ := args["account_id"].(string)
	_, err := t.client.getOrDetectAccountID(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `mutation DeleteDashboard($guid: EntityGuid!) {
	  dashboardDelete(guid: $guid) {
		status
		errors { type description }
	  }
	}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": guid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to delete dashboard: %w", err)
	}
	result, _ := data["dashboardDelete"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	errs, _ := result["errors"].([]interface{})
	if len(errs) > 0 {
		var msgs []string
		for _, e := range errs {
			if errObj, ok := e.(map[string]interface{}); ok {
				desc, _ := errObj["description"].(string)
				msgs = append(msgs, desc)
			}
		}
		return framework.TextResult(""), fmt.Errorf("API error: %s", strings.Join(msgs, "; "))
	}
	return framework.TextResult(fmt.Sprintf("Deleted dashboard: %s", guid)), nil
}
func (t *DeleteDashboardTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactDelete),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(true),
	)
}
func (t *DeleteDashboardTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"status": map[string]interface{}{
				"type":        "string",
				"description": "Deletion status",
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "API errors, if any",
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
}
