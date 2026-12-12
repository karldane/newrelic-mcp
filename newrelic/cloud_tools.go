package newrelic

import (
	"fmt"
	"strconv"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

// ListCloudProvidersTool lists the cloud integrations available to an account.
type ListCloudProvidersTool struct {
	framework.BaseTool
	client *Client
}

func (t *ListCloudProvidersTool) Name() string { return "list_cloud_providers" }
func (t *ListCloudProvidersTool) Description() string {
	return "List cloud providers available to an account"
}
func (t *ListCloudProvidersTool) Title() string { return "Cloud Providers" }

func (t *ListCloudProvidersTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		},
	}
}

func (t *ListCloudProvidersTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	accountID, _ := args["account_id"].(string)
	if accountID != "" {
		if _, err := strconv.ParseUint(accountID, 10, 64); err != nil {
			return framework.TextResult(""), fmt.Errorf("invalid account_id: must be a decimal integer")
		}
	}
	aid, err := t.client.getOrDetectAccountID(ctx, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := fmt.Sprintf(`{
  actor {
    account(id: %s) {
      cloud {
        providers {
          id
          name
          slug
        }
      }
    }
  }
}`, aid)
	acct, err := t.client.nerdGraphQuery(ctx, gql)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to query cloud providers: %w", err)
	}
	cloud, _ := acct["cloud"].(map[string]interface{})
	if cloud == nil {
		return framework.TextResult("No cloud providers found"), nil
	}
	rawProviders, _ := cloud["providers"].([]interface{})
	var providers []map[string]interface{}
	for _, provider := range rawProviders {
		if item, ok := provider.(map[string]interface{}); ok {
			providers = append(providers, item)
		}
	}
	if len(providers) == 0 {
		return framework.TextResult("No cloud providers found"), nil
	}
	return framework.TextResult(formatResults(providers)), nil
}

func (t *ListCloudProvidersTool) OutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{
		Type: "object",
		Properties: map[string]interface{}{
			"providers": map[string]interface{}{
				"type":        "array",
				"description": "Cloud providers available for integration",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":   map[string]interface{}{"type": "integer", "description": "New Relic cloud provider identifier"},
						"name": map[string]interface{}{"type": "string", "description": "Cloud provider name"},
						"slug": map[string]interface{}{"type": "string", "description": "Cloud provider short name"},
					},
				},
			},
		},
	}
}

func (t *ListCloudProvidersTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskLow),
		framework.WithImpact(framework.ImpactRead),
		framework.WithResourceCost(2),
		framework.WithPII(false),
	)
}
