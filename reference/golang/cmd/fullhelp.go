package cmd

import "fmt"

// fullHelpText is the complete markdown documentation for ot-example,
// following the Optimus Textum --full-help contract.
const fullHelpText = `# ot-example

A minimal task manager demonstrating the Optimus Textum (OT) CLI standard.

## Usage

` + "```" + `
ot-example list [--json] [-o FILE]
ot-example add <title> [-p PRIORITY]
ot-example done <id>
ot-example tui
ot-example --full-help
ot-example --version
ot-example --help
` + "```" + `

## Description

ot-example is a reference implementation of the Optimus Textum (OT) CLI standard,
written in Go. It implements a minimal task manager that stores tasks in a local
JSON file and supports all required and recommended OT conventions.

The tool demonstrates how a CLI can be equally usable by LLM agents, human
operators, and automated pipelines. Agents can discover all capabilities through
` + "`--full-help`" + `, humans can use ` + "`tui`" + ` for interactive operation, and pipelines can
consume structured output via ` + "`--json`" + `.

Tasks are persisted to ~/.ot-example/tasks.json.

## Commands

| Command | Description |
|---------|-------------|
| ` + "`list`" + `  | List all tasks. Supports ` + "`--json`" + ` for structured output and ` + "`-o FILE`" + ` to write to a file. |
| ` + "`add`" + `   | Add a new task with a title and optional priority. |
| ` + "`done`" + `  | Mark a task as done by its numeric ID. |
| ` + "`tui`" + `   | Launch an interactive terminal user interface for managing tasks. |

## Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| ` + "`-h, --help`" + ` | flag | | Show usage information and exit |
| ` + "`--version`" + ` | flag | | Print version string and exit |
| ` + "`--full-help`" + ` | flag | | Print this complete markdown documentation and exit |
| ` + "`--json`" + ` | flag | | Output task list in JSON format (used with ` + "`list`" + `) |
| ` + "`-o FILE`" + ` | string | stdout | Write output to FILE instead of stdout (used with ` + "`list`" + `) |
| ` + "`-p PRIORITY`" + ` | string | medium | Task priority: ` + "`low`" + `, ` + "`medium`" + `, or ` + "`high`" + ` (used with ` + "`add`" + `) |

## Examples

List all tasks in human-readable format:

` + "```" + `
ot-example list
` + "```" + `

List tasks as JSON (suitable for piping to jq or agent consumption):

` + "```" + `
ot-example list --json
` + "```" + `

Write task list to a file:

` + "```" + `
ot-example list -o tasks.txt
` + "```" + `

Add a new high-priority task:

` + "```" + `
ot-example add "Deploy to production" -p high
` + "```" + `

Add a task with default (medium) priority:

` + "```" + `
ot-example add "Review pull request"
` + "```" + `

Mark task 3 as done:

` + "```" + `
ot-example done 3
` + "```" + `

Launch the interactive TUI:

` + "```" + `
ot-example tui
` + "```" + `

Pipe task list to an agent or script:

` + "```" + `
ot-example list --json | jq '.[] | select(.done == false)'
` + "```" + `

## Environment Variables

| Variable | Description |
|----------|-------------|
| ` + "`OT_EXAMPLE_HOME`" + ` | Override the default data directory (~/.ot-example). Tasks are stored in ` + "`$OT_EXAMPLE_HOME/tasks.json`" + `. |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error (invalid arguments, file I/O failure, task not found) |
`

// PrintFullHelp writes the complete markdown documentation to stdout.
func PrintFullHelp() {
	fmt.Print(fullHelpText)
}
