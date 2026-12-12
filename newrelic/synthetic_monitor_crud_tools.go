package newrelic

import (
	"fmt"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/mark3labs/mcp-go/mcp"
)

var syntheticsPeriods = []string{
	"EVERY_MINUTE", "EVERY_5_MINUTES", "EVERY_10_MINUTES", "EVERY_15_MINUTES", "EVERY_30_MINUTES",
	"EVERY_HOUR", "EVERY_6_HOURS", "EVERY_12_HOURS", "EVERY_DAY",
}

func syntheticEnum(value string, allowed []string, defaultValue, field string) (string, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		value = defaultValue
	}
	for _, candidate := range allowed {
		if candidate == value {
			return value, nil
		}
	}
	return "", fmt.Errorf("unsupported %s value %q", field, value)
}

func syntheticCSV(value, defaultValue, field string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		value = defaultValue
	}
	values := make([]string, 0)
	seen := make(map[string]bool)
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			return nil, fmt.Errorf("%s must not contain blank values", field)
		}
		if !seen[item] {
			seen[item] = true
			values = append(values, item)
		}
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("%s is required", field)
	}
	return values, nil
}

func syntheticMonitorFields(args map[string]interface{}, monitorType string, creating bool) (map[string]interface{}, error) {
	name, _ := args["name"].(string)
	uri, _ := args["uri"].(string)
	script, _ := args["script"].(string)
	scriptType, _ := args["script_type"].(string)
	browsersText, _ := args["browsers"].(string)
	devicesText, _ := args["devices"].(string)
	locationsText, _ := args["locations"].(string)
	periodText, _ := args["period"].(string)
	statusText, _ := args["status"].(string)
	monitor := make(map[string]interface{})
	isScripted := monitorType == "SCRIPT_API" || monitorType == "SCRIPT_BROWSER"
	isBrowser := monitorType == "SIMPLE_BROWSER" || monitorType == "SCRIPT_BROWSER"
	if strings.TrimSpace(uri) != "" && monitorType != "SIMPLE_BROWSER" {
		return nil, fmt.Errorf("uri is only supported for simple browser monitors")
	}
	if strings.TrimSpace(script) != "" && !isScripted {
		return nil, fmt.Errorf("script is only supported for scripted monitors")
	}
	if strings.TrimSpace(scriptType) != "" && monitorType != "SCRIPT_BROWSER" {
		return nil, fmt.Errorf("script_type is only supported for scripted browser monitors")
	}
	if (strings.TrimSpace(browsersText) != "" || strings.TrimSpace(devicesText) != "") && !isBrowser {
		return nil, fmt.Errorf("browsers and devices are only supported for browser monitors")
	}
	if creating && strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	if strings.TrimSpace(name) != "" {
		monitor["name"] = strings.TrimSpace(name)
	}
	if strings.TrimSpace(uri) != "" {
		monitor["uri"] = strings.TrimSpace(uri)
	}
	if monitorType == "SIMPLE_BROWSER" && creating && strings.TrimSpace(uri) == "" {
		return nil, fmt.Errorf("uri is required for a simple browser monitor")
	}
	if (monitorType == "SCRIPT_API" || monitorType == "SCRIPT_BROWSER") && creating && strings.TrimSpace(script) == "" {
		return nil, fmt.Errorf("script is required for a scripted monitor")
	}
	if strings.TrimSpace(script) != "" {
		monitor["script"] = script
	}
	if creating || strings.TrimSpace(locationsText) != "" {
		publicLocations, err := syntheticCSV(locationsText, "US_EAST_1,US_WEST_1", "locations")
		if err != nil {
			return nil, err
		}
		monitor["locations"] = map[string]interface{}{"public": publicLocations}
	}
	if creating || strings.TrimSpace(periodText) != "" {
		period, err := syntheticEnum(periodText, syntheticsPeriods, "EVERY_5_MINUTES", "period")
		if err != nil {
			return nil, err
		}
		monitor["period"] = period
	}
	if creating || strings.TrimSpace(statusText) != "" {
		status, err := syntheticEnum(statusText, []string{"ENABLED", "DISABLED", "MUTED"}, "ENABLED", "status")
		if err != nil {
			return nil, err
		}
		monitor["status"] = status
	}
	if monitorType == "SIMPLE_BROWSER" || monitorType == "SCRIPT_BROWSER" {
		if creating || strings.TrimSpace(browsersText) != "" {
			browsers, err := syntheticCSV(browsersText, "CHROME", "browsers")
			if err != nil {
				return nil, err
			}
			for i, browser := range browsers {
				normalized, err := syntheticEnum(browser, []string{"CHROME", "EDGE", "FIREFOX", "NONE"}, "", "browser")
				if err != nil {
					return nil, err
				}
				browsers[i] = normalized
			}
			monitor["browsers"] = browsers
		}
		if creating || strings.TrimSpace(devicesText) != "" {
			devices, err := syntheticCSV(devicesText, "DESKTOP", "devices")
			if err != nil {
				return nil, err
			}
			for i, device := range devices {
				normalized, err := syntheticEnum(device, []string{"DESKTOP", "MOBILE_LANDSCAPE", "MOBILE_PORTRAIT", "TABLET_LANDSCAPE", "TABLET_PORTRAIT", "NONE"}, "", "device")
				if err != nil {
					return nil, err
				}
				devices[i] = normalized
			}
			monitor["devices"] = devices
		}
	}
	if monitorType == "SCRIPT_BROWSER" {
		if creating || strings.TrimSpace(scriptType) != "" {
			value, err := syntheticEnum(scriptType, []string{"NATIVE_PLAYWRIGHT", "SCRIPTED_BROWSER"}, "SCRIPTED_BROWSER", "script_type")
			if err != nil {
				return nil, err
			}
			monitor["scriptType"] = value
		}
	}
	if monitorType == "SCRIPT_API" || monitorType == "SCRIPT_BROWSER" || monitorType == "SIMPLE_BROWSER" {
		runtimeType, _ := args["runtime_type"].(string)
		runtimeVersion, _ := args["runtime_type_version"].(string)
		if strings.TrimSpace(runtimeType) != "" || strings.TrimSpace(runtimeVersion) != "" {
			if strings.TrimSpace(runtimeType) == "" || strings.TrimSpace(runtimeVersion) == "" {
				return nil, fmt.Errorf("runtime_type and runtime_type_version must be provided together")
			}
			monitor["runtime"] = map[string]interface{}{"runtimeType": strings.TrimSpace(runtimeType), "runtimeTypeVersion": strings.TrimSpace(runtimeVersion)}
		}
	}
	return monitor, nil
}

func syntheticsApplicationError(result map[string]interface{}) string {
	errors, _ := result["errors"].([]interface{})
	if len(errors) == 0 {
		return ""
	}
	for _, rawError := range errors {
		if apiError, ok := rawError.(map[string]interface{}); ok {
			if description, ok := apiError["description"].(string); ok && description != "" {
				return description
			}
		}
	}
	return "synthetic monitor response included an application error without a description"
}

func createSyntheticMonitor(ctx framework.CallContext, client *Client, args map[string]interface{}, toolType, mutationRoot, inputType string) (string, error) {
	name, _ := args["name"].(string)
	monitor, err := syntheticMonitorFields(args, toolType, true)
	if err != nil {
		return "", err
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, client, accountID)
	if err != nil {
		return "", fmt.Errorf("failed to get account ID: %w", err)
	}
	gql := fmt.Sprintf(`mutation CreateSyntheticMonitor($accountId: Int!, $monitor: %s!) {
	  %s(accountId: $accountId, monitor: $monitor) {
		monitor { guid name }
		errors { type description }
	  }
}`, inputType, mutationRoot)
	data, err := client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"accountId": aid, "monitor": monitor})
	if err != nil {
		return "", fmt.Errorf("failed to create synthetic monitor: %w", err)
	}
	result, _ := data[mutationRoot].(map[string]interface{})
	if result == nil {
		return "", fmt.Errorf("unexpected synthetic monitor create response")
	}
	if message := syntheticsApplicationError(result); message != "" {
		return "", fmt.Errorf("API error: %s", message)
	}
	created, _ := result["monitor"].(map[string]interface{})
	guid, _ := created["guid"].(string)
	if guid == "" {
		return "", fmt.Errorf("synthetic monitor creation returned no GUID")
	}
	if name == "" {
		name, _ = created["name"].(string)
	}
	return fmt.Sprintf("%s (GUID: %s)", name, guid), nil
}

func updateSyntheticMonitor(ctx framework.CallContext, client *Client, args map[string]interface{}, toolType, mutationRoot, inputType string) (string, error) {
	guid, _ := args["monitor_guid"].(string)
	guid = strings.TrimSpace(guid)
	if guid == "" {
		return "", fmt.Errorf("monitor_guid is required")
	}
	monitor, err := syntheticMonitorFields(args, toolType, false)
	if err != nil {
		return "", err
	}
	if len(monitor) == 0 {
		return "", fmt.Errorf("at least one monitor field must be updated")
	}
	gql := fmt.Sprintf(`mutation UpdateSyntheticMonitor($guid: EntityGuid!, $monitor: %s!) {
	  %s(guid: $guid, monitor: $monitor) {
		monitor { guid name }
		errors { type description }
	  }
}`, inputType, mutationRoot)
	data, err := client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{"guid": guid, "monitor": monitor})
	if err != nil {
		return "", fmt.Errorf("failed to update synthetic monitor: %w", err)
	}
	result, _ := data[mutationRoot].(map[string]interface{})
	if result == nil {
		return "", fmt.Errorf("unexpected synthetic monitor update response")
	}
	if message := syntheticsApplicationError(result); message != "" {
		return "", fmt.Errorf("API error: %s", message)
	}
	updated, _ := result["monitor"].(map[string]interface{})
	updatedGUID, _ := updated["guid"].(string)
	if updatedGUID != guid {
		return "", fmt.Errorf("synthetic monitor update response did not confirm monitor %q", guid)
	}
	return fmt.Sprintf("Updated synthetic monitor: %s", guid), nil
}

func syntheticMonitorToolSchema(toolType string, updating bool) mcp.ToolInputSchema {
	periodProperty := map[string]interface{}{"type": "string", "enum": syntheticsPeriods}
	statusProperty := map[string]interface{}{"type": "string", "enum": []string{"ENABLED", "DISABLED", "MUTED"}}
	if !updating {
		periodProperty["default"] = "EVERY_5_MINUTES"
		statusProperty["default"] = "ENABLED"
	}
	properties := map[string]interface{}{
		"name":       map[string]interface{}{"type": "string", "description": "Monitor name"},
		"period":     periodProperty,
		"status":     statusProperty,
		"locations":  map[string]interface{}{"type": "string", "description": "Comma-separated public location IDs"},
		"account_id": map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
	}
	if toolType == "SIMPLE_BROWSER" {
		properties["uri"] = map[string]interface{}{"type": "string", "description": "URL to monitor"}
		properties["browsers"] = map[string]interface{}{"type": "string", "description": "Comma-separated browser enum values (default CHROME)"}
		properties["devices"] = map[string]interface{}{"type": "string", "description": "Comma-separated device enum values (default DESKTOP)"}
	}
	if toolType == "SCRIPT_API" || toolType == "SCRIPT_BROWSER" {
		properties["script"] = map[string]interface{}{"type": "string", "description": "Monitor script source; use secure credential references, never embed raw credentials"}
		properties["runtime_type"] = map[string]interface{}{"type": "string", "description": "Optional runtime type (must pair with runtime_type_version)"}
		properties["runtime_type_version"] = map[string]interface{}{"type": "string", "description": "Optional runtime version (must pair with runtime_type)"}
	}
	if toolType == "SCRIPT_BROWSER" {
		properties["browsers"] = map[string]interface{}{"type": "string", "description": "Comma-separated browser enum values (default CHROME)"}
		properties["devices"] = map[string]interface{}{"type": "string", "description": "Comma-separated device enum values (default DESKTOP)"}
		properties["script_type"] = map[string]interface{}{"type": "string", "enum": []string{"NATIVE_PLAYWRIGHT", "SCRIPTED_BROWSER"}, "default": "SCRIPTED_BROWSER"}
	}
	if updating {
		for _, field := range []string{"period", "status"} {
			property, _ := properties[field].(map[string]interface{})
			delete(property, "default")
		}
		properties["monitor_guid"] = map[string]interface{}{"type": "string", "description": "Monitor GUID to update"}
		delete(properties, "account_id")
		return mcp.ToolInputSchema{Type: "object", Properties: properties, Required: []string{"monitor_guid"}}
	}
	properties["locations"].(map[string]interface{})["default"] = "US_EAST_1,US_WEST_1"
	required := []string{"name"}
	if toolType == "SIMPLE_BROWSER" {
		required = append(required, "uri")
	}
	if toolType == "SCRIPT_API" || toolType == "SCRIPT_BROWSER" {
		required = append(required, "script")
	}
	return mcp.ToolInputSchema{Type: "object", Properties: properties, Required: required}
}

func syntheticMutationOutputSchema() *mcp.ToolOutputSchema {
	return &mcp.ToolOutputSchema{Type: "object", Properties: map[string]interface{}{
		"guid": map[string]interface{}{"type": "string", "description": "Synthetic monitor GUID"},
		"name": map[string]interface{}{"type": "string", "description": "Synthetic monitor name"},
	}}
}

func syntheticWriteProfile() *framework.EnforcerProfile {
	return framework.NewEnforcerProfile(
		framework.WithRisk(framework.RiskMed), framework.WithImpact(framework.ImpactWrite),
		framework.WithResourceCost(3), framework.WithPII(false), framework.WithIdempotent(false),
	)
}

type CreateSimpleBrowserMonitorTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateSimpleBrowserMonitorTool) Name() string { return "create_simple_browser_monitor" }
func (t *CreateSimpleBrowserMonitorTool) Description() string {
	return "Create a simple browser monitor (requires --write-enabled)"
}
func (t *CreateSimpleBrowserMonitorTool) Title() string { return "Create Simple Browser Monitor" }
func (t *CreateSimpleBrowserMonitorTool) Schema() mcp.ToolInputSchema {
	return syntheticMonitorToolSchema("SIMPLE_BROWSER", false)
}
func (t *CreateSimpleBrowserMonitorTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	message, err := createSyntheticMonitor(ctx, t.client, args, "SIMPLE_BROWSER", "syntheticsCreateSimpleBrowserMonitor", "SyntheticsCreateSimpleBrowserMonitorInput")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult("Created simple browser monitor: " + message), nil
}
func (t *CreateSimpleBrowserMonitorTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *CreateSimpleBrowserMonitorTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type CreateScriptedAPIMonitorTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateScriptedAPIMonitorTool) Name() string { return "create_scripted_api_monitor" }
func (t *CreateScriptedAPIMonitorTool) Description() string {
	return "Create a scripted API monitor (requires --write-enabled)"
}
func (t *CreateScriptedAPIMonitorTool) Title() string { return "Create Scripted API Monitor" }
func (t *CreateScriptedAPIMonitorTool) Schema() mcp.ToolInputSchema {
	return syntheticMonitorToolSchema("SCRIPT_API", false)
}
func (t *CreateScriptedAPIMonitorTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	message, err := createSyntheticMonitor(ctx, t.client, args, "SCRIPT_API", "syntheticsCreateScriptApiMonitor", "SyntheticsCreateScriptApiMonitorInput")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult("Created scripted API monitor: " + message), nil
}
func (t *CreateScriptedAPIMonitorTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *CreateScriptedAPIMonitorTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type CreateScriptedBrowserMonitorTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreateScriptedBrowserMonitorTool) Name() string { return "create_scripted_browser_monitor" }
func (t *CreateScriptedBrowserMonitorTool) Description() string {
	return "Create a scripted browser monitor (requires --write-enabled)"
}
func (t *CreateScriptedBrowserMonitorTool) Title() string { return "Create Scripted Browser Monitor" }
func (t *CreateScriptedBrowserMonitorTool) Schema() mcp.ToolInputSchema {
	return syntheticMonitorToolSchema("SCRIPT_BROWSER", false)
}
func (t *CreateScriptedBrowserMonitorTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	message, err := createSyntheticMonitor(ctx, t.client, args, "SCRIPT_BROWSER", "syntheticsCreateScriptBrowserMonitor", "SyntheticsCreateScriptBrowserMonitorInput")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult("Created scripted browser monitor: " + message), nil
}
func (t *CreateScriptedBrowserMonitorTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *CreateScriptedBrowserMonitorTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type CreatePrivateLocationTool struct {
	framework.BaseTool
	client *Client
}

func (t *CreatePrivateLocationTool) Name() string { return "create_private_location" }
func (t *CreatePrivateLocationTool) Description() string {
	return "Create a private synthetic location record (requires --write-enabled)"
}
func (t *CreatePrivateLocationTool) Title() string { return "Create Private Location" }
func (t *CreatePrivateLocationTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"name":                      map[string]interface{}{"type": "string", "description": "Private location name"},
		"description":               map[string]interface{}{"type": "string", "description": "Optional private location description"},
		"account_id":                map[string]interface{}{"type": "string", "description": "Account ID (optional)"},
		"shared":                    map[string]interface{}{"type": "boolean", "description": "Whether this location is shared", "default": false},
		"verified_script_execution": map[string]interface{}{"type": "boolean", "description": "Enable verified script execution", "default": false},
	}, Required: []string{"name"}}
}
func (t *CreatePrivateLocationTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	name, _ := args["name"].(string)
	if strings.TrimSpace(name) == "" {
		return framework.TextResult(""), fmt.Errorf("name is required")
	}
	accountID, _ := args["account_id"].(string)
	aid, err := resolveAccountIDInt32(ctx, t.client, accountID)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to get account ID: %w", err)
	}
	shared, _ := args["shared"].(bool)
	verified, _ := args["verified_script_execution"].(bool)
	description, _ := args["description"].(string)
	gql := `mutation CreatePrivateLocation($accountId: Int!, $name: String!, $description: String, $shared: Boolean, $verifiedScriptExecution: Boolean!) {
	  syntheticsCreatePrivateLocation(accountId: $accountId, name: $name, description: $description, shared: $shared, verifiedScriptExecution: $verifiedScriptExecution) {
		guid name errors { type description }
	  }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, map[string]interface{}{
		"accountId": aid, "name": strings.TrimSpace(name), "description": description, "shared": shared, "verifiedScriptExecution": verified,
	})
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to create private location: %w", err)
	}
	result, _ := data["syntheticsCreatePrivateLocation"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected private location response")
	}
	if message := syntheticsApplicationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("API error: %s", message)
	}
	guid, _ := result["guid"].(string)
	if guid == "" {
		return framework.TextResult(""), fmt.Errorf("private location creation returned no GUID")
	}
	return framework.TextResult(fmt.Sprintf("Created private location: %s (GUID: %s)", name, guid)), nil
}
func (t *CreatePrivateLocationTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *CreatePrivateLocationTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type UpdateSimpleBrowserMonitorTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateSimpleBrowserMonitorTool) Name() string { return "update_simple_browser_monitor" }
func (t *UpdateSimpleBrowserMonitorTool) Description() string {
	return "Update a simple browser monitor (requires --write-enabled)"
}
func (t *UpdateSimpleBrowserMonitorTool) Title() string { return "Update Simple Browser Monitor" }
func (t *UpdateSimpleBrowserMonitorTool) Schema() mcp.ToolInputSchema {
	return syntheticMonitorToolSchema("SIMPLE_BROWSER", true)
}
func (t *UpdateSimpleBrowserMonitorTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	message, err := updateSyntheticMonitor(ctx, t.client, args, "SIMPLE_BROWSER", "syntheticsUpdateSimpleBrowserMonitor", "SyntheticsUpdateSimpleBrowserMonitorInput")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult(message), nil
}
func (t *UpdateSimpleBrowserMonitorTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *UpdateSimpleBrowserMonitorTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type UpdateScriptedAPIMonitorTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateScriptedAPIMonitorTool) Name() string { return "update_scripted_api_monitor" }
func (t *UpdateScriptedAPIMonitorTool) Description() string {
	return "Update a scripted API monitor (requires --write-enabled)"
}
func (t *UpdateScriptedAPIMonitorTool) Title() string { return "Update Scripted API Monitor" }
func (t *UpdateScriptedAPIMonitorTool) Schema() mcp.ToolInputSchema {
	return syntheticMonitorToolSchema("SCRIPT_API", true)
}
func (t *UpdateScriptedAPIMonitorTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	message, err := updateSyntheticMonitor(ctx, t.client, args, "SCRIPT_API", "syntheticsUpdateScriptApiMonitor", "SyntheticsUpdateScriptApiMonitorInput")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult(message), nil
}
func (t *UpdateScriptedAPIMonitorTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *UpdateScriptedAPIMonitorTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type UpdateScriptedBrowserMonitorTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdateScriptedBrowserMonitorTool) Name() string { return "update_scripted_browser_monitor" }
func (t *UpdateScriptedBrowserMonitorTool) Description() string {
	return "Update a scripted browser monitor (requires --write-enabled)"
}
func (t *UpdateScriptedBrowserMonitorTool) Title() string { return "Update Scripted Browser Monitor" }
func (t *UpdateScriptedBrowserMonitorTool) Schema() mcp.ToolInputSchema {
	return syntheticMonitorToolSchema("SCRIPT_BROWSER", true)
}
func (t *UpdateScriptedBrowserMonitorTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	message, err := updateSyntheticMonitor(ctx, t.client, args, "SCRIPT_BROWSER", "syntheticsUpdateScriptBrowserMonitor", "SyntheticsUpdateScriptBrowserMonitorInput")
	if err != nil {
		return framework.TextResult(""), err
	}
	return framework.TextResult(message), nil
}
func (t *UpdateScriptedBrowserMonitorTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *UpdateScriptedBrowserMonitorTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}

type UpdatePrivateLocationTool struct {
	framework.BaseTool
	client *Client
}

func (t *UpdatePrivateLocationTool) Name() string { return "update_private_location" }
func (t *UpdatePrivateLocationTool) Description() string {
	return "Update a private synthetic location (requires --write-enabled)"
}
func (t *UpdatePrivateLocationTool) Title() string { return "Update Private Location" }
func (t *UpdatePrivateLocationTool) Schema() mcp.ToolInputSchema {
	return mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{
		"monitor_guid":              map[string]interface{}{"type": "string", "description": "Private location GUID"},
		"description":               map[string]interface{}{"type": "string", "description": "Updated location description"},
		"shared":                    map[string]interface{}{"type": "boolean", "description": "Whether this location is shared"},
		"verified_script_execution": map[string]interface{}{"type": "boolean", "description": "Enable verified script execution"},
	}, Required: []string{"monitor_guid"}}
}
func (t *UpdatePrivateLocationTool) Handle(ctx framework.CallContext, args map[string]interface{}) (framework.ToolResult, error) {
	guid, _ := args["monitor_guid"].(string)
	guid = strings.TrimSpace(guid)
	if guid == "" {
		return framework.TextResult(""), fmt.Errorf("monitor_guid is required")
	}
	variables := map[string]interface{}{"guid": guid}
	if value, ok := args["description"].(string); ok {
		variables["description"] = value
	}
	if value, ok := args["shared"].(bool); ok {
		variables["shared"] = value
	}
	if value, ok := args["verified_script_execution"].(bool); ok {
		variables["verifiedScriptExecution"] = value
	}
	if len(variables) == 1 {
		return framework.TextResult(""), fmt.Errorf("at least one private location field must be updated")
	}
	gql := `mutation UpdatePrivateLocation($guid: EntityGuid!, $description: String, $shared: Boolean, $verifiedScriptExecution: Boolean) {
	  syntheticsUpdatePrivateLocation(guid: $guid, description: $description, shared: $shared, verifiedScriptExecution: $verifiedScriptExecution) {
		guid name errors { type description }
	  }
}`
	data, err := t.client.rawGraphQueryWithVariables(ctx, gql, variables)
	if err != nil {
		return framework.TextResult(""), fmt.Errorf("failed to update private location: %w", err)
	}
	result, _ := data["syntheticsUpdatePrivateLocation"].(map[string]interface{})
	if result == nil {
		return framework.TextResult(""), fmt.Errorf("unexpected private location update response")
	}
	if message := syntheticsApplicationError(result); message != "" {
		return framework.TextResult(""), fmt.Errorf("API error: %s", message)
	}
	if result["guid"] != guid {
		return framework.TextResult(""), fmt.Errorf("private location update did not confirm GUID %q", guid)
	}
	return framework.TextResult(fmt.Sprintf("Updated private location: %s", guid)), nil
}
func (t *UpdatePrivateLocationTool) EnforcerProfile(args map[string]interface{}) *framework.EnforcerProfile {
	return syntheticWriteProfile()
}
func (t *UpdatePrivateLocationTool) OutputSchema() *mcp.ToolOutputSchema {
	return syntheticMutationOutputSchema()
}
