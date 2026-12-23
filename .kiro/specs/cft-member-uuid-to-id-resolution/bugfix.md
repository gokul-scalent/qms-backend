# Bugfix Requirements Document

## Introduction

The CFT member (Cross Functional Team, CMS module) create and partial-update flows receive UUIDs for business unit, user and department in the request. They must resolve those UUIDs to the numeric ids stored in `cft_members` (`bu_id`, `user_id`, `department_id`, and `plant_id` derived from the business unit). Today both flows are defective:

- `CreateCftMember` resolves ids with an `INSERT ... SELECT` join. When any referenced UUID does not match an active row, nothing is inserted and the caller gets a generic 500 instead of a 400 naming the missing reference.
- `PartialUpdateCftMember` is broken end to end. The route is `PATCH /qms-core/cft-member/:id`, but the handler reads `c.Query("uuid")` and never copies it into the entity, so the `WHERE uuid = ?` matches no row. The repo does not check rows affected, so the API reports success while nothing changed. Reference UUIDs are resolved by subqueries inside the `SET` clause, so an unknown UUID writes NULL or fails with a 500. The update also uses `Exec` without the request context, never sets `updated_by`, and does not update `plant_id` when the business unit changes.

**Open questions (must be answered before design):**

- **Q1. Record identifier.** The stated `cft_members` structure has no `uuid` column, but the current code writes a `uuid` on create (service calls `GenerateUUID(ctx, "cft_members")`, repo inserts it) and filters on `uuid` in update. `model.CftMember` has no `UUID` field, and `GetCftMemberbyID` uses `SELECT *`, which fails to scan if the table does have a `uuid` column. No migration for `cft_members` exists in `deployments/migrations`. Which is true: (a) the table has a `uuid` column and the model, response and `SELECT *` are what need fixing, or (b) the table has no `uuid` column, so create must stop writing it and update must identify the record by numeric `:id` (as the route and `GetCftMemberbyID` already do)? Requirements 2.5 and 2.6 are written for both and are resolved once Q1 is answered.
- **Q2. Plant.** The requested payload lists plant among the UUIDs, but the current request types carry none. Is `plant_id` derived from the business unit's plant, or does the client send a plant UUID that must be validated against the business unit?
- **Q3. Duplicates.** Is the same user, business unit, department, module and deviation type combination allowed more than once? No unique key is documented.
- **Q4. Missing session on update.** `Access()` is commented out in `registry.go`, so no session is placed in context today and `GetSessionFromContext` returns an error (`ERR_NO_VAL_SESSION`) for every request. If `PartialUpdateCftMember` rejects a missing session, the endpoint fails on every call until `Access()` is enabled; `CreateCftMember` already behaves this way (it returns 500 on a missing session). Which behavior is wanted: (a) reject with 440 (no session) or 401 (invalid session), the proposed default, or (b) proceed and leave `updated_by` unchanged? Also, should the create path be aligned (it returns 500 with the raw session error text today)? Enabling `Access()` is out of scope for this fix.
- **Q5. Session id field.** `entity.Session.UserID` (`int`) is the only user identifier in the session and is taken here as the numeric `users.id` that `updated_by` stores, the same value `CreateCftMember` already passes as `created_by`. `cft_members.updated_by` is nullable (`model.CftMember.UpdatedBy` is `sql.NullInt64`). Confirm that `UserID` is `users.id` and that the column is an integer.

## Bug Analysis

### Current Behavior (Defect)

1.1 WHEN a create request carries a business unit, user or department UUID that matches no active (non-deleted) row THEN the system inserts nothing and returns a 500 internal server error instead of a 400 that identifies which reference was not found.

1.2 WHEN a partial update request is sent to `PATCH /qms-core/cft-member/:id` THEN the system reads the identifier from a `uuid` query parameter instead of the path, returns 400 "cft member uuid is required" when it is absent, and never passes the identifier to the service, so the repo runs `UPDATE ... WHERE uuid = ''`.

1.3 WHEN a partial update matches no row, or the request has no updatable fields THEN the system returns a success response without checking rows affected, so the client believes the record was updated.

1.4 WHEN a partial update carries a business unit, user or department UUID that matches no active row THEN the system resolves the id with a subquery inside `SET`, which yields NULL, so the statement fails with a 500 or stores NULL, instead of returning a 400 for the unknown reference.

1.5 WHEN a partial update changes the business unit THEN the system updates `bu_id` but leaves `plant_id` pointing at the previous business unit's plant.

1.6 WHEN a partial update is performed THEN the system runs the statement with `Exec` instead of `ExecContext`, so request cancellation does not propagate.

1.7 WHEN a partial update sends `module`, `deviationType` or `status` THEN the system applies no allowed-value validation, unlike the create request, so invalid values reach SQL.

1.8 WHEN a create or fetch is performed THEN the system relies on a `cft_members.uuid` column that the stated table structure does not contain, and `GetCftMemberbyID` and `ListCftMember` use `SELECT *` into a model without that field (see Q1).

1.9 WHEN a partial update is performed THEN the system does not record the editor: `CftMemberServiceImpl.PartialUpdateCftMember` never reads the session, `entity.CftMember.UpdatedBy` stays 0, and the repo builds no `updated_by` assignment, so `cft_members.updated_by` is never written on update.

1.10 WHEN a partial update runs and no session is present in the request context (today `Access()` is commented out in `registry.go`, so no session is set on any request) THEN the system has no defined behavior for the missing session, because the update path never looks for one.

### Expected Behavior (Correct)

2.1 WHEN a create request carries a business unit, user or department UUID that matches no active row THEN the system SHALL return 400 with a message naming the missing reference (for example "business unit not found"), and SHALL NOT insert a row.

2.2 WHEN a create request carries valid UUIDs THEN the system SHALL resolve them with parameterized queries filtered by `deleted_at IS NULL`, insert `bu_id`, `user_id`, `department_id` and the business unit's `plant_id` (per Q2), set `created_by` from the session, and return success.

2.3 WHEN a partial update request carries a business unit, user or department UUID that matches no active row THEN the system SHALL return 400 naming the missing reference and SHALL NOT modify the record.

2.4 WHEN a partial update carries valid reference UUIDs THEN the system SHALL resolve each to its numeric id before building the `SET` clause, update only the fields sent, update `plant_id` to the new business unit's plant when the business unit changes, set `updated_by` as described in 2.10, and use `ExecContext` with the request context.

2.5 WHEN a partial update is sent to `PATCH /qms-core/cft-member/:id` THEN the system SHALL take the record identifier from the path parameter and pass it through the entity to the repo, and return 400 if it is empty or malformed. The identifier type (numeric id or uuid) follows the answer to Q1.

2.6 WHEN a partial update matches no non-deleted record THEN the system SHALL return 404, and WHEN the request contains no updatable fields THEN the system SHALL return 400 "no fields provided for update".

2.7 WHEN a create or partial update sends `module`, `deviationType` or `status` THEN the system SHALL validate each against the same fixed set of allowed values and return 400 for any other value. The allowed values are confirmed with the business and are not invented here. The create request currently lists `CANGE_MGMT`, which looks like a typo for `CHANGE_MGMT` and must be confirmed.

2.8 WHEN a create or fetch is performed THEN the system SHALL use only columns that exist in `cft_members` and name them explicitly instead of `SELECT *`, consistent with the answer to Q1.

2.9 WHEN any of these flows fails unexpectedly THEN the system SHALL log the real error with the request ID and return a generic 500 message with no SQL, driver text or stack trace.

2.10 WHEN a partial update reaches the service layer with a valid session in context THEN `PartialUpdateCftMember` SHALL read the acting user with `projectContext.GetSessionFromContext(ctx)` (returns `entity.Session`), set `entity.CftMember.UpdatedBy` from `Session.UserID` (an `int`, matching `entity.CftMember.UpdatedBy int` and the nullable integer column `updated_by`), and pass the entity to the repo, and the repo SHALL persist that value to `cft_members.updated_by` in the same `UPDATE` as the other changed fields, using parameterized SQL and `ExecContext`.

2.11 WHEN a partial update is sent with an `updatedBy` (or any other editor identity) in the request body THEN the system SHALL ignore it and SHALL use only the session user. `UpdateCftMemberRequest` SHALL NOT declare an `updatedBy` field (it declares none today and none is to be added), and the handler and converter SHALL NOT copy any client-supplied value into `entity.CftMember.UpdatedBy`.

2.12 WHEN a partial update runs and the session is missing from context, is not an `*entity.Session`, or carries a `UserID` of 0 or less THEN the system SHALL NOT panic, SHALL log the real error with the request ID, and SHALL return an `errors.Response` without modifying the record. The status code and the exact handling follow the answer to Q4; until Q4 is answered the proposed default is 440 for a missing session (the project's session-missing code) and 401 for an invalid session value, with a generic message that does not expose context keys or internals.

2.13 WHEN a partial update fails the session check in 2.12 THEN the system SHALL perform that check before any repo call, so that no UUID resolution or `UPDATE` runs without a known editor (subject to Q4 option (b)).

### Unchanged Behavior (Regression Prevention)

3.1 WHEN a create request is valid and all referenced rows exist THEN the system SHALL CONTINUE TO create one `cft_members` row and return the existing success envelope ("CftMember created successfully").

3.2 WHEN a create request is missing `buUUID`, `userUUID`, `departmentUUID` or `module`, or has an invalid `module` or `deviationType` THEN the system SHALL CONTINUE TO return a 400 validation error with `{Field, Msg}` entries.

3.3 WHEN `GET /qms-core/cft-member/:id` is called with an existing id THEN the system SHALL CONTINUE TO return the record, and with a non-numeric id SHALL CONTINUE TO return 400.

3.4 WHEN `GET /qms-core/cft-member/` is called THEN the system SHALL CONTINUE TO return a paginated, filtered and sorted list through the `CftMemberModelMap` whitelist with the existing response envelope.

3.5 WHEN a record has `deleted_at` set THEN the system SHALL CONTINUE TO exclude it from reads and updates.

3.6 WHEN a partial update sends only some fields THEN the system SHALL CONTINUE TO leave the unsent columns unchanged.

3.7 WHEN these flows run THEN the system SHALL CONTINUE TO use the existing route paths, response envelope, `Access()` and Casbin configuration unchanged, and SHALL CONTINUE TO follow the existing UUID-resolution pattern used by `CmsWorkflowMgmt`.

3.8 WHEN a create request is performed THEN the system SHALL CONTINUE TO set `created_by` from the session through `CreateCftMember` as it does today, and SHALL NOT populate `updated_by` on create unless the business confirms it.

3.9 WHEN a partial update runs with a valid session THEN the system SHALL CONTINUE TO leave `created_by`, `created_at` and `deleted_at` unchanged, and SHALL CONTINUE TO return only the existing response envelope without exposing session contents.
