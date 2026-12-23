# CFT Member UUID-to-ID Resolution Bugfix Design

## Overview

The CFT member (CMS module) create and partial-update flows receive business unit, user and department UUIDs and must store the matching numeric ids (`bu_id`, `user_id`, `department_id`) plus `plant_id` derived from the business unit. Both flows are defective today:

- Create resolves ids inside an `INSERT ... SELECT` join. An unknown UUID inserts nothing and the repo returns a generic 500.
- Partial update is broken end to end. The route is `PATCH /qms-core/cft-member/:id`, but the handler reads `c.Query("uuid")`, never copies it to the entity, and the repo filters `WHERE uuid = ?`. The repo also reads `cftMember.BuUUID`, `UserUUID` and `DepartmentUUID`, which do not exist on `entity.CftMember`, so **`go build ./...` currently fails** in `services/core/repo` (six errors at `repo/CftMember.go` lines 109-121, confirmed by running the build).

Fix strategy: follow the pattern already used by `repo/CmsWorkflowMgmt.go` (resolve UUIDs to ids first with one parameterized lookup, return 400 for any unknown reference, then run the write with `ExecContext`). Add session handling to the update service, check rows affected, validate enum values in the update request, derive `plant_id` from the business unit, and use explicit column lists. No route, envelope, `Access()` or Casbin change.

The record identifier (Q1) and several other points are unconfirmed. The design states an assumption for each, marks it, and keeps the affected code isolated so a different answer changes few lines.

## Glossary

- **Bug_Condition (C)**: The set of create or partial-update requests whose UUID resolution, record identification, row check, validation or audit handling produces a wrong result (section "Bug Details").
- **Property (P)**: The behavior required when C holds (Correctness Properties 1 and 2).
- **Preservation**: Behavior for requests outside C that must not change (Correctness Property 3).
- **F / F'**: The original and the fixed code.
- **Reference UUIDs**: `buUUID`, `userUUID`, `departmentUUID` in the request body.
- **Resolved ids**: `business_units.id`, `business_units.plant_id`, `users.id`, `departments.id` for rows with `deleted_at IS NULL`.
- **Record identifier**: Value that selects the `cft_members` row to update. Numeric `:id` or `uuid`, depending on Q1.
- **Session user**: `entity.Session.UserID`, read with `qmsContext.GetSessionFromContext(ctx)`.
- **CmsWorkflowMgmt pattern**: The reference implementation in `services/core/repo/CmsWorkflowMgmt.go` (`PartialUpdateCmsWorkflowMgmt`, lines ~80-165).

## Current Code Map

| Layer | File | Relevant state |
|---|---|---|
| Route | `services/core/web/registry.go` | `POST /qms-core/cft-member/`, `PATCH /:id`, `GET /:id`, `GET /` |
| Handler | `services/core/web/CftMember.go` | Update handler reads `c.Query("uuid")`, ignores `c.Param("id")`, passes no identifier to the entity. List handler ignores `json.Unmarshal` errors (out of scope). |
| Service | `services/core/service/CftMember.go` | Create reads session (500 with raw error text on failure) and calls `GenerateUUID`. Update never reads the session. Typo in create error text ("add department"). |
| Repo | `services/core/repo/CftMember.go` | Create: `INSERT ... SELECT` with joins, 500 on 0 rows. Update: uses nonexistent entity fields, subqueries in `SET`, `r.db.Exec`, no rows-affected check, no-op returns nil. Get/List: `SELECT *`, `r.db.Get`/`Select` without context, every `Get` error mapped to 404. |
| Entity | `entity/CftMember.go` | `ID`, `UUID`, `Plant`, `Bu`, `User`, `Department` (nested), `Module`, `DeviationType`, `Status`, `CreatedBy`, `UpdatedBy`. No `BuUUID`/`UserUUID`/`DepartmentUUID` fields. |
| Model | `model/CftMember.go` | No `UUID` field; `DeviationType` is `sql.NullString`; map `CftMemberModelMap` has no uuid entry. |
| API | `apimodel/core/request.go` | `CftMember` (create, `oneof` on module and deviationType; module list contains `CANGE_MGMT`), `UpdateCftMemberRequest` (no `oneof`, no `updatedBy`). Create fields `UserUUIID`, `DepartmentUUIID` are misspelled (JSON tags are correct). |
| Converter | `internal/converter/*.go` | `ApiToEntity` maps UUIDs into `Bu.UUID`, `User.UUID`, `Department.UUID`. `ModelToEntity` leaves `Bu` unset (line commented out), so responses always show `buID` 0. |

## Assumptions and Open Items

Items carried over from `bugfix.md`. "Assumed" means the design proceeds with that choice. "Open" means the business or the user must confirm before implementation.

| Ref | Item | Status | Design choice |
|---|---|---|---|
| Q1 | Does `cft_members` have a `uuid` column? No migration for `cft_members` exists in `deployments/migrations`. | **Open** | Assumed (b): no `uuid` column. Identify the record by numeric `:id`, stop writing `uuid` on create, drop `GenerateUUID` from create. If the answer is (a), keep the uuid write, add `UUID` to the model and map, and identify by uuid. Only the lines marked "Q1" in Fix Implementation change. Request `SHOW CREATE TABLE cft_members` before coding. |
| Q2 | Is `plant_id` derived from the business unit or sent as a plant UUID? | **Open** | Assumed derived: `plant_id = business_units.plant_id`. No plant field is added to requests. |
| Q3 | Is a duplicate user + business unit + department + module + deviation type allowed? | **Open** | Assumed allowed. No duplicate check and no 409 mapping is added. If confirmed unique, add a unique key in a migration and map MySQL error 1062 to 409. |
| Q4 | Behavior when the session is missing on update. | **Open** | Assumed (a): reject. 440 when no session is in context, 401 when the session value is invalid (`UserID <= 0`), generic messages. Because `Access()` is commented out in `registry.go`, **every update call returns 440 until `Access()` is enabled**. Enabling it is out of scope. Create is aligned in the same way (see below); that is an addition beyond 3.1 and needs confirmation. |
| Q5 | `Session.UserID` is `users.id` and `updated_by` is an integer column. | **Open** | Assumed yes. `model.CftMember.UpdatedBy` is `sql.NullInt64`, which supports this. |
| 2.7 | Allowed values for `module`, `deviationType`, `status`; `CANGE_MGMT` may be a typo for `CHANGE_MGMT`. | **Open** | Create keeps its current lists unchanged. Update reuses the create lists for `module` and `deviationType`. The `status` set is not documented anywhere in the repo, so the design does not invent one: update validation of `status` is **blocked** until the business supplies the values. The `CANGE_MGMT` spelling is not changed without confirmation, because it may match the database enum. |
| New | `MySQL RowsAffected` returns 0 when an `UPDATE` sets identical values (unless the DSN sets `clientFoundRows`). The DSN is `...?parseTime=true`. | Assumed | Setting `updated_by` does not help when the session user is unchanged and `updated_at` has no explicit assignment. After a 0 result the repo performs an existence check (`SELECT 1 ... WHERE id = ? AND deleted_at IS NULL`) and returns 404 only when the row is absent; otherwise success. |
| New | The current build failure (`entity.CftMember` lacks `BuUUID` etc.) means no running baseline exists for update. | Fact | "Original behavior" for update preservation is defined by the source code and the route contract, not by observed runtime. |

## Bug Details

### Bug Condition

The bug manifests when any of the following holds. The create path fails to report a missing reference. The update path fails to identify the record, fails to resolve or validate references, fails to report no-match or no-fields, loses the editor, or leaves `plant_id` stale.

**Formal Specification:**

```
FUNCTION isBugCondition(X)
  INPUT: X of type CftMemberRequest { op, pathID, queryUUID, body, session, db }
  OUTPUT: boolean

  refs := { X.body.buUUID, X.body.userUUID, X.body.departmentUUID } WITHOUT empty values

  // Create paths (1.1, 1.8)
  IF X.op = CREATE THEN
    RETURN anyReferenceUnresolved(refs, X.db)          // 1.1: 500 instead of 400
  END IF

  // Update paths (1.2 - 1.7, 1.9, 1.10)
  IF X.op = PARTIAL_UPDATE THEN
    RETURN X.queryUUID is the only identifier read       // 1.2: path :id ignored
        OR matchedRows(X) = 0                            // 1.3: success reported
        OR noUpdatableFields(X.body)                     // 1.3: success reported
        OR anyReferenceUnresolved(refs, X.db)            // 1.4: NULL or 500
        OR (X.body.buUUID != "" AND plantNotUpdated(X))  // 1.5
        OR NOT usesRequestContext(X)                     // 1.6
        OR hasInvalidEnum(X.body)                        // 1.7
        OR editorNotRecorded(X)                          // 1.9
        OR sessionMissingOrInvalid(X.session)            // 1.10: no defined behavior
  END IF

  RETURN false
END FUNCTION
```

Not every defect is observable until the build is repaired. The fix removes the compile errors first, then behavior is verified.

### Examples

- Create with `buUUID` of a deleted business unit: expected 400 "business unit not found"; actual 500 "internal server error" and no row.
- `PATCH /qms-core/cft-member/42` with body `{"status":"ACTIVE"}`: expected row 42 updated; actual 400 "cft member uuid is required" (no `uuid` query), or, if `?uuid=x` is supplied, `UPDATE ... WHERE uuid = ''`/`x` matching nothing and a success response.
- `PATCH /qms-core/cft-member/9999` (no such row): expected 404; actual success.
- `PATCH` with `{}`: expected 400 "no fields provided for update"; actual success.
- `PATCH` with unknown `departmentUUID`: expected 400 "department not found"; actual NULL assignment or 500.
- `PATCH` changing `buUUID`: expected `bu_id` and `plant_id` both change; actual only `bu_id`.
- `PATCH` with `{"module":"BOGUS"}`: expected 400 validation error; actual value reaches SQL.
- `PATCH` with `{"updatedBy": 5}`: expected field ignored, session user stored; actual `updated_by` never written.
- Edge: `PATCH /qms-core/cft-member/abc`: expected 400 "invalid cft member id".
- Edge: update sets values equal to the stored ones: expected success (row exists), not 404 (see MySQL note above).

## Expected Behavior

### Preservation Requirements

**Unchanged Behaviors:**
- Valid create (all references exist) inserts one row and returns 200 "CftMember created successfully" (3.1, 3.8).
- Create body validation errors (missing `buUUID`, `userUUID`, `departmentUUID`, `module`; invalid `module`/`deviationType`) keep returning 400 with `{Field, Msg}` entries (3.2).
- `GET /qms-core/cft-member/:id` returns the record for an existing id and 400 for a non-numeric id (3.3). `GET /qms-core/cft-member/` keeps the same filter, sort and pagination envelope (3.4).
- Soft-deleted rows stay excluded from reads and updates (3.5).
- Partial update leaves unsent columns unchanged and keeps `created_by`, `created_at`, `deleted_at` (3.6, 3.9).
- Route paths, response envelope, `Access()` and Casbin configuration are not touched (3.7).

**Scope:**
All requests for which `isBugCondition` is false are unaffected. This includes valid creates, all GET and list calls, and updates that already supply a known record, valid references, a valid session and at least one valid field.

**Note on caller-visible changes (not regressions):** update calls that returned success while changing nothing now return 400 or 404, and update calls without a session return 440/401. Create without a session changes from 500 to 440/401 only if Q4 is confirmed for create.

## Hypothesized Root Cause

1. **Resolution inside SQL hides "not found"**: `INSERT ... SELECT` with inner joins affects 0 rows when any reference is missing, and the repo cannot tell which reference failed, so it returns 500. Subqueries in the update `SET` clause yield NULL for the same reason.
2. **Handler and route disagree on the identifier**: the route declares `:id`, the handler reads the `uuid` query parameter. `entity.CftMember.UUID` is never populated, and the `UPDATE` filters on a column the stated table structure lacks (Q1).
3. **Incomplete port of the CmsWorkflowMgmt pattern**: the update was copied without the rows-affected check, no-fields 400, `updated_by`, and context-aware execution. The entity was changed to nested `Bu`/`User`/`Department` objects without updating the repo, which causes the build errors.
4. **Update request lacks validation tags**: `UpdateCftMemberRequest` has `omitempty` only; create has `oneof`.
5. **Service skips the session on update**: no `GetSessionFromContext` call, so `UpdatedBy` stays 0.
6. **Schema drift**: `SELECT *` into a model without `UUID` fails if a uuid column exists (Q1 option a).

## Correctness Properties

Property 1: Bug Condition - Create and update resolve references and report failures correctly

_For any_ create or partial-update request where the bug condition holds (isBugCondition returns true), the fixed code SHALL: return 400 naming the first unresolved reference ("business unit not found", "user not found", "department not found") without modifying data; identify the update target from the path `:id` (400 if malformed); return 404 when the record is absent or soft-deleted; return 400 "no fields provided for update" when nothing updatable is sent; reject invalid `module`/`deviationType` with 400; resolve references with parameterized queries filtered by `deleted_at IS NULL` before any write; set `plant_id` from the new business unit when `buUUID` is sent; write `updated_by` from the session user in the same `UPDATE`, ignoring any client-supplied editor; use `ExecContext`/`GetContext`; and return a generic 500 with the real error logged for unexpected failures.

**Validates: Requirements 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2.9, 2.10, 2.11**

Property 2: Bug Condition - Session handling and explicit columns

_For any_ partial-update request where the session is missing from context, is not an `*entity.Session`, or has `UserID <= 0`, the fixed code SHALL check the session before any repo call, SHALL NOT panic, SHALL log the real error with the request ID, SHALL return 440 (missing) or 401 (invalid) with a generic message, and SHALL NOT modify the record. _For any_ create or fetch, the fixed code SHALL name only columns that exist in `cft_members` and SHALL NOT use `SELECT *`.

**Validates: Requirements 2.8, 2.12, 2.13**

Property 3: Preservation - Behavior outside the bug condition

_For any_ input where the bug condition does NOT hold (isBugCondition returns false), the fixed code SHALL produce the same result as the original code: valid creates insert one row and return the same envelope and message; validation errors keep their shape; GET by id and list return the same data and pagination; soft-deleted rows stay excluded; unsent columns, `created_by`, `created_at` and `deleted_at` are unchanged by updates; routes, envelope, `Access()` and Casbin are unchanged.

**Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8, 3.9**

## Fix Implementation

### Changes Required

Assuming the root cause analysis holds. Items tagged **Q1**, **Q4**, **2.7** depend on open items above. Keep all additions above the `DO NOT ADD CODE BELOW THIS LINE` markers.

**File**: `apimodel/core/request.go`
1. `UpdateCftMemberRequest`: add `oneof` to `module` and `deviationType` using the same lists as create (**2.7**). Add `oneof` for `status` only after the business supplies values. Do **not** add `updatedBy` (2.11). Spelling fixes to `UserUUIID`/`DepartmentUUIID` are optional and out of scope; skip unless asked.

**File**: `entity/CftMember.go`
2. No new `*UUID` fields. Use the existing nested `Bu.UUID`, `User.UUID`, `Department.UUID`, which the converter already fills. This also removes the compile errors once the repo is changed.

**File**: `internal/converter/ApiToEntity.go`
3. `UpdateCftMemberAPIRequestToCftMemberEntity`: no change needed for references. The record id is set by the handler (see below), not by the request body.

**File**: `services/core/web/CftMember.go` (`PartialUpdateCftMemberHandler`)
4. Replace the `c.Query("uuid")` check with `strings.TrimSpace(c.Param("id"))` parsed by `strconv.Atoi`; reject non-numeric or `<= 0` with `ResponseBadRequestError("invalid cft member id")`, as `GetCftMemberbyIDHandler` does. Set `cftMemberEntity.ID = id` after conversion. **Q1:** if the table has a uuid column, take the uuid from the path instead and set `cftMemberEntity.UUID`.
5. Keep the `DecodeAndValidate` call and the response envelope. Update log lines to use the id.

**File**: `services/core/service/CftMember.go`
6. `PartialUpdateCftMember`: before any repo call, call `qmsContext.GetSessionFromContext(ctx)`. On error or `UserID <= 0`, log the real error with the request ID and return 440 (`ResponseLoginTimeoutError`) for a missing session, 401 (`ResponseUnauthorizedError`) for an invalid one, with a generic message. Set `cftMember.UpdatedBy = sessionEntity.UserID`. Never read an editor from the request (2.11, 2.12, 2.13). **Q4**.
7. `CreateCftMember`: replace `ResponseInternalServerError(err.Error())` for the session error with the same 440/401 handling so raw error text is not returned (2.9). **Q4, needs confirmation**.
8. **Q1 (b):** remove the `GenerateUUID` call and the `cftUUID` argument from create; this changes the `CftMemberRepo.CreateCftMember` signature in `service/repo.go`. Fix the "Unable to add department" message if the call remains (Q1 (a)).

**File**: `services/core/repo/CftMember.go`
9. Add a private helper `resolveCftMemberReferences(ctx, buUUID, userUUID, departmentUUID)` that runs one parameterized lookup and returns `buID`, `plantID`, `userID`, `departmentID` as `sql.NullInt64`:
   ```
   SELECT
     (SELECT id       FROM business_units WHERE uuid = ? AND deleted_at IS NULL) AS bu_id,
     (SELECT plant_id FROM business_units WHERE uuid = ? AND deleted_at IS NULL) AS plant_id,
     (SELECT id       FROM users          WHERE uuid = ? AND deleted_at IS NULL) AS user_id,
     (SELECT id       FROM departments    WHERE uuid = ? AND deleted_at IS NULL) AS department_id
   ```
   Use `GetContext`. For each non-empty input UUID whose result is not valid, return `ResponseBadRequestError("business unit not found" | "user not found" | "department not found")`. A database error is logged and returns the generic 500. This mirrors the CmsWorkflowMgmt pattern.
10. `CreateCftMember`: call the helper, then `INSERT INTO cft_members (plant_id, bu_id, user_id, department_id, module, deviation_type, created_by) VALUES (?, ?, ?, ?, ?, ?, ?)` with `ExecContext` (add `uuid` first only under Q1 (a)). Treat an empty `deviationType` as NULL (`sql.NullString`) so the nullable column is not given an empty string (the current `INSERT ... SELECT` passes it through unchanged; confirm the column is a nullable enum before changing, otherwise keep behavior). Keep `LastInsertId` and the existing success path.
11. `PartialUpdateCftMember`: resolve references with the helper (only for the UUIDs sent), then build `SET` fragments from resolved ids: `bu_id=?, plant_id=?` when `Bu.UUID` is sent, `user_id=?`, `department_id=?`, `deviation_type=?`, `module=?`, `status=?`, and always `updated_by=?` when at least one other field is present. If no field other than `updated_by` is present, return `ResponseBadRequestError("no fields provided for update")` before the `UPDATE`. Execute with `ExecContext`, `WHERE id = ? AND deleted_at IS NULL` (**Q1:** `uuid = ?` under option a).
12. After the `UPDATE`, read `RowsAffected()`. When 0, run `SELECT 1 FROM cft_members WHERE id = ? AND deleted_at IS NULL` (with context). No row: return `ResponseNotFoundError(errors.NOT_FOUND_ERROR)`. Row exists (values unchanged): return nil. Log driver errors and return a generic 500 (2.9).
13. `GetCftMemberbyID` and `ListCftMember`: replace `SELECT *` with the explicit column list `id, plant_id, bu_id, user_id, department_id, module, deviation_type, status, created_by, updated_by, created_at, updated_at, deleted_at` (2.8), use `GetContext`/`SelectContext`, and map only `sql.ErrNoRows` to 404 in `GetCftMemberbyID`, everything else to a generic 500. These last two changes go slightly beyond the listed defects (1.8 covers `SELECT *`; the context and 404 mapping are repo conventions). They are included because the same method bodies are edited; drop them if a minimal diff is preferred. The `ListCftMember` filter code path is not otherwise touched (3.4).

**Not changed:** `registry.go`, `middleware`, Casbin, `wire.go` (no new providers; Wire is not re-run unless a constructor signature changes, which it does not). `GetCftMemberDetails` (string-built SQL) is left alone and no new callers are added.

**Migrations:** none planned. If Q1 is answered (b) and the live table still carries a `uuid` column, or Q3 requires a unique key, a migration pair is needed and the `cft_members` baseline must be captured first. Not run without approval.

## Testing Strategy

### Validation Approach

Two phases: surface counterexamples on the unfixed code, then verify the fix and preservation. Because the unfixed repo does not compile, the exploratory phase first needs a compiling baseline (add only the missing entity access in a scratch copy, or test the handler and service layers, which compile independently of the repo). Tests follow `testing-guidelines.md`: standard `testing`, table-driven, hand-written fakes for `CftMemberRepo`, `CommonFunctionRepo` and `CftMemberService`, `httptest` with `gin.TestMode`. SQL behavior has no available test database in the repo, so repo tests are integration tests behind `//go:build integration` against a dedicated test database; if none is available this is reported as a gap and not claimed as verified.

### Exploratory Bug Condition Checking

**Goal**: Surface counterexamples that demonstrate the bug before the fix, and confirm or refute the root cause analysis. If refuted, re-hypothesize.

**Test Plan**: Handler tests with a fake service for 1.2; service tests with a fake repo for 1.9/1.10; integration tests for repo behavior (1.1, 1.3-1.5).

**Test Cases**:
1. **Path id ignored**: `PATCH /qms-core/cft-member/42` with a valid body; assert the fake service receives `ID == 42` (fails on unfixed code, which returns 400 for missing `uuid`).
2. **Update without session**: call `PartialUpdateCftMember` with a plain `context.Background()`; assert 440 and no repo call (fails: service calls repo).
3. **Editor not recorded**: update with a session `UserID` 7; assert the repo receives `UpdatedBy == 7` (fails: 0).
4. **Unknown reference on create** (integration): unknown `departmentUUID`; assert 400 "department not found" (fails: 500).
5. **Unknown reference on update** (integration): assert 400 and the row unchanged (fails: NULL or 500).
6. **No row matched** (integration): id 999999; assert 404 (fails: success).
7. **Business unit change** (integration): assert `plant_id` follows the new business unit (fails: stale).
8. **Invalid enum on update**: body `{"module":"BOGUS"}`; assert 400 (fails: reaches service).

**Expected Counterexamples**:
- Handler passes no identifier; update path never reads the session; repo returns success for 0 rows.
- Possible causes: the handler/route mismatch, copied-but-incomplete update pattern, SQL-embedded resolution.

### Fix Checking

**Goal**: For all inputs where the bug condition holds, the fixed code produces the expected behavior.

**Pseudocode:**
```
FOR ALL X WHERE isBugCondition(X) DO
  result := cftMemberFlow_fixed(X)
  ASSERT expectedBehavior(result)
END FOR

FUNCTION expectedBehavior(result)
  RETURN (result.status = 400 AND result.message names the failure AND no row changed)
      OR (result.status = 404 AND no row changed)
      OR (result.status IN {440, 401} AND no repo write)
      OR (result.status = 200 AND row has resolved ids, plant_id from BU,
          updated_by = session user, unsent columns unchanged)
END FUNCTION
```

### Preservation Checking

**Goal**: For all inputs where the bug condition does NOT hold, the fixed code produces the same result as the original code.

**Pseudocode:**
```
FOR ALL X WHERE NOT isBugCondition(X) DO
  ASSERT original(X) = fixed(X)
END FOR
```

**Testing Approach**: Property-based testing fits preservation because it generates many inputs and catches edge cases. The repo has no property-testing library and adding one needs approval (`tech.md`), so the design uses table-driven tests with generated case lists from the standard library (`math/rand` with a fixed seed) and records the gap. The original update path does not compile, so update preservation is defined by the contract (unsent columns unchanged, protected columns unchanged) rather than by an observed run; create, get and list preservation are observed on the original code first.

**Test Plan**: Observe create, get, list and validation behavior on the unfixed code (using a scratch compiling baseline), then write tests that assert the same results after the fix.

**Test Cases**:
1. **Valid create**: all references exist; same 200 envelope and message "CftMember created successfully"; one row with `created_by` from the session.
2. **Create validation**: each missing or invalid body field returns 400 with `{Field, Msg}` entries.
3. **Get by id and list**: same fields, pagination envelope, filter and sort through `CftMemberModelMap`; non-numeric id returns 400.
4. **Soft delete**: a row with `deleted_at` set is excluded from get, list and update.
5. **Partial update scope**: updating one field leaves the others, `created_by`, `created_at` and `deleted_at` unchanged.

### Unit Tests

- Handler: path id parsing (valid, empty, non-numeric, zero, negative), body validation errors, service error mapping, no `updatedBy` binding (a body containing `updatedBy` leaves `entity.UpdatedBy` 0 at the handler).
- Service: session missing (440), session wrong type or `UserID <= 0` (401), valid session sets `UpdatedBy`, repo error passthrough, create session handling.
- Converter: update request to entity copies references and enums only.
- Reference helper (with fake DB layer is not possible; covered by integration tests).

### Property-Based Tests

- Generated combinations of subsets of `{buUUID, userUUID, departmentUUID, module, deviationType, status}`: only the sent columns appear in the `SET` clause, `updated_by` appears exactly when another column does, and an empty subset yields 400.
- Generated reference sets with random subsets unresolved: the returned message names the first unresolved reference and no write occurs.
- Generated invalid enum strings: always rejected by the update request validation.

### Integration Tests

Behind `//go:build integration`, dedicated test database, own data, cleanup (per `testing-guidelines.md`):
- Create with valid and unknown references; `plant_id` equals the business unit's plant.
- Update: unknown reference leaves the row unchanged; business unit change updates `plant_id`; zero-match returns 404; identical-value update returns success; soft-deleted target returns 404; `updated_by` equals the session user.
- Get and list with the explicit column list on the real schema (also proves Q1 empirically).
- API flow with `Access()` bypassed by placing a session in the request context in the test engine; do not enable `Access()` in production code.

### Verification Commands

`gofmt -l <touched files>`, `go build ./...`, `go vet ./...`, `go test ./...`, and `go test -tags=integration ./...` only when a test database exists. Results are reported as run; unrun steps are reported as gaps.
