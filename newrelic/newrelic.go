package newrelic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	defaultNREndpoint   = "https://api.newrelic.com/graphql"
	defaultNREndpointEU = "https://api.eu.newrelic.com/graphql"
	defaultNREndpointJP = "https://api.jp.newrelic.com/graphql"
)

type Client struct {
	apiKey     string
	endpoint   string
	httpClient *http.Client
	accountID  string
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		endpoint:   defaultNREndpoint,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func NewClientWithRegion(apiKey, region string) *Client {
	endpoint, err := EndpointForRegion(region)
	if err != nil {
		return nil
	}
	return &Client{
		apiKey:     apiKey,
		endpoint:   endpoint,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// EndpointForRegion returns the NerdGraph endpoint for a supported data region.
// An error is returned for unsupported regions so callers cannot silently use US.
func EndpointForRegion(region string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "", "us":
		return defaultNREndpoint, nil
	case "eu":
		return defaultNREndpointEU, nil
	case "jp":
		return defaultNREndpointJP, nil
	default:
		return "", fmt.Errorf("unsupported New Relic region %q (want us, eu, or jp)", region)
	}
}

func NewClientWithEndpoint(apiKey, endpoint string) *Client {
	client := NewClient(apiKey)
	client.endpoint = endpoint
	return client
}

func graphQLError(result map[string]interface{}) string {
	rawErrors, _ := result["errors"].([]interface{})
	if len(rawErrors) == 0 {
		return ""
	}
	var msgs []string
	for _, e := range rawErrors {
		if m, ok := e.(map[string]interface{}); ok {
			if msg, ok := m["message"].(string); ok {
				msgs = append(msgs, msg)
			}
		}
	}
	return strings.Join(msgs, "; ")
}

// rawGraphQuery sends a mutation and returns the "data" object directly.
// A response containing both data and top-level GraphQL errors is rejected:
// the server may have applied the mutation before reporting the error, so the
// outcome is uncertain and callers must not retry automatically.
func (c *Client) rawGraphQuery(ctx context.Context, gql string) (map[string]interface{}, error) {
	return c.rawGraphQueryWithVariables(ctx, gql, nil)
}

func (c *Client) rawGraphQueryWithVariables(ctx context.Context, gql string, variables map[string]interface{}) (map[string]interface{}, error) {
	result, err := c.Query(ctx, gql, variables)
	if err != nil {
		return nil, err
	}
	if errMsg := graphQLError(result); errMsg != "" {
		return nil, fmt.Errorf("GraphQL error: %s (mutation outcome is uncertain; do not retry automatically)", errMsg)
	}
	data, _ := result["data"].(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("no data in response")
	}
	return data, nil
}

func (c *Client) actorGraphQuery(ctx context.Context, gql string) (map[string]interface{}, error) {
	return c.actorGraphQueryWithVariables(ctx, gql, nil)
}

func (c *Client) actorGraphQueryWithVariables(ctx context.Context, gql string, variables map[string]interface{}) (map[string]interface{}, error) {
	result, err := c.Query(ctx, gql, variables)
	if err != nil {
		return nil, err
	}
	if errMsg := graphQLError(result); errMsg != "" {
		return nil, fmt.Errorf("GraphQL error: %s", errMsg)
	}
	data, _ := result["data"].(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("no data in response")
	}
	actor, _ := data["actor"].(map[string]interface{})
	if actor == nil {
		return nil, fmt.Errorf("no actor in response")
	}
	return actor, nil
}

func (c *Client) nerdGraphQuery(ctx context.Context, gql string) (map[string]interface{}, error) {
	return c.nerdGraphQueryWithVariables(ctx, gql, nil)
}

func (c *Client) nerdGraphQueryWithVariables(ctx context.Context, gql string, variables map[string]interface{}) (map[string]interface{}, error) {
	result, err := c.Query(ctx, gql, variables)
	if err != nil {
		return nil, err
	}
	if errMsg := graphQLError(result); errMsg != "" {
		return nil, fmt.Errorf("GraphQL error: %s", errMsg)
	}
	data, _ := result["data"].(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("no data in response")
	}
	actor, _ := data["actor"].(map[string]interface{})
	if actor == nil {
		return nil, fmt.Errorf("no actor in response")
	}
	acct, _ := actor["account"].(map[string]interface{})
	if acct == nil {
		return nil, fmt.Errorf("no account in response")
	}
	return acct, nil
}

func (c *Client) GetAccountID(ctx context.Context) (string, error) {
	if c.accountID != "" {
		return c.accountID, nil
	}
	query := `query { actor { accounts { id name } } }`
	result, err := c.Query(ctx, query, nil)
	if err != nil {
		return "", err
	}
	if errMsg := graphQLError(result); errMsg != "" {
		return "", fmt.Errorf("GraphQL error: %s", errMsg)
	}
	data, _ := result["data"].(map[string]interface{})
	actor, _ := data["actor"].(map[string]interface{})
	accounts, _ := actor["accounts"].([]interface{})
	if len(accounts) > 0 {
		account, _ := accounts[0].(map[string]interface{})
		id, _ := account["id"].(float64)
		c.accountID = fmt.Sprintf("%.0f", id)
	}
	if c.accountID == "" {
		return "", fmt.Errorf("no accounts found for API key")
	}
	return c.accountID, nil
}

// getOrDetectAccountID returns the provided accountID if non-empty,
// otherwise auto-detects it via the GraphQL API.
func (c *Client) getOrDetectAccountID(ctx context.Context, providedID string) (string, error) {
	if providedID != "" {
		return providedID, nil
	}
	return c.GetAccountID(ctx)
}

func (c *Client) getOrDetectAccountIDInt32(ctx context.Context, providedID string) (int64, error) {
	accountID, err := c.getOrDetectAccountID(ctx, providedID)
	if err != nil {
		return 0, err
	}
	parsed, err := strconv.ParseInt(accountID, 10, 32)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid account_id: must be a positive 32-bit integer")
	}
	return parsed, nil
}

// executeNRQL sends an NRQL query via NerdGraph and returns the results array.
func (c *Client) executeNRQL(ctx context.Context, accountID, nrql string) ([]map[string]interface{}, error) {
	return c.executeNRQLWithVariables(ctx, accountID, nrql)
}

func (c *Client) executeNRQLWithVariables(ctx context.Context, accountID, nrql string) ([]map[string]interface{}, error) {
	parsedAccountID, err := strconv.ParseInt(accountID, 10, 32)
	if err != nil || parsedAccountID <= 0 {
		return nil, fmt.Errorf("invalid account_id: must be a positive 32-bit integer")
	}
	gql := `query ExecuteNRQL($accountId: Int!, $query: Nrql!) {
	  actor {
	    account(id: $accountId) {
	      nrql(query: $query, timeout: 30) {
	        results
	        metadata { timeWindow { begin end } facets }
	      }
	    }
	  }
	}`
	result, err := c.Query(ctx, gql, map[string]interface{}{"accountId": parsedAccountID, "query": nrql})
	if err != nil {
		return nil, fmt.Errorf("NRQL query failed: %w", err)
	}
	if errMsg := graphQLError(result); errMsg != "" {
		return nil, fmt.Errorf("GraphQL error: %s", errMsg)
	}
	data, _ := result["data"].(map[string]interface{})
	if data == nil {
		return nil, fmt.Errorf("no data in response")
	}
	actor, _ := data["actor"].(map[string]interface{})
	if actor == nil {
		return nil, fmt.Errorf("no actor in response")
	}
	account, _ := actor["account"].(map[string]interface{})
	if account == nil {
		return nil, fmt.Errorf("no account in response")
	}
	nrqlResult, _ := account["nrql"].(map[string]interface{})
	if nrqlResult == nil {
		return nil, fmt.Errorf("no nrql result in response")
	}
	if errMsg, ok := nrqlResult["error"].(string); ok && errMsg != "" {
		return nil, fmt.Errorf("NRQL error: %s", errMsg)
	}
	rawResults, _ := nrqlResult["results"].([]interface{})
	results := make([]map[string]interface{}, 0, len(rawResults))
	for _, row := range rawResults {
		if result, ok := row.(map[string]interface{}); ok {
			results = append(results, result)
		}
	}
	return results, nil
}

func formatValue(v interface{}) string {
	switch val := v.(type) {
	case map[string]interface{}, []interface{}:
		b, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(b)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatResults(results []map[string]interface{}) string {
	if len(results) == 0 {
		return "No results found"
	}
	var sb strings.Builder
	for i, r := range results {
		if i > 0 {
			sb.WriteString("\n---\n")
		}
		keys := make([]string, 0, len(r))
		for k := range r {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("%s: %s\n", k, formatValue(r[k])))
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

func formatSingleResult(r map[string]interface{}) string {
	if len(r) == 0 {
		return ""
	}
	var sb strings.Builder
	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		sb.WriteString(fmt.Sprintf("%s: %s\n", k, formatValue(r[k])))
	}
	return strings.TrimRight(sb.String(), "\n")
}

func (c *Client) Query(ctx context.Context, query string, variables map[string]interface{}) (map[string]interface{}, error) {
	requestBody := map[string]interface{}{"query": query, "variables": variables}
	jsonBody, _ := json.Marshal(requestBody)
	req, _ := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("API-Key", c.apiKey)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	return result, nil
}

type Server struct {
	*framework.Server
	client *Client
}

func NewServer(apiKey string, writeEnabled ...bool) *Server {
	enabled := false
	if len(writeEnabled) > 0 {
		enabled = writeEnabled[0]
	}
	return newServerWithClient(NewClient(apiKey), enabled)
}

func NewServerWithRegion(apiKey, region string, writeEnabled ...bool) *Server {
	enabled := false
	if len(writeEnabled) > 0 {
		enabled = writeEnabled[0]
	}
	client := NewClientWithRegion(apiKey, region)
	if client == nil {
		return nil
	}
	return newServerWithClient(client, enabled)
}

func NewServerWithEndpoint(apiKey, endpoint string, writeEnabled ...bool) *Server {
	enabled := false
	if len(writeEnabled) > 0 {
		enabled = writeEnabled[0]
	}
	return newServerWithClient(NewClientWithEndpoint(apiKey, endpoint), enabled)
}

func newServerWithClient(client *Client, writeEnabled bool) *Server {
	config := &framework.Config{
		Name:         "newrelic-mcp",
		Version:      "1.0.0",
		Instructions: "New Relic MCP Server with tools for querying data and managing alerts.",
	}
	s := &Server{Server: framework.NewServerWithConfig(config), client: client}
	s.SetWriteEnabled(writeEnabled)
	s.registerTools()
	return s
}

func (s *Server) registerTools() {
	s.RegisterTool(&NRQLQueryTool{client: s.client})
	s.RegisterTool(&NRQLAsyncQueryTool{client: s.client})
	s.RegisterTool(&NRQLQueryProgressTool{client: s.client})
	s.RegisterTool(&ListAlertsTool{client: s.client})
	s.RegisterTool(&GetAPMMetricsTool{client: s.client})
	s.RegisterTool(&SearchLogsTool{client: s.client})
	s.RegisterTool(&ListApplicationsTool{client: s.client})
	s.RegisterTool(&ListTeamsTool{client: s.client})
	s.RegisterTool(&GetAlertConditionsTool{client: s.client})
	s.RegisterTool(&QueryTracesTool{client: s.client})
	s.RegisterTool(&GetApplicationMetricsTool{client: s.client})
	s.RegisterTool(&GetAlertViolationsTool{client: s.client})
	s.RegisterTool(&GetTransactionTracesTool{client: s.client})
	s.RegisterTool(&GetTraceDetailsTool{client: s.client})
	s.RegisterTool(&TailLogsTool{client: s.client})
	s.RegisterTool(&GetInfrastructureMetricsTool{client: s.client})
	s.RegisterTool(&ListDashboardsTool{client: s.client})
	s.RegisterTool(&GetDashboardDataTool{client: s.client})
	// Synthetics tools
	s.RegisterTool(&ListSyntheticMonitorsTool{client: s.client})
	s.RegisterTool(&GetSyntheticMonitorTool{client: s.client})
	s.RegisterTool(&ListPrivateLocationsTool{client: s.client})
	s.RegisterTool(&CreatePrivateLocationTool{client: s.client})
	s.RegisterTool(&UpdatePrivateLocationTool{client: s.client})
	s.RegisterTool(&CreateSimpleBrowserMonitorTool{client: s.client})
	s.RegisterTool(&CreateScriptedAPIMonitorTool{client: s.client})
	s.RegisterTool(&CreateScriptedBrowserMonitorTool{client: s.client})
	s.RegisterTool(&UpdateSimpleBrowserMonitorTool{client: s.client})
	s.RegisterTool(&UpdateScriptedAPIMonitorTool{client: s.client})
	s.RegisterTool(&UpdateScriptedBrowserMonitorTool{client: s.client})
	// Synthetics write tools
	s.RegisterTool(&CreatePingMonitorTool{client: s.client})
	s.RegisterTool(&DeleteSyntheticMonitorTool{client: s.client})
	// Dashboard CRUD tools
	s.RegisterTool(&GetDashboardTool{client: s.client})
	s.RegisterTool(&CreateDashboardTool{client: s.client})
	s.RegisterTool(&UpdateDashboardTool{client: s.client})
	s.RegisterTool(&DeleteDashboardTool{client: s.client})
	// Alert Policy CRUD + NRQL conditions tools
	s.RegisterTool(&GetAlertPolicyTool{client: s.client})
	s.RegisterTool(&CreateAlertPolicyTool{client: s.client})
	s.RegisterTool(&UpdateAlertPolicyTool{client: s.client})
	s.RegisterTool(&DeleteAlertPolicyTool{client: s.client})
	s.RegisterTool(&ListNRQLAlertConditionsTool{client: s.client})
	s.RegisterTool(&UpdateAlertConditionTool{client: s.client})
	s.RegisterTool(&DeleteAlertConditionTool{client: s.client})
	// Workflow tools
	s.RegisterTool(&ListWorkflowsTool{client: s.client})
	s.RegisterTool(&GetWorkflowTool{client: s.client})
	// Workflow write tools
	s.RegisterTool(&CreateWorkflowTool{client: s.client})
	s.RegisterTool(&UpdateWorkflowTool{client: s.client})
	s.RegisterTool(&DeleteWorkflowTool{client: s.client})
	s.RegisterTool(&TestWorkflowTool{client: s.client})
	// Notification tools
	s.RegisterTool(&ListNotificationChannelsTool{client: s.client})
	s.RegisterTool(&ListDestinationsTool{client: s.client})
	// Notification write tools
	s.RegisterTool(&CreateSlackChannelTool{client: s.client})
	s.RegisterTool(&CreateEmailChannelTool{client: s.client})
	s.RegisterTool(&CreateWebhookChannelTool{client: s.client})
	s.RegisterTool(&DeleteNotificationChannelTool{client: s.client})
	// Tier 3: Service Level tools
	s.RegisterTool(&ListServiceLevelsTool{client: s.client})
	// Service Level write tools
	s.RegisterTool(&CreateServiceLevelTool{client: s.client})
	s.RegisterTool(&UpdateServiceLevelTool{client: s.client})
	// Tier 3: Tag Management tools
	s.RegisterTool(&GetEntityTagsTool{client: s.client})
	// Tag write tools
	s.RegisterTool(&AddEntityTagsTool{client: s.client})
	s.RegisterTool(&RemoveEntityTagsTool{client: s.client})
	s.RegisterTool(&ReplaceEntityTagsTool{client: s.client})
	// Tier 3: Entity Operations tools
	s.RegisterTool(&SearchEntitiesTool{client: s.client})
	// Entity write tools
	s.RegisterTool(&DeleteEntityTool{client: s.client})
	// Tier 3: Cross-account NRQL
	s.RegisterTool(&CrossAccountNRQLTool{client: s.client})
	// Tier 3: Workloads tools
	s.RegisterTool(&ListWorkloadsTool{client: s.client})
	s.RegisterTool(&GetWorkloadTool{client: s.client})
	s.RegisterTool(&ListCloudProvidersTool{client: s.client})
	s.RegisterTool(&ListLogParsingRulesTool{client: s.client})
	s.RegisterTool(&ListDataPartitionRulesTool{client: s.client})
	// Write tools - disabled by default
	s.RegisterTool(&AcknowledgeAlertViolationTool{client: s.client})
	s.RegisterTool(&RealCreateAlertConditionTool{client: s.client})
	s.RegisterTool(&AddDashboardWidgetTool{client: s.client})
}

type NRQLQueryTool struct {
	framework.BaseTool
	client *Client
}

func (t *NRQLQueryTool) Name() string        { return "nrql_query" }
func (t *NRQLQueryTool) Description() string { return "Execute NRQL queries" }
func (t *NRQLQueryTool) Title() string       { return "NRQL Query" }
func (t *NRQLQueryTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"query":      map[string]interface{}{"type": "string", "description": "NRQL query"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
		Required: []string{"query"},
	}
}
func (t *NRQLQueryTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query, _ := args["query"].(string)
	if query == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: query")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountID(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	results, err := t.client.executeNRQL(ctx, aid, query)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("NRQL query failed: %w", err)
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *NRQLQueryTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"results": map[string]interface{}{
				"type":        "array",
				"description": "Query results",
				"items": map[string]interface{}{
					"type":        "object",
					"description": "Result row with dynamic fields based on NRQL query",
				},
			},
		},
	}
	return &schema
}
func (t *NRQLQueryTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(4),
		framework.WithPII(true),
	)
}

type ListAlertsTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListAlertsTool) Name() string        { return "list_alerts" }
func (t *ListAlertsTool) Description() string { return "List alert policies" }
func (t *ListAlertsTool) Title() string       { return "Alert Policies" }
func (t *ListAlertsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *ListAlertsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountIDInt32(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListAlertPolicies($accountId: Int!) {
	  actor {
		account(id: $accountId) {
		  alerts {
			policiesSearch {
			  policies {
				id
				name
				incidentPreference
			  }
			}
		  }
		}
	  }
	}`
	acct, err := t.client.nerdGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query alerts: %w", err)
	}
	alertsMap, _ := acct["alerts"].(map[string]interface{})
	if alertsMap == nil {
		return framework.TextResult("No alert policies found"), nil
	}
	policiesSearch, _ := alertsMap["policiesSearch"].(map[string]interface{})
	if policiesSearch == nil {
		return framework.TextResult("No alert policies found"), nil
	}
	rawPolicies, _ := policiesSearch["policies"].([]interface{})
	var policies []map[string]interface{}
	for _, p := range rawPolicies {
		if m, ok := p.(map[string]interface{}); ok {
			policies = append(policies, m)
		}
	}
	if len(policies) == 0 {
		return framework.TextResult("No alert policies found"), nil
	}
	return framework.TextResult(formatResults(policies)), nil
}
func (t *ListAlertsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"policies": map[string]interface{}{
				"type":        "array",
				"description": "List of alert policies",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":                 map[string]interface{}{"type": "string", "description": "Policy ID"},
						"name":               map[string]interface{}{"type": "string", "description": "Policy name"},
						"incidentPreference": map[string]interface{}{"type": "string", "description": "Incident preference (PER_POLICY, PER_CONDITION, PER_CONDITION_AND_TARGET)"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *ListAlertsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}

type GetAPMMetricsTool struct {
	framework.BaseTool
	client *Client
}

func (t *GetAPMMetricsTool) Name() string        { return "get_apm_metrics" }
func (t *GetAPMMetricsTool) Description() string { return "Get APM metrics" }
func (t *GetAPMMetricsTool) Title() string       { return "APM Metrics" }
func (t *GetAPMMetricsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"app_name":   map[string]interface{}{"type": "string", "description": "Application name (optional)"},
			"duration":   map[string]interface{}{"type": "string", "description": "Time range up to 90 days (default: 1 hour)", "default": "1 hour"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *GetAPMMetricsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	appName, _ := args["app_name"].(string)
	duration, _ := args["duration"].(string)
	duration, err := telemetryDuration(duration, "1 hour")
	if err != nil {
		return framework.TextResult(""), err
	}
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	nrql := transactionMetricsNRQL(appName, duration)
	results, err := t.client.executeNRQLWithVariables(ctx, fmt.Sprintf("%d", aid), nrql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("APM metrics query failed: %w", err)
	}
	if len(results) == 0 {
		if strings.TrimSpace(appName) == "" {
			return framework.TextResult("No APM metrics found"), nil
		}
		return framework.TextResult(fmt.Sprintf("No APM metrics found for %s", appName)), nil
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *GetAPMMetricsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"metrics": map[string]interface{}{
				"type":        "array",
				"description": "APM application metrics",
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

func transactionMetricsNRQL(appName, duration string) string {
	query := "SELECT count(*) AS transactionCount, average(duration) AS averageDuration FROM Transaction"
	if strings.TrimSpace(appName) != "" {
		query += " WHERE appName = '" + escapeString(strings.TrimSpace(appName)) + "'"
	}
	return query + " SINCE " + duration + " ago LIMIT 100"
}
func (t *GetAPMMetricsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(3),
		framework.WithPII(false),
	)
}

type SearchLogsTool struct {
	framework.BaseTool
	client *Client
}

func (t *SearchLogsTool) Name() string        { return "search_logs" }
func (t *SearchLogsTool) Description() string { return "Search logs" }
func (t *SearchLogsTool) Title() string       { return "Log Search" }
func (t *SearchLogsTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"query":      map[string]interface{}{"type": "string", "description": "Optional filter syntax: field:value, quoted values, AND/OR/NOT; supported fields: message, level, service, timestamp"},
			"duration":   map[string]interface{}{"type": "string", "description": "Time range up to 90 days (default: 30 minutes)", "default": "30 minutes"},
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}
func (t *SearchLogsTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	queryVal, _ := args["query"].(string)
	duration, _ := args["duration"].(string)
	duration, err := telemetryDuration(duration, "30 minutes")
	if err != nil {
		return framework.TextResult(""), err
	}
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	whereClause := ""
	if queryVal != "" {
		parsed, err := parseLogQuery(queryVal)
		if err != nil {
			return framework.TextResult(""), fmt.Errorf("failed to parse log query: %w", err)
		}
		if parsed != "" {
			whereClause = " WHERE " + parsed
		}
	}
	nrql := fmt.Sprintf("SELECT timestamp, message, level, service FROM Log SINCE %s ago%s LIMIT 100", duration, whereClause)
	results, err := t.client.executeNRQLWithVariables(ctx, fmt.Sprintf("%d", aid), nrql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("log search failed: %w", err)
	}
	if len(results) == 0 {
		return framework.TextResult("No log entries found"), nil
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *SearchLogsTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"logs": map[string]interface{}{
				"type":        "array",
				"description": "Log entries matching search criteria",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"timestamp": map[string]interface{}{"type": "number", "description": "Log timestamp (epoch milliseconds)"},
						"message":   map[string]interface{}{"type": "string", "description": "Log message"},
						"level":     map[string]interface{}{"type": "string", "description": "Log level (INFO, WARN, ERROR, etc.)"},
						"service":   map[string]interface{}{"type": "string", "description": "Service name"},
					},
				},
			},
		},
	}
	return &schema
}
func (t *SearchLogsTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(5),
		framework.WithPII(true),
	)
}
