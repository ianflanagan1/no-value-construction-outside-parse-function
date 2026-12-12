# go-analyzer-no-value-construction-outside-parse-function

`devbox run -- task check` runs every check: vet, golangci-lint (with exhaustruct,
which requires every field in every struct literal, and exhaustive, which requires
every constant of an enum in each switch on it), the custom analyzers and the
tests.

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and golangci-lint
reads the preset's `.config/.golangci.yml`. Change a check there, not here.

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
the preset's `analyze` task runs each analyzer with `go run` on `./...`.

Fixtures live under `novalueconstructionoutsideparsefunction/testdata/src`, one
package per behaviour, named for it; `example.com/model` declares the types most
of them use.
