---
inclusion: always
---

# Database Guidelines

Detail for SQL, repositories, schema and migrations. The master rules and workflow are in `backend-development.md`. Derived from the current code.

## Connection
- MySQL via `pkg/db/sqlx.NewDBConn`: DSN `user:pass@tcp(host:3306)/name?parseTime=true`. The port is fixed at 3306 in code. No pool limits are set.
- One shared `*sqlx.DB`, injected by Wire into each repo. Do not open another connection.
- Changing pool settings or port handling is a separate, requested change.

## Known tables (inferred from code, no migrations exist)
- `users`: `id` bigint, `uuid` char, `email` varchar, `password` varchar, `is_password_set` enum, `first_name`, `last_name`, `status` enum, `last_login_at` datetime, `session_token`, `registered_from_url`, `created_at`, `updated_at`, `deleted_at` (soft delete).
- `roles`: `id`, `code`, `name`, `description` (nullable), `created_at`, `updated_at`.
- `casbin_policy`: created and managed by the Casbin sqlx adapter.
- No foreign keys, indexes or relationships are documented in the repo. Do not assume them. Ask for `SHOW CREATE TABLE` output or read the live schema before designing joins or indexes.

## Repository pattern (mirror `repo/User.go`, `repo/Roles.go`)
```go
type XxxRepoImpl struct{ db *sqlx.DB }

func NewXxxRepoImpl(db *sqlx.DB) (*XxxRepoImpl, error) { return &XxxRepoImpl{db: db}, nil }

func (r *XxxRepoImpl) GetXxx(ctx context.Context, id int) (entity.Xxx, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>xxx: GetXxx started", reqID)
	var m model.Xxx
	err := r.db.GetContext(ctx, &m, "SELECT id, name FROM xxx WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		log.Error("core>repo>xxx: GetXxx failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.Xxx{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.Xxx{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	return converter.XxxModelToXxxEntity(m), nil
}
```
- Repos hold SQL only. Return `entity` types, never `model` or `apimodel`.
- Constructor and file naming: `New<Name>RepoImpl`, `repo/<Name>.go`. Register in `wire.go` with `wire.Bind` to the interface in `service/repo.go`.

## Query standards
- Parameterized queries only (`?`). Never concatenate user input into SQL.
- Identifiers (table, column, `ORDER BY`) may be interpolated only from compile-time constants or a `model.*ModelMap` whitelist. Do not add callers to `GetUserDetails`, which builds SQL from its arguments.
- Use the context variants with the request `ctx`: `GetContext`, `SelectContext`, `ExecContext`, `QueryxContext`, `NamedExecContext`. (`User.go` currently omits context; new code must not.)
- Name columns explicitly. Avoid `SELECT *` in new queries.
- Row structs use `db:"col"` tags and `sql.Null*` for nullable columns. Convert to `entity` in `internal/converter/ModelToEntity.go`.
- Soft delete: on `users` and any table with `deleted_at`, every read and update includes `deleted_at IS NULL`. New deletes on those tables set `deleted_at`; they do not `DELETE`.
- Close rows (`defer rows.Close()`) and check `rows.Err()` when iterating manually.

## Error mapping
- `sql.ErrNoRows` → `ResponseNotFoundError`.
- MySQL duplicate key (error 1062) → `ResponseConflictError`.
- Anything else → log the real error, return `ResponseInternalServerError` with a generic message.
- Never return driver or SQL text to the client. Do not map every error to 404 (as `GetUserbyID` does).

## Dynamic updates and lists
- Partial update builds `SET col=?` fragments from non-empty fields, appends the ID last, and skips the query if nothing changed. Keep that pattern. New code should return 404 when `RowsAffected()` is 0 and 400 when no fields were sent (existing code returns success).
- Filtered lists: add `<Name>ModelMap map[string]model.FieldStruct` (Go field name → MySQL type and column) in `model/`, then use `filterPkg.CreateFilterStr` and `CreateSortStr`. The type controls which operators are allowed (`FilterConditionsMap`).
- Paginate with `LIMIT ?,?`. Count total with a separate `COUNT` over the same filter.

## Transactions
- Two or more dependent writes must run in one transaction:
```go
tx, err := r.db.BeginTxx(ctx, nil)
if err != nil { /* log, 500 */ }
defer tx.Rollback() // no-op after Commit
// ... tx.ExecContext(ctx, ...)
if err := tx.Commit(); err != nil { /* log, 500 */ }
```
- Keep the transaction inside one repo method, or pass `*sqlx.Tx` explicitly. If a service must span repos, add a repo method that takes the tx rather than hiding it in context. Keep transactions short; no network calls inside.
- No transactions exist yet. Introducing the first one is fine under this rule, but describe the approach in the plan.

## Performance
- Add an index for every column used in `WHERE`, `JOIN` or `ORDER BY` on tables that can grow; verify with `EXPLAIN`. Put index changes in a migration.
- No queries inside loops. Fetch related rows with `IN` or a join.
- Always bound result sets.
- Do not run `ALTER TABLE` on large tables without considering locking; describe the risk in the plan.

## Migrations and schema changes
- Current state: the Makefile targets (`migrate`, `migrateup`, `migratedown`) expect `deployments/migrations/{up,down}` and `deployments/scripts/migration.sh`. None exist, so the schema is not version-controlled. `migrateup` hardcodes `root:password@…/qms_db`.
- Every schema change ships with a pair of versioned scripts: `deployments/migrations/up/YYYYMMDDHHMMSS_<name>.up.sql` and `deployments/migrations/down/YYYYMMDDHHMMSS_<name>.down.sql` (golang-migrate style, UTC timestamp prefix, for example `20260427103000_create_gauge_master.up.sql`; the up and down files of a pair share the same timestamp). Existing `000001` and `000002` files keep their names; new files use the timestamp prefix, which sorts after them. Never edit a migration that has been applied.
- Creating the `deployments/` tree is a decision: confirm with the user first. Also ask whether the existing schema should be captured as a baseline migration, and request a schema dump instead of guessing columns.
- Backward compatibility: add columns as nullable or with defaults; backfill in a separate step. Renames and drops use expand → migrate → contract across releases, after listing every query, model and API that uses the column.
- Never rename or remove a table or column without a compatibility review.
- Do not run `make migrateup` or `make migratedown` on any database without explicit approval. Never run `migratedown`, `DROP`, `TRUNCATE` or bulk `DELETE` on a shared database.
- No credentials in the Makefile, scripts or migrations.
- Casbin policy rows are data: ship them as a migration or a documented seed script when adding protected routes.
- Each migration begins with a one-line comment stating its purpose, and the down script must reverse the up script.

## Redis
- Used only for sessions today (`FALCONS:<token>`, via `internal/auth`). Config in `pkg/db/cache`.
- Prefix every key and give it a TTL. No `KEYS` in request paths. Do not flush or delete keys you did not create without approval.

## Checklist
- [ ] parameterized SQL; identifiers whitelisted
- [ ] `*Context` calls; `deleted_at IS NULL` where relevant
- [ ] `ErrNoRows` → 404, duplicate → 409, other → generic 500
- [ ] transaction for multi-write
- [ ] index considered; no N+1; result bounded
- [ ] migration up and down added; compatibility reviewed
- [ ] nothing destructive run without approval
