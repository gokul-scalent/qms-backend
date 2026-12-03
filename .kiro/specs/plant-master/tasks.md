# Implementation Plan

## Overview

Implement Plant Master in the `core` service by mirroring the `User` domain: migration, types and converters, repository, service, handlers and routes, Wire providers, tests, Postman files and README. Tasks follow the order in `feature-implementation.md`. Task 1 collects answers to the open decisions in the design, and task 2.2 needs explicit approval before any migration runs.

## Tasks

- [x] 1. Resolve open decisions before coding
  - Get answers to the **Confirm** items in the design: route prefix `/qms-core/plants`, numeric `{id}` in paths, reuse of soft-deleted plant codes, access level and Casbin roles, and approval to create the `deployments/` tree
  - Ask for `SHOW CREATE TABLE` output if existing tables are relevant, and ask whether the existing schema should be captured as a baseline migration
  - _Requirements: 1.1, 6.1, 7.1_

- [x] 2. Create the database migration
  - [x] 2.1 Write the migration scripts
    - Create `deployments/migrations/up/000001_create_plants_table.up.sql` with the `plants` table and indexes from the design, starting with a one-line purpose comment
    - Create `deployments/migrations/down/000001_create_plants_table.down.sql` that drops the table
    - Use no credentials in the scripts
    - _Requirements: 1.1, 1.2_
  - [x] 2.2 Execute and verify the migration (only after approval)
    - Read the configured DB host and name and confirm it is a local or development database
    - Check that the `plants` table does not already exist and check the migration status
    - Get explicit user approval, then apply `up`
    - Verify the table, columns and types, indexes and unique keys, and the migration version, and record the real output
    - Never run `migratedown` or destructive SQL
    - _Requirements: 1.1, 1.2_

- [x] 3. Add types and converters
  - [x] 3.1 Add the API, entity and model types
    - Add `PlantRequest`, `PlantResponse` and `PlantListResponse` to `apimodel/core/request.go` and `response.go` above the marker, with `json` and `binding` tags from the design
    - Create `entity/Plant.go`
    - Create `model/Plant.go` with the row struct (`sql.NullString` for nullable columns) and `PlantModelMap` (PlantCode, PlantName, Status, CreatedAt)
    - _Requirements: 1.1, 2.3, 2.4, 2.7, 2.8, 4.4_
  - [x] 3.2 Add converters in `internal/converter`
    - Add `PlantAPIToPlantEntity` to `ApiToEntity.go`, `PlantEntityToPlantAPIModelResponse` to `EntityToApi.go`, and `PlantModelToPlantEntity` to `ModelToEntity.go`, all above the markers
    - Trim identifying strings and map NULL columns to empty strings
    - _Requirements: 2.1, 3.1_
  - [x] 3.3 Write table-driven converter tests
    - Cover trimming, nullable mapping and field-by-field mapping in both directions
    - _Requirements: 2.1, 3.1_

- [x] 4. Implement the repository
  - [x] 4.1 Declare the repo interface and implementation
    - Add `PlantRepo` to `service/repo.go` above the marker
    - Create `repo/Plant.go` with `PlantRepoImpl` and `NewPlantRepoImpl(db *sqlx.DB)`
    - Use parameterized SQL, explicit columns, `*Context` calls, and `deleted_at IS NULL` on every read and update
    - _Requirements: 1.3_
  - [x] 4.2 Implement create, get, update and delete
    - Create: map MySQL error 1062 to 409 and other errors to a generic 500
    - Get: map `sql.ErrNoRows` to 404
    - Update: map 1062 to 409. When `RowsAffected()` is 0, run an existence check and return 404 only if the row is missing
    - Delete: set `deleted_at` and return 404 when no row was affected
    - Log the real error once with the request ID and return a generic message
    - _Requirements: 2.1, 2.5, 3.1, 3.2, 5.1, 5.2, 5.3, 6.1, 6.2_
  - [x] 4.3 Implement the paginated list with search and filters
    - Build the where clause from `filterPkg.CreateFilterStr` with `PlantModelMap`, and drop empty clauses
    - Add the escaped `plant_code`/`plant_name` search and run a matching `COUNT(*)`
    - Apply `CreateSortStr`, default to `ORDER BY id ASC`, and always apply `LIMIT ?,?`
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_
  - [x] 4.4 Write integration tests behind `//go:build integration`
    - Use a dedicated test database from environment variables, unique values per test, and cleanup
    - Cover insert and read-back, duplicate code, soft-deleted exclusion, unchanged-value update, status filter, search including `%` and `_`, sort whitelist, pagination counts, and migration `up` then `down`
    - If no test database is available, report the gap instead of claiming it passed
    - _Requirements: 2.5, 3.2, 4.1, 4.2, 4.3, 4.5, 5.1, 6.2_

- [x] 5. Implement the service
  - [x] 5.1 Declare the service interface and implementation
    - Add `PlantService` to `service/service.go` above the marker
    - Create `service/Plant.go` with `PlantServiceImpl` and `NewPlantServiceImpl(plantRepo PlantRepo)`
    - Generate the UUID with `uuid.NewString()`, default status to ACTIVE, and re-read the stored plant after create and update
    - Return `entity` types and `errors.Response`
    - _Requirements: 2.1, 2.2, 2.6, 5.1_
  - [x] 5.2 Write service unit tests with a fake repo
    - Cover default status, generated UUID, and 404, 409 and 500 propagation for each method
    - _Requirements: 2.2, 2.5, 2.6, 3.2, 5.2, 5.3, 6.2_

- [x] 6. Implement handlers and routes
  - [x] 6.1 Add the handlers
    - Create `web/Plant.go` with create, get, list, update and delete handlers
    - Validate bodies with `validation.DecodeAndValidate`, trim after binding, and re-check required fields
    - Return 400 for invalid IDs, `page`, `filtersJSON` and `sortOptionJSON`; bound page, search length and filter count
    - Respond only through `httpUtils`, with 201 on create
    - _Requirements: 2.3, 2.4, 2.7, 2.8, 3.3, 4.1, 4.2, 4.3_
  - [x] 6.2 Register routes
    - Add `PlantService` to `CoreHandlerRegistryOptions` in `registry.go`
    - Add the `/plants` group with the five routes above the marker, without enabling, disabling or changing `Access()`
    - _Requirements: 7.1_
  - [x] 6.3 Write API tests with `httptest`
    - Use a Gin engine in test mode with a fake `PlantService`
    - Cover valid create, invalid JSON, missing `plantCode` or `plantName`, bad email, bad status, over-length values, non-numeric ID, bad `page` or `filtersJSON`, and 404, 409 and 500 from the service
    - Assert the envelope fields and that error bodies contain no SQL or driver text
    - _Requirements: 2.3, 2.4, 2.5, 2.7, 2.8, 3.2, 3.3, 5.2, 5.3, 6.2_

- [x] 7. Wire dependencies
  - Add `repo.NewPlantRepoImpl`, `service.NewPlantServiceImpl` and the two `wire.Bind` entries to `wire.go` above the marker
  - Run `cd services/core/app && wire`. If `wire` is not installed, report it and do not edit `wire_gen.go` by hand
  - _Requirements: 8.2, 8.3_

- [x] 8. Checkpoint: build and test
  - Run `gofmt -l` on touched files (output must be empty), `go build ./...`, `go vet ./...`, and `go test ./...`
  - Add `-race` only if concurrency was introduced, and `-tags=integration` only with a test database
  - Ensure all tests pass, and ask the user if questions arise
  - _Requirements: 8.5_

- [x] 9. Produce Postman files
  - [x] 9.1 Create the collection
    - Create `postman/Plant_Master.postman_collection.json` (schema v2.1) with Create, List (with search, status filter, pagination and sort examples), Get by ID, Update, Delete, and a Get-after-delete request that expects 404
    - Create stores `plant_id` and `plant_uuid` through a test script, and later requests reuse them
    - Add test scripts for status codes, the envelope fields (`code`, `status`, `message`, `data`), required response fields, and 400, 404 and 409 cases
    - Send the token in the `token` header
    - _Requirements: 9.1, 9.2_
  - [x] 9.2 Create the environment and validate both files
    - Create `postman/Plant_Master.postman_environment.json` with `base_url`, `auth_token` (empty), `plant_id` and `plant_uuid`
    - Validate both files with a JSON parser
    - _Requirements: 9.3_

- [x] 10. Update documentation
  - Add the five routes to `README.md` with method, path, access level, request fields and error codes
  - _Requirements: 7.1, 8.1_

- [x] 11. Final verification and report
  - Re-run `gofmt`, `go build ./...`, `go vet ./...` and `go test ./...`, and run `git status` and `git diff` to confirm only intended files changed
  - Ask the user to start the service (`make run-core`) and run the Postman collection, then verify persistence in the database. Mark API execution BLOCKED if this is not possible
  - Produce the final report in the `feature-implementation.md` section 8 format, with each item marked COMPLETED, FAILED, BLOCKED or PENDING, including the Casbin policy rows and the open questions
  - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6_

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1"] },
    { "id": 1, "tasks": ["2.1", "3.1"] },
    { "id": 2, "tasks": ["2.2", "3.2"] },
    { "id": 3, "tasks": ["3.3", "4.1", "5.1"] },
    { "id": 4, "tasks": ["4.2", "4.3", "5.2", "6.1"] },
    { "id": 5, "tasks": ["4.4", "6.2"] },
    { "id": 6, "tasks": ["6.3", "7"] },
    { "id": 7, "tasks": ["8"] },
    { "id": 8, "tasks": ["9.1", "10"] },
    { "id": 9, "tasks": ["9.2"] },
    { "id": 10, "tasks": ["11"] }
  ]
}
```

## Notes

- Migrations, Casbin policy rows and the `deployments/` tree are created only after the user confirms them in task 1.
- `make migrateup` and `make migratedown` are never run without explicit approval, and never against a shared or production database.
- Never hand-edit `wire_gen.go`. If `wire` is missing, report it.
- Do not enable or disable `Access()`, change CORS or change Casbin matchers.
- Report only commands that were actually run. Mark anything that could not run (database, Redis, `wire`, running service) as BLOCKED.
