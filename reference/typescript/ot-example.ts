#!/usr/bin/env npx tsx

import * as fs from "fs";
import * as path from "path";
import * as readline from "readline";
import { docopt } from "docopt";

// ---------------------------------------------------------------------------
// Constants
// ---------------------------------------------------------------------------

const VERSION = "ot-example 1.0.0 (typescript)";

const USAGE = `ot-example - A minimal task manager demonstrating OT conventions.

Usage:
  ot-example list [--json] [-o FILE]
  ot-example add <title> [-p PRIORITY]
  ot-example done <id>
  ot-example tui
  ot-example --help
  ot-example --full-help
  ot-example --version

Commands:
  list          List all tasks
  add <title>   Add a new task
  done <id>     Mark a task as done
  tui           Launch interactive TUI

Options:
  -h --help       Show this help message
  --full-help     Show complete markdown documentation
  --version       Show version information
  --json          Output in JSON format
  -o FILE         Write output to FILE instead of stdout
  -p PRIORITY     Set task priority (low, medium, high) [default: medium]
`;

const FULL_HELP = `# ot-example

A minimal task manager that demonstrates Optimus Textum (OT) CLI conventions.

## Usage

\`\`\`
ot-example list [--json] [-o FILE]
ot-example add <title> [-p PRIORITY]
ot-example done <id>
ot-example tui
ot-example --help
ot-example --full-help
ot-example --version
\`\`\`

## Description

\`ot-example\` is a reference implementation of the Optimus Textum standard
written in TypeScript. It implements a trivial task manager backed by a JSON
file stored at \`~/.ot-example/tasks.json\`.

The tool exists solely to demonstrate the required and recommended OT
conventions:

- \`--version\` for version information
- \`--help\` for CLI usage
- \`--full-help\` for complete markdown documentation (this output)
- \`tui\` subcommand for interactive use
- Structured \`--json\` output
- File output via \`-o\`
- POSIX-style exit codes
- Errors on stderr, data on stdout

## Commands

| Command         | Description                                  |
|-----------------|----------------------------------------------|
| \`list\`          | List all tasks. Supports \`--json\` and \`-o\`.   |
| \`add <title>\`   | Add a new task with an optional priority.    |
| \`done <id>\`     | Mark the task with the given ID as done.     |
| \`tui\`           | Launch an interactive text-based interface.  |

## Options

| Option          | Description                                           |
|-----------------|-------------------------------------------------------|
| \`-h, --help\`    | Print usage information and exit.                     |
| \`--full-help\`   | Print this complete markdown documentation and exit.  |
| \`--version\`     | Print version string and exit.                        |
| \`--json\`        | Format output as a JSON array (used with \`list\`).     |
| \`-o FILE\`       | Write output to FILE instead of stdout.               |
| \`-p PRIORITY\`   | Task priority: \`low\`, \`medium\`, or \`high\` (default: \`medium\`). |

## Examples

List all tasks in human-readable format:

\`\`\`
ot-example list
\`\`\`

List tasks as JSON and save to a file:

\`\`\`
ot-example list --json -o tasks.json
\`\`\`

Add a high-priority task:

\`\`\`
ot-example add "Write unit tests" -p high
\`\`\`

Mark task 3 as done:

\`\`\`
ot-example done 3
\`\`\`

Launch the interactive TUI:

\`\`\`
ot-example tui
\`\`\`

## Environment Variables

| Variable              | Description                                      |
|-----------------------|--------------------------------------------------|
| \`OT_EXAMPLE_HOME\`     | Override the default data directory (\`~/.ot-example\`). |
| \`NO_COLOR\`            | When set, disables any colored output.           |

## Exit Codes

| Code | Meaning                        |
|------|--------------------------------|
| 0    | Success                        |
| 1    | General error                  |
| 2    | Invalid usage / bad arguments  |
`;

// ---------------------------------------------------------------------------
// Task store
// ---------------------------------------------------------------------------

interface Task {
  id: number;
  title: string;
  priority: string;
  done: boolean;
  created_at: string;
}

function dataDir(): string {
  return process.env.OT_EXAMPLE_HOME || path.join(process.env.HOME || "~", ".ot-example");
}

function tasksPath(): string {
  return path.join(dataDir(), "tasks.json");
}

function loadTasks(): Task[] {
  const p = tasksPath();
  if (!fs.existsSync(p)) {
    return [];
  }
  try {
    const raw = fs.readFileSync(p, "utf-8");
    return JSON.parse(raw) as Task[];
  } catch {
    return [];
  }
}

function saveTasks(tasks: Task[]): void {
  const dir = dataDir();
  if (!fs.existsSync(dir)) {
    fs.mkdirSync(dir, { recursive: true });
  }
  fs.writeFileSync(tasksPath(), JSON.stringify(tasks, null, 2) + "\n", "utf-8");
}

function nextId(tasks: Task[]): number {
  if (tasks.length === 0) return 1;
  return Math.max(...tasks.map((t) => t.id)) + 1;
}

// ---------------------------------------------------------------------------
// Output helpers
// ---------------------------------------------------------------------------

function writeOutput(text: string, file: string | null): void {
  if (file) {
    fs.writeFileSync(file, text, "utf-8");
  } else {
    process.stdout.write(text);
  }
}

// ---------------------------------------------------------------------------
// Subcommand: list
// ---------------------------------------------------------------------------

function cmdList(jsonMode: boolean, outFile: string | null): void {
  const tasks = loadTasks();

  if (jsonMode) {
    writeOutput(JSON.stringify(tasks, null, 2) + "\n", outFile);
    return;
  }

  if (tasks.length === 0) {
    writeOutput("No tasks.\n", outFile);
    return;
  }

  const lines: string[] = [];
  const idWidth = Math.max(2, ...tasks.map((t) => String(t.id).length));
  const titleWidth = Math.max(5, ...tasks.map((t) => t.title.length));

  lines.push(
    `${"ID".padEnd(idWidth)}  ${"Title".padEnd(titleWidth)}  ${"Priority".padEnd(8)}  Status`
  );
  lines.push(`${"-".repeat(idWidth)}  ${"-".repeat(titleWidth)}  ${"-".repeat(8)}  ------`);

  for (const t of tasks) {
    const status = t.done ? "done" : "pending";
    lines.push(
      `${String(t.id).padEnd(idWidth)}  ${t.title.padEnd(titleWidth)}  ${t.priority.padEnd(8)}  ${status}`
    );
  }

  writeOutput(lines.join("\n") + "\n", outFile);
}

// ---------------------------------------------------------------------------
// Subcommand: add
// ---------------------------------------------------------------------------

function cmdAdd(title: string, priority: string): void {
  const valid = ["low", "medium", "high"];
  if (!valid.includes(priority)) {
    process.stderr.write(`Error: invalid priority "${priority}". Must be one of: ${valid.join(", ")}\n`);
    process.exit(2);
  }

  const tasks = loadTasks();
  const id = nextId(tasks);
  const task: Task = {
    id,
    title,
    priority,
    done: false,
    created_at: new Date().toISOString(),
  };
  tasks.push(task);
  saveTasks(tasks);
  console.log(`Added task ${id}: ${title} [${priority}]`);
}

// ---------------------------------------------------------------------------
// Subcommand: done
// ---------------------------------------------------------------------------

function cmdDone(idStr: string): void {
  const id = parseInt(idStr, 10);
  if (isNaN(id)) {
    process.stderr.write(`Error: invalid task ID "${idStr}"\n`);
    process.exit(2);
  }

  const tasks = loadTasks();
  const task = tasks.find((t) => t.id === id);
  if (!task) {
    process.stderr.write(`Error: task ${id} not found\n`);
    process.exit(1);
  }

  task.done = true;
  saveTasks(tasks);
  console.log(`Task ${id} marked as done.`);
}

// ---------------------------------------------------------------------------
// Subcommand: tui
// ---------------------------------------------------------------------------

async function cmdTui(): Promise<void> {
  const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout,
  });

  const prompt = (query: string): Promise<string> =>
    new Promise((resolve) => rl.question(query, resolve));

  console.log("ot-example interactive TUI");
  console.log("==========================\n");

  let running = true;
  while (running) {
    console.log("  1) List tasks");
    console.log("  2) Add task");
    console.log("  3) Mark task done");
    console.log("  4) Quit\n");

    const choice = (await prompt("Select [1-4]: ")).trim();

    switch (choice) {
      case "1":
        console.log("");
        cmdList(false, null);
        console.log("");
        break;

      case "2": {
        const title = (await prompt("Title: ")).trim();
        if (!title) {
          console.log("Cancelled.\n");
          break;
        }
        const prio = (await prompt("Priority (low/medium/high) [medium]: ")).trim() || "medium";
        cmdAdd(title, prio);
        console.log("");
        break;
      }

      case "3": {
        const idInput = (await prompt("Task ID: ")).trim();
        if (!idInput) {
          console.log("Cancelled.\n");
          break;
        }
        cmdDone(idInput);
        console.log("");
        break;
      }

      case "4":
        running = false;
        break;

      default:
        console.log("Invalid choice.\n");
    }
  }

  rl.close();
  console.log("Goodbye.");
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

async function main(): Promise<void> {
  const rawArgs = process.argv.slice(2);

  // Handle special flags before docopt parses — docopt intercepts --help
  // and --version itself, so we handle them manually for clean output.
  if (rawArgs.includes("--full-help")) {
    process.stdout.write(FULL_HELP);
    process.exit(0);
  }

  if (rawArgs.includes("--version")) {
    console.log(VERSION);
    process.exit(0);
  }

  if (rawArgs.includes("--help") || rawArgs.includes("-h") || rawArgs.length === 0) {
    process.stdout.write(USAGE);
    process.exit(0);
  }

  let args: Record<string, unknown>;
  try {
    args = docopt(USAGE, { argv: rawArgs, help: false, version: undefined, exit: false });
  } catch (e: unknown) {
    // docopt throws on bad usage patterns
    const msg = e instanceof Error ? e.message : String(e);
    process.stderr.write(msg + "\n");
    process.exit(2);
  }

  if (args["tui"]) {
    await cmdTui();
  } else if (args["list"]) {
    cmdList(args["--json"] as boolean, (args["-o"] as string) || null);
  } else if (args["add"]) {
    const title = args["<title>"] as string;
    const priority = (args["-p"] as string) || "medium";
    cmdAdd(title, priority);
  } else if (args["done"]) {
    const id = args["<id>"] as string;
    cmdDone(id);
  } else {
    process.stdout.write(USAGE);
    process.exit(2);
  }
}

main().catch((err) => {
  process.stderr.write(`Error: ${err.message || err}\n`);
  process.exit(1);
});
