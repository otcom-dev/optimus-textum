# Optimus Textum

A standard for console applications built for agents, humans, and traditional software alike.

*Optimus Textum* is Latin for "the best text." This standard defines how command-line tools should behave so that they are equally usable by LLM-powered agents, human operators, and automated pipelines. When your CLI follows Optimus Textum, you don't need Model Context Protocol (MCP) — you just call the tool.

## Why OPTIMUS TEXTUM?

The unix philosophy got it right: small, composable tools that communicate via text. But as LLM agents become first-class consumers of CLI tools, we need a thin set of conventions that make tools **self-describing** and **agent-friendly** without sacrificing the human experience.

MCP adds a middleware layer between the agent and the tool. OPTIMUS TEXTUM eliminates that layer entirely. The `<command>` just calls the endpoints or does whatever it is supposed to do. Text in, text out. No protocol servers, no JSON-RPC, no schema negotiation. The command *is* the interface.

## The Standard

### Required Conventions

Every Optimus Textum compliant tool MUST support the following:

| Convention | Description |
|---|---|
| `<command> --version` | Print version information to stdout and exit |
| `<command> --help` | Print detailed CLI usage, options, and subcommands to stdout and exit |
| `<command> --full-help` | Print **complete markdown documentation** including usage, context, all options, and examples — designed for both LLMs and humans |
| `<command> <sub-command> [flags...]` | Standard POSIX-style subcommands and flags (e.g. `-o ./file.txt --verbose`) |

### Recommended Conventions

| Convention | Description |
|---|---|
| `<command> tui` | Launch an interactive text-based user interface (TUI) for human operators |
| Structured output | Support `--json` or `--format json` for machine-parseable output for structured data |
| Prose output | Support `--md` or `--format md` for human and machine parseable output |
| Exit codes | `0` for success, non-zero for errors, following POSIX conventions |
| Stderr for errors | Diagnostic and error messages go to stderr, data goes to stdout |

### The `--full-help` Contract

The `--full-help` flag is the cornerstone of Optimus Textum. It outputs a **complete markdown document** that serves as both human documentation and agent context. It MUST include:

```
# <command-name>

<one-line description>

## Usage

<usage patterns>

## Description

<detailed description of what the tool does, its purpose, and context>

## Commands

<list of all subcommands with descriptions>

## Options

<all flags and options with types, defaults, and description for all sub-commands>

## Examples

<real-world usage examples with explanations>

### <Sub-Command> Example

<real-world usage examples of sub-commands with explanations>

## Environment Variables

<any relevant environment variables>

## Exit Codes

<exit code meanings>
```

When an LLM agent encounters an unfamiliar tool, it runs `<command> --full-help` and has everything it needs to use the tool correctly. No schema files, no server processes, no discovery protocols.

### Subcommand Structure

```
<command> <sub-command> [options...] [arguments...]
```

Follow POSIX conventions:
- Short flags: `-v`, `-o file.txt`
- Long flags: `--verbose`, `--output=file.txt`
- Combined short flags: `-vo file.txt`
- `--` to separate flags from positional arguments
- Subcommands may have their own `--help` but this help should also be included in `--full-help`

### The `tui` Subcommand

The `tui` subcommand launches an interactive terminal user interface. This bridges the gap between scriptable CLI and human-friendly interaction:

- Agents use the CLI subcommands and flags directly
- Humans can use the CLI *or* launch `tui` for a richer experience
- The TUI and CLI share the same underlying functionality

### Authorization

> **Status: Under Development**

Authorization in Optimus Textum is an area of active refinement. The current thinking:

- Tools SHOULD support standard environment variable patterns for credentials (e.g. `<TOOL>_TOKEN`, `<TOOL>_API_KEY`)
- Tools SHOULD support configuration files in standard locations (`~/.config/<tool>/`, `$XDG_CONFIG_HOME/<tool>/`)
- Tools MAY support `<command> auth login` interactive flows
- Tools SHOULD document their auth requirements in `--full-help` output

Contributions and discussion on the authorization model are welcome.

### Output Conventions

For agent consumption:
- Default to human-readable output (markdown)
- Support `--json` for structured output when practical
- Errors on stderr with clear, actionable messages
- Exit codes that reflect the actual outcome

## Reference Implementations

Working examples of Optimus Textum compliant tools in multiple languages, located in the [`reference/`](./reference/) directory:

| Language | Style | Path | Notes |
|---|---|---|---|
| Go | gorun (single-file) | [`reference/gorun/`](./reference/gorun/) | Executable single-file Go using gorun |
| Go | Full application | [`reference/golang/`](./reference/golang/) | Multi-file Go application |
| Ruby | Script | [`reference/ruby/`](./reference/ruby/) | Using docopt |
| Python | Script | [`reference/python/`](./reference/python/) | Using docopt |
| TypeScript | Script | [`reference/typescript/`](./reference/typescript/) | Using docopt |
| Rust | Application | [`reference/rust/`](./reference/rust/) | Using docopt |

All reference implementations demonstrate the same tool: **`ot-example`** — a minimal task manager that showcases every OT convention.

## Projects Adhering to Optimus Textum

The following projects follow or are adopting the Optimus Textum standard:

| Project | Description |
|---|---|

## Contributing

Optimus Textum is an open standard. Contributions are welcome:

1. **Spec improvements** — Open an issue or PR to refine the standard
2. **New reference implementations** — Add examples in additional languages
3. **Authorization model** — Help define the auth conventions
4. **Adopt OT** — Build your CLI tools following the standard and submit a PR to be listed
