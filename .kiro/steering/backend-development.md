---
inclusion: always
---

# Backend Development: Master Engineering Guideline

These rules apply to every backend task: new features, changes, bug fixes, refactors, APIs, database work and tests. They were derived from the code as it exists. Each section separates **Current state** (what the repo does today) from **Rules** (what new and changed code must do). Where current code violates a rule, follow the rule in new code and do not rewrite old code unless asked.

Related files: `product.md`, `structure.md`, `tech.md`, `coding-conventions.md`, `api-and-auth.md`, `database-and-testing.md`. If they conflict with this file, the stricter rule wins; report the conflict.

---

## Mandatory workflow for every request

1. **Understand.** Read the requirement, then read the existing code for the affected domain (`web`, `service`, `repo`, `converter`, `model`) before writing anything.
2. **Impact analysis.** List affected packages, routes, tables, Casbin policies, Wire providers, config keys and callers.
3. **Plan.** State a short plan: files to create or modify and the approach. For anything beyond a small change, share the plan before implementing.
4. **Implement.** Only the requested scope, following the architecture below.
5. **Database.** If the schema changes, add versioned migration scripts (section 9) and check compatibility with existing data.
6. **Test.** Write or update tests, then run `gofmt` on touched files, `go build ./...`, `go vet ./...` and `go test ./...`.
7. **Review.** Re-read the diff for security, performance, error handling, backward compatibility and side effects.
8. **Report.** Give: functionality implemented; files created or modified; database changes and migration details; APIs added or modified; tests written and their actual results; dependencies added; known limitations or pending work.

Behavior rules:
- Ask before assuming when a requirement is ambiguous or conflicts with the architecture. If a request conflicts with a convention, explain the conflict and recommend the safest option.
- Never claim a build, lint or test passed unless you ran it and saw the result. If a tool is unavailable (for example `wire` or `golangci-lint`), say so.
- Never commit, push, or open a pull request unless asked.
- Never run destructive database or infrastructure actions (drop, truncate, delete data, flush Redis, run `migratedown`) without explicit approval.
- Do not modify unrelated files or functionality. Do not overwrite an existing implementation until you know its callers.
- Code review runs only when the user asks for it.

---

## 1. Project Architecture and Development Principles

**Current state**
- Single deployable service: `services/core`. Go REST API on Gin, layered as `web` (handler) → `service` → `repo` → MySQL, with Redis for sessions and Casbin for authorization.
- Three type layers: `apimodel` (HTTP) ↔ `entity` (domain) ↔ `model` (DB rows). Conversions live only in `internal/converter`.
- Dependency injection with Google Wire (`services/core/app/wire.go`, generated `wire_gen.go`). Each layer depends on interfaces: repo interfaces in `service/repo.go`, service interfaces in `service/service.go`.
- Handlers hang off one struct, `CoreHandlerRegistry`, which receives services through `CoreHandlerRegistryOptions`.

**Rules**
- Follow this layering and these patterns. Do not introduce a new architectural pattern (new framework, ORM, event bus, generic repository, CQRS, new DI approach) without first explaining why the existing one is insufficient and getting approval.
- Strict separation: handlers do HTTP, services do business rules, repos do SQL. No layer may skip another.
- Prefer the simplest change that fits the existing pattern. No speculative abstractions.
- Reuse existing helpers (`pkg/utils`, `pkg/validation`, `pkg/filter`, `pkg/errors`, `pkg/log`, `pkg/context`, `internal/converter`) before writing new ones.

## 2. Technology Stack and Dependency Management

**Current state**: Go 1.23.8 (toolchain 1.24.10); Gin 1.10; `jmoiron/sqlx` + `go-sql-driver/mysql`; `go-redis/v8`; Casbin v2 + `Blank-Xu/sqlx-adapter`; Google Wire; Viper; Zerolog; `go-playground/validator/v10`; `google/uuid`; `iancoleman/strcase`. No vendor directory. No CI or linter configuration in the repo.

**Rules**
- Backend code is Go only.
- Do not add a module dependency without stating its purpose, the benefits, and at least one alternative (including the standard library). Wait for approval for non-trivial additions.
- Do not upgrade the Go version or existing dependencies as a side effect of a feature. Upgrades are a separate, requested task.
- After any `go.mod` change run `go mod tidy` and review the `go.mod` and `go.sum` diff.
- Never edit `wire_gen.go` by hand. Regenerate with `cd services/core/app && wire`. If `wire` is not installed, say so rather than hand-writing the file.

## 3. Go Coding Standards and Best Practices

**Current state**: Files are not fully gofmt-clean. Names: PascalCase file names per domain (`User.go`), exported `New<Name>Impl` constructors, UPPER_SNAKE constants, import aliases `coreAPIModel`, `httpUtils`, `projectContext`, `filterPkg`.

**Rules**
- Run `gofmt` on every file you touch, and only on those files.
- `ctx context.Context` is the first parameter of every service and repo method.
- Service and repo methods return `errors.Response` (from `pkg/errors`), never a bare `error`, and return `nil` on success.
- Handle every error. Do not discard errors with `_` unless the failure is genuinely irrelevant, and add a comment saying why. Existing code that ignores `json.Unmarshal` or `Viper.Unmarshal` errors is not a pattern to copy.
- No `panic` in request paths. `panic` is tolerated only in start-up wiring (as `pkg/casbin` does today).
- No `fmt.Print*`; use `pkg/log`.
- Keep functions short and single-purpose. Return early on errors.
- Exported identifiers need a doc comment when their purpose is not obvious from the name.
- Constants: UPPER_SNAKE, grouped in the nearest `constants.go`. No magic numbers or repeated string literals for statuses, roles or limits.
- Do not introduce new `falcon`/`FALCONS` identifiers. Existing leftovers stay unless a rename is requested.
- Linting: no linter is configured. Run `go vet ./...` at minimum. If `golangci-lint` is installed, run it on the touched packages and report; do not add a config file without asking.

## 4. Package and Folder Structure

```
apimodel/            HTTP request/response models (core/ for core service)
entity/              Domain entities; subpackages authconstants, commonConstants, filters
model/               DB row structs (sqlx tags), FieldStruct, <Name>ModelMap
internal/            auth, converter, middleware (not importable outside the module)
pkg/                 casbin, context, db/{sqlx,cache}, errors, filter, log, server, utils, validation
services/core/       app (main, config, wire), web, service, repo
```

**Rules**
- Place code in the layer that owns it; never import upward (`repo` must not import `web` or `apimodel`; `web` must not import `model`).
- File names are PascalCase per domain and mirrored across layers (`User.go` in `web`, `service`, `repo`).
- A new service (not a new feature in `core`) needs agreement first, because only `core` exists. If approved, mirror `services/core/{app,web,service,repo}`.
- Shared, domain-free code goes in `pkg/`; code tied to this app's domain goes in `internal/`.
- Respect the `//-----==DO NOT ADD CODE BELOW THIS LINE------` markers in `service.go`, `repo.go`, `registry.go` and `wire.go`. Add new code above them and keep the marker last.

## 5. Handler, Service and Repository Responsibilities

| Layer | Does | Must not |
|---|---|---|
| Handler (`web`) | Read path/query/body, validate, convert `apimodel`→`entity`, call one service method, convert `entity`→`apimodel`, write the response via `pkg/utils` | Contain business rules, SQL, or `model` types; write raw JSON |
| Service | Business rules, orchestration across repos, authorization decisions beyond route-level, transaction boundaries when they span repos | Know about Gin, HTTP status codes beyond `errors.Response`, or SQL |
| Repo | SQL, scanning rows into `model`, converting `model`→`entity` | Contain business rules, call services, or use `apimodel` |

**Rules**
- A handler calls services only through `h.Options.<X>Service`.
- Repo constructors take `*sqlx.DB`; service constructors take repo interfaces; both are registered in `wire.go` with `wire.Bind`.
- Adding a feature: types and converters → repo interface (`service/repo.go`) and impl → service interface (`service/service.go`) and impl → handler → `CoreHandlerRegistryOptions` field → route in `registry.go` → Wire providers → run `wire`.
- Note: `RolesService` currently returns `apimodel` types, which breaks the entity boundary. Do not copy this; return `entity` types and convert in the handler.

## 6. API Development Standards

**Current state**
- Routes are under `/qms-core`, one `Group` per resource. Verbs: `POST /user/`, `PATCH /user/:id`, `GET /user/:id`, `GET /user/`, `GET /roles`, `GET /home`.
- Envelope for every response: `{"code": <int>, "status": "SUCCESS"|"FAILED", "message": <string>, "data": <any, omitted if nil>}`. Validation failures use the same envelope with `message` as an array of `{Field, Msg}`.
- Lists: query params `page`, `filtersJSON`, `sortOptionJSON`; response `{totalRecords, noOfRecordsPerPage, <items>}`; page size `commonConstants.NO_OF_RECORDS_PER_PAGE` (10).

**Rules**
- Do not change the envelope, status strings or field names. Respond only through `httpUtils.DataResponse`, `ErrorResponse` and `ValidationErrorResponse`.
- JSON field names are lowerCamelCase.
- Use `POST` create, `GET` read/list, `PATCH` partial update, `PUT` full replace, `DELETE` remove. Use correct status codes: 200 or 201 on success, 400 invalid input, 401/440 auth, 403 forbidden, 404 missing, 409 conflict, 500 unexpected.
- Mind trailing slashes: existing routes registered as `"/"` under a group (for example `/qms-core/user/`). Keep that style within a resource for consistency, and document the exact path.
- Lists must paginate and sort through `pkg/filter` with a `<Name>ModelMap` whitelist. Never accept raw column names or raw `ORDER BY` from the client.
- A new or changed endpoint needs: apimodel request/response types with `json` and `binding` tags, a handler, a route, a Casbin policy note (section 10), and a test.
- Backward compatibility: do not rename or remove existing routes, fields or status codes without evaluating existing clients. Prefer adding optional fields. If a breaking change is needed, propose a versioned path and wait for approval.

## 7. Request Validation and Data Sanitization

**Current state**: `validation.DecodeAndValidate` (JSON body via `ShouldBindJSON`), `DecodeAndValidateForQueryParams`, `DecodeAndValidateForm`; custom messages in `validation-translations.go`; email and phone validators in `pkg/validation`. Path IDs are parsed with `strconv.Atoi` in handlers. `ListUserHandler` parses `filtersJSON` and `sortOptionJSON` and ignores unmarshal errors.

**Rules**
- Validate at the handler boundary, before calling a service. Use `binding:"..."` tags and the existing helpers; add new custom validators to `pkg/validation` and register them in the same place as the email/phone validators.
- Invalid input returns 400. Check every parse (`Atoi`, `json.Unmarshal`, time parsing) and return `errors.ResponseBadRequestError`; do not continue with zero values.
- Trim whitespace on strings that identify things (emails, codes, IDs), as `FilterAPIRequestToFilterEntity` does.
- Bound inputs: maximum string lengths, maximum page numbers and page sizes, maximum filter counts, maximum body size for new endpoints.
- Validate enum-like fields (`status`, `is_password_set`, role codes) against a fixed set before they reach SQL.
- Authorization-relevant values (user ID, role) come from the session in context, never from the request body.

## 8. Database Design and SQL Query Standards

**Current state**
- `sqlx` with raw SQL; `*sqlx.DB` created in `pkg/db/sqlx.NewDBConn` (DSN `user:pass@tcp(host:3306)/db?parseTime=true`). No pool settings, no transactions, no `Context` calls in `User.go` (`Roles.go` does use `SelectContext`).
- `users`: soft delete via `deleted_at`; queries append `deleted_at IS NULL`. `roles`: plain table. Casbin adapter manages `casbin_policy`.
- `GetUserDetails` builds SQL from `table`, `selectColumns` and `whereColumn` arguments by string concatenation.
- `SELECT *` is used for users.

**Rules**
- Parameterized queries only (`?` placeholders). Never concatenate user input into SQL. Table, column and `ORDER BY` names may be interpolated only from compile-time constants or a `model.*ModelMap` whitelist. Do not add new callers to `GetUserDetails`-style generic builders.
- Use `GetContext`, `SelectContext`, `ExecContext`, `QueryxContext`, `NamedExecContext` with the request `ctx` so cancellation propagates.
- Select explicit columns in new queries; avoid `SELECT *`.
- Row structs use `db:"column"` tags and `sql.Null*` for nullable columns. Convert to `entity` in `internal/converter/ModelToEntity.go`.
- Soft-deletable tables: every read and update includes `deleted_at IS NULL`. New delete operations on those tables set `deleted_at`, they do not `DELETE`.
- Map `sql.ErrNoRows` to `ResponseNotFoundError`. Map duplicate-key errors (MySQL 1062) to `ResponseConflictError`. Everything else logs the real error and returns a generic 500. Do not return 404 for non-"no rows" errors.
- Transactions: any operation with two or more dependent writes uses `db.BeginTxx(ctx, nil)`, `defer tx.Rollback()` (safe after commit), and `tx.Commit()`. Keep the transaction in one repo method, or pass a `*sqlx.Tx` explicitly. Keep transactions short; no network calls inside them.
- Performance: add an index for every new column used in `WHERE`, `JOIN` or `ORDER BY` on a large table; check queries with `EXPLAIN`. Avoid N+1 queries; fetch related rows with `IN` or a join. Paginate with `LIMIT`. Counting for pagination must not scan more than needed.
- Check and set connection pool limits (`SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`) only as a requested, reviewed change.
- Relationships: no foreign keys or ERD are documented in the repo. Do not assume them. Read the live schema or ask before designing joins.

## 9. Database Migration and Schema Management

**Current state**: The Makefile targets `migrate`, `migrateup`, `migratedown` expect `deployments/migrations/{up,down}` and `deployments/scripts/migration.sh`. None of these exist, so the real schema is not version-controlled. The `migrateup` target hardcodes `root:password@…/qms_db`.

**Rules**
- Every schema change ships with versioned migration scripts, `golang-migrate` style: `deployments/migrations/up/YYYYMMDDHHMMSS_<name>.up.sql` and a matching `down/YYYYMMDDHHMMSS_<name>.down.sql` (UTC timestamp prefix, same value for the pair, for example `20260427103000_create_gauge_master`; existing `000001` and `000002` keep their names); never edit a migration that has been applied.
- Creating the `deployments/` tree is itself a decision: confirm with the user first.
- Migrations must be backward compatible with the running code: add columns as nullable or with defaults; add indexes; backfill in a separate step. For renames or drops use expand → migrate → contract across releases, and evaluate API and code impact first.
- Never rename or remove an existing table or column without a compatibility review that lists every query and model using it.
- Do not run `make migrateup` or `make migratedown` against any database without explicit approval. Never run `migratedown` or destructive SQL on a shared database.
- Never put real credentials in the Makefile or migration scripts. Do not copy the hardcoded `root:password` pattern.
- Before the first migration is added, ask whether the existing schema should be captured as a baseline migration, and request a schema dump (`SHOW CREATE TABLE`) rather than guessing columns.
- Casbin policy rows are data. Provide them as a migration or documented seed script when adding protected routes.

## 10. Authentication and Authorization

**Current state**
- Sessions: JSON in Redis at `FALCONS:<token>` where token is two concatenated UUIDs; TTL `commonConstants.SESSION_TTL` minutes, refreshed on every use. Token is read from the `token` header or the `token` cookie.
- `middleware.Access()` validates the session and runs a Casbin check (`sub=role`, `obj=path` with `keyMatch4`, `act=method` or `*`). Session in context is `*entity.Session`; read it with `projectContext.GetSessionFromContext`.
- 440 for missing or expired session, 401 for denied access.
- `Access()` is commented out in `registry.go`, so all routes are currently open. Login and logout are interfaces only. Passwords are not hashed anywhere.

**Rules**
- Use the existing mechanisms: `middleware.Access()`, `AuthImpl`, Casbin. Do not build a parallel auth system.
- New endpoints must declare their intended access: public, authenticated, or role-restricted, and the Casbin policy rows required. State this in the plan and report.
- Do not enable or disable `Access()`, change Casbin matchers, change CORS, or alter session TTLs as a side effect of another task. If a task needs it, ask.
- Never read the acting user's identity or role from request input. Use the session.
- Enforce object-level checks in the service when a user may only touch their own data.
- Passwords: store only a salted hash (bcrypt or argon2id). Never log, return or store plaintext; never include the password or hash in an API response model. Adding a hashing library is a dependency decision (section 2); the standard `golang.org/x/crypto` is the usual choice.
- Never log tokens or session contents. Invalidate the Redis key on logout.

## 11. Error Handling and Logging

**Current state**
- Errors are `errors.Response` values (`Error()`, `StatusCode()`), built with `ResponseBadRequestError`, `ResponseNotFoundError`, `ResponseConflictError`, `ResponseUnauthorizedError`, `ResponseForbiddenRequestError`, `ResponseInternalServerError`, `ResponseLoginTimeoutError` (440). Message constants live in `pkg/errors/constants.go`.
- Logging is `pkg/log.Info/Error/Debug(msg, reqID)` with variants `...WithData`. Format: `"core>layer>domain: action started|completed"`. Every layer logs start and finish.
- Known gaps: some repos return `errors.NOT_FOUND_ERROR` for all errors; `DecodeAndValidate` returns a 500 `errors.Response` for bad bodies (the handler still sends 400); `main.go` logs startup errors and keeps going.

**Rules**
- Log the real error once, where it is first caught, with the request ID; return a generic, safe message to the client.
- Client messages never include SQL text, driver errors, stack traces, file paths, hostnames, credentials, tokens or other secrets. Never pass `err.Error()` from `database/sql`, Redis or the OS into an API response.
- Choose the status code by cause (section 8 for DB errors; 400 for bad input; 404 for missing; 409 for conflicts; 500 only for unexpected failures).
- Wrap context in log messages (`"core>repo>user: CreateUser failed: "+err.Error()`); do not use `%+v` dumps of request bodies or entities that contain passwords, tokens or personal data.
- Use `log.Error` for failures, `log.Info` for lifecycle events, `log.Debug` for diagnostics. Use `...WithData` only with non-sensitive data.
- Use `reqID, _ := projectContext.GetRequestIDFromContext(ctx)` at the top of each method. Be aware it is empty unless `Access()` ran.
- New startup code should fail fast: if config, DB or Redis cannot be initialized, log and exit non-zero instead of continuing.

## 12. Security Best Practices

- SQL injection: see section 8. This is the top rule.
- Secrets: never commit `config.yaml`, `.env*` (except `.env.example`), keys or certificates (all gitignored). Never print secrets in logs or responses. The template's default `root` / `password` values are placeholders only.
- CORS: current code allows every origin and sets `Allow-Credentials: true`. Do not extend this. If asked to touch CORS, recommend the allow-list that already exists in `allowedDomains` and explain the risk.
- Input: validate and bound everything (section 7). Treat `filtersJSON`, `sortOptionJSON` and `page` as untrusted.
- Output: response models expose only intended fields. Never serialize `entity.User` or `model.User` directly: it contains `Password` and `SessionToken`. Always use an explicit `apimodel` response type.
- Mass assignment: do not bind request bodies onto `entity` or `model` types; bind to `apimodel` types with an explicit field list.
- Rate limiting, request body size limits and server timeouts: `server.Config` holds read/write/idle timeouts but `router.Run` does not apply them. Do not claim timeouts are enforced. Raise this when adding public endpoints.
- Sensitive data in logs: no passwords, tokens, session IDs, full emails or phone numbers in new log lines where avoidable.
- Dependencies: no new dependency without section 2 justification; prefer well-maintained libraries and note known advisories if you know of any.
- Run `go vet ./...`; when available, `govulncheck ./...` and report results honestly.

## 13. Configuration and Environment Management

**Current state**
- Viper reads `config.yaml` from the working directory (`viper.AddConfigPath(".")`), so the app must run from `services/core/app`. Sections: `server` (`port`, `readTimeout`, `writeTimeout`, `idleTimeout`), `db` (`driver`, `host`, `user`, `pass`, `name`), `cache` (`host`, `port`, `user`, `pass`, `DB`). `viper.SetEnvPrefix("core")` is set but `AutomaticEnv` is not, so environment overrides do not work today.
- `config.yaml.template` is committed; `config.yaml` is gitignored. The DB name differs across files: `falcondb` (template), `qms_db` (Makefile), `qmsdb` (README).
- DB port is fixed at 3306 in `pkg/db/sqlx`.

**Rules**
- New configuration goes through `CoreConfig` and `config.yaml.template` (with a safe placeholder), is wired via Wire, and is documented in the README.
- Never hardcode hosts, credentials, ports, timeouts or feature flags in code.
- Do not commit real values. Do not read secrets from anywhere that gets logged.
- Do not enable env-var overrides, change the DB port handling, or reconcile the DB names as a side effect; raise it and ask.
- Validate required config at startup and fail fast when missing.

## 14. Concurrency and Goroutine Management

**Current state**: The code base starts no goroutines and uses no channels, mutexes or `sync` primitives. Gin runs one goroutine per request; `*sqlx.DB`, the Redis client and the Casbin enforcer are shared across requests.

**Rules**
- Default to synchronous code. Add concurrency only when there is a measured or clearly stated need.
- Every goroutine has an owner, a bounded lifetime and a stop condition (`ctx.Done()`, `errgroup`, `WaitGroup`). No fire-and-forget goroutines in request handlers.
- Do not use a request-scoped `*gin.Context` or `c.Request.Context()` in a goroutine that outlives the request. Copy needed values, or use `c.Copy()` and a fresh, bounded context.
- Pass `ctx` into every DB, Redis and HTTP call so client disconnects cancel work. Set timeouts with `context.WithTimeout` for external calls and `defer cancel()`.
- Close what you open: `rows.Close()`, `tx.Rollback()`, response bodies, tickers. Recover from panics in long-lived goroutines and log them.
- Shared mutable state must be protected (`sync.Mutex`, `atomic`, or channel ownership). Run `go test -race` on packages that use concurrency.
- Channels: define ownership; only the sender closes; avoid unbounded buffering.

## 15. Performance and Scalability

- Avoid unnecessary queries: no query in loops, no repeated reads of the same row within one request, no `COUNT` plus full scan when one query suffices.
- Always paginate list endpoints. Never return an unbounded result set; `ListUser` returns all rows when no page, filter or sort is given, so do not copy that for large tables.
- Index columns used for filtering, sorting and joins; verify with `EXPLAIN`. Include index changes in a migration.
- Select only needed columns. Avoid large JSON blobs in list responses.
- Redis: keep keys prefixed and give every key a TTL. Do not store large payloads. Do not use `KEYS` in request paths.
- Hot paths run on every request (middleware, auth). Do not add queries or heavy work there without discussing it.
- Prefer stateless handlers so the service scales horizontally; no in-process session or cache state.
- Measure before optimizing. State the expected cost of a new query or loop in the plan when it matters.

## 16. Unit, Integration and API Testing

**Current state**: There are no test files. There is no CI, mock library or test database setup.

**Rules**
- New business logic requires unit tests. New or changed SQL requires an integration test or, if no database is available, a stated gap in the report. New or changed endpoints require API tests.
- Unit tests: standard `testing` package, table-driven, `<Name>_test.go` beside the code. Mock via the interfaces in `service/repo.go` and `service/service.go` using hand-written fakes. Cover success, not found, validation failure, repo error and edge cases.
- API tests: `net/http/httptest` with a Gin engine in test mode and fake services; assert status code, envelope (`code`, `status`, `message`, `data`) and that errors do not leak internals.
- Integration tests: gated behind a build tag (for example `//go:build integration`) and a test-only database named in environment variables. Never point tests at a shared or production database. They must create their own data and clean up.
- Adding a test framework or library (testify, sqlmock, testcontainers) is a dependency decision; propose it first.
- Run and report: `go build ./...`, `go vet ./...`, `go test ./...` (add `-race` for concurrent code). Report the exact outcome, including packages with no tests. If something cannot run in the environment, say so; do not state it passed.
- Fix flaky or failing tests that you touch; do not delete or skip tests to get green.

## 17. Code Reusability and Maintainability

- Look for an existing helper first: `pkg/filter` (list filtering and sorting), `pkg/validation`, `pkg/utils` (responses), `pkg/errors`, `pkg/context`, `internal/converter`.
- Extract a shared helper when the same logic appears a third time, or when it is a security-sensitive operation. Do not abstract on the first or second use.
- Put conversions in `internal/converter`, not inline in handlers or repos.
- Keep each package focused. Avoid import cycles by depending on interfaces in the lower layer.
- Leave the code better in the area you touch only when it is needed for the task. Unrelated cleanups, renames and reformatting go in a separate, requested change.
- Delete dead code you introduced; do not delete existing code you do not understand.

## 18. Documentation Standards

- Update `README.md` when you add routes, config keys, setup steps or commands.
- Update `config.yaml.template` for every new config key.
- Update the steering files when a convention changes (ask first).
- Doc comments on new exported types and functions that are not self-evident, starting with the identifier name.
- For each new endpoint document: method and full path, auth requirement and role, request fields with validation rules, response example, and error codes.
- Comment the "why" for non-obvious decisions, SQL tricks and security-relevant code. Do not comment the obvious.
- Keep migration scripts self-explanatory with a one-line header comment.

## 19. Git and Change Management

- Do not commit, push, amend, rebase, force-push or open pull requests unless explicitly asked.
- Keep changes small and scoped to the request; do not mix refactors with features.
- When asked to commit: one logical change per commit, imperative subject line under about 72 characters, body that explains why. Match the existing style (short plain messages).
- Never commit `config.yaml`, `.env`, keys, binaries or coverage output (all gitignored). Check `git status` before committing.
- Do not use `git reset --hard`, `git clean -fd`, `git checkout -- .` or similar on the user's working tree.
- A schema change, its migration scripts and the code that depends on it travel together.
- Before reporting completion run `git status` and `git diff` and confirm that only intended files changed.

## 20. Implementation and Code Review Guidelines

Before declaring a task done, confirm each of these:

- [ ] Existing implementation was inspected and the existing pattern was followed.
- [ ] Layers are separated; no `model` type outside `repo`/`converter`, no `apimodel` type in `repo`.
- [ ] All input is validated at the handler; parse errors are handled.
- [ ] SQL is parameterized; dynamic identifiers come from whitelists; `deleted_at IS NULL` applied where relevant.
- [ ] Multi-write operations use a transaction.
- [ ] Errors are logged with the request ID and a safe message is returned; no internals leak.
- [ ] Response uses the standard envelope through `pkg/utils`.
- [ ] Auth requirement and Casbin policy for each new route are stated and handled.
- [ ] No passwords, tokens or hashes in responses or logs.
- [ ] Migration scripts (up and down) exist for any schema change, and are backward compatible.
- [ ] Existing routes, fields and columns were not removed or renamed without a compatibility review.
- [ ] Goroutines, contexts and resources are cleaned up (or none were added).
- [ ] No unnecessary queries; list endpoints paginate; new filter columns are indexed.
- [ ] No new dependency without justification; `go.mod` diff reviewed.
- [ ] `wire` was run if providers changed; `wire_gen.go` untouched by hand.
- [ ] `gofmt`, `go build ./...`, `go vet ./...` and relevant tests were run, and results are reported truthfully.
- [ ] Only the requested files and behavior changed; the final report follows the step 8 format.

Review severity guide: **Blocking** = SQL injection, auth bypass, data leakage, data loss, broken build or tests, breaking API change without approval, missing migration. **Should fix** = missing validation, missing tests for new logic, wrong status code, unbounded query, missing index. **Minor** = naming, comments, small duplication.

---

## Known issues in the current code (do not copy, do not fix unless asked)

- `Access()` is disabled; CORS allows all origins; request ID is only set by `Access()`.
- No login, logout or password hashing; `CreateUser` stores the password it is given.
- `GetUserbyID` maps every DB error to 404; `PartialUpdateUser` reports success if no row matches or no fields are sent.
- `DecodeAndValidate` returns a 500-class `errors.Response` for bad bodies.
- `main.go` continues after config or startup errors.
- `GetUserDetails` concatenates table and column names into SQL.
- `RolesService` returns `apimodel` types.
- `server.Config` timeouts are not applied; env overrides are not enabled; DB port is hardcoded.
- No migrations, no tests, no CI or linter config; DB name differs between template, Makefile and README.
