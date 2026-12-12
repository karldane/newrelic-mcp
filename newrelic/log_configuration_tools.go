package newrelic

import (
	"fmt"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

func minimizedLogConfigurationRules(value interface{}, allowedFields ...string) []map[string]interface{} {
	rawRules, _ := value.([]interface{})
	rules := make([]map[string]interface{}, 0, len(rawRules))
	for _, rawRule := range rawRules {
		rule, ok := rawRule.(map[string]interface{})
		if !ok {
			continue
		}
		minimized := make(map[string]interface{}, len(allowedFields))
		for _, field := range allowedFields {
			if fieldValue, exists := rule[field]; exists {
				minimized[field] = fieldValue
			}
		}
		rules = append(rules, minimized)
	}
	return rules
}

type ListLogParsingRulesTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListLogParsingRulesTool) Name() string { return "list_log_parsing_rules" }
func (t *ListLogParsingRulesTool) Description() string {
	return "List log parsing rules without creator/updater identity fields"
}
func (t *ListLogParsingRulesTool) Title() string { return "Log Parsing Rules" }
func (t *ListLogParsingRulesTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
	}}
}
func (t *ListLogParsingRulesTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListLogParsingRules($accountId: Int!) {
	  actor {
		account(id: $accountId) {
		  logConfigurations {
			parsingRules { accountId attribute deleted description enabled grok id lucene nrql source updatedAt }
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query log parsing rules: %w", err)
	}
	account, _ := actor["account"].(map[string]interface{})
	configuration, _ := account["logConfigurations"].(map[string]interface{})
	rules := minimizedLogConfigurationRules(configuration["parsingRules"],
		"accountId", "attribute", "deleted", "description", "enabled", "grok", "id", "lucene", "nrql", "source", "updatedAt")
	if len(rules) == 0 {
		return framework.TextResult("No log parsing rules found"), nil
	}
	return framework.TextResult(formatResults(rules)), nil
}
func (t *ListLogParsingRulesTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow), framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2), framework.WithPII(false),
	)
}
func (t *ListLogParsingRulesTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"parsingRules": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
			"accountId":   map[string]interface{}{"type": "integer"},
			"attribute":   map[string]interface{}{"type": "string"},
			"deleted":     map[string]interface{}{"type": "boolean"},
			"description": map[string]interface{}{"type": "string"},
			"enabled":     map[string]interface{}{"type": "boolean"},
			"grok":        map[string]interface{}{"type": "string"},
			"id":          map[string]interface{}{"type": "string"},
			"lucene":      map[string]interface{}{"type": "string"},
			"nrql":        map[string]interface{}{"type": "string"},
			"source":      map[string]interface{}{"type": "string"},
			"updatedAt":   map[string]interface{}{"type": "string"},
		}}},
	}}
}

type ListDataPartitionRulesTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListDataPartitionRulesTool) Name() string { return "list_data_partition_rules" }
func (t *ListDataPartitionRulesTool) Description() string {
	return "List data partition rules without identity fields or deprecated matching criteria"
}
func (t *ListDataPartitionRulesTool) Title() string { return "Data Partition Rules" }
func (t *ListDataPartitionRulesTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
	}}
}
func (t *ListDataPartitionRulesTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := `query ListDataPartitionRules($accountId: Int!) {
	  actor {
		account(id: $accountId) {
		  logConfigurations {
			dataPartitionRules { createdAt deleted description enabled id nrql retentionPolicy targetDataPartition updatedAt }
		  }
		}
	  }
	}`
	actor, err := t.client.actorGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query data partition rules: %w", err)
	}
	account, _ := actor["account"].(map[string]interface{})
	configuration, _ := account["logConfigurations"].(map[string]interface{})
	rules := minimizedLogConfigurationRules(configuration["dataPartitionRules"],
		"createdAt", "deleted", "description", "enabled", "id", "nrql", "retentionPolicy", "targetDataPartition", "updatedAt")
	if len(rules) == 0 {
		return framework.TextResult("No data partition rules found"), nil
	}
	return framework.TextResult(formatResults(rules)), nil
}
func (t *ListDataPartitionRulesTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow), framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2), framework.WithPII(false),
	)
}
func (t *ListDataPartitionRulesTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"dataPartitionRules": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{
			"createdAt":           map[string]interface{}{"type": "string"},
			"deleted":             map[string]interface{}{"type": "boolean"},
			"description":         map[string]interface{}{"type": "string"},
			"enabled":             map[string]interface{}{"type": "boolean"},
			"id":                  map[string]interface{}{"type": "string"},
			"nrql":                map[string]interface{}{"type": "string"},
			"retentionPolicy":     map[string]interface{}{"type": "string"},
			"targetDataPartition": map[string]interface{}{"type": "string"},
			"updatedAt":           map[string]interface{}{"type": "string"},
		}}},
	}}
}
