# GOLANG.md

Go conventions for `GoHoroscope`.
The house rules below hold across projects;
"Stack" and "Project conventions" are this project's own.

## Go version

Go 1.27 — the `go` directive in `go.mod` is the source of truth.
Language features, `encoding/json/v2`, `go fix` modernization and version discipline
live in the `golang-modern` skill; use it rather than restating them here.

## Taskfile

Every Go project has a `Taskfile.yml`; it is the one place commands are defined.

- If the project has none, add one. If it no longer covers the project —
  a new binary, a code-generation step, a deploy or release target — update it
  in the same change.
- Expected tasks: `default` (lists tasks), `build`, `test`, `lint`, `fmt`,
  and `check` — the gate that runs at least fmt/vet, lint and test.
- The gate rule is `.claude/rules/quality-gate.md`.

## Build output

All binaries go into `bin/`, which is gitignored.
Build through the Taskfile, or `go build -o bin/<name> <pkg>` — never into the repo root.

## House rules

- Wrap errors with context: `fmt.Errorf("doing X: %w", err)`; match with `errors.Is` / `errors.As`.
- `ctx context.Context` is the first parameter of every function that does I/O.
- Keep `main` thin: exit with `os.Exit` from `main` or a `run()` wrapper;
  never `log.Fatal` or `log.Panic`.
- No `io/ioutil`; use `os.ReadFile`, `os.WriteFile` and friends.
- Files are `snake_case.go`, named by concern (`config.go`, `errors.go`, `logging.go`);
  packages are single lowercase words.
- Layout follows size: a small tool stays a flat `package main` at the root;
  a service with real subsystems uses `cmd/<name>/main.go` plus `internal/<pkg>/`.
- Tests sit beside the code as `*_test.go`: stdlib `testing`, table-driven with `t.Run`,
  `t.Helper()` in helpers, `t.TempDir()` / `t.Setenv()` for state.
  Use testify only where the project already does.
- Lint with `golangci-lint` and format with `gofmt`; both clean before done.

## Stack

- `github.com/mshafiee/swephgo` — cgo wrapper around the Swiss Ephemeris C
  library; all astronomical computation goes through it. Requires `libswe`
  (Swiss Ephemeris 3.02.00; `docs/STATUS.md` says how it is built).
- `github.com/araddon/dateparse` — flexible date parsing for the CLI argument.
- `github.com/joho/godotenv/autoload` — loads `.env` at startup.
- `github.com/scylladb/termtables` — terminal table rendering.
- `github.com/kyokomi/emoji/v2` — emoji for the moon phase table.

## Project conventions

- cgo stays on (`CGO_ENABLED: "1"` in `Taskfile.yml`). `libswe.so` is not in
  the repository: the linker finds it via `LIBSWE_LIBDIR`, and `task build`
  rewrites the binary's load path to `LIBSWE_ABS_PATH` with `install_name_tool`.
  Test binaries are not rewritten, so the test tasks depend on `libswe:link`,
  which symlinks `libswe.so` into the repo root (gitignored).
  On another machine, adjust both `LIBSWE_*` vars in `Taskfile.yml`.
- A flat `package main` at the root is deliberate: this is a small tool.
- Configuration is environment-only (`CITY`, `LATITUDE`, `LONGITUDE`,
  `HOUSE_SYSTEM`, `SWISSPATH`), read once at startup; `.env` follows
  `.env.example` (dotenv `KEY=value` format, not YAML).
- Errors travel up as values: every `Print*` function returns an error,
  `run` in `main.go` prints it to standard error and returns the exit status
  (0 success, 1 failed computation, 2 wrong command line or setting; a `usageError` marks the last).
  Nothing calls `log`, and nothing exits except `main`.
  Compute before printing, so a failed command prints no partial table.
  Never discard an ephemeris error: a discarded one once printed eclipse rows dated year 4294962583.
- Ephemeris tests skip when `SWISSPATH` is unset (`requireEphemeris`);
  keep that guard on any new test that needs ephemeris data.
