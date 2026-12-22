---
inclusion: always
---

# Feature Implementation Workflow (Specification-Driven)

Reusable workflow for implementing a backend feature or master module end-to-end from a requirement specification. Engineering rules (layering, SQL, API, testing) live in the other steering files; this file defines the order of work and the deliverables. If this file conflicts with them, the stricter rule wins and the conflict is reported.

The first feature to implement with this workflow is Plant Master. Do not hardcode Plant-specific assumptions; every feature is derived from its own specification.

## 1. Inputs

The developer provides a specification with: feature name, table name, columns and data types, nullability, defaults, keys, relationships, constraints, indexes, validation rules, business rules.

- The specification is the source of truth for names, types, constraints and rules.
- Never invent business rules, master values, roles or approval hierarchies (see `product.md`, section 16). List missing or ambiguous items and ask before implementing.
- Technical defaults (for example column lengths, index choices, timestamps) may be proposed. Label them "assumed default" and keep them separate from confirmed requirements.

## 2. Workflow

Follow in order. Share a short plan (files, tables, routes, Casbin rows, assumptions) before writing code.

1. **Analyze the project.** Read the closest existing domain (`User` across `web`, `service`, `repo`, `converter`, `model`, `apimodel`), `wire.go`, `registry.go`, `config.yaml.template`, and the Makefile. Confirm the DB name and environment from config. Do not modify unrelated code.
2. **Plan.** Resolve spec gaps, state access level and Casbin policy rows for each route, and list conflicts with project conventions.
3. **Migration.** Create versioned scripts.
4. **Execute and verify the migration** (only after the checks in section 3).
5. **Implement CRUD** (section 4).
6. **Write tests** (section 5).
7. **Generate the Postman files** (section 6).
8. **Run and verify** (section 7).
9. **Report** (section 8).

## 3. Database and Migrations

- Scripts: `deployments/migrations/up/YYYYMMDDHHMMSS_<name>.up.sql` and `deployments/migrations/down/YYYYMMDDHHMMSS_<name>.down.sql` (golang-migrate style, UTC timestamp prefix such as `20260427103000_create_gauge_master.up.sql`, same timestamp for the up and down pair; existing `000001` and `000002` keep their names; one-line purpose comment, down reverses up). The `deployments/` tree does not exist yet; get confirmation before creating it, and ask about a baseline of the existing schema.
- Use exactly the specified table, columns, types, primary key, foreign keys, unique constraints, indexes and defaults. Add an index for columns used in filters, sorting or joins.
- Timestamps and soft delete: follow the existing `users` convention (`created_at`, `updated_at`, `deleted_at`) unless the specification says otherwise. Soft-deleted tables need `deleted_at IS NULL` in every read and update, and delete sets `deleted_at`. A unique constraint on a soft-deleted table must account for deleted rows; raise this with the user.
- Never edit an applied migration, and never touch unrelated tables.
- No credentials in scripts. Do not copy the Makefile's hardcoded `root:password`.

### Before executing a migration

1. Read the configured DB host and name; confirm it is local or development.
2. Check migration status and whether the table already exists.
3. Get explicit user approval, since `make migrateup` and `make migratedown` must not run without it.

If the environment cannot be verified, stop. Never run against production or a shared database, and never run `migratedown` or destructive SQL.

After execution, verify: table exists, columns and types, indexes, foreign keys, constraints, migration version. Report the actual output.

## 4. Backend Implementation

Mirror `User` and the layering in `structure.md`. Add in this order:

1. `apimodel/core` request and response types (`json` lowerCamelCase, `binding` tags; no secrets or internal fields).
2. `entity` type; `model` row struct (`db` tags, `sql.Null*` for nullable) and `<Name>ModelMap` whitelist for filter and sort.
3. Converters in `internal/converter` (`ApiToEntity`, `EntityToApi`, `ModelToEntity`).
4. Repo interface in `service/repo.go` and implementation in `repo/<Name>.go` (`New<Name>RepoImpl`). SQL only, parameterized, explicit columns, `*Context` calls. Map `sql.ErrNoRows` to 404 and MySQL error 1062 to 409. Other errors are logged and returned as a generic 500.
5. Service interface in `service/service.go` and implementation in `service/<Name>.go` (`New<Name>ServiceImpl`). Business rules and foreign-key existence checks. Returns `entity` types and `errors.Response`.
6. Handler in `web/<Name>.go`, field in `CoreHandlerRegistryOptions`, routes in `registry.go`.
7. Wire providers with `wire.Bind` in `wire.go`, then `cd services/core/app && wire`. Never hand-edit `wire_gen.go`; if `wire` is missing, say so.

Keep all new code above the `DO NOT ADD CODE BELOW THIS LINE` markers. Reuse `pkg/utils`, `pkg/validation`, `pkg/filter`, `pkg/errors`, `pkg/log`. Do not add dependencies without proposing them first.

### Endpoints

| Method | Path | Function |
|---|---|---|
| POST | `/qms-core/{resource}/` | Create |
| GET | `/qms-core/{resource}/` | List (paginated) |
| GET | `/qms-core/{resource}/:id` | Get by ID |
| PUT | `/qms-core/{resource}/:id` | Update |
| DELETE | `/qms-core/{resource}/:id` | Delete |

- The `/qms-core` prefix and trailing-slash style follow `registry.go`. The older `/api/v1/...` form is not used by this codebase; if the specification demands it, confirm with the user before deviating. Derive `{resource}` from the feature name and existing naming. Document the exact paths.
- Existing code uses `PATCH` for partial update. Implement `PUT` as specified; add `PATCH` only if the specification asks for partial updates.
- List: `page`, `filtersJSON`, `sortOptionJSON`, always paginated, searched and filtered only through the `ModelMap` whitelist. Return 400 on malformed JSON or unknown fields.
- Handle: validation (400), invalid ID (400), not found (404), duplicate (409), invalid foreign key (400 or 409 per the specification), unexpected (500). Use the standard envelope through `httpUtils` only.
- Do not enable, disable or bypass `Access()` or change Casbin matchers. State the access level and the Casbin policy rows needed per route, and deliver them as a migration or seed script (confirm first).
- Audit and traceability (`product.md`, section 10): never silently overwrite history. If the specification requires change history, ask rather than invent a design.

## 5. Automated Tests

Follow `testing-guidelines.md`: standard `testing`, table-driven, hand-written fakes, `httptest` for handlers, no new test libraries without approval. Integration tests use `//go:build integration` and a dedicated test database.

Cover: create success; missing required fields; invalid types, lengths and enum values; duplicate; get success and not found; invalid ID; update success and invalid update; list, pagination, search, filters and sort whitelist; delete success and not found; foreign key validation; DB constraint mapping (409, 404); no SQL or driver text in error responses.

## 6. Postman Collection

Create under `postman/` (the folder is the only new location allowed for this step):

- `postman/{Feature_Name}_Master.postman_collection.json`
- `postman/{Feature_Name}_Master.postman_environment.json`

Requirements:

- Requests: Create, List, Get by ID, Update, Delete, plus search, filter and pagination examples.
- Order the requests so the collection runs without manual ID copying: Create stores `record_id` (and `record_uuid` if applicable) with a test script; later requests reuse it; Delete runs last. Add a request that expects 404 after delete.
- Test scripts check status codes, envelope fields (`code`, `status`, `message`, `data`), required response fields, and error responses (400, 404, 409).
- Environment variables: `base_url`, `auth_token`, `record_id`, `record_uuid` (if applicable). Send the token in the `token` header (the project's session mechanism). Leave `auth_token` empty; never include real credentials.
- Use realistic data from the specification. Use Postman schema v2.1, valid JSON. Never overwrite another module's collection.

## 7. Verification

Run on touched files and packages, in order, and report actual results:

1. `gofmt -l <touched files>` (empty output)
2. `go build ./...`
3. `go vet ./...`
4. `go test ./...` (add `-race` for concurrent code; `-tags=integration` only with a test database)

If the app can be started safely, ask the user to start it (`make run-core` is long-running; do not block a shell), then run the Postman collection or equivalent requests and verify persistence in the database. Validate the Postman files with a JSON parser.

If something is blocked (credentials, database, Redis, network, missing `wire`), report the blocker. Never mark unexecuted steps or APIs as verified, and never skip or weaken tests to get a green run.

## 8. Final Report

Provide, with each item marked COMPLETED, FAILED, BLOCKED or PENDING:

1. Feature name and specification used (including assumed defaults and open questions)
2. Table and migration files
3. Migration execution and database verification results
4. Go files created or modified
5. Endpoints, access level and Casbin policy rows
6. Test commands run and their outcomes
7. Postman collection and environment paths
8. API execution results
9. Pending items and blockers

## 9. Reusability

- Read the specification afresh for each feature; extract names, columns, constraints and rules from it.
- Reuse existing infrastructure and patterns; do not create a new architecture.
- Do not overwrite existing modules, migrations or Postman collections.
- Do not commit, push or open pull requests unless asked.
