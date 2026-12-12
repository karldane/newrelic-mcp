package newrelic

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

func nrqlTimeoutSeconds(value float64) (int, error) {
	if value == 0 {
		value = 30
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 1 || value > 300 || math.Trunc(value) != value {
		return 0, fmt.Errorf("timeout must be a whole number of seconds between 1 and 300")
	}
	return int(value), nil
}

func (c *Client) asyncNRQL(ctx context.Context, accountID, query string, timeout float64, options map[string]interface{}) (map[string]interface{}, error) {
	parsedAccountID, err := strconv.ParseInt(accountID, 10, 32)
	if err != nil || parsedAccountID <= 0 {
		return nil, fmt.Errorf("invalid account_id: must be a positive 32-bit integer")
	}
	timeoutSeconds, err := nrqlTimeoutSeconds(timeout)
	if err != nil {
		return nil, err
	}
	if options != nil {
		for key := range options {
			if key != "eventNamespaces" {
				return nil, fmt.Errorf("invalid options field %q", key)
			}
		}
		if rawNamespaces, exists := options["eventNamespaces"]; exists {
			namespaces, ok := rawNamespaces.([]interface{})
			if !ok {
				return nil, fmt.Errorf("options.eventNamespaces must be a list of strings")
			}
			for _, rawNamespace := range namespaces {
				if _, ok := rawNamespace.(string); !ok {
					return nil, fmt.Errorf("options.eventNamespaces must contain only strings")
				}
			}
		}
	}
	gql := `query AsyncNRQL($accountId: Int!, $query: Nrql!, $timeout: Seconds, $options: NrqlQueryOptions) {
	  actor {
		account(id: $accountId) {
		  nrql(query: $query, async: true, timeout: $timeout, options: $options) {
			results
			queryProgress { queryId completed retryAfter retryDeadline resultExpiration }
		  }
		}
	  }
	}`
	actor, err := c.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": parsedAccountID, "query": query, "timeout": timeoutSeconds, "options": options,
	})
	if err != nil {
		return nil, err
	}
	account, _ := actor["account"].(map[string]interface{})
	if account == nil {
		return nil, fmt.Errorf("no account in response")
	}
	nrql, _ := account["nrql"].(map[string]interface{})
	if nrql == nil {
		return nil, fmt.Errorf("no nrql result in response")
	}
	if message, _ := nrql["error"].(string); message != "" {
		return nil, fmt.Errorf("NRQL error: %s", message)
	}
	return nrql, nil
}

// graphqlInputValue renders JSON-like tool arguments as GraphQL input values.
// GraphQL input object keys are names, not quoted JSON strings.
func graphqlInputValue(value interface{}) (string, error) {
	switch value := value.(type) {
	case nil:
		return "null", nil
	case string:
		return graphqlStringValue(value)
	case bool:
		return strconv.FormatBool(value), nil
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64), nil
	case float32:
		return strconv.FormatFloat(float64(value), 'f', -1, 32), nil
	case int:
		return strconv.Itoa(value), nil
	case int64:
		return strconv.FormatInt(value, 10), nil
	case []interface{}:
		parts := make([]string, len(value))
		for i, item := range value {
			encoded, err := graphqlInputValue(item)
			if err != nil {
				return "", err
			}
			parts[i] = encoded
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case map[string]interface{}:
		keys := make([]string, 0, len(value))
		for key := range value {
			if key == "" || !isGraphQLName(key) {
				return "", fmt.Errorf("invalid GraphQL input field name %q", key)
			}
			keys = append(keys, key)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, key := range keys {
			encoded, err := graphqlInputValue(value[key])
			if err != nil {
				return "", err
			}
			parts[i] = key + ": " + encoded
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	default:
		return "", fmt.Errorf("unsupported GraphQL input value %T", value)
	}
}

// graphqlStringValue quotes a GraphQL StringValue. strconv.Quote is not
// sufficient here because it may emit Go-only escapes such as \\a, \\v, or
// \\xNN, which GraphQL does not accept. Use GraphQL short escapes where
// available and valid unicode escapes for all other control characters.
func graphqlStringValue(value string) (string, error) {
	var encoded strings.Builder
	encoded.WriteByte('"')
	for len(value) > 0 {
		r, size := utf8.DecodeRuneInString(value)
		if r == utf8.RuneError && size == 1 {
			return "", fmt.Errorf("invalid UTF-8 in GraphQL string value")
		}
		value = value[size:]
		switch r {
		case '"', '\\':
			encoded.WriteByte('\\')
			encoded.WriteRune(r)
		case '\b':
			encoded.WriteString(`\b`)
		case '\f':
			encoded.WriteString(`\f`)
		case '\n':
			encoded.WriteString(`\n`)
		case '\r':
			encoded.WriteString(`\r`)
		case '\t':
			encoded.WriteString(`\t`)
		default:
			if unicode.IsControl(r) {
				encoded.WriteString(fmt.Sprintf(`\u%04X`, r))
			} else {
				encoded.WriteRune(r)
			}
		}
	}
	encoded.WriteByte('"')
	return encoded.String(), nil
}

func isGraphQLName(value string) bool {
	for i, r := range value {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (i == 0 || r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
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
		"timeout":    map[string]interface{}{"type": "number", "description": "Query timeout in seconds (1-300; defaults to 30)", "minimum": 1, "maximum": 300},
		"options": map[string]interface{}{"type": "object", "description": "NRQL query options", "properties": map[string]interface{}{
			"eventNamespaces": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
		}},
	}, Required: []string{"query"}}
}
func (t *NRQLAsyncQueryTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	query, _ := args["query"].(string)
	if strings.TrimSpace(query) == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: query")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	timeout, _ := args["timeout"].(float64)
	options, _ := args["options"].(map[string]interface{})
	nrql, err := t.client.asyncNRQL(ctx, strconv.FormatInt(aid, 10), strings.TrimSpace(query), timeout, options)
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
	queryID = strings.TrimSpace(queryID)
	if queryID == "" {
		return framework.TextResult(""), fmt.Errorf("missing required parameter: query_id")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query NRQLQueryProgress($accountId: Int!, $queryId: ID!) {
	  actor {
		account(id: $accountId) {
		  nrqlQueryProgress(queryId: $queryId) {
			results
			queryProgress { queryId completed retryAfter retryDeadline resultExpiration }
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "queryId": queryID})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("NRQL query progress failed: %w", err)
	}
	account, _ := actor["account"].(map[string]interface{})
	nrql, _ := account["nrqlQueryProgress"].(map[string]interface{})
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
			"retryAfter": map[string]interface{}{"type": "number"}, "retryDeadline": map[string]interface{}{"type": "number"}, "resultExpiration": map[string]interface{}{"type": "number"},
		}},
	}}
	return &schema
}
