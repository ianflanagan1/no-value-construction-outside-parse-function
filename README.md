# go-analyzer-no-value-construction-outside-parse-function

A Go analyzer that reports code that makes a value of a value type outside that type's parse function, so that every value that exists came from one.

## What it reports

Value types, parse functions and project types come from [go-facts-struct-roles](https://github.com/ianflanagan1/go-facts-struct-roles):

- A **value type** is a project value struct, or a project named type whose underlying type is basic or an array of value-safe elements (`Port`, `Host`, `Digits [3]int`).
- A **parse function** of `T` is a package-level function in `T`'s package, not in a `_test.go` file, named `Parse` or `parse`, alone or followed by an upper-case letter and more (`ParseTotal`, `parseServer`), that returns `(T, error)`.

Code is inside the parse function of `T` when the innermost package-level function declaration around it is one, function literals within it included. A parse function of another type doesn't count: `parseServer` may write `Server{…}`, but not `Port(n)`, which it gets from `parsePort`.

Outside the parse function of the value type concerned, it reports:

1. **A composite literal of a value type**: `T{…}`, `&T{…}`, and an element of a larger literal with its type left out (`[]Server{{…}}`). So `Config{Server: Server{…}}` in `Parse` reports the inner `Server{…}`: call `parseServer`.
2. **A conversion to a value type**, from any type, another value type among them: `Port(x)`, `Config(rec)`.
3. **An untyped constant given a value type**: `var p Port = 99999`, `f(99999)` for a `Port` parameter, `return 5, nil`, `useEnabled(true)`.
4. **Arithmetic whose result is a value type**: binary `+ - * / % & | ^ << >> &^`, unary `- + ^`, and `++`, `--` and operator assignments on a value-typed operand (`port + 1`, `host + ".com"`, `p++`, `p += 2`). These make a value no parse function checked. `DefaultPort + 1` is reported here, once, not again for its `1`.
5. **A value type as a type argument, where the type parameter's constraint has a type term** (`~int`, `cmp.Ordered`, `Port | int`), since generic code may then convert to it with `T(x)` or compute with it (`a + b`): `convert[Port](1)`, and `slices.Sort(ports)` through `E cmp.Ordered`. A collection of values as a type argument (`S ~[]E` with `[]Port`) passes: Go converts nothing but another `[]Port` to `[]Port`, so converting to `S` makes no new value.
6. **A call to package `reflect` with an argument or type argument that holds a value**: `reflect.TypeOf(cfg)`, `reflect.TypeFor[Config]()`, `reflect.DeepEqual(a, b)`. `reflect` can make a value (`reflect.New`) without its parse function.
7. **A value of an unnamed struct or array type given to a value type**. Go assigns one to a named type with the same underlying type, with no conversion written: `var r Range = struct{ Lo, Hi int }{5, 1}`, `return [3]int{9, 9, 99}, nil` for a `Digits` result. It is reported wherever a value is given: a declared variable, an assignment (`d, err = f()` and `d, ok = m[k]` too), a result, an argument (a variadic one, and one of a generic callee as the call instantiates it), a channel send, a field, element or key of a literal, a map index, and a range clause that assigns with `=`.

It also reports, even in the type's own package:

8. **A function that can't fail and only fills a literal of a value type**, `func newServer(h Host, p Port) Server { return Server{Host: h, Port: p} }`: its body is a single `return` of one literal, or its address. The function is reported in place of its literal. Write the literal in the parse function, from the values it parsed.

Each message says where the value should come from: the parse functions of the type that the package can call (`get it from model.ParsePort`), the package that declares it when its parse functions are unexported, or a parse function to write when the type has none.

These pass:

- Anything in the parse function of exactly the type concerned.
- A constant in a `const` declaration in the type's own package, at package level or in a function: enum variants, `iota + 1`, `Mode("slow")`, `ModeFast + "+" + ModeSlow`.
- An untyped constant that is an operand of a comparison (`==`, `!=`, `<`, `<=`, `>`, `>=`) or a switch case value: `p == 80`, `case 80, 443:`.
- A typed constant already of the type, anywhere: `LogLevelDebug`, `model.DefaultPort`.
- An empty literal or a zero constant returned as a result other than the last beside an error proved non-nil or a literal `false`, exactly as [go-analyzer-no-zero-values](https://github.com/ianflanagan1/go-analyzer-no-zero-values) allows it (its README lists what proves an error non-nil): `return config.Config{}, err` inside `if err != nil` or after `if err == nil { return … }`, `return 0, fmt.Errorf(…)`, `return Port(0), ErrNotFound`. Beside an error nothing proves non-nil, such as `err := doThing(); return Port(0), err`, the zero value is reported, since a nil error would hand the caller it as a success, and the message adds how to prove the error non-nil: `; a zero value may be returned only beside an error known to be non-nil: test err != nil before this return, …`. Both analyzers take what is proved from [go-facts-proven-failures](https://github.com/ianflanagan1/go-facts-proven-failures), so the two allow exactly the same returns. A package-level error variable of another package is trusted here because go-analyzer-no-zero-values reports one that may be nil where it is declared.
- Types that aren't value types: built-in, standard-library and other modules' types, records, shells, empty structs, slices and maps.
- A type argument whose constraint has only methods (`any`, `comparable`, an interface of methods).
- A value type's value given to an unnamed type with the same underlying type (`var plain [3]int = digits`), and compared with one (`digits == [3]int{1, 2, 3}`): neither makes a value of the value type.

A struct whose only parse function is unexported is still known to be a value in another package, through the fact struct-roles exports. Test files are read too: a parse function in a `_test.go` file counts only for a struct a `_test.go` file declares, so a test gets the values of every other struct from the real parse functions.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function/cmd/go-analyzer-no-value-construction-outside-parse-function
go tool go-analyzer-no-value-construction-outside-parse-function ./...
```

- **The pattern `./...`** reads the module's own packages. Its dependencies' types aren't the project's, so `all` would only check them against their own module.
- **Test files** are read too. Add `-test=false` to leave them out.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Known gaps

- A shell struct pointed to (`*orchestrator`) that holds a value in an exported field can be written by reflection-based libraries.
- Generic code from another module instantiated with a value type may build one through `reflect`.
- Immutable collections: values may not hold slices or maps at all until a first-party immutable collection module exists and the classifier recognises it.
- A comparison's result is an untyped bool that isn't a constant, so `var e Enabled = a == b` gives a value type a value without a conversion, and isn't reported.
- A pointer to a value isn't a type that holds one, so `reflect.ValueOf(&cfg)` isn't reported here; [go-analyzer-no-value-mutation](https://github.com/ianflanagan1/go-analyzer-no-value-mutation) reports the pointer.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
