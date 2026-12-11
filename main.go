package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/karldane/mcp-framework/framework"
	"github.com/karldane/newrelic-mcp/newrelic"
)

func main() {
	// Get API key from environment early for scan mode
	apiKey := os.Getenv("NEWRELIC_API_KEY")
	region := strings.ToLower(os.Getenv("NEWRELIC_REGION"))
	if region == "" {
		region = "us"
	}

	// Create server BEFORE flag parsing. Region selection is explicit so an
	// unsupported value cannot silently fall back to the US endpoint.
	server := newrelic.NewServerWithRegion(apiKey, region, false)
	if server == nil {
		fmt.Fprintf(os.Stderr, "Error: unsupported NEWRELIC_REGION %q (want us, eu, or jp)\n", region)
		os.Exit(1)
	}

	// Handle --scan flag BEFORE flag.Parse() to avoid "flag not defined" error
	if framework.HandleScanFlag(server.Server) {
		// HandleScanFlag exits the program on success
		return
	}

	// Define command-line flags
	writeEnabled := flag.Bool("write-enabled", false, "Enable write tools (disabled by default for safety)")
	flag.Parse()

	// Also check WRITE_ENABLED env var (for Smithery config support)
	writeEnv := os.Getenv("WRITE_ENABLED")
	if writeEnv == "true" || writeEnv == "1" {
		*writeEnabled = true
	}

	// Check for API key after flag parsing (scan mode doesn't need it)
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Error: NEWRELIC_API_KEY environment variable is required")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Usage:")
		fmt.Fprintln(os.Stderr, "  export NEWRELIC_API_KEY=your_api_key_here")
		fmt.Fprintln(os.Stderr, "  export NEWRELIC_REGION=us  # or 'eu'/'jp' (optional, defaults to us)")
		fmt.Fprintln(os.Stderr, "  /path/to/newrelic-mcp")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Note: select the region matching your New Relic account")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Flags:")
		fmt.Fprintln(os.Stderr, "  -write-enabled    Enable write tools (acknowledge violations, create alerts, etc.)")
		os.Exit(1)
	}

	// Update write-enabled flag on existing server
	server.SetWriteEnabled(*writeEnabled)

	fmt.Fprintf(os.Stderr, "New Relic MCP Server initialized (%s region)\n", strings.ToUpper(region))

	if *writeEnabled {
		fmt.Fprintln(os.Stderr, "Write tools ENABLED")
	} else {
		fmt.Fprintln(os.Stderr, "Write tools disabled (use -write-enabled to enable)")
	}

	server.Initialize()

	fmt.Fprintf(os.Stderr, "Registered tools: %v\n", server.ListTools())
	fmt.Fprintln(os.Stderr, "Ready to serve requests via stdio...")

	// Start serving MCP requests via stdio (blocking)
	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
