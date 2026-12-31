# Implementation Plan: Functionality Frontend Mappings

## Overview

Implementation language is Go (existing module). The work follows the layering in `design.md`: shared types and validators first, then converters, service, repo, handlers, Wire, docs, migrations and integration tests. Property tests use the standard library `testing/quick`, so no dependency is added. Run `gofmt -l` on touched files only, and never edit `wire_gen.go` by hand.

Blocking items from `requirements.md` / `design.md` (Open Items): the live `SHOW CREATE TABLE functionalities` and `modules` output, the migration numbers, and the `moduleID` compatibility decision. Task 8.1 must not start until the live schema is provided. No migration is executed and no Casbin seed is written without user approval.

## Tasks

- [ ] 1. Add shared types, constants, validator and DB error mapping
  - [ ] 1.1 Add constants, entity and model types
    - In `entity/commonConstants/constants.go` add UPPER_SNAKE constants for mapping types `URL` and `TAG` and the allowed HTTP methods
    - In `entity/Functionality.go` add `FrontendMapping` (with `IsNew`) and `FrontendMappings []FrontendMapping` on `Functionality` (nil = not supplied, non-nil empty = replace with none); ensure `Module.UUID` exists in `entity/Module.go`
    - In `model/Functionality.go` add `FunctionalityFrontendMapping` and `ModuleUUID sql.NullString` (`db:"module_uuid"`)
    - _Requirements: 1.3, 3.1, 3.3, 3.4, 4.2, 4.6, 4.7_

  - [ ] 1.2 Add API request and response models
    - In `apimodel/core/request.go` replace `uUID` and `moduleID` on the create request with `moduleUUID`; add `FrontendMappingRequest` and `UpdateFunctionalityRequest` (pointer slice for `frontendMappings`) with the binding tags from the design
    - In `apimodel/core/response.go` add `FrontendMappingResponse` and `FunctionalityDetailResponse`; leave `FunctionalityResponse` and `FunctionalityListResponse` unchanged
    - _Requirements: 1.1, 2.1, 2.2, 2.3, 2.4, 2.6, 2.7, 3.3, 3.4, 8.4, 8.6_

  - [ ] 1.3 Add the `notblank` custom validator
    - Add the validator in `pkg/validation` beside the email and phone validators, register it in the same place, and add its message in `validation-translations.go`
    - _Requirements: 2.1, 2.2, 2.7_

  - [ ] 1.4 Add `mapDBError` in `services/core/repo/dbErrors.go`
    - Map `sql.ErrNoRows` to 404, MySQL error 1062 to 409, anything else to a generic 500 (no driver text)
    - Reuse an existing conflict message constant in `pkg/errors/constants.go`, or add one if none exists
    - _Requirements: 2.10, 7.5, 7.6_

  - [ ]* 1.5 Write property test for `mapDBError`
    - **Property 10: Database errors map to the correct status**
    - **Validates: Requirements 2.10, 7.5, 7.6**

  - [ ]* 1.6 Write property test for request validation
    - Validate generated create and update requests with the binding tags and `notblank`; assert acceptance if and only if every supplied field satisfies its rule
    - **Property 1: Validation accepts exactly the valid requests**
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 2.6, 2.7, 4.11**

- [ ] 2. Implement converters
  - [ ] 2.1 Update API-to-entity converters in `internal/converter/ApiToEntity.go`
    - Change `FunctionalityAPIToFunctionalityEntity` to trim strings, set `Module.UUID` and map mappings with `IsNew = true`
    - Change `UpdateFunctionalityAPIRequestToFunctionalityEntity` so a nil pointer gives a nil slice, a non-nil pointer gives a non-nil slice, and `IsNew = (uuid == "")`; trim `mappingValue` and preserve order
    - _Requirements: 1.1, 4.2, 4.3, 4.6, 4.7_

  - [ ] 2.2 Add entity-to-API and model-to-entity converters
    - In `EntityToApi.go` add `FunctionalityEntityToFunctionalityDetailResponse` (always a non-nil mappings slice)
    - In `ModelToEntity.go` add `FrontendMappingModelToFrontendMappingEntity` and update `FunctionalityModelToFunctionalityEntity` to fill `Module.ID` and `Module.UUID`
    - _Requirements: 1.8, 3.1, 3.2, 3.3, 3.4_

  - [ ]* 2.3 Write property tests for converters
    - Add tests next to the converters (the package already has `Plant_test.go`)
    - **Property 5: Mapping conversion preserves content and order**
    - **Validates: Requirements 1.8, 3.1, 3.2, 3.3, 3.4**
    - **Property 6: Nil and empty mapping lists stay distinct**
    - **Validates: Requirements 4.6, 4.7**

- [ ] 3. Implement the service layer
  - [ ] 3.1 Add `ValidateFrontendMappings` in `services/core/service/FunctionalityValidation.go`
    - Pure function returning a 400 `errors.Response` for a type outside URL/TAG, a blank trimmed value, or a duplicate (type, trimmed value) pair; message names the index only, never the value
    - _Requirements: 2.6, 2.7, 2.8, 7.2_

  - [ ]* 3.2 Write property test for duplicate detection
    - **Property 2: Duplicate mappings are rejected**
    - **Validates: Requirements 2.8, 1.7, 7.2**

  - [ ] 3.3 Update interfaces and add module lookup by UUID
    - In `service/service.go` change `CreateFunctionality` to return `entity.Functionality` and add `DeleteFunctionality`; in `service/repo.go` add `DeleteFunctionality` to `FunctionalityRepo` and `GetModuleByUUID` to `ModuleRepo`; keep the `DO NOT ADD CODE BELOW THIS LINE` markers last
    - Add `GetModuleByUUID` in `repo/Module.go` with explicit columns, `deleted_at IS NULL`, `*Context` call and `mapDBError`
    - _Requirements: 2.5, 5.1, 7.3, 7.4, 8.7_

  - [ ] 3.4 Implement the service methods in `services/core/service/Functionality.go`
    - Change `NewFunctionalityServiceImpl` to take `FunctionalityRepo` and `ModuleRepo`
    - Create: validate mappings, resolve `moduleUUID` (repo 404 becomes 400 `invalid moduleUUID` with no write), generate UUIDs with `github.com/google/uuid`, trim fields, call the repo, return the entity with `ID`
    - Update: return 400 when no scalar field and `FrontendMappings == nil`; validate mappings when non-nil; resolve `moduleUUID` when present; assign UUIDs to entries with `IsNew`
    - Delete: pass through to the repo
    - Log start, completion and failure with the request ID and without names, endpoints or mapping values
    - _Requirements: 1.3, 1.7, 2.5, 2.8, 4.10, 4.11, 4.12, 7.1, 7.2, 8.7_

  - [ ]* 3.5 Write service unit and property tests with hand-written fakes
    - Fake `FunctionalityRepo` and `ModuleRepo` implementing every interface method; table-driven cases for create success, invalid input, unknown module (repo not called), duplicate mappings, repo error, update (including no updatable field), and delete
    - **Property 3: Unknown module blocks all writes**
    - **Validates: Requirements 2.5, 4.10**
    - **Property 4: Generated identifiers are valid and unique**
    - **Validates: Requirements 1.3**
    - _Requirements: 9.1_

- [ ] 4. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 5. Implement the repository layer
  - [ ] 5.1 Add `planMappingChanges` in `services/core/repo/FunctionalityMappingPlan.go`
    - Pure unexported function returning insert, update and delete groups plus a foreign-UUID flag, as specified in the design; an empty non-nil desired list deletes all existing rows
    - _Requirements: 4.2, 4.3, 4.4, 4.5, 4.7, 4.8_

  - [ ]* 5.2 Write property test for `planMappingChanges`
    - **Property 7: Mapping reconciliation yields exactly the desired set**
    - **Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.7, 4.8**

  - [ ] 5.3 Rewrite Create and Get in `services/core/repo/Functionality.go`
    - Create: `BeginTxx`, `defer tx.Rollback()`, insert the Functionality, one multi-row insert for mappings when any, commit; all `*Context` calls with bound args
    - Get: the two explicit-column queries from the design (join on `modules` for `module_uuid`, then mappings with `deleted_at IS NULL ORDER BY id`); `mapDBError` for errors, log the real error first; mappings slice is never nil
    - Leave List and `GetFunctionalityDetails` unchanged
    - _Requirements: 1.2, 1.4, 1.5, 1.6, 3.1, 3.2, 3.5, 3.7, 3.8, 7.3, 7.4, 7.6, 8.4_

  - [ ] 5.4 Rewrite PartialUpdate and add Delete in `services/core/repo/Functionality.go`
    - Update: one transaction; `SELECT id ... FOR UPDATE` with `deleted_at IS NULL` (404 if none); build `SET` from non-empty scalar fields and update only when something changed; when mappings are non-nil, read active mappings, run `planMappingChanges`, return 400 and roll back on a foreign UUID, then apply soft-deletes, updates, inserts in that order
    - Delete: one transaction soft-deleting the Functionality (404 when `RowsAffected` is 0) and its active mappings; no `DELETE` statement
    - Every update statement includes `deleted_at IS NULL`
    - _Requirements: 4.1, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.13, 4.14, 5.2, 5.3, 5.4, 5.6, 5.8_

- [ ] 6. Implement handlers and route
  - [ ] 6.1 Update handlers in `services/core/web/Functionality.go` and register the route
    - Add `parseFunctionalityID(c) (int, bool)` (trim, positive integer, 400 otherwise) and use it in Get, Update and Delete
    - Create returns `FunctionalityDetailResponse` in `data`; Get returns the detail response; Update binds `UpdateFunctionalityRequest`; add `DeleteFunctionalityHandler` returning a success envelope with `data: nil`
    - Respond 400 on bind failure even though `DecodeAndValidate` returns a 500-class value; respond only through `httpUtils`
    - In `registry.go` add `functionalityRouter.DELETE("/:id", h.DeleteFunctionalityHandler)` above the marker; do not touch `Access()`, CORS or Casbin
    - _Requirements: 1.1, 1.8, 2.9, 3.6, 4.12, 5.1, 5.5, 5.7, 8.1, 8.2, 8.5_

  - [ ]* 6.2 Write `httptest` handler tests with a fake service
    - Cover valid create, invalid JSON, missing required fields, invalid `apiMethod`, invalid `mappingType`, empty `mappingValue`, non-numeric `:id`, not found and conflict; assert envelope fields and that error bodies contain no SQL or driver text
    - **Property 8: Path IDs must be positive integers**
    - **Validates: Requirements 3.6, 5.5**
    - **Property 9: Error responses never expose internals**
    - **Validates: Requirements 1.5, 7.5, 8.2**
    - _Requirements: 9.2_

- [ ] 7. Wire and documentation
  - [ ] 7.1 Update Wire providers and regenerate
    - In `services/core/app/wire.go` confirm `ModuleRepo` is bound and `NewFunctionalityServiceImpl` receives it; run `cd services/core/app && wire`; if `wire` is not installed, report it and do not hand-edit `wire_gen.go`
    - _Requirements: 8.7_

  - [ ] 7.2 Update `README.md`
    - Document the new DELETE route and its access level, the changed request fields (`moduleUUID`, `frontendMappings`) and the new response fields, with error codes
    - _Requirements: 8.8_

- [ ] 8. Migrations
  - [ ] 8.1 Create migration scripts after the live schema is provided
    - Do not start until the user supplies `SHOW CREATE TABLE functionalities` and `modules` and confirms the migration numbers (collision at `000002`; design proposes `000003`, optional `000004`)
    - Add `deployments/migrations/up/*` and `down/*` for `functionality_frontend_mappings` (FK to `functionalities.id`, `mapping_type` limited to URL/TAG, unique `uuid`, index on `functionality_id`, active-row unique key with the `is_active` virtual column) and, only if missing, nullable `uuid` and `deleted_at` on `functionalities` with a separate backfill; one-line purpose comment on each; down reverses up
    - Do not execute any migration; do not write Casbin seed rows
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9_

- [ ] 9. Integration tests
  - [ ]* 9.1 Write integration tests behind `//go:build integration`
    - Use a dedicated test database from environment variables; cover create with multiple URLs and TAGs, create without mappings, rollback when a mapping insert fails, Get returning mappings, update add/change/remove, soft delete of Functionality and mappings, uniqueness with soft-deleted rows, and migration `up` then `down` on an empty test database
    - If no test database exists, report these as not run
    - _Requirements: 9.4, 9.5, 1.2, 1.4, 4.9, 5.2, 5.3_

- [ ] 10. Final checkpoint - Ensure all tests pass
  - Run `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...` and report actual results; ask the user if questions arise.
  - _Requirements: 9.6_

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP
- Each task references specific requirements for traceability
- Property tests use `testing/quick` and carry the comment tag `Feature: functionality-frontend-mappings, Property N: <title>`
- Unit tests cover specific examples and edge cases; SQL behavior (transactions, foreign keys, unique key) is covered by integration tests only
- Open items from the design (live schema, `moduleID` compatibility, migration numbers, Casbin roles) need user answers before tasks 8.1 and any Casbin seed

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2", "1.3", "1.4"] },
    { "id": 2, "tasks": ["1.5", "1.6", "2.1", "2.2"] },
    { "id": 3, "tasks": ["2.3", "3.1", "3.3"] },
    { "id": 4, "tasks": ["3.2", "3.4"] },
    { "id": 5, "tasks": ["3.5"] },
    { "id": 6, "tasks": ["4"] },
    { "id": 7, "tasks": ["5.1", "5.3"] },
    { "id": 8, "tasks": ["5.2", "5.4"] },
    { "id": 9, "tasks": ["6.1"] },
    { "id": 10, "tasks": ["6.2", "7.1"] },
    { "id": 11, "tasks": ["7.2", "8.1"] },
    { "id": 12, "tasks": ["9.1"] },
    { "id": 13, "tasks": ["10"] }
  ]
}
```
