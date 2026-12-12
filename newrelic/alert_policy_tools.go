package newrelic

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

func alertAccountID(ctx framework.CallContext, client *Client, providedID string) (int64, error) {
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

func alertIncidentPreference(value string, useDefault bool) (string, error) {
	preference := strings.ToUpper(strings.TrimSpace(value))
	if preference == "" && useDefault {
		preference = "PER_CONDITION"
	}
	if preference == "" {
		return "", nil
	}
	switch preference {
	case "CUSTOM", "PER_CONDITION", "PER_CONDITION_AND_TARGET", "PER_POLICY":
		return preference, nil
	default:
		return "", fmt.Errorf("incident_preference must be CUSTOM, PER_CONDITION, PER_CONDITION_AND_TARGET, or PER_POLICY")
	}
}

type GetAlertPolicyTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetAlertPolicyTool) Name() string        { return "get_alert_policy" }
func (t *GetAlertPolicyTool) Description() string { return "Get an alert policy by ID" }
func (t *GetAlertPolicyTool) Title() string       { return "Alert Policy Details" }
func (t *GetAlertPolicyTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id":  map[string]interface{}{"type": "string", "description": "Alert policy ID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"policy_id"},
	}
}
func (t *GetAlertPolicyTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	policyID, _ := args["policy_id"].(string)
	if policyID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: policy_id")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := alertAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query GetAlertPolicy($accountId: Int!, $policyId: ID!) {
	  actor {
		account(id: $accountId) {
		  alerts {
			policy(id: $policyId) {
			  id
			  name
			  incidentPreference
			}
		  }
		}
	  }
	}`
	acct, err := t.client.nerdGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "policyId": policyID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query alert policy: %w", err)
	}
	alertsMap, _ := acct["alerts"].(map[string]interface{})
	if alertsMap == nil {
		return framework.TextResult("No alert policy found"), nil
	}
	policy, _ := alertsMap["policy"].(map[string]interface{})
	if policy == nil {
		return framework.TextResult("No alert policy found"), nil
	}
	return framework.TextResult(formatSingleResult(policy)), nil
}
func (t *GetAlertPolicyTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}

func (t *GetAlertPolicyTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy": map[string]interface{}{
				"type":        "object",
				"description": "Alert policy details",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Policy ID",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Policy name",
					},
					"incidentPreference": map[string]interface{}{
						"type":        "string",
						"description": "Incident rollup preference (CUSTOM, PER_POLICY, PER_CONDITION, or PER_CONDITION_AND_TARGET)",
					},
				},
			},
		},
	}
	return &schema
}

type CreateAlertPolicyTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateAlertPolicyTool) Name() string { return "create_alert_policy" }
func (t *CreateAlertPolicyTool) Description() string {
	return "Create an alert policy (requires --write-enabled)"
}
func (t *CreateAlertPolicyTool) Title() string { return "Create Alert Policy" }
func (t *CreateAlertPolicyTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"name":                map[string]interface{}{"type": "string", "description": "Policy name"},
			"incident_preference": map[string]interface{}{"type": "string", "description": "CUSTOM, PER_POLICY, PER_CONDITION, or PER_CONDITION_AND_TARGET", "default": "PER_CONDITION"},
			"account_id":          map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"name"},
	}
}
func (t *CreateAlertPolicyTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	if name == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: name")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	incidentPref, _ := args["incident_preference"].(string)
	incidentPref, err = alertIncidentPreference(incidentPref, true)
	if err != nil {
		return framework.TextResult(""), err
	}
	gql := `mutation CreateAlertPolicy($accountId: Int!, $policy: AlertsPolicyInput!) {
	  alertsPolicyCreate(
		accountId: $accountId
		policy: $policy
	  ) {
		id
		name
		incidentPreference
	  }
	}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid,
		"policy":    map[string]interface{}{"name": name, "incidentPreference": incidentPref},
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to create alert policy: %w", err)
	}
	result, _ := data["alertsPolicyCreate"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	return framework.TextResult(fmt.Sprintf("Created alert policy: %s (ID: %v)", name, result["id"])), nil
}
func (t *CreateAlertPolicyTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}

func (t *CreateAlertPolicyTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"alertsPolicyCreate": map[string]interface{}{
				"type":        "object",
				"description": "Created alert policy details",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Policy ID",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Policy name",
					},
					"incidentPreference": map[string]interface{}{
						"type":        "string",
						"description": "Incident rollup preference",
					},
				},
			},
		},
	}
	return &schema
}

type UpdateAlertPolicyTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateAlertPolicyTool) Name() string { return "update_alert_policy" }
func (t *UpdateAlertPolicyTool) Description() string {
	return "Update an alert policy (requires --write-enabled)"
}
func (t *UpdateAlertPolicyTool) Title() string { return "Update Alert Policy" }
func (t *UpdateAlertPolicyTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id":           map[string]interface{}{"type": "string", "description": "Alert policy ID"},
			"name":                map[string]interface{}{"type": "string", "description": "New policy name"},
			"incident_preference": map[string]interface{}{"type": "string", "description": "CUSTOM, PER_POLICY, PER_CONDITION, or PER_CONDITION_AND_TARGET"},
			"account_id":          map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"policy_id", "name"},
	}
}
func (t *UpdateAlertPolicyTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	policyID, _ := args["policy_id"].(string)
	name, _ := args["name"].(string)
	if policyID == "" || name == "" {
		return framework.TextResult(""), fmt.Errorf("policy_id and name are required")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	incidentPref, _ := args["incident_preference"].(string)
	incidentPref, err = alertIncidentPreference(incidentPref, false)
	if err != nil {
		return framework.TextResult(""), err
	}
	policy := map[string]interface{}{"name": name}
	if incidentPref != "" {
		policy["incidentPreference"] = incidentPref
	}
	gql := `mutation UpdateAlertPolicy($accountId: Int!, $id: ID!, $policy: AlertsPolicyUpdateInput!) {
	  alertsPolicyUpdate(
		accountId: $accountId
		id: $id
		policy: $policy
	  ) {
		id
		name
		incidentPreference
	  }
	}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "id": policyID, "policy": policy})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to update alert policy: %w", err)
	}
	result, _ := data["alertsPolicyUpdate"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	return framework.TextResult(fmt.Sprintf("Updated alert policy: %s", name)), nil
}
func (t *UpdateAlertPolicyTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}

func (t *UpdateAlertPolicyTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"alertsPolicyUpdate": map[string]interface{}{
				"type":        "object",
				"description": "Updated alert policy details",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Policy ID",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Policy name",
					},
					"incidentPreference": map[string]interface{}{
						"type":        "string",
						"description": "Incident rollup preference",
					},
				},
			},
		},
	}
	return &schema
}

type DeleteAlertPolicyTool struct {
	framework.BaseTool
	client *Client
}

func (t *DeleteAlertPolicyTool) Name() string { return "delete_alert_policy" }
func (t *DeleteAlertPolicyTool) Description() string {
	return "Delete an alert policy (requires --write-enabled)"
}
func (t *DeleteAlertPolicyTool) Title() string { return "Delete Alert Policy" }
func (t *DeleteAlertPolicyTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id":  map[string]interface{}{"type": "string", "description": "Alert policy ID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"policy_id"},
	}
}
func (t *DeleteAlertPolicyTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	policyID, _ := args["policy_id"].(string)
	if policyID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: policy_id")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `mutation DeleteAlertPolicy($accountId: Int!, $id: ID!) {
	  alertsPolicyDelete(accountId: $accountId, id: $id) {
		id
	  }
	}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "id": policyID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to delete alert policy: %w", err)
	}
	result, _ := data["alertsPolicyDelete"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	return framework.TextResult(fmt.Sprintf("Deleted alert policy: %s", policyID)), nil
}
func (t *DeleteAlertPolicyTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskHigh),
		framework.WithImpact(framework.ImpactDelete),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(true),
	)
}

func (t *DeleteAlertPolicyTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"alertsPolicyDelete": map[string]interface{}{
				"type":        "object",
				"description": "Deleted alert policy confirmation",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "ID of the deleted policy",
					},
				},
			},
		},
	}
	return &schema
}

type ListNRQLAlertConditionsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListNRQLAlertConditionsTool) Name() string { return "list_nrql_alert_conditions" }
func (t *ListNRQLAlertConditionsTool) Description() string {
	return "List NRQL alert conditions for a policy"
}
func (t *ListNRQLAlertConditionsTool) Title() string { return "NRQL Alert Conditions" }
func (t *ListNRQLAlertConditionsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id":  map[string]interface{}{"type": "string", "description": "Alert policy ID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"policy_id"},
	}
}
func (t *ListNRQLAlertConditionsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	policyID, _ := args["policy_id"].(string)
	if strings.TrimSpace(policyID) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: policy_id")
	}
	policyID = strings.TrimSpace(policyID)
	accountID, _ := args["account_id"].(string)
	aid, err := alertAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListNRQLAlertConditions($accountId: Int!, $searchCriteria: AlertsNrqlConditionsSearchCriteriaInput!) {
	  actor {
		account(id: $accountId) {
		  alerts {
			nrqlConditionsSearch(searchCriteria: $searchCriteria) {
			  nrqlConditions {
				id
				name
				type
				enabled
				nrql { query }
			  }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid, "searchCriteria": map[string]interface{}{"policyId": policyID},
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query NRQL conditions: %w", err)
	}
	account, _ := actor["account"].(map[string]interface{})
	alertsMap, _ := account["alerts"].(map[string]interface{})
	if alertsMap == nil {
		return framework.TextResult("No alert conditions found"), nil
	}
	searchResult, _ := alertsMap["nrqlConditionsSearch"].(map[string]interface{})
	if searchResult == nil {
		return framework.TextResult("No alert conditions found"), nil
	}
	rawConditions, _ := searchResult["nrqlConditions"].([]interface{})
	if len(rawConditions) == 0 {
		return framework.TextResult("No alert conditions found"), nil
	}
	var conditions []map[string]interface{}
	for _, c := range rawConditions {
		if m, ok := c.(map[string]interface{}); ok {
			conditions = append(conditions, m)
		}
	}
	if len(conditions) == 0 {
		return framework.TextResult("No alert conditions found"), nil
	}
	return framework.TextResult(formatResults(conditions)), nil
}
func (t *ListNRQLAlertConditionsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}

func (t *ListNRQLAlertConditionsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"nrqlConditions": map[string]interface{}{
				"type":        "array",
				"description": "List of NRQL alert conditions",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Condition ID",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Condition name",
						},
						"enabled": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the condition is enabled",
						},
						"nrql": map[string]interface{}{
							"type":        "object",
							"description": "NRQL query details",
							"properties": map[string]interface{}{
								"query": map[string]interface{}{
									"type":        "string",
									"description": "NRQL query string",
								},
							},
						},
					},
				},
			},
		},
	}
	return &schema
}

// Make existing create_alert_condition tool real by updating its Handle method.
// We can't redefine the type, so we create a replacement version to register instead.
type RealCreateAlertConditionTool struct {
	framework.BaseTool
	client *Client
}

func (t *RealCreateAlertConditionTool) Name() string { return "create_alert_condition" }
func (t *RealCreateAlertConditionTool) Description() string {
	return "Create a new alert condition in an alert policy (requires --write-enabled)"
}
func (t *RealCreateAlertConditionTool) Title() string { return "Create NRQL Condition" }
func (t *RealCreateAlertConditionTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id":  map[string]interface{}{"type": "string", "description": "The alert policy ID"},
			"name":       map[string]interface{}{"type": "string", "description": "Name of the alert condition"},
			"nrql_query": map[string]interface{}{"type": "string", "description": "NRQL query for the condition"},
			"critical_threshold": map[string]interface{}{
				"type":        "number",
				"description": "Critical threshold value",
			},
			"warning_threshold": map[string]interface{}{
				"type":        "number",
				"description": "Warning threshold value (optional)",
			},
			"duration_minutes": map[string]interface{}{
				"type":        "number",
				"description": "Duration in minutes (1, 2, 5, 10, 15, 30, 60, 120)",
				"default":     5,
			},
			"condition_type": map[string]interface{}{
				"type": "string", "enum": []string{"STATIC", "BASELINE"},
				"description": "NRQL condition type; defaults to STATIC",
				"default":     "STATIC",
			},
			"baseline_direction": map[string]interface{}{
				"type": "string", "enum": []string{"UPPER_ONLY", "LOWER_ONLY", "UPPER_AND_LOWER"},
				"description": "Baseline direction (used only when condition_type=BASELINE)",
				"default":     "UPPER_ONLY",
			},
			"operator": map[string]interface{}{
				"type": "string", "enum": []string{"ABOVE", "ABOVE_OR_EQUALS", "BELOW", "BELOW_OR_EQUALS", "EQUALS", "NOT_EQUALS"},
				"description": "Threshold comparison operator", "default": "ABOVE",
			},
			"threshold_occurrences": map[string]interface{}{
				"type": "string", "enum": []string{"ALL", "AT_LEAST_ONCE"},
				"description": "Threshold occurrence behavior", "default": "ALL",
			},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"policy_id", "name", "nrql_query", "critical_threshold"},
	}
}
func (t *RealCreateAlertConditionTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	policyID, _ := args["policy_id"].(string)
	name, _ := args["name"].(string)
	nrqlQuery, _ := args["nrql_query"].(string)
	if strings.TrimSpace(policyID) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(nrqlQuery) == "" {
		return framework.TextResult(""), fmt.Errorf("policy_id, name, and nrql_query are required")
	}
	policyID, name, nrqlQuery = strings.TrimSpace(policyID), strings.TrimSpace(name), strings.TrimSpace(nrqlQuery)
	accountID, _ := args["account_id"].(string)
	aid, err := alertAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	criticalThreshold, ok := args["critical_threshold"].(float64)
	if !ok || criticalThreshold <= 0 {
		return framework.TextResult(""), fmt.Errorf("critical_threshold must be a positive number")
	}
	warningThreshold, _ := args["warning_threshold"].(float64)
	if warningThreshold < 0 {
		return framework.TextResult(""), fmt.Errorf("warning_threshold must be a positive number")
	}
	duration, _ := args["duration_minutes"].(float64)
	if duration == 0 {
		duration = 5
	}
	supportedDurations := map[float64]bool{1: true, 2: true, 5: true, 10: true, 15: true, 30: true, 60: true, 120: true}
	if !supportedDurations[duration] {
		return framework.TextResult(""), fmt.Errorf("duration_minutes must be one of 1, 2, 5, 10, 15, 30, 60, or 120")
	}
	conditionType, _ := args["condition_type"].(string)
	if conditionType == "" {
		conditionType = "STATIC"
	}
	conditionType = strings.ToUpper(strings.TrimSpace(conditionType))
	if conditionType != "STATIC" && conditionType != "BASELINE" {
		return framework.TextResult(""), fmt.Errorf("condition_type must be STATIC or BASELINE")
	}
	operator, _ := args["operator"].(string)
	if operator == "" {
		operator = "ABOVE"
	}
	if !map[string]bool{"ABOVE": true, "ABOVE_OR_EQUALS": true, "BELOW": true, "BELOW_OR_EQUALS": true, "EQUALS": true, "NOT_EQUALS": true}[operator] {
		return framework.TextResult(""), fmt.Errorf("unsupported alert threshold operator %q", operator)
	}
	occurrences, _ := args["threshold_occurrences"].(string)
	if occurrences == "" {
		occurrences = "ALL"
	}
	if occurrences != "ALL" && occurrences != "AT_LEAST_ONCE" {
		return framework.TextResult(""), fmt.Errorf("threshold_occurrences must be ALL or AT_LEAST_ONCE")
	}
	terms := []interface{}{map[string]interface{}{
		"threshold": criticalThreshold, "thresholdDuration": int(duration * 60), "thresholdOccurrences": occurrences,
		"operator": operator, "priority": "CRITICAL",
	}}
	if warningThreshold > 0 {
		terms = append(terms, map[string]interface{}{
			"threshold": warningThreshold, "thresholdDuration": int(duration * 60), "thresholdOccurrences": occurrences,
			"operator": operator, "priority": "WARNING",
		})
	}
	condition := map[string]interface{}{
		"name": name, "enabled": true, "nrql": map[string]interface{}{"query": nrqlQuery}, "terms": terms,
	}
	root, inputType := "alertsNrqlConditionStaticCreate", "AlertsNrqlConditionStaticInput"
	if conditionType == "BASELINE" {
		baselineDirection, _ := args["baseline_direction"].(string)
		if baselineDirection == "" {
			baselineDirection = "UPPER_ONLY"
		}
		if !map[string]bool{"UPPER_ONLY": true, "LOWER_ONLY": true, "UPPER_AND_LOWER": true}[baselineDirection] {
			return framework.TextResult(""), fmt.Errorf("invalid baseline_direction %q", baselineDirection)
		}
		condition["baselineDirection"] = baselineDirection
		root, inputType = "alertsNrqlConditionBaselineCreate", "AlertsNrqlConditionBaselineInput"
	}
	gql := fmt.Sprintf(`mutation CreateAlertCondition($accountId: Int!, $policyId: ID!, $condition: %s!) {
	  %s(accountId: $accountId, policyId: $policyId, condition: $condition) { id name enabled }
}`, inputType, root)
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid, "policyId": policyID, "condition": condition,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to create alert condition: %w", err)
	}
	result, _ := data[root].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	id, _ := result["id"].(string)
	if id == "" {
		return framework.TextResult(""), fmt.Errorf("alert condition mutation returned no ID")
	}
	return framework.TextResult(fmt.Sprintf("Created alert condition: %s (ID: %s)", name, id)), nil
}
func (t *RealCreateAlertConditionTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}

func (t *RealCreateAlertConditionTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"alertsNrqlConditionCreate": map[string]interface{}{
				"type":        "object",
				"description": "Created alert condition details",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":        "string",
						"description": "Condition ID",
					},
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Condition name",
					},
					"enabled": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether the condition is enabled",
					},
				},
			},
		},
	}
	return &schema
}

type UpdateAlertConditionTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateAlertConditionTool) Name() string { return "update_alert_condition" }
func (t *UpdateAlertConditionTool) Description() string {
	return "Update a static or baseline NRQL alert condition (requires --write-enabled)"
}
func (t *UpdateAlertConditionTool) Title() string { return "Update Alert Condition" }
func (t *UpdateAlertConditionTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"condition_id":   map[string]interface{}{"type": "string", "description": "Condition ID"},
			"condition_type": map[string]interface{}{"type": "string", "enum": []string{"STATIC", "BASELINE"}, "description": "Existing condition type"},
			"account_id":     map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
			"name":           map[string]interface{}{"type": "string", "description": "New condition name (optional)"},
			"enabled":        map[string]interface{}{"type": "boolean", "description": "Whether the condition is enabled (optional)"},
			"nrql_query":     map[string]interface{}{"type": "string", "description": "Replacement NRQL query (optional)"},
		},
		Required: []string{"condition_id", "condition_type"},
	}
}
func (t *UpdateAlertConditionTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	conditionID, _ := args["condition_id"].(string)
	conditionType, _ := args["condition_type"].(string)
	conditionID = strings.TrimSpace(conditionID)
	conditionType = strings.ToUpper(strings.TrimSpace(conditionType))
	if conditionID == "" {
		return framework.TextResult(""), fmt.Errorf("condition_id is required")
	}
	if conditionType != "STATIC" && conditionType != "BASELINE" {
		return framework.TextResult(""), fmt.Errorf("condition_type must be STATIC or BASELINE")
	}
	condition := make(map[string]interface{})
	if name, ok := args["name"].(string); ok {
		if strings.TrimSpace(name) == "" {
			return framework.TextResult(""), fmt.Errorf("name cannot be blank")
		}
		condition["name"] = strings.TrimSpace(name)
	}
	if enabled, ok := args["enabled"].(bool); ok {
		condition["enabled"] = enabled
	}
	if query, ok := args["nrql_query"].(string); ok {
		if strings.TrimSpace(query) == "" {
			return framework.TextResult(""), fmt.Errorf("nrql_query cannot be blank")
		}
		condition["nrql"] = map[string]interface{}{"query": strings.TrimSpace(query)}
	}
	if len(condition) == 0 {
		return framework.TextResult(""), fmt.Errorf("at least one of name, enabled, or nrql_query is required")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := alertAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	root, inputType := "alertsNrqlConditionStaticUpdate", "AlertsNrqlConditionUpdateStaticInput"
	if conditionType == "BASELINE" {
		root, inputType = "alertsNrqlConditionBaselineUpdate", "AlertsNrqlConditionUpdateBaselineInput"
	}
	gql := fmt.Sprintf(`mutation UpdateAlertCondition($accountId: Int!, $id: ID!, $condition: %s!) {
	  %s(accountId: $accountId, id: $id, condition: $condition) { id name enabled }
}`, inputType, root)
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid, "id": conditionID, "condition": condition,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to update alert condition: %w", err)
	}
	result, _ := data[root].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected response format")
	}
	id, _ := result["id"].(string)
	if id == "" {
		return framework.TextResult(""), fmt.Errorf("alert condition update returned no ID")
	}
	return framework.TextResult(fmt.Sprintf("Updated alert condition %s", id)), nil
}
func (t *UpdateAlertConditionTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed), framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3), framework.WithPII(false), framework.WithIdempotent(false),
	)
}
func (t *UpdateAlertConditionTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"id":      map[string]interface{}{"type": "string", "description": "Updated condition ID"},
		"name":    map[string]interface{}{"type": "string", "description": "Updated condition name"},
		"enabled": map[string]interface{}{"type": "boolean", "description": "Condition enabled state"},
	}}
}

type DeleteAlertConditionTool struct {
	framework.BaseTool
	client *Client
}

func (t *DeleteAlertConditionTool) Name() string { return "delete_alert_condition" }
func (t *DeleteAlertConditionTool) Description() string {
	return "Delete an alert condition (requires --write-enabled)"
}
func (t *DeleteAlertConditionTool) Title() string { return "Delete Alert Condition" }
func (t *DeleteAlertConditionTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"condition_id": map[string]interface{}{"type": "string", "description": "Condition ID"},
			"account_id":   map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"condition_id"},
	}
}
func (t *DeleteAlertConditionTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	conditionID, _ := args["condition_id"].(string)
	conditionID = strings.TrimSpace(conditionID)
	if conditionID == "" {
		return framework.TextResult(""), fmt.Errorf("condition_id is required")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := alertAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `mutation DeleteAlertCondition($accountId: Int!, $id: ID!) {
	  alertsConditionDelete(accountId: $accountId, id: $id) { id }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "id": conditionID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to delete alert condition: %w", err)
	}
	result, _ := data["alertsConditionDelete"].(map[string]interface{})
	if result == nil || result["id"] != conditionID {
		return framework.TextResult(""), fmt.Errorf("unexpected alert condition delete response")
	}
	return framework.TextResult(fmt.Sprintf("Deleted alert condition %s", conditionID)), nil
}
func (t *DeleteAlertConditionTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskHigh), framework.WithImpact(framework.ImpactDelete),
		framework.WithResourceCost(3), framework.WithPII(false), framework.WithIdempotent(false),
	)
}
func (t *DeleteAlertConditionTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"id": map[string]interface{}{"type": "string", "description": "Deleted condition ID"},
	}}
}

func getAlertPolicyErrorMessages(result map[string]interface{}) string {
	errs, _ := result["errors"].([]interface{})
	if len(errs) == 0 {
		return ""
	}
	var msgs []string
	for _, e := range errs {
		if errObj, ok := e.(map[string]interface{}); ok {
			desc, _ := errObj["description"].(string)
			if desc != "" {
				msgs = append(msgs, desc)
			}
		}
	}
	return strings.Join(msgs, "; ")
}
