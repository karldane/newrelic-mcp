package newrelic

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

var asyncNRQLProgressFields = `
				queryProgress {
					queryId
					completed
					retryAfter
					retryDeadline
					resultExpiration
				}`

func (c *Client) asyncNRQL(ctx context.Context, accountID, query string, timeout float64, options map[string]interface{}) (map[string]interface{}, error) {
	timeoutPart := ""
	if timeout > 0 {
		timeoutPart = fmt.Sprintf(", timeout: %.0f", timeout)
	}
	optionsPart := ""
	if options != nil {
		encoded, err := json.Marshal(options)
		if err != nil {
			return nil, fmt.Errorf("invalid options: %w", err)
		}
		optionsPart = fmt.Sprintf(", options: %s", encoded)
	}
	gql := fmt.Sprintf(`{
		actor {
			account(id: %s) {
				nrql(query: %q, async: true%s%s) {
					results
					%s
				}
			}
		}
	}`, accountID, query, timeoutPart, optionsPart, asyncNRQLProgressFields)
	acct, err := c.nerdGraphQuery(ctx, gql)
	if err != nil {
		return nil, err
	}
	nrql, _ := acct["nrql"].(map[string]interface{})
	if nrql == nil {
		return nil, fmt.Errorf("no nrql result in response")
	}
	if message, _ := nrql["error"].(string); message != "" {
		return nil, fmt.Errorf("NRQL error: %s", message)
	}
	return nrql, nil
}

func formatAsyncNRQLResult(nrql map[string]interface{}) string {
	if raw, ok := nrql["results"].([]interface{}); ok && len(raw) > 0 {
		results := make([]map[string]interface{}, 0, len(raw))
		for _, row := range raw {
			if result, ok := row.(map[string]interface{}); ok {
				results = append(results, result)
			}
		}
		if len(results) > 0 {
			return formatResults(results)
		}
	}
	if progress, ok := nrql["queryProgress"].(map[string]interface{}); ok && len(progress) > 0 {
		return "Query progress:\n" + formatSingleResult(progress)
	}
	return "No results found"
}

type NRQLAsyncQueryTool struct {
	framework.BaseTool
	client *Client
}

func (t *NRQLAsyncQueryTool) Name() string        { return "nrql_async_query" }
func (t *NRQLAsyncQueryTool) Description() string { return "Execute an asynchronous NRQL query" }
func (t *NRQLAsyncQueryTool) Title() string       { return "Async NRQL Query" }
func (t *NRQLAsyncQueryTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"query":      map[string]interface{}{"type": "string", "description": "NRQL query"},
		"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		"timeout":    map[string]interface{}{"type": "number", "description": "Query timeout in seconds (optional)"},
		"options":    map[string]interface{}{"type": "object", "description": "NRQL query options (optional)"},
	}, Required: []string{"query"}}
}
func (t *NRQLAsyncQueryTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query, _ := args["query"].(string)
	if query == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: query")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountID(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	timeout, _ := args["timeout"].(float64)
	options, _ := args["options"].(map[string]interface{})
	nrql, err := t.client.asyncNRQL(ctx, aid, query, timeout, options)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("async NRQL query failed: %w", err)
	}
	return framework.TextResult(formatAsyncNRQLResult(nrql)), nil
}
func (t *NRQLAsyncQueryTool) OutputSchema() *mcp.ToolOutputSchema { return asyncNRQLOutputSchema() }
func (t *NRQLAsyncQueryTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(framework.WithRisk(framework.RiskLow), framework.WithImpact(framework.ImpactRead), framework.WithResourceCost(4), framework.WithPII(true))
}

type NRQLQueryProgressTool struct {
	framework.BaseTool
	client *Client
}

func (t *NRQLQueryProgressTool) Name() string { return "nrql_query_progress" }
func (t *NRQLQueryProgressTool) Description() string {
	return "Retrieve asynchronous NRQL query progress or results"
}
func (t *NRQLQueryProgressTool) Title() string { return "NRQL Query Progress" }
func (t *NRQLQueryProgressTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"query_id":   map[string]interface{}{"type": "string", "description": "Asynchronous NRQL query ID"},
		"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
	}, Required: []string{"query_id"}}
}
func (t *NRQLQueryProgressTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	queryID, _ := args["query_id"].(string)
	if queryID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: query_id")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := t.client.getOrDetectAccountID(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := fmt.Sprintf(`{
		actor { account(id: %s) {
			nrqlQueryProgress(queryId: %q) { results %s }
		} }
	}`, aid, queryID, asyncNRQLProgressFields)
	acct, err := t.client.nerdGraphQuery(ctx, gql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("NRQL query progress failed: %w", err)
	}
	nrql, _ := acct["nrqlQueryProgress"].(map[string]interface{})
	if nrql == nil {
		return framework.TextResult(""), fmt.Errorf("no nrql query progress result in response")
	}
	return framework.TextResult(formatAsyncNRQLResult(nrql)), nil
}
func (t *NRQLQueryProgressTool) OutputSchema() *mcp.ToolOutputSchema { return asyncNRQLOutputSchema() }
func (t *NRQLQueryProgressTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(framework.WithRisk(framework.RiskLow), framework.WithImpact(framework.ImpactRead), framework.WithResourceCost(2), framework.WithPII(true))
}

func asyncNRQLOutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"results": map[string]interface{}{"type": "array", "description": "Query result rows", "items": map[string]interface{}{"type": "object"}},
		"queryProgress": map[string]interface{}{"type": "object", "description": "Asynchronous query progress metadata", "properties": map[string]interface{}{
			"queryId": map[string]interface{}{"type": "string"}, "completed": map[string]interface{}{"type": "boolean"},
			"retryAfter": map[string]interface{}{"type": "number"}, "retryDeadline": map[string]interface{}{"type": "string"}, "resultExpiration": map[string]interface{}{"type": "string"},
		}},
	}}
	return &schema
}
