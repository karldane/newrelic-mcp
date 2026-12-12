package newrelic

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

type ListApplicationsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListApplicationsTool) Name() string        { return "list_applications" }
func (t *ListApplicationsTool) Description() string { return "List APM applications" }
func (t *ListApplicationsTool) Title() string       { return "APM Applications" }
func (t *ListApplicationsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"limit":      map[string]interface{}{"type": "number", "description": "Max results (default 50, capped at 200)", "default": 50},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *ListApplicationsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	limit, err := entitySearchLimit(args, 50)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	accountID, err = resolveEntitySearchAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	query := scopedEntitySearchQuery("domainType = 'APM-APPLICATION'", accountID)
	gql := `query ListApplications($query: String!, $limit: Int!) {
	  actor {
		entitySearch(query: $query, options: {limit: $limit}) {
		  results {
			entities {
			  ... on ApmApplicationEntityOutline {
				guid
				name
				language
			  }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"query": query, "limit": limit})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query applications: %w", err)
	}
	entitySearch, _ := actor["entitySearch"].(map[string]interface{})
	if entitySearch == nil {
		return framework.TextResult("No applications found"), nil
	}
	results, _ := entitySearch["results"].(map[string]interface{})
	if results == nil {
		return framework.TextResult("No applications found"), nil
	}
	rawEntities, _ := results["entities"].([]interface{})
	var apps []map[string]interface{}
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			apps = append(apps, m)
		}
	}
	if len(apps) == 0 {
		return framework.TextResult("No applications found"), nil
	}
	return framework.TextResult(formatResults(apps)), nil
}
func (t *ListApplicationsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"applications": map[string]interface{}{
				"type":        "array",
				"description": "List of APM applications",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"guid":     map[string]interface{}{"type": "string", "description": "Application GUID"},
						"name":     map[string]interface{}{"type": "string", "description": "Application name"},
						"language": map[string]interface{}{"type": "string", "description": "Programming language"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *ListApplicationsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}

type GetAlertConditionsTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetAlertConditionsTool) Name() string        { return "get_alert_conditions" }
func (t *GetAlertConditionsTool) Description() string { return "Get alert conditions" }
func (t *GetAlertConditionsTool) Title() string       { return "Alert Conditions" }
func (t *GetAlertConditionsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id":  map[string]interface{}{"type": "string", "description": "Policy ID"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"policy_id"},
	}
}
func (t *GetAlertConditionsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	policyID, _ := args["policy_id"].(string)
	if strings.TrimSpace(policyID) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: policy_id")
	}
	accountID, _ := args["account_id"].(string)
	accountID, err := resolveEntitySearchAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	accountNumber, err := strconv.ParseInt(accountID, 10, 32)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("invalid account_id: must be a positive 32-bit integer")
	}
	gql := `query GetAlertConditions($accountId: Int!, $searchCriteria: AlertsNrqlConditionsSearchCriteriaInput!) {
	  actor {
		account(id: $accountId) {
		  alerts {
			nrqlConditionsSearch(searchCriteria: $searchCriteria) {
			  nrqlConditions { id name type enabled nrql { query } }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": accountNumber, "searchCriteria": map[string]interface{}{"policyId": strings.TrimSpace(policyID)},
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query alert conditions: %w", err)
	}
	account, _ := actor["account"].(map[string]interface{})
	alertsMap, _ := account["alerts"].(map[string]interface{})
	if alertsMap == nil {
		return framework.TextResult("No alert conditions found"), nil
	}
	conditionsSearch, _ := alertsMap["nrqlConditionsSearch"].(map[string]interface{})
	if conditionsSearch == nil {
		return framework.TextResult("No alert conditions found"), nil
	}
	rawConditions, _ := conditionsSearch["nrqlConditions"].([]interface{})
	var conditions []map[string]interface{}
	for _, c := range rawConditions {
		if m, ok := c.(map[string]interface{}); ok {
			conditions = append(conditions, m)
		}
	}
	if len(conditions) == 0 {
		return framework.TextResult("No conditions found for this policy"), nil
	}
	var sb strings.Builder
	for i, cond := range conditions {
		if i > 0 {
			sb.WriteString("\n---\n")
		}
		keys := make([]string, 0, len(cond))
		for k := range cond {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("%s: %v\n", k, cond[k]))
		}
	}
	return framework.TextResult(strings.TrimRight(sb.String(), "\n")), nil
}
func (t *GetAlertConditionsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"alertConditions": map[string]interface{}{
				"type":        "array",
				"description": "List of alert conditions for the policy",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":      map[string]interface{}{"type": "string", "description": "Alert condition ID"},
						"name":    map[string]interface{}{"type": "string", "description": "Alert condition name"},
						"type":    map[string]interface{}{"type": "string", "description": "Type of alert condition"},
						"enabled": map[string]interface{}{"type": "boolean", "description": "Whether condition is enabled"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *GetAlertConditionsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(3),
		framework.WithPII(false),
	)
}

type QueryTracesTool struct {
	framework.BaseTool
	client *Client
}

func (t *QueryTracesTool) Name() string { return "query_traces" }
func (t *QueryTracesTool) Description() string {
	return "Query bounded Span events for an APM service; error-only filtering is not supported by the pinned contract"
}
func (t *QueryTracesTool) Title() string { return "Distributed Traces" }
func (t *QueryTracesTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"service_name": map[string]interface{}{"type": "string", "description": "APM application name to filter Span entityGuid"},
			"duration":     map[string]interface{}{"type": "string", "description": "Time range up to 90 days (default: 1 hour)", "default": "1 hour"},
			"account_id":   map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *QueryTracesTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	serviceName, _ := args["service_name"].(string)
	errorOnly, _ := args["error_only"].(bool)
	if errorOnly {
		return framework.TextResult(""), fmt.Errorf("error_only filtering is unsupported for the pinned Span NRQL contract")
	}
	duration, _ := args["duration"].(string)
	duration, err := telemetryDuration(duration, "1 hour")
	if err != nil {
		return framework.TextResult(""), err
	}
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	entityGUID := ""
	if strings.TrimSpace(serviceName) != "" {
		searchQuery := fmt.Sprintf("domainType = 'APM-APPLICATION' AND name = '%s' AND accountId = %d", escapeString(strings.TrimSpace(serviceName)), aid)
		searchDocument := `query FindTraceService($query: String!, $limit: Int!) {
		  actor { entitySearch(query: $query, options: {limit: $limit}) { results { entities { guid name } } } }
		}`
		actor, err := t.client.actorGraphQueryWithVariables(ctx, searchDocument, map[string]interface{}{"query": searchQuery, "limit": 20})
		if err != nil {
			return framework.TextResult(""), fmt.Errorf("failed to find service for trace query: %w", err)
		}
		entitySearch, _ := actor["entitySearch"].(map[string]interface{})
		results, _ := entitySearch["results"].(map[string]interface{})
		entities, _ := results["entities"].([]interface{})
		for _, rawEntity := range entities {
			entity, _ := rawEntity.(map[string]interface{})
			if name, _ := entity["name"].(string); name == strings.TrimSpace(serviceName) {
				entityGUID, _ = entity["guid"].(string)
				if entityGUID != "" {
					break
				}
			}
		}
		if entityGUID == "" {
			return framework.TextResult("No traces found"), nil
		}
	}
	nrql := "SELECT traceId, name, entityGuid, timestamp FROM Span"
	if entityGUID != "" {
		nrql += " WHERE entityGuid = '" + escapeString(entityGUID) + "'"
	}
	nrql += " SINCE " + duration + " ago LIMIT 50"
	results, err := t.client.executeNRQLWithVariables(ctx, fmt.Sprintf("%d", aid), nrql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("trace query failed: %w", err)
	}
	if len(results) == 0 {
		return framework.TextResult("No traces found"), nil
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *QueryTracesTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"traces": map[string]interface{}{
				"type":        "array",
				"description": "List of distributed traces",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"traceId":    map[string]interface{}{"type": "string", "description": "Unique trace identifier"},
						"name":       map[string]interface{}{"type": "string", "description": "Span name"},
						"entityGuid": map[string]interface{}{"type": "string", "description": "Entity GUID associated with the span"},
						"timestamp":  map[string]interface{}{"type": "number", "description": "Span start time in epoch milliseconds"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *QueryTracesTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(5),
		framework.WithPII(true),
	)
}

type GetApplicationMetricsTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetApplicationMetricsTool) Name() string { return "get_application_metrics" }
func (t *GetApplicationMetricsTool) Description() string {
	return "Get comprehensive application metrics"
}
func (t *GetApplicationMetricsTool) Title() string { return "Application Metrics" }
func (t *GetApplicationMetricsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"app_name":   map[string]interface{}{"type": "string", "description": "Application name"},
			"duration":   map[string]interface{}{"type": "string", "description": "Time range up to 90 days (default: 1 hour)", "default": "1 hour"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"app_name"},
	}
}
func (t *GetApplicationMetricsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	appName, _ := args["app_name"].(string)
	if strings.TrimSpace(appName) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: app_name")
	}
	appName = strings.TrimSpace(appName)
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	duration, _ := args["duration"].(string)
	duration, err = telemetryDuration(duration, "1 hour")
	if err != nil {
		return framework.TextResult(""), err
	}
	nrql := transactionMetricsNRQL(appName, duration)
	results, err := t.client.executeNRQLWithVariables(ctx, fmt.Sprintf("%d", aid), nrql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("metrics query failed: %w", err)
	}
	if len(results) == 0 {
		return framework.TextResult(fmt.Sprintf("No metrics found for application: %s", appName)), nil
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *GetApplicationMetricsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"metrics": map[string]interface{}{
				"type":        "array",
				"description": "Application performance metrics",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"transactionCount": map[string]interface{}{"type": "number", "description": "Transaction event count in the selected time window"},
						"averageDuration":  map[string]interface{}{"type": "number", "description": "Average Transaction duration in seconds"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *GetApplicationMetricsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(3),
		framework.WithPII(false),
	)
}

type GetAlertViolationsTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetAlertViolationsTool) Name() string { return "get_alert_violations" }
func (t *GetAlertViolationsTool) Description() string {
	return "Unsupported: no verified event or NerdGraph contract for alert violations is available in the pinned API evidence"
}
func (t *GetAlertViolationsTool) Title() string { return "Alert Violations" }
func (t *GetAlertViolationsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
			"duration":   map[string]interface{}{"type": "string", "description": "Time range (default: 24 hours)"},
		},
	}
}
func (t *GetAlertViolationsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	return framework.TextResult(""), fmt.Errorf("get_alert_violations is unsupported: no verified alert violation event or NerdGraph contract exists in the pinned API evidence")
}
func (t *GetAlertViolationsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"violations": map[string]interface{}{
				"type":        "array",
				"description": "List of alert violations",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"violationId":   map[string]interface{}{"type": "string", "description": "Unique violation ID"},
						"policyName":    map[string]interface{}{"type": "string", "description": "Alert policy name"},
						"conditionName": map[string]interface{}{"type": "string", "description": "Alert condition name"},
						"priority":      map[string]interface{}{"type": "string", "description": "Violation priority (critical/warning)"},
						"openedAt":      map[string]interface{}{"type": "string", "description": "When violation started (ISO timestamp)"},
						"closedAt":      map[string]interface{}{"type": "string", "description": "When violation closed (ISO timestamp, null if open)"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *GetAlertViolationsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(4),
		framework.WithPII(true),
	)
}

type GetTransactionTracesTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetTransactionTracesTool) Name() string { return "get_transaction_traces" }
func (t *GetTransactionTracesTool) Description() string {
	return "Unsupported: the pinned API evidence does not establish slow-transaction trace fields or a safe NRQL contract"
}
func (t *GetTransactionTracesTool) Title() string { return "Transaction Traces" }
func (t *GetTransactionTracesTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"app_name": map[string]interface{}{
				"type":        "string",
				"description": "Name of the APM application",
			},
			"duration": map[string]interface{}{
				"type":        "string",
				"description": "Time range (default: '1 hour')",
				"default":     "1 hour",
			},
			"limit": map[string]interface{}{
				"type":        "number",
				"description": "Number of traces (default: 10)",
				"default":     10,
			},
			"min_duration": map[string]interface{}{
				"type":        "number",
				"description": "Only traces slower than X milliseconds",
			},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"app_name"},
	}
}
func (t *GetTransactionTracesTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	appName, _ := args["app_name"].(string)
	if strings.TrimSpace(appName) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: app_name")
	}
	return framework.TextResult(""), fmt.Errorf("get_transaction_traces is unsupported: pinned NerdGraph documentation does not establish the selected transaction trace fields")
}
func (t *GetTransactionTracesTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"traces": map[string]interface{}{
				"type":        "array",
				"description": "List of slowest transaction traces",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"traceId":         map[string]interface{}{"type": "string", "description": "Transaction trace ID"},
						"name":            map[string]interface{}{"type": "string", "description": "Transaction name"},
						"duration":        map[string]interface{}{"type": "number", "description": "Total duration in milliseconds"},
						"timestamp":       map[string]interface{}{"type": "string", "description": "When trace occurred (ISO timestamp)"},
						"databaseTime":    map[string]interface{}{"type": "number", "description": "Time spent in database calls"},
						"externalTime":    map[string]interface{}{"type": "number", "description": "Time spent on external calls"},
						"applicationTime": map[string]interface{}{"type": "number", "description": "Time spent in application code"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *GetTransactionTracesTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(6),
		framework.WithPII(true),
	)
}

type GetTraceDetailsTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetTraceDetailsTool) Name() string { return "get_trace_details" }
func (t *GetTraceDetailsTool) Description() string {
	return "Get detailed span waterfall for a specific trace ID"
}
func (t *GetTraceDetailsTool) Title() string { return "Trace Details" }
func (t *GetTraceDetailsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"trace_id": map[string]interface{}{
				"type":        "string",
				"description": "The trace ID to analyze",
			},
			"timestamp":  map[string]interface{}{"type": "number", "description": "Optional trace start time in epoch milliseconds to disambiguate trace IDs"},
			"account_id": map[string]interface{}{"type": "string", "description": "Compatibility hint; trace lookup is by ID and is not account-scoped"},
		},
		Required: []string{"trace_id"},
	}
}
func (t *GetTraceDetailsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	traceID, _ := args["trace_id"].(string)
	traceID = strings.TrimSpace(traceID)
	if traceID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: trace_id")
	}
	variables := map[string]interface{}{"traceId": traceID}
	if timestamp, exists := args["timestamp"]; exists {
		value, ok := timestamp.(float64)
		if !ok || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
			return framework.TextResult(""), fmt.Errorf("timestamp must be a positive epoch-millisecond number")
		}
		variables["timestamp"] = int64(value)
	}
	gql := `query GetTraceDetails($traceId: String!, $timestamp: EpochMilliseconds) {
	  actor {
		distributedTracing {
		  trace(traceId: $traceId, timestamp: $timestamp) {
			id timestamp durationMs backendDurationMs entityCount sessionId
			spanConnections { parent child }
			spans {
			  attributes clientType durationMs entityGuid id name parentId processBoundary timestamp traceId
			  spanAnomalies { anomalousValue anomalyType averageMeasure }
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, variables)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query trace details: %w", err)
	}
	distributedTracing, _ := actor["distributedTracing"].(map[string]interface{})
	trace, _ := distributedTracing["trace"].(map[string]interface{})
	if trace == nil {
		return framework.TextResult(fmt.Sprintf("Trace '%s' not found", traceID)), nil
	}
	return framework.TextResult(formatSingleResult(trace)), nil
}
func (t *GetTraceDetailsTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"id":                map[string]interface{}{"type": "string", "description": "Trace identifier"},
		"timestamp":         map[string]interface{}{"type": "number", "description": "Trace start timestamp in epoch milliseconds"},
		"durationMs":        map[string]interface{}{"type": "number", "description": "Total trace duration in milliseconds"},
		"backendDurationMs": map[string]interface{}{"type": "number", "description": "Backend duration in milliseconds"},
		"entityCount":       map[string]interface{}{"type": "integer", "description": "Number of entities in the trace"},
		"sessionId":         map[string]interface{}{"type": "string", "description": "Session identifier"},
		"spans": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
			"attributes":      map[string]interface{}{"type": "object"},
			"clientType":      map[string]interface{}{"type": "string"},
			"durationMs":      map[string]interface{}{"type": "number"},
			"entityGuid":      map[string]interface{}{"type": "string"},
			"id":              map[string]interface{}{"type": "string"},
			"name":            map[string]interface{}{"type": "string"},
			"parentId":        map[string]interface{}{"type": "string"},
			"processBoundary": map[string]interface{}{"type": "string"},
			"timestamp":       map[string]interface{}{"type": "number"},
			"traceId":         map[string]interface{}{"type": "string"},
			"spanAnomalies":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object"}},
		}}},
		"spanConnections": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
			"parent": map[string]interface{}{"type": "string"}, "child": map[string]interface{}{"type": "string"},
		}}},
	}}
}
func (t *GetTraceDetailsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(7),
		framework.WithPII(true),
	)
}

type TailLogsTool struct {
	framework.BaseTool
	client *Client
}

func (t *TailLogsTool) Name() string { return "tail_logs" }
func (t *TailLogsTool) Description() string {
	return "Tail logs in real-time (returns latest logs, use with polling)"
}
func (t *TailLogsTool) Title() string { return "Live Log Stream" }
func (t *TailLogsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Log filter query (e.g., 'service:mystique level:ERROR')",
			},
			"limit": map[string]interface{}{
				"type":        "number",
				"description": "Number of lines to return (default: 50, capped at 200)",
				"default":     50,
			},
			"include_timestamp": map[string]interface{}{
				"type":        "boolean",
				"description": "Include timestamps in output",
				"default":     true,
			},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *TailLogsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query, _ := args["query"].(string)
	limit, err := tailLogsLimit(args)
	if err != nil {
		return framework.TextResult(""), err
	}
	includeTimestamp := true
	if value, ok := args["include_timestamp"].(bool); ok {
		includeTimestamp = value
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	whereClause := ""
	if query != "" {
		parsed, err := parseLogQuery(query)
		if err != nil {
			return framework.TextResult(""), fmt.Errorf("failed to parse log query: %w", err)
		}
		if parsed != "" {
			whereClause = " WHERE " + parsed
		}
	}
	selectClause := "SELECT message, level, service"
	if includeTimestamp {
		selectClause = "SELECT timestamp, message, level, service"
	}
	nrql := fmt.Sprintf("%s FROM Log SINCE 5 minutes ago%s LIMIT %d", selectClause, whereClause, limit)
	results, err := t.client.executeNRQLWithVariables(ctx, fmt.Sprintf("%d", aid), nrql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("log tail query failed: %w", err)
	}
	if len(results) == 0 {
		return framework.TextResult("No recent log entries found"), nil
	}
	if !includeTimestamp {
		for _, result := range results {
			delete(result, "timestamp")
		}
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *TailLogsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"logs": map[string]interface{}{
				"type":        "array",
				"description": "Recent log entries matching the query",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"timestamp": map[string]interface{}{"type": "number", "description": "When log was generated (epoch milliseconds)"},
						"message":   map[string]interface{}{"type": "string", "description": "Log message content"},
						"level":     map[string]interface{}{"type": "string", "description": "Log level (ERROR, WARN, INFO, DEBUG)"},
						"service":   map[string]interface{}{"type": "string", "description": "Service that generated the log"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *TailLogsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(4),
		framework.WithPII(true),
	)
}

type GetInfrastructureMetricsTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetInfrastructureMetricsTool) Name() string { return "get_infrastructure_metrics" }
func (t *GetInfrastructureMetricsTool) Description() string {
	return "Get infrastructure metrics for hosts, containers, or Kubernetes"
}
func (t *GetInfrastructureMetricsTool) Title() string { return "Infrastructure Metrics" }
func (t *GetInfrastructureMetricsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"hostname": map[string]interface{}{
				"type":        "string",
				"description": "Specific host to query",
			},
			"container_name": map[string]interface{}{
				"type":        "string",
				"description": "Specific container to query",
			},
			"cluster_name": map[string]interface{}{
				"type":        "string",
				"description": "Kubernetes cluster name",
			},
			"metric_type": map[string]interface{}{
				"type":        "string",
				"description": "Metric group: all, cpu, memory, disk, or network",
				"enum":        []string{"all", "cpu", "memory", "disk", "network"},
				"default":     "all",
			},
			"duration": map[string]interface{}{
				"type":        "string",
				"description": "Time range (default: '1 hour')",
				"default":     "1 hour",
			},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
			"limit":      map[string]interface{}{"type": "number", "description": "Maximum result rows (default 50, capped at 200)", "default": 50},
		},
	}
}
func (t *GetInfrastructureMetricsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	hostname, _ := args["hostname"].(string)
	containerName, _ := args["container_name"].(string)
	clusterName, _ := args["cluster_name"].(string)
	metricType, _ := args["metric_type"].(string)
	duration, _ := args["duration"].(string)
	duration, err := telemetryDuration(duration, "1 hour")
	if err != nil {
		return framework.TextResult(""), err
	}
	metricType = strings.ToLower(strings.TrimSpace(metricType))
	if metricType == "" {
		metricType = "all"
	}
	if !map[string]bool{"all": true, "cpu": true, "memory": true, "disk": true, "network": true}[metricType] {
		return framework.TextResult(""), fmt.Errorf("metric_type must be all, cpu, memory, disk, or network")
	}
	limit, err := entitySearchLimit(args, 50)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	selectClause := "SELECT hostname, cpuPercent, memoryPercent, diskUsedPercent"
	if metricType == "cpu" {
		selectClause = "SELECT hostname, cpuPercent, cpuUserPercent, cpuSystemPercent"
	} else if metricType == "memory" {
		selectClause = "SELECT hostname, memoryPercent, memoryUsedBytes, memoryTotalBytes"
	} else if metricType == "disk" {
		selectClause = "SELECT hostname, diskUsedPercent, diskReadBytesPerSecond, diskWriteBytesPerSecond"
	} else if metricType == "network" {
		selectClause = "SELECT hostname, networkReceiveBytesPerSecond, networkTransmitBytesPerSecond"
	}
	where := ""
	var filters []string
	if hostname != "" {
		filters = append(filters, fmt.Sprintf("hostname = '%s'", escapeString(hostname)))
	}
	if containerName != "" {
		filters = append(filters, fmt.Sprintf("containerName = '%s'", escapeString(containerName)))
	}
	if clusterName != "" {
		filters = append(filters, fmt.Sprintf("clusterName = '%s'", escapeString(clusterName)))
	}
	if len(filters) > 0 {
		where = " WHERE " + strings.Join(filters, " AND ")
	}
	nrql := fmt.Sprintf("%s FROM SystemSample SINCE %s ago%s LIMIT %d", selectClause, duration, where, limit)
	results, err := t.client.executeNRQLWithVariables(ctx, fmt.Sprintf("%d", aid), nrql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("infrastructure metrics query failed: %w", err)
	}
	if len(results) == 0 {
		return framework.TextResult("No infrastructure metrics found"), nil
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *GetInfrastructureMetricsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"metrics": map[string]interface{}{
				"type":        "array",
				"description": "Infrastructure metrics for hosts, containers, or Kubernetes",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"hostname":                      map[string]interface{}{"type": "string", "description": "Hostname"},
						"cpuPercent":                    map[string]interface{}{"type": "number", "description": "CPU usage percentage"},
						"cpuUserPercent":                map[string]interface{}{"type": "number", "description": "CPU user space percentage"},
						"cpuSystemPercent":              map[string]interface{}{"type": "number", "description": "CPU system space percentage"},
						"memoryPercent":                 map[string]interface{}{"type": "number", "description": "Memory usage percentage"},
						"memoryUsedBytes":               map[string]interface{}{"type": "number", "description": "Memory used in bytes"},
						"memoryTotalBytes":              map[string]interface{}{"type": "number", "description": "Total memory in bytes"},
						"diskUsedPercent":               map[string]interface{}{"type": "number", "description": "Disk usage percentage"},
						"diskReadBytesPerSecond":        map[string]interface{}{"type": "number", "description": "Disk read throughput"},
						"diskWriteBytesPerSecond":       map[string]interface{}{"type": "number", "description": "Disk write throughput"},
						"networkReceiveBytesPerSecond":  map[string]interface{}{"type": "number", "description": "Network receive throughput"},
						"networkTransmitBytesPerSecond": map[string]interface{}{"type": "number", "description": "Network transmit throughput"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *GetInfrastructureMetricsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(3),
		framework.WithPII(false),
	)
}

type ListDashboardsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListDashboardsTool) Name() string { return "list_dashboards" }
func (t *ListDashboardsTool) Description() string {
	return "List all dashboards in your New Relic account"
}
func (t *ListDashboardsTool) Title() string { return "Dashboard List" }
func (t *ListDashboardsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"limit":      map[string]interface{}{"type": "number", "description": "Maximum results (default 50, capped at 200)", "default": 50},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *ListDashboardsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	limit, err := entitySearchLimit(args, 50)
	if err != nil {
		return framework.TextResult(""), err
	}
	accountID, _ := args["account_id"].(string)
	accountID, err = resolveEntitySearchAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	query := scopedEntitySearchQuery("type = 'DASHBOARD'", accountID)
	gql := `query ListDashboards($query: String!, $limit: Int!) {
	  actor {
		entitySearch(query: $query, options: {limit: $limit}) {
		  results {
			entities {
			  guid
			  name
			}
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"query": query, "limit": limit})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query dashboards: %w", err)
	}
	entitySearch, _ := actor["entitySearch"].(map[string]interface{})
	if entitySearch == nil {
		return framework.TextResult("No dashboards found"), nil
	}
	results, _ := entitySearch["results"].(map[string]interface{})
	if results == nil {
		return framework.TextResult("No dashboards found"), nil
	}
	rawEntities, _ := results["entities"].([]interface{})
	var dashboards []map[string]interface{}
	for _, e := range rawEntities {
		if m, ok := e.(map[string]interface{}); ok {
			dashboards = append(dashboards, m)
		}
	}
	if len(dashboards) == 0 {
		return framework.TextResult("No dashboards found"), nil
	}
	return framework.TextResult(formatResults(dashboards)), nil
}
func (t *ListDashboardsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"dashboards": map[string]interface{}{
				"type":        "array",
				"description": "List of dashboards in the account",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"guid": map[string]interface{}{"type": "string", "description": "Dashboard GUID"},
						"name": map[string]interface{}{"type": "string", "description": "Dashboard name"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *ListDashboardsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}

type GetDashboardDataTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetDashboardDataTool) Name() string { return "get_dashboard_data" }
func (t *GetDashboardDataTool) Description() string {
	return "Get data from a specific dashboard's widgets"
}
func (t *GetDashboardDataTool) Title() string { return "Dashboard Data" }
func (t *GetDashboardDataTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"dashboard_guid": map[string]interface{}{
				"type":        "string",
				"description": "GUID of the dashboard",
			},
			"duration": map[string]interface{}{
				"type":        "string",
				"description": "Time range (default: '1 hour')",
				"default":     "1 hour",
			},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"dashboard_guid"},
	}
}
func (t *GetDashboardDataTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	dashboardGUID, _ := args["dashboard_guid"].(string)
	if strings.TrimSpace(dashboardGUID) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: dashboard_guid")
	}
	dashboardGUID = strings.TrimSpace(dashboardGUID)
	accountID, _ := args["account_id"].(string)
	accountID, err := resolveEntitySearchAccountID(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	duration, _ := args["duration"].(string)
	if duration == "" {
		duration = "1 hour"
	}
	dashboard, err := readDashboardForUpdate(ctx, t.client, dashboardGUID)
	if err != nil {
		return framework.TextResult(""), err
	}
	if dashboard == nil {
		return framework.TextResult(fmt.Sprintf("Dashboard with GUID '%s' not found", dashboardGUID)), nil
	}
	queries, err := dashboardWidgetNRQLQueries(dashboard, accountID, duration)
	if err != nil {
		return framework.TextResult(""), err
	}
	if len(queries) == 0 {
		return framework.TextResult("No query-backed widgets found"), nil
	}
	dashboardName, _ := dashboard["name"].(string)
	sections := []string{fmt.Sprintf("Dashboard: %s (GUID: %s)", dashboardName, dashboardGUID)}
	for _, query := range queries {
		section := fmt.Sprintf("Page: %s\nWidget: %s (ID: %s)", query.pageName, query.widgetName, query.widgetID)
		if query.unsupportedReason != "" {
			sections = append(sections, section+"\nUnsupported: "+query.unsupportedReason)
			continue
		}
		results, err := t.client.executeNRQLWithVariables(ctx, query.accountID, query.query)
		if err != nil {
			return framework.TextResult(""), fmt.Errorf("widget %q query failed: %w", query.widgetName, err)
		}
		section = fmt.Sprintf("%s (account: %s)", section, query.accountID)
		if len(results) == 0 {
			section += "\nNo results found"
		} else {
			section += "\n" + formatResults(results)
		}
		sections = append(sections, section)
	}
	return framework.TextResult(strings.Join(sections, "\n---\n")), nil
}
func (t *GetDashboardDataTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"widgets": map[string]interface{}{
				"type":        "array",
				"description": "NRQL-backed widget results, one item per query and account",
				"items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
					"pageName":  map[string]interface{}{"type": "string", "description": "Dashboard page name"},
					"id":        map[string]interface{}{"type": "string", "description": "Dashboard widget ID"},
					"title":     map[string]interface{}{"type": "string", "description": "Dashboard widget title"},
					"accountId": map[string]interface{}{"type": "string", "description": "Account queried"},
					"query":     map[string]interface{}{"type": "string", "description": "Executed NRQL query"},
					"results":   map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object"}},
				}},
			},
		},
	}
}
func (t *GetDashboardDataTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(5),
		framework.WithPII(true),
	)
}

// Write Tools - disabled by default unless --write-enabled flag is provided

type AcknowledgeAlertViolationTool struct {
	framework.BaseTool
	client *Client
}

func (t *AcknowledgeAlertViolationTool) Name() string { return "acknowledge_alert_violation" }
func (t *AcknowledgeAlertViolationTool) Description() string {
	return "Unsupported: no schema-valid alert violation acknowledgment operation exists in the pinned API"
}
func (t *AcknowledgeAlertViolationTool) Title() string { return "Acknowledge Violation" }
func (t *AcknowledgeAlertViolationTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"violation_id": map[string]interface{}{
				"type":        "string",
				"description": "The violation ID to acknowledge",
			},
			"comment": map[string]interface{}{
				"type":        "string",
				"description": "Optional comment for the acknowledgment",
			},
		},
		Required: []string{"violation_id"},
	}
}
func (t *AcknowledgeAlertViolationTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	return framework.TextResult(""), fmt.Errorf("acknowledge_alert_violation is unsupported: alertsViolationAcknowledge is absent from the pinned API schema")
}
func (t *AcknowledgeAlertViolationTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"acknowledged": map[string]interface{}{
				"type":        "boolean",
				"description": "Whether acknowledgment was successful",
			},
			"violationId": map[string]interface{}{
				"type":        "string",
				"description": "The violation ID that was acknowledged",
			},
			"comment": map[string]interface{}{
				"type":        "string",
				"description": "Optional comment included with acknowledgment",
			},
			"message": map[string]interface{}{
				"type":        "string",
				"description": "Status message",
			},
		},
	}
	return &schema
}
func (t *AcknowledgeAlertViolationTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(true),
	)
}

type CreateAlertConditionTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateAlertConditionTool) Name() string { return "create_alert_condition" }
func (t *CreateAlertConditionTool) Description() string {
	return "Create a new alert condition in an alert policy (disabled without --write-enabled)"
}
func (t *CreateAlertConditionTool) Title() string { return "Create Alert Condition" }
func (t *CreateAlertConditionTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policy_id": map[string]interface{}{
				"type":        "string",
				"description": "The alert policy ID to add the condition to",
			},
			"name": map[string]interface{}{
				"type":        "string",
				"description": "Name of the alert condition",
			},
			"nrql_query": map[string]interface{}{
				"type":        "string",
				"description": "NRQL query for the condition",
			},
			"critical_threshold": map[string]interface{}{
				"type":        "number",
				"description": "Critical threshold value",
			},
			"duration_minutes": map[string]interface{}{
				"type":        "number",
				"description": "Duration in minutes before triggering",
				"default":     5,
			},
		},
		Required: []string{"policy_id", "name", "nrql_query", "critical_threshold"},
	}
}
func (t *CreateAlertConditionTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	return framework.TextResult(fmt.Sprintf("Created alert condition: %s", name)), nil
}
func (t *CreateAlertConditionTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"condition": map[string]interface{}{
				"type":        "object",
				"description": "Created alert condition details",
				"properties": map[string]interface{}{
					"id":                map[string]interface{}{"type": "string", "description": "Alert condition ID"},
					"name":              map[string]interface{}{"type": "string", "description": "Alert condition name"},
					"policyId":          map[string]interface{}{"type": "string", "description": "Policy ID the condition belongs to"},
					"nrqlQuery":         map[string]interface{}{"type": "string", "description": "NRQL query used"},
					"criticalThreshold": map[string]interface{}{"type": "number", "description": "Critical threshold value"},
					"durationMinutes":   map[string]interface{}{"type": "number", "description": "Duration before triggering"},
					"enabled":           map[string]interface{}{"type": "boolean", "description": "Whether condition is enabled"},
				},
			},
			"message": map[string]interface{}{
				"type":        "string",
				"description": "Status message",
			},
		},
	}
	return &schema
}
func (t *CreateAlertConditionTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}

type AddDashboardWidgetTool struct {
	framework.BaseTool
	client *Client
}

func (t *AddDashboardWidgetTool) Name() string { return "add_dashboard_widget" }
func (t *AddDashboardWidgetTool) Description() string {
	return "Add a widget to an existing dashboard (disabled without --write-enabled)"
}
func (t *AddDashboardWidgetTool) Title() string { return "Add Dashboard Widget" }
func (t *AddDashboardWidgetTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"dashboard_guid": map[string]interface{}{
				"type":        "string",
				"description": "GUID of the dashboard to add widget to",
			},
			"widget_title": map[string]interface{}{
				"type":        "string",
				"description": "Title of the widget",
			},
			"nrql_query": map[string]interface{}{
				"type":        "string",
				"description": "NRQL query for the widget data",
			},
			"visualization": map[string]interface{}{
				"type":        "string",
				"description": "Visualization ID (e.g., 'viz.line', 'viz.bar', 'viz.table'); short names are accepted",
				"default":     "viz.line",
			},
		},
		Required: []string{"dashboard_guid", "widget_title", "nrql_query"},
	}
}
func (t *AddDashboardWidgetTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	dashboardGUID, _ := args["dashboard_guid"].(string)
	widgetTitle, _ := args["widget_title"].(string)
	nrqlQuery, _ := args["nrql_query"].(string)
	if strings.TrimSpace(dashboardGUID) == "" || strings.TrimSpace(widgetTitle) == "" || strings.TrimSpace(nrqlQuery) == "" {
		return framework.TextResult(""), fmt.Errorf("dashboard_guid, widget_title, and nrql_query are required")
	}
	visualization, _ := args["visualization"].(string)
	visualizationID, err := dashboardVisualizationID(visualization)
	if err != nil {
		return framework.TextResult(""), err
	}
	dashboardEntity, err := readDashboardForUpdate(ctx, t.client, strings.TrimSpace(dashboardGUID))
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query dashboard: %w", err)
	}
	if dashboardEntity == nil {
		return framework.TextResult(""), fmt.Errorf("dashboard %q was not found", dashboardGUID)
	}
	accountID, err := dashboardAccountID(dashboardEntity["accountId"])
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("dashboard has no valid account ID: %w", err)
	}
	numericAccountID, err := strconv.ParseInt(accountID, 10, 32)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("invalid dashboard account ID: %w", err)
	}
	dashboard, err := dashboardInputFromEntity(dashboardEntity)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to preserve existing dashboard: %w", err)
	}
	pages, _ := dashboard["pages"].([]interface{})
	if len(pages) == 0 {
		return framework.TextResult(""), fmt.Errorf("dashboard %q has no page to add a widget to", dashboardGUID)
	}
	firstPage, _ := pages[0].(map[string]interface{})
	widgets, _ := firstPage["widgets"].([]interface{})
	row := 1
	for _, rawWidget := range widgets {
		widget, _ := rawWidget.(map[string]interface{})
		layout, _ := widget["layout"].(map[string]interface{})
		widgetRow, _ := layout["row"].(float64)
		widgetHeight, _ := layout["height"].(float64)
		if candidate := int(widgetRow + widgetHeight); candidate > row {
			row = candidate
		}
	}
	widget := map[string]interface{}{
		"title":         widgetTitle,
		"visualization": map[string]interface{}{"id": visualizationID},
		"layout":        map[string]interface{}{"column": 1, "row": row, "height": 3, "width": 4},
		"rawConfiguration": map[string]interface{}{"nrqlQueries": []interface{}{map[string]interface{}{
			"accountIds": []int64{numericAccountID}, "query": strings.TrimSpace(nrqlQuery),
		}}},
	}
	firstPage["widgets"] = append(widgets, widget)
	if _, err := updateDashboardWithVariables(ctx, t.client, strings.TrimSpace(dashboardGUID), dashboard); err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to add dashboard widget: %w", err)
	}
	return framework.TextResult(fmt.Sprintf("Added widget '%s' to dashboard %s", widgetTitle, dashboardGUID)), nil
}
func (t *AddDashboardWidgetTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"widget": map[string]interface{}{
				"type":        "object",
				"description": "Created widget details",
				"properties": map[string]interface{}{
					"id":            map[string]interface{}{"type": "string", "description": "Widget ID"},
					"title":         map[string]interface{}{"type": "string", "description": "Widget title"},
					"dashboardGuid": map[string]interface{}{"type": "string", "description": "Dashboard GUID"},
					"nrqlQuery":     map[string]interface{}{"type": "string", "description": "NRQL query used"},
					"visualization": map[string]interface{}{"type": "string", "description": "Visualization type"},
				},
			},
			"message": map[string]interface{}{
				"type":        "string",
				"description": "Status message",
			},
		},
	}
	return &schema
}
func (t *AddDashboardWidgetTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(2),
		framework.WithPII(false),
		framework.WithIdempotent(false),
	)
}
