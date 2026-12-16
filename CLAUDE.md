# CLAUDE.md

Snowflake is a Go CLI that scaffolds opinionated Go web projects with selectable features.

## Commands

```
make test              # run all tests (uses gotestsum)
make test.coverage     # run tests with HTML coverage report
make smoke FLAGS="..." # generate a project with these flags, check it and start it
make build             # build to bin/main
make audit             # tidy check + vet + staticcheck + govulncheck
make tidy              # go mod tidy + go fmt
make run               # run the CLI
```

## Architecture

- `main.go` — Cobra CLI wiring
- `internal/command/tui/` — interactive TUI (charmbracelet/huh)
- `internal/command/run/` — non-interactive CLI flags
- `internal/initialize/` — core scaffolding logic
  - `types.go` — `Database`, `Cloud`, `ContainerRuntime` and the other enums
  - `initialize.go` — `Config` struct and `Run()` orchestrator
  - `project.go` — `Project` struct, file exclusions, file renames
  - `operations.go` — post-generation commands (go mod init, tidy, build, etc.)
  - `template/base/` — embedded Go template files (`.templ` suffix = snowflake template, stripped on output)
  - `template/base/infra/` — OpenTofu files, which only a project with a cloud gets
  - `template/fragments/database/` — per-database SQL migration/query fragments

## CLI usage

```
snowflake new                           # interactive project scaffold (TUI)
snowflake run <name> [flags]            # non-interactive project scaffold
```

## Adding a new feature

Follow the pattern of existing features (SMTP, Storage, Templ):

1. **Config + Project** — Add a `bool` field to `Config` in `initialize.go` and `Project` in `project.go`. Wire it in `NewProject`.
2. **TUI** — Add an option to `featureOptions` in `internal/command/tui/command.go`.
3. **CLI** — Add a `--flag` in `internal/command/run/command.go`.
4. **Template files** — Create files under `template/base/` with `.templ` suffix. Use `{{- if .FeatureName }}` guards in shared templates (server.go, main.go, env.go, Makefile, .env, etc.).
5. **File exclusions** — Add a `FileExclusion` entry in `project.go` so files are skipped when the feature is disabled.
6. **Post-commands** — If the feature needs a build step (like `templ generate` or `sqlc generate`), add it to `operations.go`. Order matters: generation steps must run before `go mod tidy`. If it needs a tool, pin it in `projectTools` (`go.tool.mod`) and call it with `$(TOOL)` in the Makefile; do not ask users to install it.
7. **Tests** — Add `TestGenerateFeature` and `TestGenerateNoFeature` in `initialize_test.go`.

## Template naming

Snowflake uses `.templ` as its own template suffix, which gets stripped to produce the output filename. To generate a file that itself has a `.templ` extension (e.g. for the templ library), name it `.templ.templ`.

## Generated code

- Import by `{{ .Module }}`, not `{{ .Name }}`: `--module` can make them differ.
- List every import a Go template may need, without conditions. `imports.go` drops the ones the output does not use. If a package's name is not the last part of its path, add it to `packageNames` there.
- What the server needs goes in `deps` in `server.go.templ`, and `main.go.templ` sets it.
- Pick between a real service and its stand-in with `vars.IsLocal()`, and add the settings the real one needs to `Validate` in `env.go.templ`.
- Mount dev pages under the `/dev` group in `main.go.templ`, which `localOnly` guards. They have no login.
- Render pages with `html.Render`.
- Every database comes with the posts example. Its SQL is in `template/fragments/database/`, so a new database needs its own. sqlc cannot read `RETURNING` in MySQL or MariaDB; there, the handler reads the new row back.
- The version in `absurdVersion` (`operations.go`), `schemaVersion` (`jobs.go.templ`) and `schema/absurd.sql` must be the same release. Take `absurd.sql` from the release page, not from the main branch.
- The cloud decides the storage service: `gcs.go` for `gcp`, `s3.go` for everything else.
- Let each cloud's resources take the smallest size that works, and put a variable on the ones people outgrow.
- `cloud_run.tf` ignores changes to images, since `scripts/deploy.sh` sets them.
- A cloud brings OpenTofu and a secret manager (`internal/secrets`), and neither has an option of its own. `infra/` keeps the settings that are secrets there, and Cloud Run passes them to the app. Without a cloud, they are plain settings.
- Databases in `devenv.yaml` and `cloud_sql.tf` must be the same major version.
- SQLite with a cloud (`HasLitestream`) runs through `cmd/start`, which holds the lock in `internal/lock`. Two copies that write to one Litestream bucket lose data, so never start the app there without the lock. The owner must stop before `ttl`: keep `giveUpAfter` + `stopTimeout` below it.
- In `infra/`, use `.HasDatabaseService` for what a database server needs. `.HasDatabase` is true for SQLite too.
- If a part needs another, return an error from `normalizeConfig`; do not drop it in silence.

## Generated Makefile

- Give every target a `.PHONY` line and a `## description`; `make help` lists them from it.
- Targets that compile the app depend on `templ`, since git ignores `*_templ.go`.
- Run `$(USE_STATE)` before any command that reads the infrastructure's state, or `DEPLOY_ENV` could change the wrong environment.
- Guard targets with the same `Has...` method that excludes the file they use.
- List new targets in `README.md.templ` and `docs/docs/make.md`.

## Testing

Tests in `initialize_test.go` render the templates only. The Makefile tests also call `make`, mostly as a dry run. `finalize_test.go` runs the post-generation commands with fake programs and checks their order.

`combinations_test.go` renders every valid set of parts and checks the imports. Add a new part to `combinations`.

The tests cannot tell whether a generated project compiles. After changing a template, run `scripts/smoke.sh` with the flags that reach it, and once with no flags. CI runs it for seven sets of flags, also every night. A new feature belongs in one of them, in `.github/workflows/smoke.yml`.

`scripts/smoke/check.sh` uses each part of the running project. Give a new part a check there. `scripts/smoke/*.sql` hold a column of each type in `sqlc.yaml`; keep the two in step.

A generated project tests its own clients against fake servers, so `make test` needs no network and no containers. A test of one cloud's file, such as `gcs_test.go`, goes in the same `FileExclusion` as that file.

Generation never overwrites existing files.

Tests use `Quiet: true`, and `Git: false` unless git is what they test, to keep them fast and side-effect-free.
