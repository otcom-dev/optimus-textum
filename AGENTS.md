# AGENTS.md

## Cursor Cloud specific instructions

This repo (`Optimus Textum`) is a CLI standard spec plus six independent
reference implementations of the same `ot-example` task-manager CLI under
`reference/`. There are no automated tests, lint configs, or CI in the repo;
"running the app" means executing one of the reference CLIs (e.g.
`add` a task then `list` it).

The update script (run on startup) refreshes per-project dependencies. Language
runtimes themselves (Go, Rust, Node, Python, Ruby) and the `gorun` binary are
already provisioned in the VM image, not by the update script.

### Per-implementation run notes

- **Go (`reference/golang`)**: `go build -o ot-example . && ./ot-example list`.
  Task store dir via `OT_EXAMPLE_HOME`.
- **gorun (`reference/gorun`)**: the single-file program `ot-example` has **no
  `.go` extension** and uses a `///usr/bin/env gorun` shebang. Direct execution
  (`./ot-example`) FAILS with modern Go because this `gorun` fork only renames
  files with a `#!` shebang to `.go`, and `go build` cannot build a
  no-extension file inside a git repo without a `go.mod`. Workaround: invoke via
  a `.go`-named symlink, e.g. `ln -sf ot-example ot-example.go && gorun ./ot-example.go list`.
  `gorun` lives at `~/go/bin/gorun` (already on `PATH` via `~/.bashrc`). Store
  file via `OT_EXAMPLE_STORE`.
- **Python (`reference/python`)**: run inside the venv:
  `reference/python/.venv/bin/python ot-example list` (or activate the venv).
  Store file via `OT_EXAMPLE_STORE`.
- **Ruby (`reference/ruby`)**: `bundle install` then `./ot-example list`. The
  `docopt` gem is installed system-wide; if `bundle install` ever needs to fetch
  a new gem it requires `sudo gem install` (the gems dir `/var/lib/gems` is not
  user-writable). Store dir via `OT_EXAMPLE_HOME`.
- **TypeScript (`reference/typescript`)**: `npm install` then
  `npm run ot-example -- list` (or `npx tsx ot-example.ts list`). Store dir via
  `OT_EXAMPLE_HOME`.
- **Rust (`reference/rust`)**: `cargo run -- list`. Store dir via
  `OT_EXAMPLE_DIR`.

### Gotchas

- Each implementation uses a **different** env var for its task store
  (`OT_EXAMPLE_HOME` vs `OT_EXAMPLE_STORE` vs `OT_EXAMPLE_DIR`) — see notes
  above. All default to `~/.ot-example/tasks.json`.
- Build/lint sanity checks (no test suite exists): `go vet ./...`,
  `cargo check`, `npx tsc --noEmit`, `python -m py_compile ot-example`,
  `ruby -c ot-example`.
