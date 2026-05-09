# ot-example (Go)

A reference implementation of the [Optimus Textum (OT)](../../README.md) CLI standard, written as a multi-file Go application using [docopt-go](https://github.com/docopt/docopt-go) for argument parsing.

## Prerequisites

- Go 1.21 or later

## Build

```bash
cd reference/golang
go build -o ot-example .
```

## Run

```bash
# Show version
./ot-example --version

# Show CLI help
./ot-example --help

# Show complete markdown documentation (the OT cornerstone)
./ot-example --full-help

# Add tasks
./ot-example add "Write unit tests" -p high
./ot-example add "Update documentation"
./ot-example add "Fix login bug" -p low

# List tasks (human-readable)
./ot-example list

# List tasks (JSON, for agents and pipelines)
./ot-example list --json

# Write task list to a file
./ot-example list -o tasks.txt

# Mark a task as done
./ot-example done 1

# Launch the interactive TUI
./ot-example tui
```

## Project Structure

```
golang/
  go.mod          Module definition and dependencies
  main.go         Entry point
  cmd/
    root.go       Docopt usage string, argument parsing, dispatch
    list.go       list subcommand (--json, -o FILE)
    add.go        add subcommand (-p PRIORITY)
    done.go       done subcommand
    tui.go        Interactive terminal UI
    fullhelp.go   Complete markdown documentation (--full-help)
  store/
    store.go      File-based JSON task persistence
```

## Data Storage

Tasks are stored in `~/.ot-example/tasks.json`. Override the data directory by setting the `OT_EXAMPLE_HOME` environment variable:

```bash
export OT_EXAMPLE_HOME=/tmp/my-tasks
./ot-example add "Test task"
```

## OT Conventions Demonstrated

| Convention | Implementation |
|---|---|
| `--version` | Prints `ot-example 1.0.0 (go)` |
| `--help` | Prints CLI usage with all subcommands and options |
| `--full-help` | Prints complete markdown documentation |
| `tui` | Interactive terminal menu for task management |
| `--json` | Structured JSON output for agent/pipeline consumption |
| `-o FILE` | File output redirection |
| Exit codes | 0 for success, 1 for errors |
| Stderr for errors | All error messages go to stderr |
