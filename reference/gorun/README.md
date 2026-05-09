# ot-example (Go / gorun)

A reference implementation of the [Optimus Textum](../../README.md) CLI standard as a single-file Go program, runnable directly via [gorun](https://github.com/erning/gorun).

## What is gorun?

gorun lets you run `.go` files (or files containing Go source) as if they were scripts. It compiles and caches the binary transparently. Combined with a shebang-like header, you can execute a Go file directly from the command line without a separate build step.

## Prerequisites

- Go 1.21 or later
- gorun

### Installing gorun

```bash
go install github.com/erning/gorun@latest
```

Make sure `$GOPATH/bin` (or `$HOME/go/bin`) is on your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Usage

The file `ot-example` is a self-contained Go program with no `.go` extension. Make it executable and run it directly:

```bash
chmod +x ot-example
./ot-example --version
./ot-example --help
./ot-example --full-help
```

### Managing tasks

```bash
# Add tasks
./ot-example add "Buy groceries"
./ot-example add "Fix production bug" -p high

# List tasks
./ot-example list
./ot-example list --json
./ot-example list --json -o tasks.json

# Mark a task as done
./ot-example done 1

# Launch interactive TUI
./ot-example tui
```

### How the shebang works

The first line of the file is:

```
///usr/bin/env gorun "$0" "$@" ; exit $?
```

This is a valid shell command (the leading `///` is treated as a path by the shell, but `///usr/bin/env` resolves to `/usr/bin/env`). Go's compiler ignores lines starting with `//` as comments. This trick allows the same file to be both a valid shell script entry point and valid Go source.

## OT Conventions Demonstrated

| Convention | Command |
|---|---|
| Version | `ot-example --version` |
| Help | `ot-example --help` |
| Full help (markdown) | `ot-example --full-help` |
| Interactive TUI | `ot-example tui` |
| Structured output | `ot-example list --json` |
| File output | `ot-example list -o FILE` |
| POSIX exit codes | `0` success, `1` error, `2` bad usage |
| Errors on stderr | Invalid input writes to stderr |

## Data Storage

Tasks are stored in `~/.ot-example/tasks.json`. Override the location by setting the `OT_EXAMPLE_STORE` environment variable:

```bash
OT_EXAMPLE_STORE=/tmp/my-tasks.json ./ot-example list
```

## Project Structure

```
reference/gorun/
  ot-example   # Single-file Go CLI (executable, no .go extension)
  README.md    # This file
```

## Why no external dependencies?

The argument parser is hand-rolled to keep the file fully self-contained with zero imports outside the Go standard library. This means no `go.mod`, no `go.sum`, and no network fetches on first run -- gorun compiles it directly.
