// Package cmd implements the CLI commands for ot-example.
package cmd

import (
	"fmt"
	"os"

	"github.com/docopt/docopt-go"
)

// Version is the application version string.
const Version = "ot-example 1.0.0 (go)"

// Usage is the docopt usage string shown by --help.
const Usage = `ot-example - A minimal task manager demonstrating the Optimus Textum (OT) CLI standard.

Usage:
  ot-example list [--json] [-o FILE]
  ot-example add <title> [-p PRIORITY]
  ot-example done <id>
  ot-example tui
  ot-example --full-help
  ot-example --version
  ot-example --help

Commands:
  list        List all tasks
  add         Add a new task
  done        Mark a task as done
  tui         Launch interactive terminal UI

Options:
  -h --help       Show this help message
  --version       Show version information
  --full-help     Show complete markdown documentation
  --json          Output in JSON format
  -o FILE         Write output to FILE instead of stdout
  -p PRIORITY     Task priority: low, medium, high [default: medium]
`

// Execute is the main entry point for the CLI. It parses arguments with docopt
// and dispatches to the appropriate subcommand handler.
func Execute() {
	// Parse arguments with docopt.
	// We set optionsFirst=false so flags can appear anywhere,
	// and help=false so we handle --help ourselves via the parsed map.
	args, err := docopt.ParseArgs(Usage, os.Args[1:], "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// --version: docopt handles this via the version parameter, but we also
	// check explicitly to be safe.
	if v, _ := args.Bool("--version"); v {
		fmt.Println(Version)
		os.Exit(0)
	}

	// --full-help: print complete markdown documentation.
	if v, _ := args.Bool("--full-help"); v {
		PrintFullHelp()
		os.Exit(0)
	}

	// Dispatch to subcommands.
	switch {
	case mustBool(args, "list"):
		jsonFlag, _ := args.Bool("--json")
		outFile, _ := args.String("-o")
		RunList(jsonFlag, outFile)

	case mustBool(args, "add"):
		title, _ := args.String("<title>")
		priority, _ := args.String("-p")
		RunAdd(title, priority)

	case mustBool(args, "done"):
		idStr, _ := args.String("<id>")
		RunDone(idStr)

	case mustBool(args, "tui"):
		RunTUI()

	default:
		fmt.Print(Usage)
		os.Exit(0)
	}
}

// mustBool retrieves a boolean flag from docopt args, returning false on error.
func mustBool(args docopt.Opts, key string) bool {
	v, _ := args.Bool(key)
	return v
}
