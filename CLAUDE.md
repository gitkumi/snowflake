# CLAUDE.md

Snowflake is a Go CLI that scaffolds opinionated Go web projects with selectable features, and generates CRUD resources into existing projects.

## Commands

```
make test              # run all tests (uses gotestsum)
make test.coverage     # run tests with HTML coverage report
make build             # build to bin/main
make audit             # tidy check + vet + staticcheck + govulncheck
make tidy              # go mod tidy + go fmt
make run               # run the CLI
```

## Architecture

- `main.go` — Cobra CLI wiring
- `internal/command/tui/` — interactive TUI (charmbracelet/huh)
- `internal/command/run/` — non-interactive CLI flags
- `internal/command/generate/` — `gen resource` and `gen migration` subcommands
- `internal/initialize/` — core scaffolding logic
  - `types.go` — `Database`, `ContainerRuntime` enums
  - `initialize.go` — `Config` struct and `Run()` orchestrator
  - `project.go` — `Project` struct, file exclusions, file renames
  - `operations.go` — post-generation commands (go mod init, tidy, build, etc.)
  - `template/base/` — embedded Go template files (`.templ` suffix = snowflake template, stripped on output)
  - `template/fragments/database/` — per-database SQL migration/query fragments
- `internal/generate/` — resource/migration generation into existing projects
  - `generate.go` — `Run()` (full resource) and `RunMigration()` (migration only)
  - `config.go` — reads the module from `go.mod` and the database from `sqlc.yaml`
  - `resource.go` — `Resource`/`Field` structs, field parsing, pluralization
  - `identifier.go` — resource/table/field name validation, reserved words per database
  - `typemap.go` — SQL and Go type mapping per database dialect
  - `migration.go` — timestamp-based migration numbering, kept unique across existing migrations
  - `template/` — embedded `.tmpl` files for migrations, queries, services, handlers

## CLI usage

```
snowflake new                           # interactive project scaffold (TUI)
snowflake run <name> [flags]            # non-interactive project scaffold
snowflake gen resource <Name> <plural> [field:type ...]  # generate full CRUD resource
snowflake gen migration <Name> <plural> [field:type ...]  # generate migration only
```

Field types: `string`, `text`, `int`, `bigint`, `bool`, `float`, `timestamp`.

## Adding a new feature

Follow the pattern of existing features (SMTP, Storage, Redis, Templ):

1. **Config + Project** — Add a `bool` field to `Config` in `initialize.go` and `Project` in `project.go`. Wire it in `NewProject`.
2. **TUI** — Add an option to the `huh.NewMultiSelect` in `internal/command/tui/command.go`.
3. **CLI** — Add a `--flag` in `internal/command/run/command.go`.
4. **Template files** — Create files under `template/base/` with `.templ` suffix. Use `{{- if .FeatureName }}` guards in shared templates (server.go, main.go, env.go, Makefile, .env, etc.).
5. **File exclusions** — Add a `FileExclusion` entry in `project.go` so files are skipped when the feature is disabled.
6. **Post-commands** — If the feature needs a build step (like `templ generate` or `sqlc generate`), add it to `operations.go`. Order matters: generation steps must run before `go mod tidy`.
7. **Tests** — Add `TestGenerateFeature` and `TestGenerateNoFeature` in `initialize_test.go`.

## Adding a new gen subcommand

1. Add a `Run*()` function in `internal/generate/generate.go`.
2. Add a Cobra subcommand in `internal/command/generate/command.go` and register it in `Command()`.
3. Add templates in `internal/generate/template/` if needed.
4. Add tests in `internal/generate/generate_test.go`.

## Template naming

Snowflake uses `.templ` as its own template suffix, which gets stripped to produce the output filename. To generate a file that itself has a `.templ` extension (e.g. for the templ library), name it `.templ.templ`.

## Testing

Tests in `initialize_test.go` render the templates only; they do not run the post-generation commands.

Tests in `internal/generate/` cover resource and migration generation. `TestGeneratedResourcesBuild` scaffolds a project per database, generates resources covering every field type, and compiles them. For SQLite it also runs `testdata/resource_test.go.txt` against the generated handlers. It needs `go` and `sqlc` on PATH plus network access for modules, and is skipped with `go test -short` or when `sqlc` is missing. When you add a field type, add it to that test.

Generation never overwrites existing files, in both `internal/initialize` and `internal/generate`.

All tests use `Quiet: true` and `Git: false` to keep them fast and side-effect-free.
