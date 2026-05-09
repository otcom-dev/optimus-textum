# ot-example (TypeScript)

A reference implementation of the [Optimus Textum](../../README.md) CLI standard in TypeScript.

## Prerequisites

- Node.js 18 or later
- npm

## Setup

```bash
cd reference/typescript
npm install
```

## Usage

Run the tool via `npx tsx`:

```bash
npx tsx ot-example.ts --version
npx tsx ot-example.ts --help
npx tsx ot-example.ts --full-help
```

Or use the npm script:

```bash
npm run ot-example -- --version
npm run ot-example -- list
npm run ot-example -- add "Buy milk" -p high
npm run ot-example -- done 1
npm run ot-example -- list --json -o tasks.json
npm run ot-example -- tui
```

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

Tasks are stored in `~/.ot-example/tasks.json`. Override the location by setting the `OT_EXAMPLE_HOME` environment variable:

```bash
OT_EXAMPLE_HOME=/tmp/my-tasks npx tsx ot-example.ts list
```

## Project Structure

```
reference/typescript/
  ot-example.ts   # Single-file CLI implementation
  package.json     # Dependencies (docopt, tsx)
  tsconfig.json    # TypeScript configuration
  README.md        # This file
```
