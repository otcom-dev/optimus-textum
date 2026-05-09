use docopt::Docopt;
use serde::{Deserialize, Serialize};
use std::fs;
use std::io::{self, BufRead, Write};
use std::path::PathBuf;
use std::process;

// ---------------------------------------------------------------------------
// Docopt usage string
// ---------------------------------------------------------------------------

const USAGE: &str = "ot-example — a minimal task manager (OT reference, Rust)

Usage:
  ot-example --version
  ot-example --help
  ot-example --full-help
  ot-example tui
  ot-example list [--json] [-o <file>]
  ot-example add <title> [-p <priority>]
  ot-example done <id>

Options:
  -h, --help        Show this help message and exit.
  --version         Show version information and exit.
  --full-help       Show full markdown documentation and exit.
  --json            Output in JSON format.
  -o <file>         Write output to a file instead of stdout.
  -p <priority>     Task priority (low, medium, high) [default: medium].
";

#[derive(Debug, Deserialize)]
struct Args {
    cmd_tui: bool,
    cmd_list: bool,
    cmd_add: bool,
    cmd_done: bool,
    arg_title: String,
    arg_id: String,
    flag_version: bool,
    flag_help: bool,
    flag_full_help: bool,
    flag_json: bool,
    flag_o: Option<String>,
    flag_p: String,
}

// ---------------------------------------------------------------------------
// Task model and store
// ---------------------------------------------------------------------------

#[derive(Debug, Clone, Serialize, Deserialize)]
struct Task {
    id: u64,
    title: String,
    priority: String,
    done: bool,
}

#[derive(Debug, Serialize, Deserialize)]
struct Store {
    next_id: u64,
    tasks: Vec<Task>,
}

impl Store {
    fn new() -> Self {
        Store {
            next_id: 1,
            tasks: Vec::new(),
        }
    }
}

fn store_path() -> PathBuf {
    let home = std::env::var("HOME").unwrap_or_else(|_| ".".to_string());
    let base = std::env::var("OT_EXAMPLE_DIR").unwrap_or_else(|_| {
        let mut p = PathBuf::from(&home);
        p.push(".ot-example");
        p.to_string_lossy().to_string()
    });
    let mut p = PathBuf::from(base);
    p.push("tasks.json");
    p
}

fn load_store() -> Store {
    let path = store_path();
    if path.exists() {
        let data = fs::read_to_string(&path).unwrap_or_else(|e| {
            eprintln!("error: failed to read {}: {}", path.display(), e);
            process::exit(1);
        });
        serde_json::from_str(&data).unwrap_or_else(|e| {
            eprintln!("error: corrupt store at {}: {}", path.display(), e);
            process::exit(1);
        })
    } else {
        Store::new()
    }
}

fn save_store(store: &Store) {
    let path = store_path();
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent).unwrap_or_else(|e| {
            eprintln!("error: cannot create directory {}: {}", parent.display(), e);
            process::exit(1);
        });
    }
    let data = serde_json::to_string_pretty(store).expect("failed to serialize store");
    fs::write(&path, data).unwrap_or_else(|e| {
        eprintln!("error: failed to write {}: {}", path.display(), e);
        process::exit(1);
    });
}

// ---------------------------------------------------------------------------
// Full-help markdown
// ---------------------------------------------------------------------------

const FULL_HELP: &str = r#"# ot-example

A minimal task manager that demonstrates the Optimus Textum (OT) CLI standard.

## Usage

```
ot-example --version
ot-example --help
ot-example --full-help
ot-example tui
ot-example list [--json] [-o <file>]
ot-example add <title> [-p <priority>]
ot-example done <id>
```

## Description

`ot-example` is the reference implementation of the OT standard for Rust.
It manages a simple list of tasks stored in a local JSON file. The tool
showcases every convention required and recommended by the Optimus Textum
standard:

- `--version`, `--help`, and `--full-help` flags
- POSIX-style subcommands with flags and arguments
- Structured JSON output (`--json`)
- File output redirection (`-o`)
- An interactive TUI mode (`tui`)
- Clear exit codes and stderr diagnostics

## Commands

| Command | Description |
|---------|-------------|
| `tui`   | Launch an interactive text-based interface for managing tasks. |
| `list`  | List all tasks. Supports `--json` for structured output and `-o <file>` to write to a file. |
| `add`   | Add a new task. Requires a `<title>` argument. Accepts `-p <priority>` (low, medium, high). |
| `done`  | Mark a task as done by its numeric `<id>`. |

## Options

| Option | Description |
|--------|-------------|
| `--version` | Print version information and exit. |
| `-h, --help` | Print CLI usage summary and exit. |
| `--full-help` | Print this complete markdown documentation and exit. |
| `--json` | (list) Output tasks as a JSON array. |
| `-o <file>` | (list) Write output to `<file>` instead of stdout. |
| `-p <priority>` | (add) Set task priority: `low`, `medium`, or `high`. Default: `medium`. |

## Examples

Add a task with default priority:

```
ot-example add "Buy groceries"
```

Add a high-priority task:

```
ot-example add "Deploy hotfix" -p high
```

List tasks as JSON, saving to a file:

```
ot-example list --json -o tasks.json
```

Mark task 3 as done:

```
ot-example done 3
```

Launch the interactive TUI:

```
ot-example tui
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `OT_EXAMPLE_DIR` | Override the default data directory (`~/.ot-example`). |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success. |
| 1 | General error (invalid input, I/O failure, corrupt data). |
"#;

// ---------------------------------------------------------------------------
// Subcommand implementations
// ---------------------------------------------------------------------------

fn cmd_list(json: bool, output_file: Option<String>) {
    let store = load_store();

    let text = if json {
        serde_json::to_string_pretty(&store.tasks).expect("failed to serialize tasks")
    } else if store.tasks.is_empty() {
        "No tasks.".to_string()
    } else {
        let mut lines: Vec<String> = Vec::new();
        for t in &store.tasks {
            let status = if t.done { "x" } else { " " };
            lines.push(format!(
                "[{}] #{} {} (priority: {})",
                status, t.id, t.title, t.priority
            ));
        }
        lines.join("\n")
    };

    match output_file {
        Some(path) => {
            fs::write(&path, format!("{}\n", text)).unwrap_or_else(|e| {
                eprintln!("error: cannot write to {}: {}", path, e);
                process::exit(1);
            });
            eprintln!("Output written to {}", path);
        }
        None => {
            println!("{}", text);
        }
    }
}

fn cmd_add(title: &str, priority: &str) {
    let valid = ["low", "medium", "high"];
    if !valid.contains(&priority) {
        eprintln!(
            "error: invalid priority '{}'. Must be one of: low, medium, high.",
            priority
        );
        process::exit(1);
    }

    let mut store = load_store();
    let id = store.next_id;
    store.next_id += 1;
    store.tasks.push(Task {
        id,
        title: title.to_string(),
        priority: priority.to_string(),
        done: false,
    });
    save_store(&store);
    println!("Added task #{}: {}", id, title);
}

fn cmd_done(id_str: &str) {
    let id: u64 = id_str.parse().unwrap_or_else(|_| {
        eprintln!("error: '{}' is not a valid task id.", id_str);
        process::exit(1);
    });

    let mut store = load_store();
    let task = store.tasks.iter_mut().find(|t| t.id == id);
    match task {
        Some(t) => {
            if t.done {
                eprintln!("Task #{} is already done.", id);
            } else {
                t.done = true;
                save_store(&store);
                println!("Marked task #{} as done.", id);
            }
        }
        None => {
            eprintln!("error: task #{} not found.", id);
            process::exit(1);
        }
    }
}

fn cmd_tui() {
    let stdin = io::stdin();
    let mut reader = stdin.lock();

    println!("ot-example interactive TUI");
    println!("==========================");

    loop {
        println!();
        println!("Commands: [l]ist  [a]dd  [d]one  [q]uit");
        print!("> ");
        io::stdout().flush().unwrap();

        let mut line = String::new();
        if reader.read_line(&mut line).unwrap_or(0) == 0 {
            // EOF
            println!();
            break;
        }
        let input = line.trim();

        match input {
            "l" | "list" => cmd_list(false, None),
            "a" | "add" => {
                print!("Title: ");
                io::stdout().flush().unwrap();
                let mut title = String::new();
                if reader.read_line(&mut title).unwrap_or(0) == 0 {
                    break;
                }
                let title = title.trim();
                if title.is_empty() {
                    eprintln!("error: title cannot be empty.");
                    continue;
                }

                print!("Priority (low/medium/high) [medium]: ");
                io::stdout().flush().unwrap();
                let mut prio = String::new();
                if reader.read_line(&mut prio).unwrap_or(0) == 0 {
                    break;
                }
                let prio = prio.trim();
                let prio = if prio.is_empty() { "medium" } else { prio };
                cmd_add(title, prio);
            }
            "d" | "done" => {
                print!("Task ID: ");
                io::stdout().flush().unwrap();
                let mut id = String::new();
                if reader.read_line(&mut id).unwrap_or(0) == 0 {
                    break;
                }
                let id = id.trim();
                if id.is_empty() {
                    eprintln!("error: id cannot be empty.");
                    continue;
                }
                cmd_done(id);
            }
            "q" | "quit" | "exit" => {
                println!("Goodbye.");
                break;
            }
            "" => {}
            _ => {
                eprintln!("Unknown command: {}", input);
            }
        }
    }
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

fn main() {
    let args: Args = Docopt::new(USAGE)
        .and_then(|d| {
            d.help(false) // we handle --help ourselves
                .version(None) // we handle --version ourselves
                .deserialize()
        })
        .unwrap_or_else(|e| e.exit());

    if args.flag_version {
        println!("ot-example 1.0.0 (rust)");
        return;
    }

    if args.flag_help {
        print!("{}", USAGE);
        return;
    }

    if args.flag_full_help {
        print!("{}", FULL_HELP);
        return;
    }

    if args.cmd_tui {
        cmd_tui();
    } else if args.cmd_list {
        cmd_list(args.flag_json, args.flag_o);
    } else if args.cmd_add {
        cmd_add(&args.arg_title, &args.flag_p);
    } else if args.cmd_done {
        cmd_done(&args.arg_id);
    } else {
        // No subcommand given — print usage
        print!("{}", USAGE);
        process::exit(1);
    }
}
