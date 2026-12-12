package newrelic

import (
	"fmt"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

func workflowApplicationError(result map[string]interface{}) string {
	errors, _ := result["errors"].([]interface{})
	messages := make([]string, 0, len(errors))
	for _, rawError := range errors {
		apiError, _ := rawError.(map[string]interface{})
		if message, ok := apiError["description"].(string); ok && message != "" {
			messages = append(messages, message)
		}
	}
	return strings.Join(messages, "; ")
}

func readWorkflowForUpdate(ctx framework.CallContext, client *Client, accountID int64, workflowID string) (map[string]interface{}, error) {
	gql := `query ReadWorkflowForUpdate($accountId: Int!, $filters: AiWorkflowsFilters!) {
	  actor {
		account(id: $accountId) {
		  aiWorkflows {
			workflows(filters: $filters) {
			  entities {
				id name
				destinationConfigurations { channelId notificationTriggers updateOriginalMessage }
			  }
			}
		  }
		}
	  }
	}`
	actor, err := client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": accountID, "filters": map[string]interface{}{"id": workflowID},
	})
	if err != nil {
		return nil, err
	}
	account, _ := actor["account"].(map[string]interface{})
	aiWorkflows, _ := account["aiWorkflows"].(map[string]interface{})
	workflows, _ := aiWorkflows["workflows"].(map[string]interface{})
	entities, _ := workflows["entities"].([]interface{})
	for _, rawEntity := range entities {
		entity, _ := rawEntity.(map[string]interface{})
		if entity["id"] == workflowID {
			return entity, nil
		}
	}
	return nil, nil
}

type ListWorkflowsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListWorkflowsTool) Name() string        { return "list_workflows" }
func (t *ListWorkflowsTool) Description() string { return "List workflows for an account" }
func (t *ListWorkflowsTool) Title() string       { return "Workflow List" }
func (t *ListWorkflowsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *ListWorkflowsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListWorkflows($accountId: Int!) {
	  actor {
		account(id: $accountId) {
		  aiWorkflows {
			workflows {
			  entities {
				id
				name
				workflowEnabled
			  }
			  totalCount
			}
		  }
		}
	  }
	}`
	acct, err := t.client.nerdGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query workflows: %w", err)
	}
	aiWorkflows, _ := acct["aiWorkflows"].(map[string]interface{})
	if aiWorkflows == nil {
		return framework.TextResult("No workflows found"), nil
	}
	workflows, _ := aiWorkflows["workflows"].(map[string]interface{})
	if workflows == nil {
		return framework.TextResult("No workflows found"), nil
	}
	rawEntities, _ := workflows["entities"].([]interface{})
	var items []map[string]interface{}
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			items = append(items, m)
		}
	}
	if len(items) == 0 {
		return framework.TextResult(fmt.Sprintf("No workflows found (total count: %v)", workflows["totalCount"])), nil
	}
	return framework.TextResult(fmt.Sprintf("Total count: %v\n%s", workflows["totalCount"], formatResults(items))), nil
}
func (t *ListWorkflowsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *ListWorkflowsTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workflows": map[string]interface{}{
				"type":        "array",
				"description": "Array of workflow entities",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Unique workflow identifier",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Workflow name",
						},
						"workflowEnabled": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the workflow is currently enabled",
						},
					},
				},
			},
			"totalCount": map[string]interface{}{
				"type":        "integer",
				"description": "Total number of workflows",
			},
		},
	}
}

type GetWorkflowTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetWorkflowTool) Name() string        { return "get_workflow" }
func (t *GetWorkflowTool) Description() string { return "Get a workflow by ID" }
func (t *GetWorkflowTool) Title() string       { return "Workflow Details" }
func (t *GetWorkflowTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workflow_id": map[string]interface{}{"type": "string", "description": "Workflow ID"},
			"account_id":  map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"workflow_id"},
	}
}
func (t *GetWorkflowTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	workflowID, _ := args["workflow_id"].(string)
	if workflowID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: workflow_id")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query GetWorkflow($accountId: Int!, $filters: AiWorkflowsFilters!) {
	  actor {
		account(id: $accountId) {
		  aiWorkflows {
			workflows(filters: $filters) {
			  entities {
				id
				name
				workflowEnabled
			  }
			}
		  }
		}
	  }
	}`
	acct, err := t.client.nerdGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid,
		"filters":   map[string]interface{}{"id": workflowID},
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query workflow: %w", err)
	}
	aiWorkflows, _ := acct["aiWorkflows"].(map[string]interface{})
	if aiWorkflows == nil {
		return framework.TextResult(fmt.Sprintf("Workflow '%s' not found", workflowID)), nil
	}
	workflows, _ := aiWorkflows["workflows"].(map[string]interface{})
	if workflows == nil {
		return framework.TextResult(fmt.Sprintf("Workflow '%s' not found", workflowID)), nil
	}
	rawEntities, _ := workflows["entities"].([]interface{})
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			return framework.TextResult(formatSingleResult(m)), nil
		}
	}
	return framework.TextResult(fmt.Sprintf("Workflow '%s' not found", workflowID)), nil
}
func (t *GetWorkflowTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *GetWorkflowTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"id": map[string]interface{}{
				"type":        "string",
				"description": "Unique workflow identifier",
			},
			"name": map[string]interface{}{
				"type":        "string",
				"description": "Workflow name",
			},
			"workflowEnabled": map[string]interface{}{
				"type":        "boolean",
				"description": "Whether the workflow is currently enabled",
			},
		},
	}
}

type CreateWorkflowTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateWorkflowTool) Name() string { return "create_workflow" }
func (t *CreateWorkflowTool) Description() string {
	return "Create a workflow (requires --write-enabled)"
}
func (t *CreateWorkflowTool) Title() string { return "Create Workflow" }
func (t *CreateWorkflowTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"name":                  map[string]interface{}{"type": "string", "description": "Workflow name"},
			"channel_ids":           map[string]interface{}{"type": "string", "description": "Comma-separated existing notification channel IDs"},
			"muting_rules_handling": map[string]interface{}{"type": "string", "enum": []string{"DONT_NOTIFY_FULLY_MUTED_ISSUES", "DONT_NOTIFY_FULLY_OR_PARTIALLY_MUTED_ISSUES", "NOTIFY_ALL_ISSUES"}, "default": "DONT_NOTIFY_FULLY_MUTED_ISSUES"},
			"account_id":            map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"name", "channel_ids"},
	}
}
func (t *CreateWorkflowTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	channelIDs, _ := args["channel_ids"].(string)
	if strings.TrimSpace(name) == "" || strings.TrimSpace(channelIDs) == "" {
		return framework.TextResult(""), fmt.Errorf("name and channel_ids are required")
	}
	name, channelIDs = strings.TrimSpace(name), strings.TrimSpace(channelIDs)
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	destinations := make([]interface{}, 0)
	seenChannels := make(map[string]bool)
	for _, value := range strings.Split(channelIDs, ",") {
		channelID := strings.TrimSpace(value)
		if channelID == "" {
			return framework.TextResult(""), fmt.Errorf("channel_ids must not contain blank IDs")
		}
		if seenChannels[channelID] {
			continue
		}
		seenChannels[channelID] = true
		destinations = append(destinations, map[string]interface{}{
			"channelId": channelID, "notificationTriggers": []string{"ACTIVATED", "ACKNOWLEDGED", "CLOSED"},
		})
	}
	muting, _ := args["muting_rules_handling"].(string)
	if muting == "" {
		muting = "DONT_NOTIFY_FULLY_MUTED_ISSUES"
	}
	if !map[string]bool{"DONT_NOTIFY_FULLY_MUTED_ISSUES": true, "DONT_NOTIFY_FULLY_OR_PARTIALLY_MUTED_ISSUES": true, "NOTIFY_ALL_ISSUES": true}[muting] {
		return framework.TextResult(""), fmt.Errorf("unsupported muting_rules_handling value %q", muting)
	}
	workflowInput := map[string]interface{}{
		"name": name, "workflowEnabled": true, "destinationsEnabled": true,
		"issuesFilter":              map[string]interface{}{"predicates": []interface{}{}, "type": "FILTER"},
		"destinationConfigurations": destinations, "mutingRulesHandling": muting,
	}
	gql := `mutation CreateWorkflow($accountId: Int!, $createWorkflowData: AiWorkflowsCreateWorkflowInput!) {
	  aiWorkflowsCreateWorkflow(accountId: $accountId, createWorkflowData: $createWorkflowData) {
		workflow { id name }
		errors { type description }
	  }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "createWorkflowData": workflowInput})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to create workflow: %w", err)
	}
	result, _ := data["aiWorkflowsCreateWorkflow"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	if message := workflowApplicationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("API error: %s", message)
	}
	workflow, _ := result["workflow"].(map[string]interface{})
	id, _ := workflow["id"].(string)
	if id == "" {
		return framework.TextResult(""), fmt.Errorf("workflow creation returned no workflow ID")
	}
	return framework.TextResult(fmt.Sprintf("Created workflow: %s (ID: %s)", name, id)), nil
}
func (t *CreateWorkflowTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *CreateWorkflowTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workflow": map[string]interface{}{
				"type":        "object",
				"description": "The created workflow",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Unique workflow identifier",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Workflow name",
					},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "Array of errors if creation failed",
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

type UpdateWorkflowTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateWorkflowTool) Name() string { return "update_workflow" }
func (t *UpdateWorkflowTool) Description() string {
	return "Update a workflow (requires --write-enabled)"
}
func (t *UpdateWorkflowTool) Title() string { return "Update Workflow" }
func (t *UpdateWorkflowTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workflow_id":            map[string]interface{}{"type": "string", "description": "Workflow ID"},
			"name":                   map[string]interface{}{"type": "string", "description": "New workflow name"},
			"delete_unused_channels": map[string]interface{}{"type": "boolean", "description": "Whether unused notification channels may be deleted", "default": false},
			"account_id":             map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"workflow_id", "name"},
	}
}
func (t *UpdateWorkflowTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	workflowID, _ := args["workflow_id"].(string)
	name, _ := args["name"].(string)
	if strings.TrimSpace(workflowID) == "" || strings.TrimSpace(name) == "" {
		return framework.TextResult(""), fmt.Errorf("workflow_id and name are required")
	}
	workflowID, name = strings.TrimSpace(workflowID), strings.TrimSpace(name)
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	existing, err := readWorkflowForUpdate(ctx, t.client, aid, workflowID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query workflow: %w", err)
	}
	if existing == nil {
		return framework.TextResult(""), fmt.Errorf("workflow %q was not found", workflowID)
	}
	currentDestinations, ok := existing["destinationConfigurations"].([]interface{})
	if !ok {
		return framework.TextResult(""), fmt.Errorf("workflow response is missing destination configurations; refusing to replace them")
	}
	destinations := make([]interface{}, 0, len(currentDestinations))
	for _, rawDestination := range currentDestinations {
		destination, ok := rawDestination.(map[string]interface{})
		if !ok {
			return framework.TextResult(""), fmt.Errorf("workflow contains an invalid destination configuration")
		}
		channelID, _ := destination["channelId"].(string)
		if channelID == "" {
			return framework.TextResult(""), fmt.Errorf("workflow contains a destination without a channel ID")
		}
		input := map[string]interface{}{"channelId": channelID}
		for _, field := range []string{"notificationTriggers", "updateOriginalMessage"} {
			if value, exists := destination[field]; exists {
				input[field] = value
			}
		}
		destinations = append(destinations, input)
	}
	deleteUnusedChannels, _ := args["delete_unused_channels"].(bool)
	updateData := map[string]interface{}{"id": workflowID, "name": name, "destinationConfigurations": destinations}
	gql := `mutation UpdateWorkflow($accountId: Int!, $deleteUnusedChannels: Boolean!, $updateWorkflowData: AiWorkflowsUpdateWorkflowInput!) {
	  aiWorkflowsUpdateWorkflow(accountId: $accountId, deleteUnusedChannels: $deleteUnusedChannels, updateWorkflowData: $updateWorkflowData) {
		workflow { id name }
		errors { type description }
	  }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid, "deleteUnusedChannels": deleteUnusedChannels, "updateWorkflowData": updateData,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to update workflow: %w", err)
	}
	result, _ := data["aiWorkflowsUpdateWorkflow"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	if message := workflowApplicationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("API error: %s", message)
	}
	workflow, _ := result["workflow"].(map[string]interface{})
	id, _ := workflow["id"].(string)
	if id == "" {
		return framework.TextResult(""), fmt.Errorf("workflow update returned no workflow ID")
	}
	return framework.TextResult(fmt.Sprintf("Updated workflow: %s (ID: %s)", name, id)), nil
}
func (t *UpdateWorkflowTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *UpdateWorkflowTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workflow": map[string]interface{}{
				"type":        "object",
				"description": "The updated workflow",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Unique workflow identifier",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Updated workflow name",
					},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "Array of errors if update failed",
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

type TestWorkflowTool struct {
	framework.BaseTool
	client *Client
}

func (t *TestWorkflowTool) Name() string { return "test_workflow" }
func (t *TestWorkflowTool) Description() string {
	return "Send a test notification through a workflow (requires --write-enabled)"
}
func (t *TestWorkflowTool) Title() string { return "Test Workflow" }
func (t *TestWorkflowTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"channel_id":  map[string]interface{}{"type": "string", "description": "Existing destination channel ID to test"},
			"account_id":  map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
			"filter_type": map[string]interface{}{"type": "string", "enum": []string{"FILTER"}, "default": "FILTER"},
			"filter_name": map[string]interface{}{"type": "string", "description": "Optional name for the test issue filter"},
		},
		Required: []string{"channel_id"},
	}
}
func (t *TestWorkflowTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	channelID, _ := args["channel_id"].(string)
	channelID = strings.TrimSpace(channelID)
	if channelID == "" {
		return framework.TextResult(""), fmt.Errorf("channel_id is required")
	}
	filterType, _ := args["filter_type"].(string)
	if filterType == "" {
		filterType = "FILTER"
	}
	if filterType != "FILTER" {
		return framework.TextResult(""), fmt.Errorf("filter_type must be FILTER")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	filterName, _ := args["filter_name"].(string)
	issuesFilter := map[string]interface{}{"predicates": []interface{}{}, "type": filterType}
	if strings.TrimSpace(filterName) != "" {
		issuesFilter["name"] = strings.TrimSpace(filterName)
	}
	testData := map[string]interface{}{
		"destinationConfigurations": []interface{}{map[string]interface{}{"channelId": channelID}},
		"issuesFilter":              issuesFilter,
	}
	gql := `mutation TestWorkflow($accountId: Int!, $testWorkflowData: AiWorkflowsTestWorkflowInput!) {
	  aiWorkflowsTestWorkflow(accountId: $accountId, testWorkflowData: $testWorkflowData) {
		status
		notificationResponses { status evidence channelId }
		errors { type description }
	  }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "testWorkflowData": testData})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to test workflow: %w", err)
	}
	result, _ := data["aiWorkflowsTestWorkflow"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected workflow test response")
	}
	if message := workflowApplicationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("workflow test failed: %s", message)
	}
	status, _ := result["status"].(string)
	if status != "SUCCESS" {
		return framework.TextResult(""), fmt.Errorf("workflow test returned status %q", status)
	}
	return framework.TextResult(fmt.Sprintf("Workflow test status: %s\n%s", status, formatSingleResult(result))), nil
}
func (t *TestWorkflowTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed), framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(4), framework.WithPII(false), framework.WithIdempotent(false),
	)
}
func (t *TestWorkflowTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"status":                map[string]interface{}{"type": "string", "description": "Workflow test result status"},
		"notificationResponses": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object"}},
	}}
}

type DeleteWorkflowTool struct {
	framework.BaseTool
	client *Client
}

func (t *DeleteWorkflowTool) Name() string { return "delete_workflow" }
func (t *DeleteWorkflowTool) Description() string {
	return "Delete a workflow (requires --write-enabled)"
}
func (t *DeleteWorkflowTool) Title() string { return "Delete Workflow" }
func (t *DeleteWorkflowTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"workflow_id":     map[string]interface{}{"type": "string", "description": "Workflow ID"},
			"delete_channels": map[string]interface{}{"type": "boolean", "description": "Explicitly decide whether associated channels may be deleted"},
			"account_id":      map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"workflow_id", "delete_channels"},
	}
}
func (t *DeleteWorkflowTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	workflowID, _ := args["workflow_id"].(string)
	workflowID = strings.TrimSpace(workflowID)
	if workflowID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: workflow_id")
	}
	deleteChannels, ok := args["delete_channels"].(bool)
	if !ok {
		return framework.TextResult(""), fmt.Errorf("delete_channels is required to make the cascade decision")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `mutation DeleteWorkflow($accountId: Int!, $deleteChannels: Boolean!, $id: ID!) {
	  aiWorkflowsDeleteWorkflow(accountId: $accountId, deleteChannels: $deleteChannels, id: $id) {
		id
		errors { type description }
	  }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid, "deleteChannels": deleteChannels, "id": workflowID,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to delete workflow: %w", err)
	}
	result, _ := data["aiWorkflowsDeleteWorkflow"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	if message := workflowApplicationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("API error: %s", message)
	}
	if result["id"] != workflowID {
		return framework.TextResult(""), fmt.Errorf("workflow delete response did not confirm workflow %q", workflowID)
	}
	return framework.TextResult(fmt.Sprintf("Deleted workflow: %s", workflowID)), nil
}
func (t *DeleteWorkflowTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskHigh),
		framework.WithImpact(framework.ImpactDelete),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(true),
	)
}
func (t *DeleteWorkflowTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"id": map[string]interface{}{
				"type":        "string",
				"description": "ID of the deleted workflow",
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "Array of errors if deletion failed",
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
