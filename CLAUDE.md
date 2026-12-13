# go-analyzer-no-value-construction-outside-parse-function

## Checks

Every linter, analyzer and unit test runs from the git pre-commit hook,
`.githooks/pre-commit`, which `task setup` turns on. It runs `task
pre-commit`, the fast local gate, which adds what the fixers changed to the
commit. That task refuses to run while the working tree has unstaged changes
or untracked files, so commit with `git add -A && git commit -m "…"`, and
stage everything before running it by hand. No Claude
Code hook checks this project: static-checks leaves alone a project with a
`pre-commit` task.

Run each as `devbox run -- task <name>`:

| Task | Runs |
|---|---|
| `fix` | Every auto-fixer, fixes applied: `golangci-lint fmt`, the custom fixers, `golangci-lint run --fix` and `go mod tidy`. Fails only when a tool errors, never on a finding it can't fix |
| `fix:check` | The same fixers without fixing; fails if any would change a file |
| `lint` | The project's own rules: the pinned toolchain, no import from `testdata/`, and `coupled` |
| `analyze` | `go vet`, golangci-lint (with exhaustruct, which requires every field in every struct literal, and exhaustive, which requires every constant of an enum in each switch on it), the custom analyzers, govulncheck and deadcode |
| `test:unit` | `go test -race ./...` |
| `test:all` (alias `test`) | `go test -race -tags integration ./...`, which would add integration tests; there are none yet |
| `pre-commit` | Refuses unless everything is staged, then `fix`, `lint`, `analyze`, `test:unit`, in that order, then `git add -A`; the hook and `task agent:land` run it |
| `check` | `fix:check`, `lint`, `analyze`, `test:all`; for CI, and changes nothing |

## Tools and layout

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and golangci-lint
reads the preset's `.config/.golangci.yml`. Change a check there, not here.

`devbox.json` pins its own tools rather than including the preset's
`plugin.json`. Its `GOTOOLCHAIN` must match the one in `plugin.json`, which
`lint` checks: when the preset moves to a new Go release, change it here too.

The analyzer builds on the struct-roles library
(`github.com/ianflanagan1/go-facts-struct-roles`, in
`~/projects/go/facts/struct-roles`), which classifies struct types and
decides which types are values. Use its `Result` rather than deriving a
classification here. The library isn't published, so `go.mod` has no `require`
for it, because a `require` needs a published version: `go.work` supplies it.
Once it has a tagged release, run
`go get github.com/ianflanagan1/go-facts-struct-roles@<tag>`.

It builds in the same way on the proven-failures library
(`github.com/ianflanagan1/go-facts-proven-failures`, in
`~/projects/go/facts/proven-failures`), which proves which returns say that
their call failed. Change what is proved there, not here: its tests state the
proof rules.

The custom analyzers the preset runs (in `~/projects/go/custom-analyzers` and
`~/projects/go/presets`) aren't published yet either. Until they are,
`go.work` (not committed, a symlink to `../../shared.go.work`, the workspace the Go projects in `~/projects/go` share) lists their modules, struct-roles, proven-failures and this module, and
the preset's `fix`, `fix:check` and `analyze` tasks build the analyzers from there and run them on `./...`.

Fixtures live under `novalueconstructionoutsideparsefunction/testdata/src`, one
package per behaviour, named for it; `example.com/model` declares the types most
of them use.

Parallel agent sessions each work in a slot of the agent worktree pool
(`task agent:start`; see `~/projects/agent-worktrees/README.md`), configured by
`.agent-worktrees.toml`. A slot is at `~/agent-worktrees/go/custom-analyzers/no-value-construction-outside-parse-function/slot-NN`,
so a path to anything outside the repository must not be relative: each slot
gets its own `go.work`, written from the main checkout's with the slot's path in
place of the main checkout's.

@~/projects/agent-worktrees/AGENT.md
