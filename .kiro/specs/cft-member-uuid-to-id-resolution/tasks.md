# Implementation Plan: CFT Member UUID-to-ID Resolution

## Overview

Fix the CFT member create and partial-update flows so business unit, user and department UUIDs resolve to numeric ids with clear 400/404 errors, repair the current build break in `repo/CftMember.go`, record the editor from the session, and cover the changes with tests. Order: exploration test, preservation tests, fix, extra tests, verification.

## Notes

Notes that apply to every task:

- Open items Q1 to Q5 and 2.7 in `design.md` are unconfirmed. The tasks below follow the design's assumed choices (Q1 option b: no `uuid` column, identify the record by numeric `:id`; Q2 `plant_id` derived from the business unit; Q4 reject with 440/401; the `status` allowed values are not invented). Task 3.1 confirms them before code is written.
- `go build ./...` currently fails in `services/core/repo` (six errors at `repo/CftMember.go` lines 109-121). The `service` and `web` packages compile on their own, so handler and service tests can run on the unfixed code. Repo tests cannot compile until the build break is repaired.
- No new test library. Use the standard `testing` package, hand-written fakes, `httptest` in `gin.TestMode`, and table-driven cases. Where the design calls for property-style checks, use generated case lists with `math/rand` and a fixed seed.
- Integration tests use `//go:build integration` and a dedicated test database (same environment variables and safeguards as `services/core/repo/Plant_integration_test.go`). If no test database is available, report the gap and do not claim the repo SQL behavior as verified.
- Do not change `registry.go`, `Access()`, Casbin, CORS or `wire.go`. Do not edit `wire_gen.go`. Do not commit.

## Tasks

- [ ] 1. Write bug condition exploration test
  - **Property 1: Bug Condition** - CFT member create and update resolve references and report failures correctly
  - **CRITICAL**: This test MUST FAIL on unfixed code. Failure confirms the bug exists.
  - **DO NOT attempt to fix the test or the code when it fails**
  - **NOTE**: This test encodes the expected behavior. It validates the fix when it passes after implementation.
  - **GOAL**: Surface counterexamples that demonstrate the bug exists
  - **Scoped PBT Approach**: Scope each property to the concrete failing case from `isBugCondition` in the design (path id ignored, no session, editor not recorded, invalid enum, no fields).
  - Add `services/core/web/CftMember_test.go` (package `web`, fake `CftMemberService`, `httptest`, `gin.TestMode`):
    - `PATCH /qms-core/cft-member/42` with a valid body: assert the fake service receives `ID == 42` and the response is 200 (unfixed code returns 400 "cft member uuid is required")
    - `PATCH /qms-core/cft-member/abc`: assert 400 "invalid cft member id"
    - `PATCH` with body `{"module":"BOGUS"}` and `{"deviationType":"BOGUS"}`: assert 400 `{Field, Msg}` validation error and no service call
    - `PATCH` with body containing `"updatedBy": 5`: assert the entity passed to the service has `UpdatedBy == 0`
  - Add `services/core/service/CftMember_test.go` (package `service`, fake `CftMemberRepo` and `CommonFunctionRepo`):
    - `PartialUpdateCftMember` with `context.Background()` (no session): assert 440 and no repo call (unfixed code calls the repo)
    - session value with `UserID <= 0` or wrong type: assert 401, no panic, no repo call
    - valid session with `UserID` 7: assert the repo receives `UpdatedBy == 7`
    - `CreateCftMember` with no session: assert the returned message does not contain the raw session error text
  - Run `go test ./services/core/web/... ./services/core/service/...` on UNFIXED code
  - **EXPECTED OUTCOME**: Tests FAIL (this is correct, it proves the bug exists)
  - Document the counterexamples found (for example "PATCH /cft-member/42 returns 400 'cft member uuid is required'; update never reads the session; UpdatedBy stays 0")
  - Repo-level bug conditions (1.1, 1.3 to 1.5, 1.8) cannot run until the build break is repaired. They are covered by the integration tests in task 4.6 and are not part of this run.
  - _Requirements: 1.2, 1.7, 1.9, 1.10, 2.5, 2.7, 2.10, 2.11, 2.12, 2.13_

- [ ] 2. Write preservation property tests (BEFORE implementing fix)
  - **Property 2: Preservation** - Behavior outside the bug condition is unchanged
  - **IMPORTANT**: Follow observation-first methodology
  - Observe on UNFIXED code (handler and service layers only, which compile today):
    - valid create returns 200 with message "CftMember created successfully" and the service gets the converted entity
    - create validation: missing `buUUID`, `userUUID`, `departmentUUID`, `module`, and invalid `module` or `deviationType` each return 400 with `{Field, Msg}` entries
    - `GET /qms-core/cft-member/:id` with an existing id returns the record; a non-numeric id returns 400
    - `GET /qms-core/cft-member/` returns the same `{totalRecords, noOfRecordsPerPage, <items>}` envelope and passes page, filter and sort to the service
    - create with a valid session passes `created_by` equal to the session user to the repo
    - converter: `UpdateCftMemberAPIRequestToCftMemberEntity` copies references and enums only
  - Write table-driven tests (plus seeded generated cases for the create-validation and `module`/`deviationType` value sets) in `services/core/web/CftMember_test.go`, `services/core/service/CftMember_test.go` and `internal/converter/CftMember_test.go`
  - Update preservation (unsent columns, `created_by`, `created_at`, `deleted_at` unchanged; soft-deleted rows excluded) is defined by the contract, because the unfixed update path does not compile. Those cases are written in task 4.6 as integration tests and are not run here.
  - Run tests on UNFIXED code
  - **EXPECTED OUTCOME**: Tests PASS (this confirms baseline behavior to preserve)
  - Record in the report that no property-testing library is used (needs approval per `tech.md`)
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.8, 3.9_

- [-] 3. Fix for CFT member UUID-to-id resolution (create and partial update)

  - [x] 3.1 Confirm open items before coding
    - Ask the user for `SHOW CREATE TABLE cft_members` (Q1), and for answers to Q2 to Q5 and to the `status` and `CANGE_MGMT` questions (2.7)
    - If Q1 is option (a) (table has `uuid`), apply the "Q1" variants in the design: keep the uuid write, add `UUID` to the model and `CftMemberModelMap`, identify by uuid in the handler and repo
    - If an answer differs from the design's assumption, update `design.md` and this file before implementing
    - Do not run migrations. If Q1 or Q3 needs one, stop and ask.
    - _Requirements: 2.5, 2.6, 2.7, 2.8, 2.12_

  - [x] 3.2 Repair the build break in `services/core/repo/CftMember.go`
    - Replace `cftMember.BuUUID`, `cftMember.UserUUID`, `cftMember.DepartmentUUID` (lines 109-121) with the nested `cftMember.Bu.UUID`, `cftMember.User.UUID`, `cftMember.Department.UUID` that the converter already fills. Do not add `*UUID` fields to `entity.CftMember`.
    - Run `go build ./...` and confirm the six errors are gone before continuing
    - _Bug_Condition: isBugCondition(input) where input.op = PARTIAL_UPDATE and repo cannot compile_
    - _Requirements: 1.2, 1.4, 2.4_

  - [x] 3.3 Add the reference-resolution helper in `services/core/repo/CftMember.go`
    - Add private `resolveCftMemberReferences(ctx, buUUID, userUUID, departmentUUID)` using one parameterized `SELECT` with four subselects (`bu_id`, `plant_id`, `user_id`, `department_id`), each filtered by `deleted_at IS NULL`, run with `GetContext`
    - Return `sql.NullInt64` values. For each non-empty input UUID whose result is not valid, return `ResponseBadRequestError` with "business unit not found", "user not found" or "department not found" (first unresolved reference wins)
    - Log database errors with the request ID and return a generic 500
    - Mirror `repo/CmsWorkflowMgmt.go`
    - _Bug_Condition: isBugCondition(input) where anyReferenceUnresolved(refs, db)_
    - _Expected_Behavior: expectedBehavior(result) from design, 400 naming the failure and no data change_
    - _Preservation: valid references still resolve to the same ids (3.1)_
    - _Requirements: 1.1, 1.4, 2.1, 2.2, 2.3, 2.9_

  - [x] 3.4 Rewrite repo `CreateCftMember`
    - Call the helper, then `INSERT INTO cft_members (plant_id, bu_id, user_id, department_id, module, deviation_type, created_by) VALUES (?, ?, ?, ?, ?, ?, ?)` with `ExecContext` and `LastInsertId`
    - Q1 option (b): no `uuid` column in the insert, remove the `cftUUID` parameter from the repo method and from `CftMemberRepo` in `services/core/service/repo.go`
    - Confirm the `deviation_type` column is a nullable enum before mapping an empty `deviationType` to NULL; otherwise keep current behavior
    - Keep the success path and returned id unchanged
    - _Bug_Condition: isBugCondition(input) where input.op = CREATE and anyReferenceUnresolved_
    - _Expected_Behavior: 400 for unknown reference, no row inserted; valid create inserts one row with `plant_id` from the business unit_
    - _Preservation: valid create still returns one row and the same envelope (3.1, 3.8)_
    - _Requirements: 1.1, 1.8, 2.1, 2.2, 2.8, 3.1, 3.8_

  - [x] 3.5 Rewrite repo `PartialUpdateCftMember`
    - Resolve only the UUIDs that were sent, using the helper
    - Build `SET` fragments from resolved ids: `bu_id=?, plant_id=?` when `Bu.UUID` is sent, `user_id=?`, `department_id=?`, `module=?`, `deviation_type=?`, `status=?`; add `updated_by=?` only when at least one other field is present
    - If no field other than `updated_by` is present, return `ResponseBadRequestError("no fields provided for update")` before running the `UPDATE`
    - Run `UPDATE ... WHERE id = ? AND deleted_at IS NULL` with `ExecContext`, parameterized, identifier appended last (Q1 option (a): `uuid = ?`)
    - Read `RowsAffected()`. When 0, run `SELECT 1 FROM cft_members WHERE id = ? AND deleted_at IS NULL` with `GetContext`. No row: 404. Row present (identical values): return nil
    - Log driver errors with the request ID and return a generic 500; never return SQL or driver text
    - _Bug_Condition: isBugCondition(input) where matchedRows = 0, noUpdatableFields, unresolved reference, plant not updated, or Exec without context_
    - _Expected_Behavior: expectedBehavior(result) from design_
    - _Preservation: unsent columns, `created_by`, `created_at`, `deleted_at` unchanged (3.5, 3.6, 3.9)_
    - _Requirements: 1.3, 1.4, 1.5, 1.6, 1.9, 2.3, 2.4, 2.6, 2.9, 2.10, 3.5, 3.6, 3.9_

  - [x] 3.6 Use explicit columns and context in repo reads
    - `GetCftMemberbyID` and `ListCftMember`: replace `SELECT *` with `id, plant_id, bu_id, user_id, department_id, module, deviation_type, status, created_by, updated_by, created_at, updated_at, deleted_at`; use `GetContext` and `SelectContext`
    - `GetCftMemberbyID`: map only `sql.ErrNoRows` to 404 and everything else to a generic 500 (the design marks this as droppable for a minimal diff; ask if unsure)
    - Do not change the `ListCftMember` filter, sort or pagination logic, and do not add callers to `GetCftMemberDetails`
    - _Preservation: GET by id and list return the same data and envelope (3.3, 3.4)_
    - _Requirements: 1.8, 2.8, 2.9, 3.3, 3.4_

  - [x] 3.7 Update the service in `services/core/service/CftMember.go`
    - `PartialUpdateCftMember`: before any repo call, read the session with `GetSessionFromContext`. On a missing session return `ResponseLoginTimeoutError` (440); on a wrong type or `UserID <= 0` return `ResponseUnauthorizedError` (401); both with generic messages, real error logged with the request ID. Then set `cftMember.UpdatedBy = session.UserID`
    - `CreateCftMember`: replace `ResponseInternalServerError(err.Error())` for the session error with the same 440/401 handling (needs Q4 confirmation for create; skip and report if not confirmed)
    - Q1 option (b): remove the `GenerateUUID` call and the `cftUUID` argument; update the fake-free callers. Fix the "Unable to add department" message only if that call remains
    - _Bug_Condition: isBugCondition(input) where NOT usesSession or sessionMissingOrInvalid_
    - _Expected_Behavior: 440/401 with no repo write; valid session records the editor_
    - _Preservation: create still sets `created_by` from the session (3.8)_
    - _Requirements: 1.9, 1.10, 2.9, 2.10, 2.12, 2.13, 3.8_

  - [x] 3.8 Update the handler in `services/core/web/CftMember.go`
    - `PartialUpdateCftMemberHandler`: replace the `c.Query("uuid")` check with `strings.TrimSpace(c.Param("id"))` parsed by `strconv.Atoi`; reject non-numeric or `<= 0` with `ResponseBadRequestError("invalid cft member id")`, as `GetCftMemberbyIDHandler` does
    - After conversion set `cftMemberEntity.ID = id` (Q1 option (a): take the uuid from the path instead)
    - Keep `DecodeAndValidate`, the response envelope and the success message; update log lines to refer to the id
    - Do not copy any editor value from the request
    - _Bug_Condition: isBugCondition(input) where queryUUID is the only identifier read_
    - _Expected_Behavior: path id reaches the service through the entity_
    - _Preservation: route paths and envelope unchanged (3.7)_
    - _Requirements: 1.2, 2.5, 2.11, 3.7_

  - [x] 3.9 Update the request type and converter
    - `apimodel/core/request.go`: add `oneof` to `UpdateCftMemberRequest.Module` and `.DeviationType` using the same value lists as `CftMember` (keep `omitempty`; keep the `CANGE_MGMT` spelling unless confirmed otherwise). Add `oneof` for `status` only once the business supplies the values; until then report 2.7 as partly blocked. Do not add `updatedBy`.
    - `internal/converter/ApiToEntity.go`: confirm `UpdateCftMemberAPIRequestToCftMemberEntity` needs no change (no editor copied); change it only if the build or tests show otherwise
    - Skip the optional `UserUUIID`/`DepartmentUUIID` spelling fixes (out of scope)
    - _Bug_Condition: isBugCondition(input) where hasInvalidEnum(body)_
    - _Expected_Behavior: 400 validation error for invalid enum values_
    - _Preservation: create request validation unchanged (3.2)_
    - _Requirements: 1.7, 2.7, 2.11, 3.2_

  - [ ] 3.10 Verify bug condition exploration test now passes
    - **Property 1: Expected Behavior** - CFT member create and update resolve references and report failures correctly
    - **IMPORTANT**: Re-run the SAME tests from task 1. Do NOT write new tests.
    - Run `go test ./services/core/web/... ./services/core/service/...`
    - **EXPECTED OUTCOME**: Tests PASS (confirms the bug is fixed at the handler and service layers)
    - _Requirements: 2.5, 2.7, 2.10, 2.11, 2.12, 2.13_

  - [ ] 3.11 Verify preservation tests still pass
    - **Property 2: Preservation** - Behavior outside the bug condition is unchanged
    - **IMPORTANT**: Re-run the SAME tests from task 2. Do NOT write new tests.
    - **EXPECTED OUTCOME**: Tests PASS (confirms no regressions)
    - Confirm all tests still pass after the fix

- [ ] 4. Add remaining tests for the changed code

  - [ ] 4.1 Handler tests (`services/core/web/CftMember_test.go`)
    - Table-driven cases for the update handler: valid id, empty id, non-numeric, zero, negative; invalid JSON; service returns 400, 404, 440, 401, 500; success envelope fields (`code`, `status`, `message`)
    - Assert error responses contain no SQL, driver text or stack trace
    - Do not enable `Access()`; register the single handler on a fresh `gin.New()` router
    - _Requirements: 2.5, 2.6, 2.9, 2.11_

  - [ ] 4.2 Service tests (`services/core/service/CftMember_test.go`)
    - Table-driven, named cases: missing session (440), invalid session (401), valid session sets `UpdatedBy`, repo error passthrough (400, 404, 500), create session handling, create success
    - Assert no repo call when the session check fails
    - _Requirements: 2.9, 2.10, 2.12, 2.13_

  - [ ] 4.3 Converter tests (`internal/converter/CftMember_test.go`)
    - Update request to entity copies reference UUIDs and enums only and leaves `UpdatedBy` at 0
    - _Requirements: 2.4, 2.11_

  - [ ] 4.4 Update request validation tests
    - Seeded generated invalid strings for `module` and `deviationType` are always rejected by `UpdateCftMemberRequest` through `validation.DecodeAndValidate`; each valid value is accepted; empty values are accepted (omitempty)
    - _Requirements: 1.7, 2.7_

  - [ ] 4.5 `SET` clause construction test
    - If the `SET` builder is separated into a pure function during task 3.5, test it with generated subsets of `{bu, user, department, module, deviationType, status}`: only the sent columns appear, `updated_by` appears exactly when another column does, an empty subset yields 400. If the builder is not separable without a larger refactor, skip this task and cover the behavior in 4.6.
    - _Requirements: 2.4, 2.6, 3.6_

  - [ ] 4.6 Integration tests (`services/core/repo/CftMember_integration_test.go`, `//go:build integration`)
    - Only if a dedicated test database is available (environment variables as in `Plant_integration_test.go`; name must contain "test"; never the dev database). Otherwise do not write or run them, and report the gap.
    - Each test creates its own data with unique values and cleans up
    - Create: valid references insert one row with `plant_id` equal to the business unit's plant; unknown business unit, user and department each return 400 and insert nothing
    - Update: unknown reference leaves the row unchanged (400); business unit change updates `bu_id` and `plant_id`; id with no row returns 404; soft-deleted target returns 404; no fields returns 400; identical values returns success; `updated_by` equals the session user; unsent columns, `created_by`, `created_at`, `deleted_at` unchanged
    - Get and list use the explicit column list on the real schema (also settles Q1)
    - _Requirements: 1.1, 1.3, 1.4, 1.5, 2.1, 2.2, 2.3, 2.4, 2.6, 2.8, 3.5, 3.6, 3.9_

- [ ] 5. Verification and report
  - Run in order and record the actual output: `gofmt -l` on touched files only (output must be empty), `go build ./...`, `go vet ./...`, `go test ./...`; add `go test -tags=integration ./...` only if a test database exists
  - Run `git status` and `git diff` and confirm that only intended files changed. No `wire_gen.go`, `registry.go`, migration or config changes.
  - Report: files changed, commands run and outcomes, packages without tests, integration tests not run (if applicable) and why, open items Q1 to Q5 and 2.7 with the choice made for each, and that `Access()` is still disabled, so update returns 440 on every call until it is enabled (out of scope)

- [ ] 6. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.
