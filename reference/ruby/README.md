# ot-example (Ruby)

Ruby reference implementation of the [Optimus Textum](../../README.md) CLI standard using the [docopt](https://github.com/docopt/docopt.rb) gem for argument parsing.

## Prerequisites

- Ruby 3.0+ (tested with 3.x; should work with 2.7+)
- Bundler (`gem install bundler` if not already available)

## Setup

```bash
cd reference/ruby
bundle install
```

## Usage

Run the tool directly (Bundler resolves the gem via `bundler/setup`):

```bash
./ot-example --version
./ot-example --help
./ot-example --full-help
```

### Managing tasks

```bash
# Add tasks
./ot-example add "Buy groceries" -p high
./ot-example add "Read a book"

# List tasks
./ot-example list
./ot-example list --json
./ot-example list --json -o tasks.json

# Mark a task as done
./ot-example done 1
```

### Interactive TUI

```bash
./ot-example tui
```

This launches a simple interactive loop where you can type `list`, `add <title>`, `done <id>`, `help`, or `quit`.

## Data storage

Tasks are stored in `~/.ot-example/tasks.json`. Override the storage directory by setting the `OT_EXAMPLE_HOME` environment variable:

```bash
OT_EXAMPLE_HOME=/tmp/mystore ./ot-example list
```

## OT compliance

This implementation covers every required and recommended OT convention:

| Convention | Status |
|------------|--------|
| `--version` | Prints `ot-example 1.0.0 (ruby)` |
| `--help` | Prints CLI usage with all subcommands and options |
| `--full-help` | Prints complete markdown documentation |
| Subcommands | `list`, `add`, `done`, `tui` |
| `--json` | Structured JSON output for `list` |
| `-o FILE` | File output redirection for `list` |
| `tui` | Interactive text-based interface |
| Exit codes | `0` success, `1` runtime error, `2` usage error |
| Stderr | Errors and diagnostics written to stderr |
