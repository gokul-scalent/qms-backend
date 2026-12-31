# Implementation Plan: Deviation Management Workflow

## Overview

This plan completes the Deviation / NC module in the `core` service from `requirements.md` and `design.md`. It extends existing files. It adds exactly three new production Go files: `services/core/web/DeviationWorkflow.go`, `services/core/service/DeviationWorkflow.go` and `services/core/repo/DeviationWorkflow.go`. Test files, migration scripts and Postman files are additional non-production files named in the tasks that create them.

The implementation language is Go (the design uses Go signatures). No production code is written by this document.

### Open dependency: baseline code (task 0)

The earlier changes are **not present** in the working tree on `feat/deviation-request` (HEAD `cf81905`). A search for `PartialUpdateDeviationRequestWithAttachments` and `softDeleteDeviationAttachmentsTx` finds nothing, and no local or remote branch was checked for them in this plan. The changes are:

- plant/BU lock after the request leaves `DRAFT`, enforced under `SELECT ... FOR UPDATE`
- pointer fields for optional request fields
- multipart `PATCH` with attachments
- soft delete of attachments by an array of UUIDs

Task 0 re-implements them as the first tasks. **Unless the user names another branch that already contains them (task 0.1), tasks 0.2 to 0.8 are executed.** Report which case applied.

### Markers used below

- **[APPROVAL REQUIRED]**: the agent must stop and get explicit user approval before doing it. This covers running or applying migrations, Casbin rows, running `wire`, anything that connects to a database, and config or contract changes. Without approval the task is reported as PENDING, never as done.
- **[BLOCKED: OQ n]**: depends on an unanswered open question in `requirements.md`. Such tasks are optional (`*`) until the question is answered. The question that unblocks each one is named.
- **[ASSUMED]**: implements a design default that is not a confirmed business rule. Keep the default behind one constant or function so it can change.

### Execution rules for every task

- Never run `make migrateup`, `make migratedown`, `wire`, or any command against a database or Redis without approval. Never touch `Access()`, the Casbin matcher or CORS.
- Layer rules from `structure.md` apply. `repo` must not import `service`, `web` or `apimodel`. Pure predicates that the repo needs live in `entity`; the service wraps them.
- Service and repo methods take `ctx` first and return `errors.Response`. Handlers respond only through `pkg/utils`. Responses expose no numeric ID, SQL, driver text, bucket or key.
- Tests: standard `testing`, table-driven, hand-written fakes, `httptest` for handlers, `testing/quick` (MaxCount 100) for properties with the comment `// Feature: deviation-management-workflow, Property N: <title>`. No new test library.
- Run `gofmt -l <touched files>` after each task. The full check set runs at the checkpoints.

## Tasks

- [x] 0. Baseline: re-implement the earlier deviation changes (open dependency)
  - Executes only if the baseline is not already on a branch the user names
  - _Requirements: 6.1, 6.10, 6.11, 6.14, 6.16, 1.13, 3.12, 3.13, 20.3_

  - [x] 0.1 Confirm the baseline source (gate)
    - Ask the user whether a branch contains the four baseline changes. If yes, rebase or check out that branch and mark 0.2 to 0.8 as not needed. If no, continue with 0.2.
    - Record the answer in the final report.
    - _Requirements: 20.1_

  - [x] 0.2 Reconcile model, entity, converter and repo SQL with the live `deviation_requests` columns
    - Remove `is_request_feasible`, `feasibility_remark`, `risk_status`, `investigation_remark`, `capa_remark` from the Go code (not from the table).
    - Replace `SELECT *` on `deviation_requests` with explicit column lists.
    - Files: `model/DeviationRequest.go`, `entity/DeviationRequest.go`, `internal/converter/ModelToEntity.go`, `services/core/repo/DeviationRequest.go`
    - _Requirements: 20.3, 20.4_

  - [x] 0.3 Pointer fields for optional and update fields
    - Create struct: `SupplierName`, `ValidityTill`, `AffectedProcess` become pointers. Update struct: every field a pointer, nil means not sent. Entity gets `*string` and `*time.Time`. Insert writes NULL for omitted values.
    - Files: `apimodel/core/request.go`, `entity/DeviationRequest.go`, `internal/converter/ApiToEntity.go`, `services/core/repo/DeviationRequest.go`
    - _Requirements: 1.7, 1.13, 6.14_

  - [x] 0.4 Write converter tests for 0.2 and 0.3
    - Table-driven: nil vs empty vs value for each optional field, NULL on insert, no dropped columns in the model.
    - File: `internal/converter/DeviationRequest_test.go`
    - _Requirements: 1.13, 6.14, 20.7_

  - [x] 0.5 Repo: partial update with row lock and plant/BU lock
    - Add `PartialUpdateDeviationRequestWithAttachments` in one transaction: `SELECT status, plant_id, bu_id, created_by ... FOR UPDATE`, 404 on `ErrNoRows`, reject plant/BU change when status is not `DRAFT` (400, generic message; same value is a no-op), write only non-nil fields, skip the query when nothing changed.
    - Use the pure predicate from task 2.6 once it exists; until then a private comparison with a `// replace with entity predicate` note is not allowed. Implement the comparison inline and swap to the entity predicate in 2.6's follow-up check at 5.2.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 6.3, 6.4, 6.9, 6.10, 6.11, 6.12, 6.13, 6.14, 18.13_

  - [x] 0.6 Repo: soft delete of attachments by UUID array
    - Add `softDeleteDeviationAttachmentsTx`: verify every UUID belongs to the request and is active before deleting any; any foreign UUID returns 400 and deletes nothing; set `deleted_at`; keep the object.
    - File: `services/core/repo/DeviationAttachment.go`
    - _Requirements: 3.13, 6.6, 6.7_

  - [x] 0.7 Service: shared `uploadAttachments` and PATCH with attachments
    - Extract `uploadAttachments` from `CreateDeviationRequestWithAttachments`; add a service method that validates files and counts, uploads, calls the repo from 0.5 and 0.6, and calls `cleanupObjects` on any repo error. No upload when the PATCH has no files and no UUIDs.
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 3.12, 3.14, 6.5, 6.16, 6.17_

  - [x] 0.8 Web: multipart PATCH
    - PATCH accepts JSON or `multipart/form-data` (`data`, `attachments`, `attachmentTypes`) and `deleteAttachmentUuids`. Bad body returns 400 through `httpUtils`; unknown fields in `data` stay rejected.
    - Files: `services/core/web/DeviationRequest.go`, `services/core/web/deviationMultipart.go`
    - _Requirements: 6.1, 6.5, 6.6, 6.16, 6.17_

  - [x] 0.9 Write service unit tests for 0.7
    - Table-driven with fakes: no files and no UUIDs (no upload), foreign UUID (nothing deleted, nothing uploaded), repo error (uploaded keys cleaned up), limit counted after deletions.
    - File: `services/core/service/DeviationRequestBaseline_test.go`
    - _Requirements: 3.14, 6.6, 6.7, 6.16, 6.17, 20.12_

  - [x] 0.10 Write handler tests for 0.8
    - `httptest`: JSON PATCH, multipart PATCH, invalid JSON, bad UUID, no SQL text in errors.
    - File: `services/core/web/DeviationRequestBaseline_test.go`
    - _Requirements: 6.1, 20.7_

  - [x] 0.11 Write integration tests for 0.5 and 0.6
    - **[APPROVAL REQUIRED]** Needs a dedicated test database; do not run without approval and never against the dev database in `config.yaml`.
    - `//go:build integration`. Cases: Draft plant/BU change allowed; Submitted_Request with a different value rejected; same value accepted; missing request 404; foreign attachment UUID deletes nothing.
    - File: `services/core/repo/DeviationRequestBaseline_integration_test.go`
    - _Requirements: 6.10, 6.11, 6.7, 20.12_

- [x] 1. Checkpoint - Baseline
  - Run `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...`. Report actual output. Ensure all tests pass, ask the user if questions arise.

- [x] 2. Constants, date helpers, entity types and pure rules
  - _Requirements: 4.1, 17.1, 18.3_

  - [x] 2.1 Add constants
    - Role codes (`ROLE_CODE_INITIATOR`, `ROLE_CODE_QA_MANAGER`, PQ Head [ASSUMED] `PLANT_QUALITY_HEAD`), request/step/step-user statuses, plan types, attachment types, step names. No BU code map here (see 4.11).
    - File: `entity/commonConstants/constants.go`
    - _Requirements: 18.2, 18.3_

  - [x] 2.2 Add date helpers
    - `FormatDateIST` (`02 Jan 2006`), `FormatTimeIST` (`03:04 PM`), `FinancialYearIST` [ASSUMED April to March, label is the year the FY ends, Asia/Kolkata]. Load IST once with `sync.Once`. Keep `ConvertDBDateTimeToHumanReadableIST` unchanged. Zero time returns `""`.
    - File: `pkg/utils/date.go`
    - _Requirements: 4.1, 17.1, 17.2, 17.4, 17.6_

  - [x] 2.3 Write property test for financial year
    - **Property 3: Financial year follows the IST date**
    - **Validates: Requirements 4.1**
    - File: `pkg/utils/dateFinancialYear_test.go`

  - [x] 2.4 Write property test for date formatting
    - **Property 14: Date formatting**
    - **Validates: Requirements 17.1, 17.2, 17.4**
    - File: `pkg/utils/dateFormat_test.go`

  - [x] 2.5 Add entity types
    - `DeviationRequestPatch`, `DeviationDetail`, `DeviationListItem`, `CftAssessment`, `ActionPlanInput`, `ActionPlanPatch`, `ApprovalDecision`, `EffectivenessDecision`, `CapaImplementation`, `FileDownload`. `AttachmentInput.ActionPlanID` becomes `ActionPlanUUID`. No new entity files.
    - Files: `entity/DeviationRequest.go`, `entity/DeviationActionPlan.go`, `entity/DeviationAttachment.go`
    - _Requirements: 16.1, 16.7, 20.1_

  - [x] 2.6 Add pure entity predicates
    - `(DeviationRequest).SubmissionErrors(drawingCount)`, `ShouldFillProductField(stored, supplied)`, `PlantBUChangeRejected(status, storedPlant, storedBU, newPlant, newBU)`. These live in `entity` so `repo` can call them without importing `service`.
    - File: `entity/DeviationRequest.go`
    - _Requirements: 1.4, 1.5, 2.3, 2.4, 2.5, 2.6, 6.10, 6.13_

  - [x] 2.7 Write property test for submission completeness
    - **Property 4: Submission completeness**
    - **Validates: Requirements 1.4, 1.5, 2.3**
    - File: `entity/DeviationSubmission_test.go`

  - [x] 2.8 Write property test for product part and serial fill
    - **Property 6: Product part and serial fill**
    - **Validates: Requirements 2.4, 2.5, 2.6, 2.7**
    - File: `entity/DeviationProductFill_test.go`

  - [x] 2.9 Create `service/DeviationWorkflow.go` with pure rules
    - **New file 1 of 3 (service).** `FormatDeviationRequestNo`, `GuardStepWrite`, `GuardPlantBU` (wraps the entity predicate), `StepShouldClose`, `DedupeCFT` [ASSUMED lowest `department_id`, OQ 3]. Doc comment on each function.
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 4.1, 5.5, 6.10, 9.3, 18.4, 18.6, 20.6_

  - [x] 2.10 Add input validators
    - `ValidateAssessment`, `ValidateApproval`, `ValidateEffectiveness`, `ValidateActionPlan(p, today)` [ASSUMED target date not before today IST, R8.6]. Enum, remark and required-field checks.
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 7.4, 7.5, 8.4, 8.6, 11.4, 11.8, 12.10, 13.1, 13.4_

  - [x] 2.11 Write property test for request number round trip
    - **Property 1: Request number round trip**
    - **Validates: Requirements 4.1**
    - File: `services/core/service/DeviationNumber_test.go`

  - [x] 2.12 Write property test for plant/BU immutability
    - **Property 7: Plant and business unit are immutable after submission**
    - **Validates: Requirements 6.10, 6.12, 6.13, 18.13**
    - File: `services/core/service/DeviationPlantBU_test.go`

  - [x] 2.13 Write property test for the write guard
    - **Property 8: Write guard follows request, step and user status**
    - **Validates: Requirements 7.3, 8.9, 9.8, 11.3, 12.4, 13.7, 18.4, 18.5, 18.6, 18.7**
    - File: `services/core/service/DeviationStepGuard_test.go`

  - [x] 2.14 Write property test for step closure
    - **Property 9: Step closes only when every member has completed**
    - **Validates: Requirements 9.3, 9.7**
    - File: `services/core/service/DeviationStepClose_test.go`

  - [x] 2.15 Write property test for CFT deduplication
    - **Property 12: CFT selection yields one row per user**
    - **Validates: Requirements 5.2, 5.3, 5.4, 5.5**
    - File: `services/core/service/DeviationCft_test.go`

  - [x] 2.16 Write property test for validators
    - **Property 13: Input validators reject every invalid decision**
    - **Validates: Requirements 7.4, 7.5, 8.4, 8.6, 11.4, 11.8, 12.10, 13.1, 13.4**
    - File: `services/core/service/DeviationValidators_test.go`

- [x] 3. Interfaces and attachment rules
  - _Requirements: 3.3, 3.4, 3.5, 3.6, 3.11, 3.12_

  - [x] 3.1 Add new interfaces
    - Add `DeviationWorkflowService` and `DeviationWorkflowRepo` above the `DO NOT ADD CODE BELOW THIS LINE` markers. Existing interfaces change together with their implementations in tasks 4 and 5, not here.
    - Files: `services/core/service/service.go`, `services/core/service/repo.go`
    - _Requirements: 20.1, 20.5_

  - [x] 3.2 Extend the attachment validator
    - Per-category count (5), extension allow-list `.pdf .png .jpg .jpeg`, detected types `application/pdf`, `image/png`, `image/jpeg` [ASSUMED], existing active counts per category, empty-file rejection, 400 message names the category and the rule. No second validator.
    - Files: `services/core/service/DeviationAttachmentValidator.go`, `services/core/service/DeviationAttachmentTypes.go`
    - _Requirements: 3.3, 3.4, 3.5, 3.6, 3.11_

  - [x] 3.3 Add per-route attachment allow-lists and category mapping
    - [ASSUMED, OQ 7] create/patch: `DRAWING`, `REF_DOCUMENT`, `IMMEDIATE_ACTION`; assessment: `FEASIBILITY`, `RISK`; approval: `APPROVAL`; CAPA: `CAPA`; effectiveness: `EFFECTIVENESS`. A client cannot upload `APPROVAL` through the create route. A non-empty `ActionPlanUUID` is rejected on create.
    - File: `services/core/service/DeviationAttachmentTypes.go`
    - _Requirements: 3.1, 3.2, 7.6, 11.5, 12.8, 13.2_

  - [x] 3.4 Write property test for attachment validation
    - **Property 10: Attachment validation**
    - **Validates: Requirements 3.3, 3.4, 3.5, 3.6, 6.5, 6.16**
    - File: `services/core/service/DeviationAttachmentValidator_test.go`

  - [ ]* 3.5 Narrow the existing allow-list and confirm the 100 MB limit
    - **[BLOCKED: OQ 23]** Unblocked by the answer on whether the deviation module drops `text/plain` and OOXML and whether `MaxUploadSizeBytes` is 100 MB. **[APPROVAL REQUIRED]** for any `config.yaml.template` change. Server `readTimeout`/`writeTimeout` (OQ 6) are not changed here.
    - Files: `services/core/service/DeviationAttachmentTypes.go`, `services/core/app/config.yaml.template`
    - _Requirements: 3.4, 3.5_

- [x] 4. Step 1: create, draft, submit
  - _Requirements: 1, 2, 4, 5, 16_

  - [x] 4.1 UUID request contract
    - **[APPROVAL REQUIRED]** This is a breaking API change (OQ 14). Get approval first.
    - Replace `PlantID`, `BuID`, `ProductID` with `PlantUUID`, `BuUUID`, `ProductUUID`; add `PartNo`, `SerialNo`, `Status` (`oneof=DRAFT SUBMITTED`); remove any `createdBy` field.
    - Files: `apimodel/core/request.go`, `internal/converter/ApiToEntity.go`, `entity/DeviationRequest.go`
    - _Requirements: 1.6, 16.1, 16.7, 16.8, 18.1_

  - [x] 4.2 Repo: resolve UUIDs and check pairs
    - Resolve plant, BU, product by UUID with `deleted_at IS NULL`; 400 if missing; 400 if BU not in plant or product not in plant/BU.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 1.8, 1.9, 16.5_

  - [x] 4.3 Repo: draft insert path
    - One transaction: request (status `DRAFT`, generated `uuid`, `created_by`), step 1 `IN_PROGRESS`, Initiator step-user `IN_PROGRESS`, attachment rows. No sequence read, no CFT rows, no `products` write. Request number placeholder `DRAFT/<uuid>` rendered as `""` [ASSUMED fallback for M3, OQ 16].
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 1.1, 1.2, 1.3, 2.7, 4.4_

  - [x] 4.4 Repo: submit, number and product fill
    - Shared `submitInTx`: re-run `SubmissionErrors` on the final row, fill empty product part/serial via `ShouldFillProductField`, resolve BU code [ASSUMED `business_units.code`; NULL returns 400, OQ 1], lock sequence row `FOR UPDATE`, `dev+1` in Go, build number, insert request, and `UPDATE dev` last.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 1.4, 1.5, 1.10, 2.3, 2.4, 2.5, 2.6, 4.2, 4.3, 4.7, 4.8_

  - [x] 4.5 Repo: CFT selection and workflow rows on submit
    - Select from `cft_members` (`module='DEVIATION_MGMT'`, BU, `status='ACTIVE'`, `deleted_at IS NULL`, active user, type match or NULL [ASSUMED, OQ 3]), `DedupeCFT` semantics, zero rows returns 400 and rolls back (request stays `DRAFT` on PATCH, absent on POST). Bulk insert `deviation_cft_members`; step 1 and its step-user `COMPLETED`; step 2 `PENDING` with `PENDING` step-users; status `SUBMITTED`. Returns uuid, number and CFT user IDs.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 1.10_

  - [x] 4.6 Service: create orchestration
    - Read the Session_User (nil session returns 401), validate, validate files with the extended validator, upload with `uploadAttachments`, call the repo, `cleanupObjects` on error, return the new `uuid`. No acting user from the body.
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 1.1, 1.11, 1.12, 3.9, 3.14, 18.1_

  - [x] 4.7 Web: create handler
    - `POST /` returns `data: {uuid, deviationRequestNo}` (number only when submitted). Bad body returns 400 through `ValidationErrorResponse`.
    - File: `services/core/web/DeviationRequest.go`
    - _Requirements: 1.11, 1.12, 16.4_

  - [x] 4.8 Write property test for the sequence
    - **Property 2: Sequence is gapless, unique and unchanged on failure**
    - Uses an in-test fake counter that follows the lock, add-one, insert, update-last contract, with failure injected at every step. The real SQL is checked by 14.2 and 14.7.
    - **Validates: Requirements 1.10, 4.2, 4.3, 4.5**
    - File: `services/core/service/DeviationSequence_test.go`

  - [x] 4.9 Write service unit tests for create
    - Table-driven with fakes: draft (no email), submit success, missing drawing, missing part/serial, no CFT, repo error with upload cleanup, nil session, unresolved UUID.
    - File: `services/core/service/DeviationRequestCreate_test.go`
    - _Requirements: 1, 2, 5.4, 20.7_

  - [x] 4.10 Write handler tests for create
    - `httptest`: draft, submitted, bad UUID, missing field, body `createdBy` ignored, no numeric ID key in the JSON, no SQL text in errors.
    - File: `services/core/web/DeviationRequestCreate_test.go`
    - _Requirements: 1.11, 16.2, 18.12, 20.7_

  - [ ]* 4.11 BU code constants for the request number
    - **[BLOCKED: OQ 1]** Unblocked by the confirmed BU code values (numeric DB codes or abbreviations, Safety Gloves code, behavior for unmapped BU). Until then 4.4 uses `business_units.code`.
    - File: `entity/commonConstants/constants.go`
    - _Requirements: 4.6, 4.8_

- [x] 5. Step 1: update, delete by UUID
  - _Requirements: 6, 16_

  - [x] 5.1 Repo: UUID lookups and delete
    - Lookup by UUID with `ErrNoRows` mapped to 404 and other errors to a logged generic 500 (do not copy the every-error-is-404 mapping). Soft delete by UUID.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 6.1, 6.4, 20.4_

  - [x] 5.2 Repo: patch by UUID, pointer columns, submit transition
    - Unexported `changedColumns` builder (non-nil pointers only; sent-empty required field returns 400; never `uuid`, `created_by`, `deviation_request_no`, `created_at`). Creator check (403), status check (409). Replace the inline plant/BU comparison from 0.5 with `entity.PlantBUChangeRejected`. `DRAFT` to `SUBMITTED` continues into `submitInTx` on the same transaction; a second submit returns 409.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 6.2, 6.3, 6.8, 6.9, 6.13, 6.14, 6.15_

  - [x] 5.3 Write property test for pointer semantics
    - **Property 5: Pointer semantics of update**
    - **Validates: Requirements 1.13, 6.9, 6.14, 6.15**
    - File: `services/core/repo/DeviationRequestPatch_test.go`

  - [x] 5.4 Service: patch by UUID
    - Check limits against active attachments after deletions, call the repo, clean up uploads on error, send review emails only after a successful submit transition (see 12.1).
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 6.5, 6.6, 6.8, 6.16, 3.14_

  - [x] 5.5 Service: delete by UUID
    - [ASSUMED, OQ 12] creator only, `DRAFT` only: 403 or 409 otherwise.
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 6.2, 6.3_

  - [x] 5.6 Web: UUID path params for patch, delete, get, list
    - `strconv.Atoi` IDs become UUID checks (400). List returns 400 on bad `filtersJSON` or `sortOptionJSON` and always paginates (bounded `page`).
    - File: `services/core/web/DeviationRequest.go`
    - _Requirements: 6.1, 14.8, 14.9, 16.4_

  - [x] 5.7 Write property test for attachment atomicity
    - **Property 11: Attachment changes are atomic**
    - **Validates: Requirements 3.13, 3.14, 6.6, 6.7, 6.16**
    - File: `services/core/service/DeviationAttachmentAtomic_test.go`

  - [x] 5.8 Write service unit tests for patch and delete
    - Table-driven: not creator (403), not draft (409), not found (404), second submit (409), plant/BU change on draft and on submitted, sent-empty required field (400), repo error.
    - File: `services/core/service/DeviationRequestUpdate_test.go`
    - _Requirements: 6, 20.12_

  - [x] 5.9 Write handler tests for patch, delete, list
    - `httptest`: bad UUID, bad filter JSON, 403/404/409 passthrough, no internals in errors.
    - File: `services/core/web/DeviationRequestUpdate_test.go`
    - _Requirements: 6, 14.9, 16.4, 20.7_

- [x] 6. Checkpoint - Step 1 complete
  - Run `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...`. Report actual output. Ensure all tests pass, ask the user if questions arise.

- [x] 7. Step 2: CFT feasibility and risk assessment, action plans
  - _Requirements: 7, 8, 9_

  - [x] 7.1 Create `repo/DeviationWorkflow.go` with transaction helpers
    - **New file 1 of 3 (repo).** `DeviationWorkflowRepoImpl`, `NewDeviationWorkflowRepoImpl(db *sqlx.DB)`, lock helpers in the fixed order (request row, step row, step-user rows), retry of the whole transaction once on MySQL 1213 or 1205 then 409, error mapping (`ErrNoRows` 404, 1062 409, other generic 500).
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 9.6, 18.8, 18.9, 20.4_

  - [x] 7.2 Repo: `ResolveRoleUser`
    - [ASSUMED, OQ 4] role code, one active holder, lowest `users.id`, no plant/BU scope. Placeholder only; not production-ready until OQ 4 is answered.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 9.4, 9.5_

  - [x] 7.3 Repo: save assessment
    - Lock request and step 2 rows; own step-user and CFT row by (`deviation_request_id`, `user_id`), none returns 403; run `GuardStepWrite` semantics (409); step `PENDING` to `IN_PROGRESS` with `started_at`; own step-user `IN_PROGRESS`; write only the own CFT row; attachments `FEASIBILITY`/`RISK` in the same transaction.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 7.1, 7.2, 7.3, 7.6, 7.7, 7.9, 9.1, 9.2, 9.9_

  - [x] 7.4 Repo: final assessment submit and step closure
    - On submit: require all fields; `HIGH` risk requires at least one active `MITIGATION_PLAN` by this user; own step-user `COMPLETED`; under the step lock read all step-user statuses, if `StepShouldClose` semantics hold set step `COMPLETED`, all step-users `COMPLETED`, create step 3 `PENDING` plus one `PENDING` step-user from `ResolveRoleUser`; unresolved returns 409 and rolls back. Second submit by the same member returns 409.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 7.8, 7.10, 9.3, 9.4, 9.5, 9.7, 9.8_

  - [x] 7.5 Repo: action plan add, edit, delete
    - `MITIGATION_PLAN` and `PREPARE_CAPA_PLAN` only. Generated `uuid`, `created_by` = session user, `status PENDING`. Edit and delete require `created_by = ?` (403). Soft delete sets `deleted_at = <uuid string>` (fits `char(36)`); every read filters `deleted_at IS NULL`. Same locks and guard as 7.3. Responsible user resolved through an injected resolver (implemented in 7.6).
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 8.1, 8.2, 8.5, 8.7, 8.8, 8.9, 8.10, 9.9_

  - [x] 7.6 Responsible user resolution by UUID
    - **[BLOCKED: OQ 13]** Unblocked by approval of `users.uuid` (migration 13.5). Scheduled after 13.10 in the dependency graph. Until then request bodies cannot reference users by UUID and 7.5 is not usable end to end.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 8.4, 8.5, 16.1, 16.6_

  - [x] 7.7 Service: constructor and `SaveAssessment`
    - `DeviationWorkflowServiceImpl`, `NewDeviationWorkflowServiceImpl` (repo, `FileStorage`, bucket resolver, limits, config, communication service). Session user, `ValidateAssessment` on submit, attachment validation with per-route allow-list, `uploadAttachments`, cleanup on error. Handles the submit flag.
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 7, 9, 18.1, 3.14_

  - [x] 7.8 Service: action plan methods
    - `AddActionPlan`, `UpdateActionPlan`, `DeleteActionPlan` with `ValidateActionPlan`. Investigation/RCA and department are not stored (see 7.13).
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 8.1, 8.2, 8.4, 8.5, 8.6, 8.7, 8.8, 8.9_

  - [x] 7.9 Web: assessment and action plan handlers
    - **New file 1 of 3 (web).** Handlers for `PATCH /:id/feasibility-risk-assessment` (JSON or multipart, `submit` flag), `POST /:id/action-plans`, `PATCH`/`DELETE /:id/action-plans/:planId` [ASSUMED route names, OQ 12]. Add `DeviationWorkflowService` to `CoreHandlerRegistryOptions` in `registry.go` (field only; routes in 15.1).
    - Files: `services/core/web/DeviationWorkflow.go`, `services/core/web/registry.go`
    - _Requirements: 7.1, 8.1, 16.4, 18.1_

  - [x] 7.10 Write service unit tests for the assessment
    - Table-driven with fakes: not a member (403), step not open (409), second submit (409), missing remark (400), HIGH risk without mitigation (400), save keeps member `IN_PROGRESS`, upload cleanup on repo error.
    - File: `services/core/service/DeviationWorkflowAssessment_test.go`
    - _Requirements: 7, 9.8, 20.7_

  - [x] 7.11 Write service unit tests for action plans
    - Table-driven: success, past target date (400), unknown responsible user (400), edit by non-creator (403), completed member (409), delete.
    - File: `services/core/service/DeviationWorkflowPlans_test.go`
    - _Requirements: 8, 20.7_

  - [x] 7.12 Write handler tests for assessment and plans
    - `httptest`: valid, invalid JSON, missing field, bad UUID, service 403/404/409/500, body `createdBy` ignored, no SQL text.
    - File: `services/core/web/DeviationWorkflowAssessment_test.go`
    - _Requirements: 7, 8, 18.12, 20.7_

  - [ ]* 7.13 Investigation/RCA records and responsible department
    - **[BLOCKED: OQ 5 and OQ 8]** Unblocked by the decision on how Investigation/RCA is stored (plan type, `PREPARE_CAPA_PLAN` row, or CFT column) and where the department is stored. Needs migration 13.6 applied (**[APPROVAL REQUIRED]**). Scheduled after 13.10.
    - Files: `services/core/repo/DeviationWorkflow.go`, `services/core/service/DeviationWorkflow.go`, `model/DeviationActionPlan.go`
    - _Requirements: 8.3, 8.4, 8.11, 10.2_

- [x] 8. Step 3: approval decision
  - _Requirements: 11_

  - [x] 8.1 Repo: approval decision
    - Lock request and step 3 rows; session user must have a step-user row on step 3 (403); guard (409). YES: `is_request_approved='YES'`, `approval_details`, `APPROVAL` attachments, step and step-user `COMPLETED`, create step 4 `PENDING` plus one QA Manager step-user via `ResolveRoleUser` (409 if unresolved). NO: step and step-user `REJECTED`, request `REJECTED`, no further step. A repeated call returns 409.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 11.1, 11.2, 11.3, 11.5, 11.6, 11.7, 11.9_

  - [x] 8.2 Service: `DecideApproval`
    - `ValidateApproval` (remark required for YES and NO), attachment allow-list `APPROVAL`, upload, cleanup on error.
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 11.4, 11.5, 11.8_

  - [x] 8.3 Web: approval handler
    - `PATCH /:id/approval`, JSON or multipart.
    - File: `services/core/web/DeviationWorkflow.go`
    - _Requirements: 11.1, 16.4_

  - [x] 8.4 Write service unit tests for approval
    - Table-driven: YES, NO, empty remark, not assigned, step closed (409), unresolved QA Manager (409), repo error cleanup.
    - File: `services/core/service/DeviationWorkflowApproval_test.go`
    - _Requirements: 11, 20.7_

  - [x] 8.5 Write handler tests for approval
    - `httptest`: valid, invalid enum, missing remark, bad UUID, 403/404/409.
    - File: `services/core/web/DeviationWorkflowApproval_test.go`
    - _Requirements: 11, 20.7_

- [x] 9. Step 4: CAPA implementation and effectiveness
  - _Requirements: 12, 13_

  - [x] 9.1 Repo: save CAPA implementation
    - Lock request and step 4 rows; QA assignment (403); guard (409); first save sets step and step-user `IN_PROGRESS`. Plan updates use only `SET implementation_date=?, remark=?, status=? WHERE uuid=? AND deviation_request_id=? AND plan_type IN ('MITIGATION_PLAN','PREPARE_CAPA_PLAN') AND deleted_at IS NULL`; zero rows affected returns 400 and rolls back. Add and update `IMPLEMENT_CAPA_PLAN` rows; `CAPA` attachments; delete attachments by UUID with the 0.6 helper.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 12.2, 12.3, 12.4, 12.5, 12.6, 12.7, 12.8, 12.9, 12.10_

  - [x] 9.2 Repo: effectiveness decision
    - Lock request and step 4 rows; QA assignment; guard; require at least one `IMPLEMENT_CAPA_PLAN` [ASSUMED, R13.5]. YES: `is_capa_effective='YES'`, `effectiveness_remarks`, request `ACCEPTED`, step and step-user `COMPLETED`. NO: request `REJECTED`, step and step-user `REJECTED`. Repeated call returns 409; every later write to a terminal request returns 409.
    - File: `services/core/repo/DeviationWorkflow.go`
    - _Requirements: 13.1, 13.2, 13.3, 13.5, 13.6, 13.7_

  - [x] 9.3 Service: `SaveCapaImplementation`
    - Validate plan statuses, dates, attachment allow-list `CAPA`, upload and cleanup.
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 12.7, 12.8, 12.10_

  - [x] 9.4 Service: `DecideEffectiveness`
    - `ValidateEffectiveness`, attachment allow-list `EFFECTIVENESS`.
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 13.1, 13.2, 13.3, 13.4_

  - [x] 9.5 Web: CAPA and effectiveness handlers
    - `PATCH /:id/capa-implementation` and `PATCH /:id/capa-effectiveness` [ASSUMED route names, OQ 12].
    - File: `services/core/web/DeviationWorkflow.go`
    - _Requirements: 12.2, 13.1, 16.4_

  - [x] 9.6 Write service unit tests for CAPA and effectiveness
    - Table-driven: not QA (403), step closed (409), foreign plan UUID (400), CFT columns untouched (assert the fake receives only the three columns), no implementation plan on decision (400), YES, NO, empty remark, repeat (409).
    - File: `services/core/service/DeviationWorkflowCapa_test.go`
    - _Requirements: 12, 13, 20.7_

  - [x] 9.7 Write handler tests for CAPA and effectiveness
    - `httptest`: valid, invalid enum, bad UUID, 403/404/409, no SQL text.
    - File: `services/core/web/DeviationWorkflowCapa_test.go`
    - _Requirements: 12, 13, 20.7_

  - [ ]* 9.8 Link an implementation record to the plan it implements
    - **[BLOCKED: OQ 9]** Unblocked by the answer on whether a link column is needed (needs a migration, **[APPROVAL REQUIRED]**). Scheduled after 13.10.
    - Files: `services/core/repo/DeviationWorkflow.go`, `model/DeviationActionPlan.go`
    - _Requirements: 12.6, 12.7_

- [x] 10. Detail, list and download
  - _Requirements: 10, 14, 15, 16, 17_

  - [x] 10.1 Model: list row and whitelist
    - `DeviationListRow` and a rebuilt `DeviationRequestModelMap` with qualified aliases (`dr.status`, `p.uuid`, `bu.uuid`, `dr.deviation_request_no`, `cs.step_name`, ...). `pkg/filter` is not changed.
    - File: `model/DeviationRequest.go`
    - _Requirements: 14.8, 14.10_

  - [x] 10.2 Repo: joined list and count
    - Two queries per page: the joined list from the design and the `COUNT(DISTINCT dr.id)` with the same `WHERE`. Visibility predicate (creator, assigned step-user, CFT row) [ASSUMED, OQ 11]. Always `LIMIT`. User columns are names only until 10.14. No numeric ID scanned into a response model.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5, 14.6, 14.8, 14.10, 14.11, 14.12_

  - [x] 10.4 Repo: attachment read for detail
    - `ListActiveByRequestForDetail`: one query, joins the uploader name, excludes soft-deleted rows. Also `CountActiveByTypeTx`.
    - File: `services/core/repo/DeviationAttachment.go`
    - _Requirements: 3.10, 3.13, 10.3, 15.9_

  - [x] 10.3 Repo: detail queries
    - Five queries: request with joins, steps with step-users, CFT members with department and user, action plans with names, attachments (10.4). Grouped in Go by `created_by` and `user_id`. Visibility check returns 404 for anyone else. No attachment bytes read.
    - File: `services/core/repo/DeviationRequest.go`
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 15.1, 15.8, 15.9_

  - [x] 10.5 Converters: model to entity
    - Detail and list conversion; approved date and approved-by derived from the completed approval step [ASSUMED, OQ 10]; current step is the highest `sequence_no`.
    - File: `internal/converter/ModelToEntity.go`
    - _Requirements: 14.2, 14.3, 15.6_

  - [x] 10.6 Converters and response types: entity to API
    - Step-wise response; dates through `pkg/utils` helpers; date-only as a string, timestamps as `{date, time}` [ASSUMED, OQ 15]; empty object and empty array instead of null for steps not started; no numeric ID fields; no `Password` or `SessionToken`.
    - Files: `internal/converter/EntityToApi.go`, `apimodel/core/response.go`
    - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5, 15.6, 15.7, 16.2, 17.1, 17.4, 17.5_

  - [x] 10.7 Service: get and list
    - Session user; visibility returns 404 otherwise; filters bounded.
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 14.4, 14.5, 14.6, 15.8_

  - [x] 10.8 Web: get and list handlers
    - Step-wise detail response; list envelope `{totalRecords, noOfRecordsPerPage, deviationRequest}`; 400 on bad filter JSON.
    - File: `services/core/web/DeviationRequest.go`
    - _Requirements: 14.8, 14.9, 15.1_

  - [x] 10.9 Service: attachment download
    - `DownloadDeviationAttachment`: resolve both UUIDs, check visibility and ownership by request, active only, stream through `FileStorage`. Bucket and key never returned.
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 3.10, 3.13, 16.5_

  - [x] 10.10 Web: download handler
    - `GET /:id/attachments/:attachmentId` with `Content-Disposition`. Replaces the inline base64 in `GET /:id`. **[APPROVAL REQUIRED]** (breaking response change, OQ 6).
    - File: `services/core/web/DeviationRequest.go`
    - _Requirements: 3.10_

  - [x] 10.11 Write converter tests for detail and list
    - Table-driven: empty steps return `{}` and `[]`, zero dates return `""`, a reflection test asserts no numeric ID, `Password` or `SessionToken` key anywhere in the serialized response.
    - File: `internal/converter/DeviationDetail_test.go`
    - _Requirements: 15.7, 16.2, 17.4, 20.7_

  - [x] 10.12 Write service unit tests for read paths
    - Table-driven: visible, not visible (404), download of a soft-deleted or foreign attachment (404), storage error (generic 500).
    - File: `services/core/service/DeviationRequestRead_test.go`
    - _Requirements: 15.8, 3.13, 20.7_

  - [x] 10.13 Write handler tests for read paths
    - `httptest`: detail, list pagination, bad filter JSON, bad UUID, download headers, no bucket or key in any response.
    - File: `services/core/web/DeviationRequestRead_test.go`
    - _Requirements: 14.9, 15.1, 16.4, 20.7_

  - [ ]* 10.14 User UUIDs in list and detail
    - **[BLOCKED: OQ 13]** Unblocked by approval of `users.uuid` (13.5). Adds requested-by, approved-by and responsible-user UUIDs. Scheduled after 13.10.
    - Files: `services/core/repo/DeviationRequest.go`, `internal/converter/EntityToApi.go`
    - _Requirements: 14.1, 16.1, 16.6_

- [x] 11. Checkpoint - Steps 2 to 4 and reads complete
  - Run `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...`, and `go test -race ./services/core/...`. Report actual output. Ensure all tests pass, ask the user if questions arise.

- [x] 12. Notifications
  - _Requirements: 19_

  - [x] 12.1 Service: CFT review email after commit
    - Send `DEVIATION_REQUEST_REVIEW` once per CFT user with that member's own `entity.User` (replace `entity.User{}`), only after the transaction commits, only when `IsEmailSendingEnabled == YES`, never for a Draft. A send error is logged and ignored. No tokens or passwords in the email.
    - File: `services/core/service/DeviationRequest.go`
    - _Requirements: 19.1, 19.2, 19.3, 19.5, 19.6, 19.7_

  - [x] 12.2 Service: `notifyAssigned` helper and constants
    - Define the PQ Head and QA Manager purposes and the helper. They send nothing until templates exist (12.3).
    - File: `services/core/service/DeviationWorkflow.go`
    - _Requirements: 19.4, 19.5_

  - [ ]* 12.3 PQ Head and QA Manager email templates
    - **[BLOCKED: OQ 17]** Unblocked by the approved templates, subjects and escalation rules.
    - File: `services/core/service/Communication.go`
    - _Requirements: 19.4_

  - [x] 12.4 Write service unit tests for notifications
    - Table-driven: email only after repo success, none on Draft, none when disabled, send error does not fail the workflow, each CFT user gets their own data.
    - File: `services/core/service/DeviationNotification_test.go`
    - _Requirements: 19, 20.7_

- [x] 13. Migrations and Casbin scripts
  - All tasks in this group author files only. **Nothing is executed without explicit user approval.** Version numbers are assigned in order after the baseline decision (13.1). The `up/` folder already holds two files numbered `000002`, which `golang-migrate` rejects.
  - _Requirements: 18.10, 18.11_

  - [x] 13.1 Migration baseline decision (gate)
    - **[APPROVAL REQUIRED]** Ask the user: (a) capture the live schema as a baseline migration and resolve the duplicate `000002`, (b) confirm `qms_test` is the reference (OQ 21), (c) which of M1 to M8 get a migration. Request `SHOW CREATE TABLE` output instead of guessing. Do not connect to any database to find out.
    - _Requirements: 18.10_

  - [x]* 13.2 M1: seed one `module_request_sequences` row
    - **[BLOCKED: OQ 2]** Unblocked by the sequence design (single global row, FY reset, per-BU). `INSERT ... SELECT ... WHERE NOT EXISTS`; down deletes the row only when `dev = 0`.
    - Files: `deployments/migrations/up/NNNNNN_seed_dev_sequence.up.sql`, `deployments/migrations/down/NNNNNN_seed_dev_sequence.down.sql`
    - _Requirements: 4.2, 4.7_

  - [x]* 13.3 M2: unique keys on workflow steps and step-users
    - **[BLOCKED: OQ 16]** Unblocked by the migration decision. Include a pre-check for existing duplicates. Fallback if refused: rely on the request-row lock and an existence check before insert.
    - Files: `deployments/migrations/up/NNNNNN_deviation_workflow_unique_keys.up.sql`, `deployments/migrations/down/NNNNNN_deviation_workflow_unique_keys.down.sql`
    - _Requirements: 18.10_

  - [x]* 13.4 M3: nullable `deviation_request_no`
    - **[BLOCKED: OQ 16]** Unblocked by the draft-number decision. Fallback already used in 4.3 (`DRAFT/<uuid>` placeholder).
    - Files: `deployments/migrations/up/NNNNNN_deviation_request_no_nullable.up.sql`, `deployments/migrations/down/NNNNNN_deviation_request_no_nullable.down.sql`
    - _Requirements: 4.4_

  - [x]* 13.5 M4: `users.uuid`
    - **[BLOCKED: OQ 13]** Unblocked by the decision to add the column. Unique, backfilled with `UUID()`. Unblocks 7.6 and 10.14.
    - Files: `deployments/migrations/up/NNNNNN_users_uuid.up.sql`, `deployments/migrations/down/NNNNNN_users_uuid.down.sql`
    - _Requirements: 16.1, 16.6_

  - [x]* 13.6 M5: responsible department and investigation plan type
    - **[BLOCKED: OQ 5 and OQ 8]** Unblocked by the storage decisions. Unblocks 7.13.
    - Files: `deployments/migrations/up/NNNNNN_action_plan_department.up.sql`, `deployments/migrations/down/NNNNNN_action_plan_department.down.sql`
    - _Requirements: 8.3, 8.11_

  - [x]* 13.7 M6: attachment file metadata
    - **[BLOCKED: OQ 6]** Unblocked by the decision on storing `file_name`, `content_type`, `file_size`. Fallback: file name from S3 metadata on download only.
    - Files: `deployments/migrations/up/NNNNNN_deviation_attachment_metadata.up.sql`, `deployments/migrations/down/NNNNNN_deviation_attachment_metadata.down.sql`
    - _Requirements: 3.10_

  - [x] 13.8 M7: indexes
    - Author after reading the existing indexes from the `SHOW CREATE TABLE` output from 13.1. Steps `(deviation_request_id, sequence_no)`, step-users `(assigned_user_id)` and `(deviation_workflow_steps_id)`, CFT members `(user_id)` and `(deviation_request_id)`, action plan `(deviation_request_id, plan_type)`. Describe the `ALTER TABLE` locking risk in the plan.
    - Files: `deployments/migrations/up/NNNNNN_deviation_indexes.up.sql`, `deployments/migrations/down/NNNNNN_deviation_indexes.down.sql`
    - _Requirements: 14.11_

  - [x]* 13.9 M8: Casbin policy rows
    - **[BLOCKED: OQ 22]** Unblocked by the role-to-route access decision. Read the live `casbin_policy` column layout first. The matcher is not changed. Without these rows every deviation route returns 401 while `Access()` is on.
    - Files: `deployments/migrations/up/NNNNNN_deviation_casbin_policy.up.sql`, `deployments/migrations/down/NNNNNN_deviation_casbin_policy.down.sql`
    - _Requirements: 18.2, 18.11_

  - [x] 13.10 Apply the approved migrations
    - **[APPROVAL REQUIRED]** Before running: read the configured DB host and name, confirm it is local or development, check migration status and whether tables exist, and get explicit approval. Never run `migratedown`, `DROP`, `TRUNCATE` on a shared database. After running, verify tables, columns, indexes, constraints and the migration version and report the actual output. If not approved, report PENDING.
    - _Requirements: 18.10, 18.11_

- [x] 14. Integration and concurrency tests
  - **[APPROVAL REQUIRED]** for the whole group: every task needs a dedicated test database and test Redis from environment variables, never the dev database in `config.yaml`. Without it, report the gap and do not claim the tests passed.
  - _Requirements: 20.7, 20.8_

  - [x] 14.1 Integration test harness
    - `//go:build integration`; connect from environment variables; unique UUID-named data per test; cleanup; refuse to run if the database name matches the dev name.
    - File: `services/core/repo/deviationIntegrationHelpers_test.go`
    - _Requirements: 20.7_

  - [x] 14.2 Integration tests: submit
    - Rollback leaves `dev` unchanged, number format and uniqueness, CFT selection and dedupe SQL, no CFT rolls back, soft-deleted users excluded, product part/serial fill and non-overwrite, Draft never writes `products`.
    - File: `services/core/repo/DeviationRequestSubmit_integration_test.go`
    - _Requirements: 1.10, 2, 4, 5_

  - [x] 14.3 Integration tests: patch and attachments
    - Plant/BU lock, second submit 409, foreign attachment UUID, limits after deletions, `ErrNoRows` to 404, duplicate to 409.
    - File: `services/core/repo/DeviationRequestPatch_integration_test.go`
    - _Requirements: 6, 20.12_

  - [x] 14.4 Integration tests: workflow steps
    - Assessment save and submit, HIGH risk needs mitigation, approval YES/NO, CAPA update touches only three columns, effectiveness, soft-delete marker fits `char(36)`, one member cannot change another's rows.
    - File: `services/core/repo/DeviationWorkflow_integration_test.go`
    - _Requirements: 7, 8, 9.9, 11, 12.6, 13_

  - [x] 14.5 Integration tests: list and detail
    - Query count independent of member count (counting wrapper), visibility predicate, no numeric IDs in the result, pagination bound.
    - File: `services/core/repo/DeviationRequestRead_integration_test.go`
    - _Requirements: 10.4, 14.11, 15.9_

  - [x] 14.6 Concurrency test: step closure
    - N goroutines (for example 8) submit the final assessment for N members. Assert exactly one closing transaction, exactly one step 3 row, every member's data kept. Run `go test -race -tags=integration ./services/core/repo/...`.
    - File: `services/core/repo/DeviationWorkflowConcurrency_integration_test.go`
    - _Requirements: 9.6, 9.7, 20.8_

  - [x] 14.7 Concurrency test: sequence numbers
    - N goroutines submit requests. Assert distinct numbers, `dev` advanced by exactly the number of successes, no gap. Run with `-race`.
    - File: `services/core/repo/DeviationRequestConcurrency_integration_test.go`
    - _Requirements: 4.5, 20.8_

  - [ ]* 14.8 Migration up then down test
    - **[BLOCKED: OQ 16]** Depends on the approved migrations (13.10). Apply `up` then `down` on an empty test database only.
    - File: `services/core/repo/DeviationMigration_integration_test.go`
    - _Requirements: 18.10_

- [ ] 15. Routing and wiring
  - _Requirements: 20.5_

  - [x] 15.1 Register routes
    - Add the Step 2 to 4, action plan and download routes above the marker in `registry.go`. Do not enable, disable or bypass `Access()` and do not change CORS.
    - File: `services/core/web/registry.go`
    - _Requirements: 7.1, 8.1, 11.1, 12.2, 13.1, 18.2_

  - [-] 15.2 Write route registration test
    - `httptest` against the registered engine with fake services: every new route resolves, wrong method returns 404/405, no route changes the existing five.
    - File: `services/core/web/registry_test.go`
    - _Requirements: 20.7_

  - [x] 15.3 Add Wire providers
    - Constructors and `wire.Bind` for `DeviationWorkflowRepoImpl` and `DeviationWorkflowServiceImpl`; inject `FileStorage`, bucket resolver and limits. Keep the marker last.
    - File: `services/core/app/wire.go`
    - _Requirements: 20.5_

  - [-] 15.4 Run `wire`
    - **[APPROVAL REQUIRED]** `cd services/core/app && wire`. If `wire` is not installed, say so; never hand-edit `wire_gen.go`. Then run `go build ./...`.
    - File: `services/core/app/wire_gen.go` (generated)
    - _Requirements: 20.5_

- [ ] 16. Documentation and Postman
  - _Requirements: 20.11_

  - [~] 16.1 Update the README
    - New routes with method, full path, auth requirement, request fields, response example and error codes. State the access level and the Casbin rows still pending approval.
    - File: `README.md`
    - _Requirements: 20.11_

  - [~] 16.2 Create the Postman collection and environment
    - Run order without manual IDs, status and envelope tests, 400/403/404/409 cases, final 404 after delete. Variables `base_url`, `auth_token` (empty), `record_uuid`. Token in the `token` header. Validate both files with a JSON parser.
    - Files: `postman/Deviation_Workflow.postman_collection.json`, `postman/Deviation_Workflow.postman_environment.json`
    - _Requirements: 20.11_

- [~] 17. Final checkpoint - Verification and report
  - Run in order and report actual output: `gofmt -l <touched files>` (must be empty), `go build ./...`, `go vet ./...`, `go test ./...`, `go test -race ./services/core/...`. Run `go test -race -tags=integration ./services/core/repo/...` only when an approved test database exists.
  - State any command that could not run (missing `wire`, no test database, no approval) and mark the related tasks BLOCKED or PENDING. Report packages with no tests. Never skip or weaken a test to get green.
  - Final report: which baseline case applied (0.1), files changed (only the three new production files plus extensions), migrations and Casbin rows pending approval, unanswered open questions that still block tasks, and `git status` confirming only intended files changed.
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked `*` are optional because an unanswered open question blocks them. Test tasks are not marked optional here because `testing-guidelines.md` requires tests for new logic, endpoints and bug fixes. This differs from the generic workflow default.
- Blocked tasks and what unblocks them:

| Task | Blocked by | Unblocked by |
|---|---|---|
| 3.5 | OQ 23 | Decision on allow-list narrowing and 100 MB `MaxUploadSizeBytes` |
| 4.11 | OQ 1 | Confirmed BU code values and unmapped-BU behavior |
| 7.6, 10.14 | OQ 13 | Approval of `users.uuid` (13.5) |
| 7.13 | OQ 5, OQ 8 | Storage decisions for Investigation/RCA and department (13.6) |
| 9.8 | OQ 9 | Decision on an implementation-to-plan link |
| 12.3 | OQ 17 | Approved notification templates and escalation rules |
| 13.2 | OQ 2 | Sequence row design |
| 13.3, 13.4, 14.8 | OQ 16 | Baseline and migration decision |
| 13.6 | OQ 5, OQ 8 | As 7.13 |
| 13.7 | OQ 6 | Decision on storing file metadata |
| 13.9 | OQ 22 | Role-to-route access decision |

- Design defaults used without confirmation (marked [ASSUMED]): OQ 3 (CFT selection), OQ 4 (PQ Head and QA Manager resolution, placeholder only), OQ 7 (attachment categories, `IMMEDIATE_ACTION` is weak), OQ 10 (derived approval date), OQ 11 (visibility, 404), OQ 12 (route names), OQ 15 (date shape), OQ 19 (financial year), OQ 24 (object retention), OQ 25 (no plant/BU exception). Open question 18 (audit log) has no design, so no task exists for `deviation_requests_logs`. Open question 20 (resubmission after rejection) is not implemented.
- Design adjustment: the pure plant/BU, submission and product-fill predicates live in `entity/DeviationRequest.go` so `repo` can call them. `GuardPlantBU` in `service/DeviationWorkflow.go` wraps the entity predicate. No new files are added by this.
- Tasks 7.6, 7.13, 9.8 and 10.14 appear in their feature group but are scheduled after 13.10 in the dependency graph.
- Task 0.5 has a transitional inline plant/BU comparison that 5.2 replaces with the entity predicate.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["0.1"] },
    { "id": 1, "tasks": ["0.2", "0.6"] },
    { "id": 2, "tasks": ["0.3"] },
    { "id": 3, "tasks": ["0.4", "0.5"] },
    { "id": 4, "tasks": ["0.7"] },
    { "id": 5, "tasks": ["0.8", "0.9", "0.11"] },
    { "id": 6, "tasks": ["0.10"] },
    { "id": 7, "tasks": ["1"] },
    { "id": 8, "tasks": ["2.1", "2.2", "2.5"] },
    { "id": 9, "tasks": ["2.3", "2.4", "2.6", "2.9", "3.1", "3.2"] },
    { "id": 10, "tasks": ["2.7", "2.8", "2.10", "2.11", "2.12", "2.13", "2.14", "2.15", "3.3", "3.4", "4.1"] },
    { "id": 11, "tasks": ["2.16", "3.5", "4.2", "4.11"] },
    { "id": 12, "tasks": ["4.3"] },
    { "id": 13, "tasks": ["4.4"] },
    { "id": 14, "tasks": ["4.5"] },
    { "id": 15, "tasks": ["4.6", "5.1"] },
    { "id": 16, "tasks": ["4.7", "4.8", "4.9", "5.2"] },
    { "id": 17, "tasks": ["4.10", "5.3", "5.4"] },
    { "id": 18, "tasks": ["5.5", "5.7"] },
    { "id": 19, "tasks": ["5.6", "5.8"] },
    { "id": 20, "tasks": ["5.9"] },
    { "id": 21, "tasks": ["6"] },
    { "id": 22, "tasks": ["7.1"] },
    { "id": 23, "tasks": ["7.2"] },
    { "id": 24, "tasks": ["7.3"] },
    { "id": 25, "tasks": ["7.4"] },
    { "id": 26, "tasks": ["7.5", "7.7"] },
    { "id": 27, "tasks": ["7.8", "7.10", "8.1"] },
    { "id": 28, "tasks": ["7.9", "7.11", "8.2", "9.1"] },
    { "id": 29, "tasks": ["7.12", "8.3", "8.4", "9.2", "9.3"] },
    { "id": 30, "tasks": ["8.5", "9.4"] },
    { "id": 31, "tasks": ["9.5", "9.6"] },
    { "id": 32, "tasks": ["9.7"] },
    { "id": 33, "tasks": ["10.1"] },
    { "id": 34, "tasks": ["10.2", "10.4"] },
    { "id": 35, "tasks": ["10.3"] },
    { "id": 36, "tasks": ["10.5", "10.6"] },
    { "id": 37, "tasks": ["10.7", "10.11"] },
    { "id": 38, "tasks": ["10.8", "10.9"] },
    { "id": 39, "tasks": ["10.10", "10.12"] },
    { "id": 40, "tasks": ["10.13"] },
    { "id": 41, "tasks": ["11"] },
    { "id": 42, "tasks": ["12.1", "12.2"] },
    { "id": 43, "tasks": ["12.3", "12.4"] },
    { "id": 44, "tasks": ["13.1"] },
    { "id": 45, "tasks": ["13.2", "13.3", "13.4", "13.5", "13.6", "13.7", "13.8", "13.9"] },
    { "id": 46, "tasks": ["13.10"] },
    { "id": 47, "tasks": ["7.6", "10.14"] },
    { "id": 48, "tasks": ["7.13"] },
    { "id": 49, "tasks": ["9.8"] },
    { "id": 50, "tasks": ["14.1"] },
    { "id": 51, "tasks": ["14.2", "14.3", "14.4", "14.5", "14.6", "14.7", "14.8"] },
    { "id": 52, "tasks": ["15.1", "15.3"] },
    { "id": 53, "tasks": ["15.2", "15.4"] },
    { "id": 54, "tasks": ["16.1", "16.2"] },
    { "id": 55, "tasks": ["17"] }
  ]
}
```
