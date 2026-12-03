---
inclusion: always
---

# Tech Stack

- Go 1.23.8 (toolchain 1.24.10), module `github.com/scalent.io/qms-backend`
- Web: Gin
- DB: MySQL via `jmoiron/sqlx` (raw SQL, no ORM)
- Cache: Redis (sessions)
- Authz: Casbin
- DI: Google Wire (`wire.go` + generated `wire_gen.go`)
- Config: Viper, YAML `config.yaml` loaded from the working directory (copy from `config.yaml.template`; `config.yaml` is gitignored)
- Logging: Zerolog, wrapped in `pkg/log`
- Validation: go-playground/validator, in `pkg/validation`

Do not add a new dependency, framework or ORM without proposing it first (purpose, benefit, alternatives including the standard library). Do not upgrade Go or existing dependencies as a side effect of other work.

## Commands
- Run core service (runs `wire`, then `go run .` in `services/core/app`): `make run-core`. This is long-running; ask the user to run it rather than starting it in a blocking shell.
- Regenerate DI after changing providers: `cd services/core/app && wire`
- Format touched files: `gofmt -l <files>` (output must be empty)
- Verify: `go build ./...`, `go vet ./...`, `go test ./...` (no tests exist yet; packages report "no test files")
- Deps: `go mod tidy`, then review the `go.mod` and `go.sum` diff
- Migrations: `make migrateup` / `make migratedown` (golang-migrate, `deployments/migrations/{up,down}`). The `deployments/` tree does not exist yet and the Makefile hardcodes `root:password`. Never run these without explicit approval.

## Conventions
- Run the app from `services/core/app` so Viper finds `config.yaml`.
- Never edit `wire_gen.go` by hand. If `wire` is not installed, say so instead of writing the file.
- Layer methods (service, repo) return `errors.Response` (from `pkg/errors`), not Go `error`, with `nil` on success. `context.Context` is the first parameter.
- Use `pkg/log` for logging and `pkg/utils` for HTTP responses. Do not call `fmt.Print*` or write raw JSON in handlers.
- Never log or return secrets, tokens, passwords or driver/SQL error text.
- Never commit secrets or a real `config.yaml`. Add new config keys to `CoreConfig` and `config.yaml.template` with placeholder values.
- Keep the `//-----==DO NOT ADD CODE BELOW THIS LINE------` marker last in `service/service.go`; add new interfaces above it.
- Use gofmt, but only on files you touch (existing files are not fully gofmt-clean).
- Report build, vet and test results only after running them; state any command that could not run.
