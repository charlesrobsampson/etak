# etak So module

This directory contains the So-compatible Go source for the etak C library.

## What is Solod?

[Solod](https://solod.dev/) is a strict subset of Go that translates to C11.
So code is valid Go — it compiles and tests with standard Go tooling, and
translates to C with `so translate`.

## Translating to C

From the repo root (requires Solod installed):

```bash
so translate ./c/so/ --out c/
```

Or via the Taskfile:

```bash
task generate:c-header
```

## Testing without Solod

The module includes a `so-shim/` that stubs `solod.dev/so/errors` for local
testing. Run tests with standard Go tooling:

```bash
go test ./...
```

## Differences from the main etak package

The main `etak` package is idiomatic Go. The So module is constrained by
Solod's rules for zero-runtime C output. Changes:

| Main package        | So module              | Reason                              |
|---------------------|------------------------|-------------------------------------|
| `math/big`          | `mulmod()`             | No bignum runtime in C              |
| `map[string]int64`  | linear scan            | No hash map without allocator       |
| `regexp`            | manual parser          | Not in So stdlib                    |
| `sync.Pool`         | removed                | Not needed without big.Int          |
| `switch`            | `if`/`else if` chain   | `switch` not supported in So        |
| `strings.ReplaceAll`| manual byte loop       | Not in So strings package           |
| `FuzzySearch`       | excluded               | Closures + sort not in So           |
| `(T, error)` struct returns | `{T}Result` structs | So's required pattern        |
| `(T1, T2, error)`   | `(Struct, error)`      | So max 2 return values              |
| `Neighbors → [8]string` | `Neighbors(*[8]string)` | Cannot return arrays in So    |
| `fmt.Errorf`        | `errors.New`           | Only sentinel errors in So          |

## Return value conventions

So allows at most two return values. Functions that previously returned three
values (e.g. `float64, float64, error`) now return a struct:

| Old signature                          | New signature                    |
|----------------------------------------|----------------------------------|
| `Decode → (float64, float64, error)`   | `Decode → (LatLon, error)`       |
| `PlusCodeToLatLon → (float64, float64, error)` | `PlusCodeToLatLon → (LatLon, error)` |
| `UTMToLatLon → (float64, float64, error)` | `UTMToLatLon → (LatLon, error)` |
| `BoundingBox → (string, string, error)` | `BoundingBox → (BBox, error)` |
| `Neighbors → ([8]string, error)`       | `Neighbors(*[8]string) error`    |

For `(Struct, error)` returns, So requires a `{T}Result` struct with `val T`
and `err error` fields. These are defined in `types.go`.

## File map

| File           | Notes                                              |
|----------------|----------------------------------------------------|
| `const.go`     | All constants — single source of truth             |
| `types.go`     | Result structs + LatLon, GridPos, BBox             |
| `mulmod.go`    | Overflow-safe modular multiply, replaces math/big  |
| `errors.go`    | Sentinel errors via solod.dev/so/errors            |
| `encode.go`    | Sinusoidal grid encode                             |
| `decode.go`    | Sinusoidal grid decode + internal grid helpers     |
| `geo.go`       | Haversine, destination, bearing                    |
| `units.go`     | Distance unit conversion (if/else if, no switch)   |
| `navigate.go`  | Step, Neighbors, GridStep, BoundingBox, CellSize, Interpolate |
| `pluscode.go`  | Open Location Code encode/decode                   |
| `utm.go`       | UTM encode/decode + manual ParseUTM                |
| `words.go`     | Generated word list — do not edit manually         |
| `so-shim/`     | Local stub of solod.dev/so for go test             |
