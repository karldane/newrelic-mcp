package main

import (
	"fmt"
	"os"

	"github.com/karldane/newrelic-mcp/internal/apibaseline"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: verifycmd MANIFEST ROOT")
		os.Exit(2)
	}
	manifest, err := apibaseline.LoadManifest(os.Args[1])
	if err == nil {
		err = apibaseline.VerifyChecksums(manifest, os.Args[2])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
