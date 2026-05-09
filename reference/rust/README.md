# OT Reference Implementation — Rust

A minimal task manager (`ot-example`) demonstrating the [Optimus Textum](../../README.md) CLI standard, implemented in Rust using the `docopt` crate.

## Prerequisites

- Rust toolchain (rustc and cargo) — install via [rustup](https://rustup.rs/)

## Build

```bash
cd reference/rust
cargo build --release
```

The binary will be at `target/release/ot-example`.

## Run (development)

```bash
cargo run -- --version
cargo run -- --help
cargo run -- --full-help
cargo run -- add "Buy groceries"
cargo run -- add "Deploy hotfix" -p high
cargo run -- list
cargo run -- list --json
cargo run -- list --json -o tasks.json
cargo run -- done 1
cargo run -- tui
```

## Install locally

```bash
cargo install --path .
```

This places `ot-example` on your `$PATH` (typically `~/.cargo/bin/`).

## Data storage

Tasks are stored in `~/.ot-example/tasks.json`. Override the directory by setting the `OT_EXAMPLE_DIR` environment variable:

```bash
export OT_EXAMPLE_DIR=/tmp/ot-test
ot-example add "Test task"
```

## OT Conventions Demonstrated

| Convention | How |
|---|---|
| `--version` | `ot-example --version` prints version string |
| `--help` | `ot-example --help` prints CLI usage |
| `--full-help` | `ot-example --full-help` prints full markdown documentation |
| Subcommands | `list`, `add`, `done`, `tui` |
| Structured output | `--json` flag on `list` |
| File output | `-o <file>` flag on `list` |
| TUI | `ot-example tui` launches interactive mode |
| Exit codes | 0 for success, 1 for errors |
| Stderr diagnostics | Errors and diagnostics written to stderr |
