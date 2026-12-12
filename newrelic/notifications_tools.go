package newrelic

import (
	"fmt"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

const aiNotificationsErrorFragment = `fragment AiNotificationsErrorDetails on AiNotificationsError {
	... on AiNotificationsResponseError { type description details }
	... on AiNotificationsSuggestionError { type description details }
	... on AiNotificationsDataValidationError { details fields { field message } }
	... on AiNotificationsConstraintsError { constraints { name dependencies } }
}`

const notificationChannelCreateMutation = `mutation CreateNotificationChannel($accountId: Int!, $channel: AiNotificationsChannelInput!) {
	aiNotificationsCreateChannel(accountId: $accountId, channel: $channel) {
		channel { id name }
		error { ...AiNotificationsErrorDetails }
		errors { ...AiNotificationsErrorDetails }
	}
}` + aiNotificationsErrorFragment

func notificationProduct(value string) (string, error) {
	product := strings.TrimSpace(value)
	if product == "" {
		return "ALERTS", nil
	}
	product = strings.ToUpper(product)
	if !map[string]bool{
		"ALERTS": true, "APM": true, "CHANGE_TRACKING": true, "COMMERCE": true, "CSSP": true,
		"DISCUSSIONS": true, "ERROR_TRACKING": true, "IINT": true, "LOGGING_UI": true, "NTFC": true,
		"PD": true, "PERFORMANCE_RISKS_INBOX": true, "SECURITY": true, "SHARING": true, "WORKFLOW_AUTOMATION": true,
	}[product] {
		return "", fmt.Errorf("unsupported notification product %q", value)
	}
	return product, nil
}

func notificationMutationError(result map[string]interface{}) string {
	if rawError, exists := result["error"]; exists && rawError != nil {
		if message := notificationApplicationErrorMessage(rawError); message != "" {
			return message
		}
		return "New Relic returned a notification application error without details"
	}
	errors, _ := result["errors"].([]interface{})
	if len(errors) == 0 {
		return ""
	}
	messages := make([]string, 0, len(errors))
	for _, rawError := range errors {
		if message := notificationApplicationErrorMessage(rawError); message != "" {
			messages = append(messages, message)
		}
	}
	if len(messages) == 0 {
		return "New Relic returned notification application errors without details"
	}
	return strings.Join(messages, "; ")
}

func notificationApplicationErrorMessage(rawError interface{}) string {
	apiError, _ := rawError.(map[string]interface{})
	for _, key := range []string{"description", "details", "message"} {
		if message, ok := apiError[key].(string); ok && strings.TrimSpace(message) != "" {
			return strings.TrimSpace(message)
		}
	}
	if constraints, ok := apiError["constraints"].([]interface{}); ok && len(constraints) > 0 {
		var names []string
		for _, rawConstraint := range constraints {
			constraint, _ := rawConstraint.(map[string]interface{})
			if name, ok := constraint["name"].(string); ok && name != "" {
				names = append(names, name)
			}
		}
		if len(names) > 0 {
			return "notification constraints failed: " + strings.Join(names, ", ")
		}
		return "notification constraints failed"
	}
	if fields, ok := apiError["fields"].([]interface{}); ok && len(fields) > 0 {
		var messages []string
		for _, rawField := range fields {
			field, _ := rawField.(map[string]interface{})
			if message, ok := field["message"].(string); ok && strings.TrimSpace(message) != "" {
				messages = append(messages, strings.TrimSpace(message))
			}
		}
		if len(messages) > 0 {
			return strings.Join(messages, "; ")
		}
		return "notification field validation failed"
	}
	return ""
}

func createNotificationChannel(ctx framework.CallContext, client *Client, accountID string, channel map[string]interface{}, label string) (string, error) {
	accountNumber, err := resolveAccountIDInt32(ctx, client, accountID)
	if err != nil {
		return "", fmt.Errorf("failed to get account ID: %w", err)
	}
	data, err := client.rawGraphQueryWithVariables(ctx, notificationChannelCreateMutation, map[string]interface{}{
		"accountId": accountNumber, "channel": channel,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create %s channel: %w", label, err)
	}
	result, _ := data["aiNotificationsCreateChannel"].(map[string]interface{})
	if result == nil {
		return "", fmt.Errorf("unexpected response format")
	}
	if message := notificationMutationError(result); message != "" {
		return "", fmt.Errorf("API error: %s", message)
	}
	created, _ := result["channel"].(map[string]interface{})
	id, _ := created["id"].(string)
	if id == "" {
		return "", fmt.Errorf("notification channel creation returned no channel ID")
	}
	return id, nil
}

type ListNotificationChannelsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListNotificationChannelsTool) Name() string        { return "list_notification_channels" }
func (t *ListNotificationChannelsTool) Description() string { return "List notification channels" }
func (t *ListNotificationChannelsTool) Title() string       { return "Notification Channels" }
func (t *ListNotificationChannelsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *ListNotificationChannelsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListNotificationChannels($accountId: Int!) {
	  actor {
		account(id: $accountId) {
		  aiNotifications {
			channels {
			  entities {
				id
				name
				type
			  }
			  totalCount
			}
		  }
		}
	  }
	}`
	acct, err := t.client.nerdGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query notification channels: %w", err)
	}
	aiNotifs, _ := acct["aiNotifications"].(map[string]interface{})
	if aiNotifs == nil {
		return framework.TextResult("No notification channels found"), nil
	}
	channels, _ := aiNotifs["channels"].(map[string]interface{})
	if channels == nil {
		return framework.TextResult("No notification channels found"), nil
	}
	rawEntities, _ := channels["entities"].([]interface{})
	var items []map[string]interface{}
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			items = append(items, m)
		}
	}
	if len(items) == 0 {
		return framework.TextResult(fmt.Sprintf("No notification channels found (total count: %v)", channels["totalCount"])), nil
	}
	return framework.TextResult(fmt.Sprintf("Total count: %v\n%s", channels["totalCount"], formatResults(items))), nil
}
func (t *ListNotificationChannelsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *ListNotificationChannelsTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entities": map[string]interface{}{
				"type":        "array",
				"description": "List of notification channels",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":   map[string]interface{}{"type": "string", "description": "Channel ID"},
						"name": map[string]interface{}{"type": "string", "description": "Channel name"},
						"type": map[string]interface{}{"type": "string", "description": "Channel type (e.g., SLACK, EMAIL)"},
					},
				},
			},
			"totalCount": map[string]interface{}{"type": "integer", "description": "Total number of notification channels"},
		},
	}
}

type ListDestinationsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListDestinationsTool) Name() string        { return "list_destinations" }
func (t *ListDestinationsTool) Description() string { return "List notification destinations" }
func (t *ListDestinationsTool) Title() string       { return "Notification Destinations" }
func (t *ListDestinationsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *ListDestinationsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListNotificationDestinations($accountId: Int!) {
	  actor {
		account(id: $accountId) {
		  aiNotifications {
			destinations {
			  entities {
				id
				name
				type
				status
			  }
			  totalCount
			}
		  }
		}
	  }
	}`
	acct, err := t.client.nerdGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query destinations: %w", err)
	}
	aiNotifs, _ := acct["aiNotifications"].(map[string]interface{})
	if aiNotifs == nil {
		return framework.TextResult("No destinations found"), nil
	}
	destinations, _ := aiNotifs["destinations"].(map[string]interface{})
	if destinations == nil {
		return framework.TextResult("No destinations found"), nil
	}
	rawEntities, _ := destinations["entities"].([]interface{})
	var items []map[string]interface{}
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			items = append(items, m)
		}
	}
	if len(items) == 0 {
		return framework.TextResult(fmt.Sprintf("No destinations found (total count: %v)", destinations["totalCount"])), nil
	}
	return framework.TextResult(fmt.Sprintf("Total count: %v\n%s", destinations["totalCount"], formatResults(items))), nil
}
func (t *ListDestinationsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
func (t *ListDestinationsTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"entities": map[string]interface{}{
				"type":        "array",
				"description": "List of notification destinations",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":     map[string]interface{}{"type": "string", "description": "Destination ID"},
						"name":   map[string]interface{}{"type": "string", "description": "Destination name"},
						"type":   map[string]interface{}{"type": "string", "description": "Destination type (e.g., SLACK, EMAIL)"},
						"status": map[string]interface{}{"type": "string", "description": "Destination status"},
					},
				},
			},
			"totalCount": map[string]interface{}{"type": "integer", "description": "Total number of destinations"},
		},
	}
}

type CreateSlackChannelTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateSlackChannelTool) Name() string { return "create_slack_channel" }
func (t *CreateSlackChannelTool) Description() string {
	return "Create a Slack notification channel (requires --write-enabled)"
}
func (t *CreateSlackChannelTool) Title() string { return "Create Slack Channel" }
func (t *CreateSlackChannelTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"name":             map[string]interface{}{"type": "string", "description": "Channel name"},
			"destination_id":   map[string]interface{}{"type": "string", "description": "Destination ID for Slack"},
			"slack_channel_id": map[string]interface{}{"type": "string", "description": "Slack channel ID (e.g. C12345)"},
			"product":          map[string]interface{}{"type": "string", "description": "Product enum (defaults to ALERTS)"},
			"account_id":       map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"name", "destination_id", "slack_channel_id"},
	}
}
func (t *CreateSlackChannelTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	destID, _ := args["destination_id"].(string)
	slackChannelID, _ := args["slack_channel_id"].(string)
	if strings.TrimSpace(name) == "" || strings.TrimSpace(destID) == "" || strings.TrimSpace(slackChannelID) == "" {
		return framework.TextResult(""), fmt.Errorf("name, destination_id, and slack_channel_id are required")
	}
	productArg, _ := args["product"].(string)
	product, err := notificationProduct(productArg)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	channelID, err := createNotificationChannel(ctx, t.client, accountID, map[string]interface{}{
		"name": strings.TrimSpace(name), "destinationId": strings.TrimSpace(destID), "type": "SLACK", "product": product,
		"properties": []interface{}{map[string]interface{}{"key": "channelId", "value": strings.TrimSpace(slackChannelID)}},
	}, "Slack")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult(fmt.Sprintf("Created Slack channel: %s (ID: %s)", name, channelID)), nil
}
func (t *CreateSlackChannelTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *CreateSlackChannelTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"channel": map[string]interface{}{
				"type":        "object",
				"description": "Created Slack channel",
				"properties": map[string]interface{}{
					"id":   map[string]interface{}{"type": "string", "description": "Channel ID"},
					"name": map[string]interface{}{"type": "string", "description": "Channel name"},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "List of errors if creation failed",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"type":        map[string]interface{}{"type": "string", "description": "Error type"},
						"description": map[string]interface{}{"type": "string", "description": "Error description"},
					},
				},
			},
		},
	}
}

type CreateEmailChannelTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateEmailChannelTool) Name() string { return "create_email_channel" }
func (t *CreateEmailChannelTool) Description() string {
	return "Create an email notification channel (requires --write-enabled)"
}
func (t *CreateEmailChannelTool) Title() string { return "Create Email Channel" }
func (t *CreateEmailChannelTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"name":           map[string]interface{}{"type": "string", "description": "Channel name"},
			"destination_id": map[string]interface{}{"type": "string", "description": "Destination ID for email"},
			"product":        map[string]interface{}{"type": "string", "description": "Product (e.g. ALERTS, ION, NR1)"},
			"account_id":     map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"name", "destination_id"},
	}
}
func (t *CreateEmailChannelTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	destID, _ := args["destination_id"].(string)
	if strings.TrimSpace(name) == "" || strings.TrimSpace(destID) == "" {
		return framework.TextResult(""), fmt.Errorf("name and destination_id are required")
	}
	productArg, _ := args["product"].(string)
	product, err := notificationProduct(productArg)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	channelID, err := createNotificationChannel(ctx, t.client, accountID, map[string]interface{}{
		"name": strings.TrimSpace(name), "destinationId": strings.TrimSpace(destID), "type": "EMAIL", "product": product,
		"properties": []interface{}{},
	}, "email")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult(fmt.Sprintf("Created email channel: %s (ID: %s)", name, channelID)), nil
}
func (t *CreateEmailChannelTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
func (t *CreateEmailChannelTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"channel": map[string]interface{}{
				"type":        "object",
				"description": "Created email channel",
				"properties": map[string]interface{}{
					"id":   map[string]interface{}{"type": "string", "description": "Channel ID"},
					"name": map[string]interface{}{"type": "string", "description": "Channel name"},
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "List of errors if creation failed",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"type":        map[string]interface{}{"type": "string", "description": "Error type"},
						"description": map[string]interface{}{"type": "string", "description": "Error description"},
					},
				},
			},
		},
	}
}

type CreateWebhookChannelTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateWebhookChannelTool) Name() string { return "create_webhook_channel" }
func (t *CreateWebhookChannelTool) Description() string {
	return "Create a webhook notification channel (requires --write-enabled)"
}
func (t *CreateWebhookChannelTool) Title() string { return "Create Webhook Channel" }
func (t *CreateWebhookChannelTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"name":           map[string]interface{}{"type": "string", "description": "Channel name"},
			"destination_id": map[string]interface{}{"type": "string", "description": "Existing webhook destination ID"},
			"payload":        map[string]interface{}{"type": "string", "description": "Webhook payload template (supports New Relic Handlebars variables)"},
			"product":        map[string]interface{}{"type": "string", "description": "Product enum (defaults to ALERTS)"},
			"account_id":     map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"name", "destination_id", "payload"},
	}
}
func (t *CreateWebhookChannelTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	destinationID, _ := args["destination_id"].(string)
	payload, _ := args["payload"].(string)
	if strings.TrimSpace(name) == "" || strings.TrimSpace(destinationID) == "" || strings.TrimSpace(payload) == "" {
		return framework.TextResult(""), fmt.Errorf("name, destination_id, and payload are required")
	}
	productArg, _ := args["product"].(string)
	product, err := notificationProduct(productArg)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	channelID, err := createNotificationChannel(ctx, t.client, accountID, map[string]interface{}{
		"name": strings.TrimSpace(name), "destinationId": strings.TrimSpace(destinationID), "type": "WEBHOOK", "product": product,
		"properties": []interface{}{map[string]interface{}{"key": "payload", "value": payload}},
	}, "webhook")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult(fmt.Sprintf("Created webhook channel: %s (ID: %s)", name, channelID)), nil
}
func (t *CreateWebhookChannelTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow), framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3), framework.WithPII(false), framework.WithIdempotent(false),
	)
}
func (t *CreateWebhookChannelTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"id":   map[string]interface{}{"type": "string", "description": "Created webhook channel ID"},
		"name": map[string]interface{}{"type": "string", "description": "Created webhook channel name"},
	}}
}

type DeleteNotificationChannelTool struct {
	framework.BaseTool
	client *Client
}

func (t *DeleteNotificationChannelTool) Name() string { return "delete_notification_channel" }
func (t *DeleteNotificationChannelTool) Description() string {
	return "Delete a notification channel (requires --write-enabled)"
}
func (t *DeleteNotificationChannelTool) Title() string { return "Delete Channel" }
func (t *DeleteNotificationChannelTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"channel_id": map[string]interface{}{"type": "string", "description": "Notification channel ID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"channel_id"},
	}
}
func (t *DeleteNotificationChannelTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	channelID, _ := args["channel_id"].(string)
	channelID = strings.TrimSpace(channelID)
	if channelID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: channel_id")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `mutation DeleteNotificationChannel($accountId: Int!, $channelId: ID!) {
	  aiNotificationsDeleteChannel(accountId: $accountId, channelId: $channelId) {
		ids
		error { ...AiNotificationsErrorDetails }
		errors { ...AiNotificationsErrorDetails }
	  }
}` + aiNotificationsErrorFragment
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "channelId": channelID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to delete notification channel: %w", err)
	}
	result, _ := data["aiNotificationsDeleteChannel"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	if message := notificationMutationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("API error: %s", message)
	}
	ids, _ := result["ids"].([]interface{})
	for _, deletedID := range ids {
		if deletedID == channelID {
			return framework.TextResult(fmt.Sprintf("Deleted notification channel: %s", channelID)), nil
		}
	}
	return framework.TextResult(""), fmt.Errorf("notification channel delete response did not confirm channel %q", channelID)
}
func (t *DeleteNotificationChannelTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskHigh),
		framework.WithImpact(framework.ImpactDelete),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(true),
	)
}
func (t *DeleteNotificationChannelTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"ids": map[string]interface{}{
				"type":        "array",
				"description": "List of deleted channel IDs",
				"items": map[string]interface{}{
					"type": "string",
				},
			},
			"errors": map[string]interface{}{
				"type":        "array",
				"description": "List of errors if deletion failed",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"type":        map[string]interface{}{"type": "string", "description": "Error type"},
						"description": map[string]interface{}{"type": "string", "description": "Error description"},
					},
				},
			},
		},
	}
}
