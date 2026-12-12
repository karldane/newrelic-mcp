package newrelic

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

const maxCrossAccountNRQLIDs = 100

func parseCrossAccountIDs(value string) ([]int64, error) {
	parts := strings.Split(value, ",")
	if len(parts) == 0 || len(parts) > maxCrossAccountNRQLIDs {
		return nil, fmt.Errorf("account_ids must contain between 1 and %d IDs", maxCrossAccountNRQLIDs)
	}
	ids := make([]int64, 0, len(parts))
	seen := make(map[int64]bool)
	for _, part := range parts {
		part = strings.TrimSpace(part)
		id, err := strconv.ParseInt(part, 10, 32)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("account_ids must contain only positive 32-bit integers")
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids, nil
}

type CrossAccountNRQLTool struct {
	framework.BaseTool
	client *Client
}

func (t *CrossAccountNRQLTool) Name() string        { return "cross_account_nrql" }
func (t *CrossAccountNRQLTool) Description() string { return "Run NRQL query across multiple accounts" }
func (t *CrossAccountNRQLTool) Title() string       { return "Cross-Account NRQL" }
func (t *CrossAccountNRQLTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"query":       map[string]interface{}{"type": "string", "description": "NRQL query"},
			"account_ids": map[string]interface{}{"type": "string", "description": "Comma-separated positive account IDs (maximum 100)"},
			"timeout":     map[string]interface{}{"type": "number", "description": "Query timeout in seconds (1-300; defaults to 30)", "minimum": 1, "maximum": 300},
		},
		Required: []string{"query", "account_ids"},
	}
}
func (t *CrossAccountNRQLTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query, _ := args["query"].(string)
	accountIDs, _ := args["account_ids"].(string)
	if strings.TrimSpace(query) == "" || strings.TrimSpace(accountIDs) == "" {
		return framework.TextResult(""), fmt.Errorf("query and account_ids are required")
	}
	ids, err := parseCrossAccountIDs(accountIDs)
	if err != nil {
		return framework.TextResult(""), err
	}
	timeout, _ := args["timeout"].(float64)
	timeoutSeconds, err := nrqlTimeoutSeconds(timeout)
	if err != nil {
		return framework.TextResult(""), err
	}
	gql := `query CrossAccountNRQL($accountIds: [Int!]!, $query: Nrql!, $timeout: Seconds) {
	  actor {
		nrql(accounts: $accountIds, query: $query, timeout: $timeout) {
		  results
		  metadata {
			timeWindow { begin end }
			facets
		  }
		}
	  }
	}`
	accountVariables := make([]interface{}, len(ids))
	for i, id := range ids {
		accountVariables[i] = id
	}
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountIds": accountVariables, "query": strings.TrimSpace(query), "timeout": timeoutSeconds,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("cross-account NRQL query failed: %w", err)
	}
	nrqlResult, _ := actor["nrql"].(map[string]interface{})
	if nrqlResult == nil {
		return framework.TextResult("No results found"), nil
	}
	if errMsg, ok := nrqlResult["error"].(string); ok && errMsg != "" {
		return framework.TextResult(""), fmt.Errorf("NRQL error: %s", errMsg)
	}
	rawResults, _ := nrqlResult["results"].([]interface{})
	var results []map[string]interface{}
	for _, r := range rawResults {
		if m, ok := r.(map[string]interface{}); ok {
			results = append(results, m)
		}
	}
	if len(results) == 0 {
		return framework.TextResult("No results found"), nil
	}
	return framework.TextResult(formatResults(results)), nil
}
func (t *CrossAccountNRQLTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(5),
		framework.WithPII(true),
	)
}

func (t *CrossAccountNRQLTool) OutputSchema() *mcp.ToolOutputSchema {
	schema := mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"results": map[string]interface{}{
				"type":        "array",
				"description": "Array of result objects matching the NRQL query",
				"items": map[string]interface{}{
					"type":        "object",
					"description": "Individual result row with dynamic fields based on query",
				},
			},
			"metadata": map[string]interface{}{
				"type":        "object",
				"description": "Query metadata including time window and facets",
				"properties": map[string]interface{}{
					"timeWindow": map[string]interface{}{
						"type":        "object",
						"description": "Time range of the query",
						"properties": map[string]interface{}{
							"begin": map[string]interface{}{
								"type":        "number",
								"description": "Start timestamp in milliseconds",
							},
							"end": map[string]interface{}{
								"type":        "number",
								"description": "End timestamp in milliseconds",
							},
						},
					},
					"facets": map[string]interface{}{
						"type":        "array",
						"description": "List of facet fields used in the query",
						"items": map[string]interface{}{
							"type": "string",
						},
					},
				},
			},
		},
	}
	return &schema
}
