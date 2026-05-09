# ot-example (Python Reference Implementation)

A minimal task manager that demonstrates every
[Optimus Textum (OT)](../../README.md) convention, implemented as a single
Python script using [docopt-ng](https://github.com/jazzband/docopt-ng) for
argument parsing.

## Prerequisites

- Python 3.10 or later
- pip

## Setup

```bash
# Install dependencies (ideally in a virtual environment)
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

## Running

The script is self-contained and executable:

```bash
# Make sure it is executable (should already be)
chmod +x ot-example

# Run directly
./ot-example --version
./ot-example --help
./ot-example --full-help

# Or via the Python interpreter
python3 ot-example --version
```

## Usage Examples

```bash
# Add tasks
./ot-example add "Buy groceries"
./ot-example add "Fix production bug" -p high

# List tasks (human-readable)
./ot-example list

# List tasks (JSON)
./ot-example list --json

# Write task list to a file
./ot-example list -o tasks.txt

# Mark a task as done
./ot-example done 1

# Launch the interactive TUI
./ot-example tui
```

## OT Conventions Demonstrated

| Convention | How |
|---|---|
| `--version` | Prints `ot-example 1.0.0 (python)` |
| `--help` | Concise usage via docopt's built-in help |
| `--full-help` | Complete markdown documentation |
| `tui` | Interactive menu-driven interface |
| `--json` | Structured JSON output for `list` |
| `-o FILE` | File output redirection |
| Exit codes | `0` success, `1` error, `2` usage error |
| Stderr for errors | All diagnostics go to stderr |

## Task Store

Tasks are persisted to `~/.ot-example/tasks.json`. Override the location by
setting the `OT_EXAMPLE_STORE` environment variable:

```bash
OT_EXAMPLE_STORE=/tmp/my-tasks.json ./ot-example list
```

## License

MIT
