// Command payrecon is a card-issuing reconciliation engine with an
// AI-agent investigation loop. Subcommands are added task by task.
package main

import (
	"fmt"
	"os"
)

const usage = `payrecon — card-issuing reconciliation with an AI investigation loop

Usage:
  payrecon <command> [flags]

Commands (added as the project grows):
  gen        generate a day of synthetic data with injected breaks   (PR-11)
  run        reconcile one day and report breaks                     (PR-18)
  mcp        start the MCP server for agent investigation            (PR-19)
  proposals  list, approve or reject agent adjustment proposals      (PR-25)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}
