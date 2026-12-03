# Implementation Plan: BU Master

## Overview

Implement Business Unit Master as a new Organizational Master module that mirrors Plant Master exactly: migration `000002` for `business_units` (FK to `plants`, generated `active_code` UNIQUE), Go types in `entity`/`model`/`apimodel/core`, converters in `internal/converter`, `BURepo` (joined reads for `plantUuid`/`plantCode`/`plantName`), `BUService` (resolves `plantUuid` via `PlantRepo`), handlers under `/api/v1/business-units` in `registry.go`, Wire providers, tests (unit, property, API, integration), and Postman files. Plant Master files, its migration, and its Postman files are never modified. All code is Go, following the existing `services/core` layering (`web` → `service` → `repo` → MySQL) and the `DO NOT ADD CODE BELOW THIS LINE` markers.

## Tasks

- [x] 1. Create migration 000002 for the business_units table
  - [x] 1.1 Write `deployments/migrations/up/000002_create_business_units_table.up.sql`
    - `CREATE TABLE business_units` exactly as specified in the design Data Models section: `id`, `uuid CHAR(36)` UNIQUE, `plant_id` NOT NULL, `code VARCHAR(50)`, `name VARCHAR(150)`, `description TEXT` NULL, `status` DEFAULT 'ACTIVE', `created_at`/`updated_at`/`deleted_at` timestamps, generated column `active_code VARCHAR(50) GENERATED ALWAYS AS (IF(deleted_at IS NULL, code, NULL)) STORED` with `UNIQUE KEY uq_business_units_active_code`, keys `uq_business_units_uuid`, `idx_business_units_plant_id`, `idx_business_units_code`, `idx_business_units_name`, `idx_business_units_status`, `idx_business_units_deleted_at`, constraint `fk_business_units_plant` referencing `plants(id)` `ON DELETE RESTRICT ON UPDATE RESTRICT`, InnoDB/utf8mb4
    - Copy the comment style of `000001_create_plants_table.up.sql`
  - [x] 1.2 Write `deployments/migrations/down/000002_create_business_units_table.down.sql`
    - `DROP TABLE IF EXISTS business_units;`
  - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [x] 2. Define core types: entity, model, and API models
  - [x] 2.1 Create `entity/BusinessUnit.go`
    - `BusinessUnit` struct as in the design: `ID`, `UUID`, `PlantID`, `PlantUUID`, `PlantCode`, `PlantName`, `Code`, `Name`, `Description`, `Status`, `CreatedAt`, `UpdatedAt` (plain Go types, no db tags; follow `entity/Plant.go` style)
  - [x] 2.2 Create `model/BusinessUnit.go`
    - DB row struct with `db` tags including joined columns `plant_uuid`, `plant_code`, `plant_name` and `sql.NullString`/`sql.NullTime` for nullable fields, and `BUModelMap` whitelist (`Code`→`bu.code`, `Name`→`bu.name`, `Status`→`bu.status`, `CreatedAt`→`bu.created_at`) using the same `FieldStruct` type as `model.PlantModelMap`
  - [x] 2.3 Add `BURequest`, `BUResponse`, `BUListResponse` to `apimodel/core/request.go` and `apimodel/core/response.go`
    - Binding tags exactly as in the design: `plantUuid required,uuid`, `code required,max=50`, `name required,max=150`, `description omitempty`, `status omitempty,oneof=ACTIVE INACTIVE`; response includes `plantUuid`, `plantCode`, `plantName`; list key `businessUnits`
    - Insert above the `DO NOT ADD CODE BELOW THIS LINE` marker, following the existing Plant request/response placement
  - _Requirements: 2.3, 2.9, 3.1, 4.7, 8.3_

- [x] 3. Implement converters
  - [x] 3.1 Add BU converters to `internal/converter/ApiToEntity.go`, `EntityToApi.go`, `ModelToEntity.go`
    - `BUAPIToBUEntity` (trims `plantUuid`, `code`, `name`, `status`), `BUModelToBUEntity` (maps joined plant columns into `PlantUUID`/`PlantCode`/`PlantName`, `sql.NullString` unwrapping), `BUEntityToBUResponse` (includes `plantUuid`/`plantCode`/`plantName`)
    - Add above the markers, mirroring the Plant converter functions
  - [ ]* 3.2 Write unit tests in `internal/converter/BusinessUnit_test.go`
    - Table-driven tests: request→entity trimming (whitespace-only values), model→entity with NULL description and joined plant columns, entity→response includes plant fields
  - _Requirements: 3.1, 4.7, 8.3_

- [x] 4. Implement the repo layer
  - [x] 4.1 Add the `BURepo` interface to `services/core/service/repo.go`
    - `CreateBU`, `GetBUByUUID`, `ListBUs(filter, plantUUID)`, `UpdateBU`, `DeleteBU` signatures exactly as in the design, above the marker
  - [x] 4.2 Create `services/core/repo/BusinessUnit.go`
    - `BURepoImpl`/`NewBURepoImpl` on `*sqlx.DB`; package constants `buColumns` and `buFrom` with the `INNER JOIN plants p ON bu.plant_id = p.id`
    - Create: parameterized INSERT of `uuid, plant_id, code, name, description, status`, empty description as NULL, 1062 → `ResponseConflictError("bu code already exists")`, other errors → generic 500
    - Get: joined SELECT with `WHERE bu.uuid = ? AND bu.deleted_at IS NULL`, `sql.ErrNoRows` → 404
    - List: `bu.deleted_at IS NULL` + `filterPkg.CreateFilterStr(filter.Filters, model.BUModelMap)` + search `(bu.code LIKE ? OR bu.name LIKE ?)` with escaped term, plant filter `bu.plant_id = (SELECT id FROM plants WHERE uuid = ? AND deleted_at IS NULL)`, COUNT then paged SELECT with `CreateSortStr` fallback `ORDER BY bu.id ASC`, `LIMIT ?,?`
    - Update: full replace of `plant_id, code, name, description, status`; 0 affected rows → existence check → success or 404
    - Delete: `SET deleted_at = CURRENT_TIMESTAMP`; 0 rows → 404
    - All logging `core>repo>bu: ... started|completed` with request ID; no SQL or driver text in errors
  - _Requirements: 1.5, 2.6, 3.2, 4.5, 4.6, 5.2, 5.3, 6.1, 6.2, 8.2_

- [x] 5. Implement the service layer
  - [x] 5.1 Add the `BUService` interface to `services/core/service/service.go` above the marker
  - [x] 5.2 Create `services/core/service/BusinessUnit.go`
    - `BUServiceImpl`/`NewBUServiceImpl` taking both `BURepo` and `PlantRepo`
    - Create: `uuid.NewString()`, default status ACTIVE, `plantRepo.GetPlantByUUID`; on error return 400 `plant not found`; set `PlantID`; insert then re-read via `GetBUByUUID` and return the stored row
    - Update: same plant resolution (allows moving a BU to another plant), `repo.UpdateBU` then re-read
    - Get/List/Delete: pass through, forwarding `plantUUID` on list; logs `core>service>bu: ...`
  - [ ]* 5.3 Write unit tests in `services/core/service/BusinessUnit_test.go` with fake `BURepo` and fake `PlantRepo`
    - Table-driven: default status ACTIVE; UUID generated and passed to repo; unknown plant → 400 `plant not found` with no repo write; repo 404/409/500 propagate; create/update re-read the stored BU; plant move passes the new `PlantID`
  - [ ]* 5.4 Write property test: plant must exist
    - **Property 3: Plant must exist**
    - **Validates: Requirements 2.5, 5.4**
    - 100+ randomized plant uuids (valid and invalid) against the fake `PlantRepo`: every unknown plant returns 400 `plant not found` and no BU row is created or modified; an update with a different valid plant's uuid stores the new `PlantID`
  - _Requirements: 2.2, 2.5, 2.7, 5.1, 5.4, 8.2_

- [x] 6. Implement the web layer and route registration
  - [x] 6.1 Create `services/core/web/BusinessUnit.go`
    - `CreateBUHandler` (64 KB `http.MaxBytesReader`, `validation.DecodeAndValidate` into `BURequest`, post-bind trim and emptiness re-check, `BUAPIToBUEntity`, 201 `business unit created successfully`), `ListBUHandler` (Plant query parsing: `page` 1..100000, `search` ≤100, `filtersJSON` ≤10/4096, `sortOptionJSON` 4096, plus optional `plantUuid` query param with uuid validation → 400 `invalid plant uuid`; response key `businessUnits`), `GetBUByUUIDHandler`, `UpdateBUHandler`, `DeleteBUHandler` (trim `:uuid`, `uuid.Parse`, 400 `invalid business unit uuid`)
  - [x] 6.2 Register the BU routes in `services/core/web/registry.go`
    - Add `BUService` to `CoreHandlerRegistryOptions`; add `buRouter := coreRouter.Group("/api/v1/business-units")` with POST `/`, GET `/`, GET `/:uuid`, PUT `/:uuid`, DELETE `/:uuid`, above the `DO NOT ADD CODE BELOW THIS LINE` marker, next to the plants group
  - [ ]* 6.3 Write unit tests in `services/core/web/BusinessUnit_test.go` with `httptest`, `gin.TestMode` and a fake `BUService`
    - 201 create with envelope and plant fields; blank/whitespace `plantUuid`/`code`/`name` → 400; over-length code/name; bad `status`; invalid path uuid; invalid `plantUuid` query param; 404/409/500 from the service; bad `page`/`filtersJSON`; list pagination and totals; error bodies contain no SQL or driver text
  - [ ]* 6.4 Write property test: create then get round trip
    - **Property 2: Create then get round trip**
    - **Validates: Requirements 2.1, 2.2, 2.7, 3.1, 4.7**
    - 100+ randomized valid creates (codes, names, unicode, boundary lengths 50/150, status present/absent): Create returns 201 and Get on the returned uuid returns the same values, a valid generated uuid, ACTIVE when status was omitted, and the correct `plantUuid`/`plantCode`/`plantName`
  - [ ]* 6.5 Write property test: deleted and unknown invisibility
    - **Property 4: Deleted and unknown invisibility**
    - **Validates: Requirements 3.2, 4.6, 5.2, 6.1, 6.2**
    - Randomized unknown and soft-deleted uuids: Get, Update, Delete return 404 and the uuid never appears in list results or `totalRecords`; Delete succeeds once and the second Delete returns 404
  - [ ]* 6.6 Write property test: invalid input rejection
    - **Property 6: Invalid input rejection**
    - **Validates: Requirements 2.3, 2.4, 2.8, 2.9, 3.3, 4.4, 5.4**
    - 100+ randomized invalid bodies (blank/non-uuid `plantUuid`, blank/over-length `code`/`name`, bad `status`, 51/151-char boundaries, whitespace-only fields) for both Create and Update: 400 and no BU row created or modified
  - [ ]* 6.7 Write property test: idempotent update at the API level
    - **Property 7: Idempotent update**
    - **Validates: Requirements 5.1, 5.5**
    - For randomized existing BUs, updating with the current stored values succeeds and returns the same data
  - _Requirements: 2.1, 2.3–2.9, 3.1–3.3, 4.1–4.5, 5.1, 5.2, 5.5, 6.2, 7.1, 8.3_

- [x] 7. Wire providers and verify the build
  - [x] 7.1 Add Wire providers in `services/core/app/wire.go` and regenerate `wire_gen.go`
    - Add `repo.NewBURepoImpl` + `wire.Bind(new(service.BURepo), new(*repo.BURepoImpl))`, `service.NewBUServiceImpl` + `wire.Bind(new(service.BUService), new(*service.BUServiceImpl))`, above the marker; run `wire` (via `make`/`go generate` as the project does) to regenerate `wire_gen.go`; never hand-edit the generated file
  - [x] 7.2 Checkpoint - Build, vet and unit tests
    - Run `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...`; ensure all tests pass, ask the user if questions arise.

- [x] 8. Write the repo integration tests
  - [x] 8.1 Create `services/core/repo/BusinessUnit_integration_test.go` (`//go:build integration`, same `QMS_TEST_DB_*` env guards and name-must-contain-"test" check as the plant integration test)
    - Runs migrations 000001 then 000002 up; insert plant + BUs; update with unchanged values succeeds; delete then get/update/list 404; status filter; search by code and name including literal `%` and `_`; pagination counts; migration down drops the table; plantUuid list filter; plant move via update; FK RESTRICT blocks deleting a plant that owns BUs; sort whitelist
  - [ ]* 8.2 Write integration property test: active code uniqueness
    - **Property 1: Active code uniqueness**
    - **Validates: Requirements 1.3, 2.6, 5.3**
    - Duplicate active code on create and update → 409 with no data changes; after soft delete, the same code can be created again successfully
  - [ ]* 8.3 Write integration property test: list correctness
    - **Property 5: List correctness**
    - **Validates: Requirements 4.1, 4.2, 4.3, 4.4, 4.5, 4.6**
    - Randomized BUs, search terms (with `%`/`_`), status filters and plant filters: every returned row is non-deleted and matches all filters; `totalRecords` equals the matching count; page size ≤ `noOfRecordsPerPage`; no filter or sort field outside `BUModelMap` reaches SQL (unknown fields are ignored or rejected)
  - _Requirements: 1.3, 2.6, 4.1–4.7, 5.3, 5.5, 8.4_

- [x] 9. Create Postman collection and environment
  - [x] 9.1 Create `postman/BU_Master.postman_collection.json`
    - Requests: Create Plant (or use `plant_uuid`), Create BU (stores `bu_uuid`), List (search, status filter, `plantUuid` filter, pagination, sort), Get by UUID, Update, Delete, Get-after-delete (expects 404), plus 400/404/409 negative cases; test scripts assert status codes, envelope fields, and clean error bodies; follow `Plant_Master.postman_collection.json` structure
  - [x] 9.2 Create `postman/BU_Master.postman_environment.json`
    - Variables `base_url`, `auth_token` (empty), `plant_uuid`, `bu_uuid`, following the Plant environment file structure
  - _Requirements: 9.1, 9.2, 9.3_

- [x] 10. Update README routes
  - [x] 10.1 Add the five `/qms-core/api/v1/business-units` routes to `README.md` next to the plants routes, without touching any other content
  - _Requirements: 7.1, 8.5_

- [x] 11. Final verification
  - Run `gofmt -l` on all touched files, `go build ./...`, `go vet ./...`, `go test ./...`; when a test database exists run `go test -tags=integration ./services/core/repo/...`; verify the `wire` regeneration diff is limited to BU providers; verify via `git status` that no Plant Master file, `000001` migration, or Plant Postman file was modified. Ensure all tests pass, ask the user if questions arise.
  - _Requirements: 8.1–8.6_

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP (implementation tasks must not implement them).
- Each task references specific requirements for traceability.
- Checkpoints ensure incremental validation; the final verification gates the feature.
- Property tests validate the seven correctness properties from the design; each property is its own sub-task annotated with its number and validated requirement clauses.
- Integration tests need a MySQL test database (`QMS_TEST_DB_*`); if unavailable, they are skipped and reported as a gap (repo SQL, join, generated-column uniqueness and migration are then only verified by review).
- Applying the migration and running the service for Postman are manual user steps; no task deploys or runs long-lived processes.
- Plant Master behavior, its migration, and its Postman files must remain untouched throughout.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2"] },
    { "id": 1, "tasks": ["2.1", "2.2", "2.3"] },
    { "id": 2, "tasks": ["3.1", "4.1", "5.1"] },
    { "id": 3, "tasks": ["4.2", "5.2"] },
    { "id": 4, "tasks": ["3.2", "5.3", "5.4", "6.1"] },
    { "id": 5, "tasks": ["6.2"] },
    { "id": 6, "tasks": ["6.3", "6.4", "6.5", "6.6", "6.7"] },
    { "id": 7, "tasks": ["7.1"] },
    { "id": 8, "tasks": ["7.2"] },
    { "id": 9, "tasks": ["8.1", "8.2", "8.3"] },
    { "id": 10, "tasks": ["9.1", "9.2", "10.1"] },
    { "id": 11, "tasks": ["11"] }
  ]
}
```
