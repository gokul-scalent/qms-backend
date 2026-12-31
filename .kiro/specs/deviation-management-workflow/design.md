# Design Document: Deviation Management Workflow

## Overview

This design completes the Deviation / Non-Conformance (NC) module in the `core` service. It adds submission, the CFT assessment step, approval, CAPA implementation and effectiveness, a step-wise detail response and a joined list. It extends the existing `DeviationRequest` code and adds no framework, dependency or service.

Rules for reading this document:

- **ASSUMED** marks a default chosen only so the design is implementable. It is not a business rule. Each one names the open question (OQ, numbered as in `requirements.md`) that must confirm it.
- **PENDING APPROVAL** marks a migration, Casbin row or contract change that must not be applied before the user approves it.
- No production code is written here. Signatures are illustrative.

### Baseline check (read before implementing)

The task brief describes recent changes: `PATCH /:id` accepting JSON or multipart, pointer fields in `UpdateDeviationRequestRequest`, the plant/BU lock under `SELECT ... FOR UPDATE` in `repo.PartialUpdateDeviationRequestWithAttachments`, `softDeleteDeviationAttachmentsTx` with `deleteAttachmentUUIDs`, and the shared `uploadAttachments` helper. **None of these exist in the checked-out tree** (`feat/deviation-request` at `cf81905`). A `grep` for those names finds nothing, and no local or remote branch contains `PartialUpdateDeviationRequestWithAttachments`. What the tree contains:

| Area | Actual state in the tree |
|---|---|
| `web/DeviationRequest.go` | Numeric `strconv.Atoi` path IDs. PATCH decodes JSON only. Create returns no UUID. List ignores `json.Unmarshal` errors. |
| `apimodel/core/request.go` | `UpdateDeviationRequestRequest` uses value fields, `PlantID/BuID/ProductID` are `int`. Create has `SupplierName`, `ValidityTill`, `AffectedProcess` as values. |
| `repo/DeviationRequest.go` | Insert and update still use the five dropped columns. `PartialUpdateDeviationRequest` skips zero values, has no lock and no status check. `GetDeviationRequestbyID` maps every error to 404. List is `SELECT *` over a wrapped subquery. |
| `service/DeviationRequest.go` | `CreateDeviationRequestWithAttachments`, `cleanupObjects`, `readAttachment` exist. Upload logic is inline, not a reusable `uploadAttachments`. |
| `repo/DeviationAttachment.go` | `insertDeviationAttachmentTx` and `ListActiveByDeviationRequestID` exist. There is no soft-delete helper. |

**Design position:** the design is written against the behavior the brief describes, because Requirements 6 and 20 depend on it. Implementation task 0 is to confirm the branch that contains those changes and rebase on it. If it cannot be found, those pieces are built as part of this feature using the shapes below (nothing else in the design changes). The report must state which case applied.

## Architecture

Request flow stays `web -> service -> repo -> MySQL`. Types stay `apimodel <-> entity <-> model`, converted only in `internal/converter`.

```mermaid
flowchart LR
  subgraph web
    H1[DeviationRequest.go<br/>create, patch, get, list, delete]
    H2[DeviationWorkflow.go NEW<br/>assessment, plans, approval, capa, download]
  end
  subgraph service
    S1[DeviationRequestServiceImpl<br/>existing, extended]
    S2[DeviationWorkflowServiceImpl NEW]
    R[rules: pure functions<br/>in service/DeviationWorkflow.go]
  end
  subgraph repo
    P1[DeviationRequestRepoImpl<br/>existing, extended]
    P2[DeviationWorkflowRepoImpl NEW<br/>one tx method per use case]
    P3[DeviationAttachmentRepoImpl<br/>existing, extended]
  end
  H1-->S1-->P1
  H1-->S1-->P3
  H2-->S2-->P2
  S2-->P3
  S1-->R
  S2-->R
  S1-.shared helper.->U[uploadAttachments]
  S2-.shared helper.->U
  U-->FS[(FileStorage / S3)]
  P1-->DB[(MySQL)]
  P2-->DB
  P3-->DB
```

### Design decisions

| Decision | Rationale | Alternative rejected |
|---|---|---|
| Two services: extend `DeviationRequestService` for Step 1 (create, update, submit, get, list, delete); add `DeviationWorkflowService` for Steps 2 to 4. | Keeps the existing interface from growing by 15 methods. Mirrors `structure.md` (one service per domain concern). | One large service. |
| One new repo, `DeviationWorkflowRepoImpl`, owns every multi-table transaction of Steps 2 to 4. The existing per-table repos keep their simple methods. | `database-guidelines.md`: a transaction lives inside one repo method. The step, step-user, CFT, action plan, attachment and request rows change together. | Services composing transactions across per-table repos (needs `*sqlx.Tx` leaking through interfaces). |
| Submission is one shared repo function used by `POST` (status `SUBMITTED`) and `PATCH` (`DRAFT -> SUBMITTED`). | One code path for number generation, CFT selection and step creation (Requirements 1, 4, 5, 6.8). | Two copies of the flow. |
| Authorization of step actions is by assignment rows (`deviation_workflow_steps_users`, `deviation_cft_members`), not by role string. Roles gate routes through Casbin only. | Roles are not plant-scoped (OQ4). Assignment is the only per-request truth. Satisfies R18.1, 18.2. | Role checks in services. |
| Pure rules (transition guard, number format, completeness, attachment limits, closure predicate) are plain functions. | Unit and property testable without a database. | Logic inside SQL methods. |

### Workflow state

```mermaid
stateDiagram-v2
  [*] --> DRAFT: POST status=DRAFT
  DRAFT --> SUBMITTED: submit (step 1 COMPLETED, step 2 PENDING)
  [*] --> SUBMITTED: POST status=SUBMITTED
  SUBMITTED --> SUBMITTED: all CFT submitted (step 3 PENDING)
  SUBMITTED --> SUBMITTED: approved YES (step 4 PENDING)
  SUBMITTED --> REJECTED: approved NO (step 3 REJECTED)
  SUBMITTED --> ACCEPTED: CAPA effective YES (step 4 COMPLETED)
  SUBMITTED --> REJECTED: CAPA effective NO (step 4 REJECTED)
  ACCEPTED --> [*]
  REJECTED --> [*]
```

Step status per step: `PENDING -> IN_PROGRESS -> COMPLETED | REJECTED`. `COMPLETED` and `REJECTED` are terminal (R18.6). Resubmission after rejection is not designed (OQ20).

### Locking and transactions

Every multi-table write uses `BeginTxx`, `defer tx.Rollback()`, `Commit`. **Lock order is fixed for every path: request row, then workflow step row, then step-user rows, then everything else.** A single order removes lock cycles between the submit, CFT, approval, CAPA and PATCH paths.

| Operation | Locks taken (in order) |
|---|---|
| Submit (POST or PATCH to SUBMITTED) | request row (PATCH only, `FOR UPDATE`, existing), sequence row `FOR UPDATE` |
| CFT save / final submit / plan write | request row, `FEASIBILITY_RISK_ASSESSMENT` step row, own step-user row |
| Approval decision | request row, `DEVIATION_APPROVAL` step row |
| CAPA save / effectiveness | request row, `CAPA_IMPLEMENTATION` step row |

Deadlock (MySQL 1213) and lock wait timeout (1205): the repo retries the whole transaction once, then returns 409 with a generic message. Retry count of 1 is a design choice, not a requirement.

### Submission sequence

```mermaid
sequenceDiagram
  participant C as Client
  participant H as web handler
  participant S as DeviationRequestService
  participant R as repo (one tx)
  participant FS as FileStorage
  C->>H: POST/PATCH status=SUBMITTED (+files)
  H->>S: entity + AttachmentInput[] (UUID refs)
  S->>S: validate fields, attachments (pure)
  S->>FS: upload objects (uploadAttachments)
  S->>R: SubmitInTx(plan)
  R->>R: BEGIN; resolve plant/BU/product by UUID; check pairs
  R->>R: lock request row (PATCH) and re-check status, plant/BU
  R->>R: lock sequence row, dev+1 in Go, build number
  R->>R: insert/update request, attachments, fill product part/serial if empty
  R->>R: select CFT, bulk insert cft rows, steps 1 and 2, step-users
  R->>R: UPDATE sequence dev; COMMIT
  R-->>S: uuid, number, cft user ids
  S-->>H: ok
  S-)S: after commit: send review emails (errors logged only)
  Note over S,FS: on any repo error: cleanupObjects(uploaded keys)
```

## Components and Interfaces

New files are named explicitly. Everything else extends an existing file.

| Layer | File | Change |
|---|---|---|
| web | `services/core/web/DeviationRequest.go` | **Extend.** UUID path params; `PATCH` and `POST` unchanged in content type handling; detail returns the step-wise response; list returns 400 on bad JSON; add attachment download handler. |
| web | `services/core/web/deviationMultipart.go` | **Extend.** Split into a generic `parseMultipartFiles(c)` (files, `attachmentTypes`, `actionPlanUuids`) plus a per-handler decode of `data`. `actionPlanIds` (int) becomes `actionPlanUuids` (UUID strings). |
| web | `services/core/web/DeviationWorkflow.go` | **NEW.** Handlers for Steps 2 to 4 and action plans. |
| web | `services/core/web/registry.go` | Add service field `DeviationWorkflowService` to `CoreHandlerRegistryOptions`; routes above the marker. |
| service | `services/core/service/DeviationRequest.go` | **Extend.** Submission orchestration, session user, notifications after commit. Replace inline upload with `uploadAttachments`. |
| service | `services/core/service/DeviationWorkflow.go` | **NEW.** `DeviationWorkflowServiceImpl` and the pure rule functions. |
| service | `services/core/service/DeviationAttachmentValidator.go`, `DeviationAttachmentTypes.go` | **Extend** `ValidateDeviationAttachments` and `DeviationAttachmentLimits` (per-category count, extension allow-list, existing counts). No second validator. |
| service | `services/core/service/service.go`, `repo.go` | Add `DeviationWorkflowService`, `DeviationWorkflowRepo` interfaces above the marker; extend `DeviationRequestRepo`. |
| repo | `services/core/repo/DeviationRequest.go` | **Extend.** Remove the five dropped columns, explicit column lists, UUID lookups, joined list, step-wise detail reads, shared `submitInTx`. |
| repo | `services/core/repo/DeviationWorkflow.go` | **NEW.** `DeviationWorkflowRepoImpl` with transactional use-case methods. |
| repo | `services/core/repo/DeviationAttachment.go` | **Extend.** `softDeleteDeviationAttachmentsTx` (exists per brief), `CountActiveByTypeTx`, `ListActiveByRequestForDetail` (one query, joins uploader). |
| model / entity / apimodel | existing files | Extend (see Data Models). |
| converter | `internal/converter/*.go` | Extend. |
| utils | `pkg/utils/date.go` | **Extend** with `FormatDateIST`, `FormatTimeIST`, `FinancialYearIST`. Keep `ConvertDBDateTimeToHumanReadableIST` unchanged (other modules use it). |
| constants | `entity/commonConstants/constants.go` | Add role codes, status, step, plan-type, attachment-type constants. Add BU code map (OQ1). |
| app | `services/core/app/wire.go` | Providers and `wire.Bind` for the two new types; run `wire`. |
| migrations | `deployments/migrations/{up,down}/` | **PENDING APPROVAL**, see Schema gaps. |
| tests | `*_test.go` beside code, `repo/DeviationWorkflow_integration_test.go` (`//go:build integration`) | New. |
| docs | `README.md`, `postman/Deviation_Workflow.postman_collection.json` and `.postman_environment.json` | Update / new. |

### Service interfaces (illustrative)

```go
// service/service.go (additions above the marker)
type DeviationRequestService interface {
    // existing methods keep their names; ID parameters become UUID strings
    CreateDeviationRequest(ctx, e entity.DeviationRequest, files []entity.AttachmentInput) (uuid string, errors.Response)
    PartialUpdateDeviationRequest(ctx, uuid string, p entity.DeviationRequestPatch, files []entity.AttachmentInput, deleteAttachmentUUIDs []string) errors.Response
    GetDeviationRequestbyUUID(ctx, uuid string) (entity.DeviationDetail, errors.Response)
    ListDeviationRequest(ctx, filter *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response)
    DeleteDeviationRequest(ctx, uuid string) errors.Response
    DownloadDeviationAttachment(ctx, requestUUID, attachmentUUID string) (entity.FileDownload, errors.Response)
}

type DeviationWorkflowService interface {
    SaveAssessment(ctx, reqUUID string, a entity.CftAssessment, files []entity.AttachmentInput, submit bool) errors.Response
    AddActionPlan(ctx, reqUUID string, p entity.ActionPlanInput, files []entity.AttachmentInput) (planUUID string, errors.Response)
    UpdateActionPlan(ctx, reqUUID, planUUID string, p entity.ActionPlanPatch) errors.Response
    DeleteActionPlan(ctx, reqUUID, planUUID string) errors.Response
    DecideApproval(ctx, reqUUID string, d entity.ApprovalDecision, files []entity.AttachmentInput) errors.Response
    SaveCapaImplementation(ctx, reqUUID string, in entity.CapaImplementation, files []entity.AttachmentInput, deleteAttachmentUUIDs []string) errors.Response
    DecideEffectiveness(ctx, reqUUID string, d entity.EffectivenessDecision, files []entity.AttachmentInput) errors.Response
}
```

`DeviationWorkflowRepo` has one method per service method, each opening its own transaction and receiving the already validated and uploaded input plus the `actingUserID` taken from the session. The service never passes a `*sqlx.Tx`.

### Pure rules (service/DeviationWorkflow.go)

| Function | Purpose | Requirement |
|---|---|---|
| `FormatDeviationRequestNo(buCode string, fy, seq int) string` | `DEV/{BU}/FY{FY}/{SEQ}`, `%03d` | 4.1 |
| `FinancialYearIST(t time.Time) int` | Two-digit FY label (ASSUMED: April to March, label = year in which the FY ends, evaluated in Asia/Kolkata; OQ19) | 4 |
| `(entity.DeviationRequest).SubmissionErrors(drawingCount int) []FieldError` | Missing or invalid required fields at submit; shared by service and repo (re-check on the locked row) | 1.4, 1.5, 2.3 |
| `GuardStepWrite(reqStatus, stepStatus, userStatus string) errors.Response` | 409 if request is `ACCEPTED`/`REJECTED`, or step or user record is `COMPLETED`/`REJECTED`, or step not `PENDING`/`IN_PROGRESS` | 18.4 to 18.7, 7.3, 11.3, 12.4, 13.7 |
| `GuardPlantBU(reqStatus, storedPlantUUID, storedBUUUID string, newPlant, newBU *string) errors.Response` | 400 if status is not `DRAFT` and a value differs; same value is a no-op | 6.10 to 6.13, 18.13 |
| `StepShouldClose(userStatuses []string) bool` | True iff the list is non-empty and every status is `COMPLETED` | 9.3 |
| `ValidateAssessment(a)`, `ValidateApproval(d)`, `ValidateEffectiveness(d)`, `ValidateActionPlan(p, today)` | Enum, required remark and date checks | 7, 8, 11, 12, 13 |
| `DedupeCFT(rows []CftCandidate) []CftCandidate` | One row per user (ASSUMED: lowest `department_id`; OQ3) | 5.5 |

## Data Models

### Public identifiers

All path parameters and body references are UUIDs resolved in the repo (`SELECT id FROM plants WHERE uuid=? AND deleted_at IS NULL`). Plants, business units, products, departments and action plans already have `uuid`. `users` has none (OQ13): the design assumes `users.uuid` is added (PENDING APPROVAL, M4). Until it is, user references in responses carry the name only and request bodies cannot reference users by UUID (blocks R8 and R12 user pickers). CFT members, workflow steps and step-users are only returned nested, with no UUID.

### API models (`apimodel/core`)

Optional fields are pointers. Required fields stay values with `binding:"required"`. Update structs use pointers for every field; nil means not sent (R6.14). A sent empty value for a required column fails validation with 400 (R6.15), enforced in the service, not through `binding`.

```go
type DeviationRequest struct {                 // create (JSON or multipart "data")
    Type, Description, Criticality, AffectedQuantity, RequiredCondition,
    ActualDeviation, ReasonForRequest, PotentialImpact, ReferenceComment string
    PlantUUID, BuUUID, ProductUUID string        // required, uuid format
    PartNo, SerialNo           *string          // fill empty product fields (R2)
    SupplierName, AffectedProcess *string       // optional
    ValidityTill               *string          // optional date "2006-01-02"
    Status                     string           // oneof=DRAFT SUBMITTED
}
type UpdateDeviationRequestRequest struct { /* same names, all pointers, no Status-only forced */ }

type CftAssessmentRequest struct {
    IsRequestFeasible *string `binding:"omitempty,oneof=YES NO"`
    FeasibilityRemark *string
    RiskStatus        *string `binding:"omitempty,oneof=HIGH LOW"`
    IsValidationRequired *string `binding:"omitempty,oneof=YES NO"`
    ValidationRemark  *string
    Submit            bool                       // false = save (IN_PROGRESS), true = final submit
}
type ActionPlanRequest struct {
    PlanType string                              // MITIGATION_PLAN | PREPARE_CAPA_PLAN (investigation: OQ5)
    RootCause, ActionPlan string
    ResponsibleUserUUID, ResponsibleDepartmentUUID string
    TargetDate string                            // "2006-01-02"
}
type ApprovalRequest      struct { IsRequestApproved string; Remark string }
type CapaImplementationRequest struct {
    PlanUpdates []PlanImplementationUpdate       // {PlanUUID, ImplementationDate*, Remark*, Status*}
    ImplementationPlans []ActionPlanRequest       // new IMPLEMENT_CAPA_PLAN rows, with ImplementationDate, Status, Remark
    DeleteAttachmentUUIDs []string
}
type EffectivenessRequest struct { IsCapaEffective string; Remark string }
```

Responses never expose a numeric ID. Date fields are strings produced by the date helpers.

### Detail response (step-wise)

```json
{
  "uuid": "…", "deviationRequestNo": "DEV/…", "status": "SUBMITTED",
  "workflow": { "currentStep": "FEASIBILITY_RISK_ASSESSMENT",
    "steps": [ { "name": "DEVIATION_REQUEST", "sequenceNo": 1, "status": "COMPLETED",
                 "startedAt": {"date":"26 Dec 2026","time":"04:30 PM"}, "completedAt": {…},
                 "users": [ {"name":"…","status":"COMPLETED"} ] } ] },
  "step1": { "details": {…}, "plant": {"uuid","name"}, "businessUnit": {…},
             "product": {"uuid","name","partNo","serialNo"}, "initiator": {"name"},
             "attachments": [ {"uuid","category","uploadedBy","uploadedAt","downloadPath"} ],
             "cftMembers": [ {"name","department":{"uuid","name"}} ] },
  "step2": { "members": [ { "name","department","status",
              "assessment": {"isRequestFeasible","feasibilityRemark","riskStatus","isValidationRequired","validationRemark"},
              "feasibilityAttachments": [], "validationAttachments": [],
              "mitigationPlans": [], "investigations": [], "capaPlans": [] } ] },
  "step3": { "status","isRequestApproved","remark","approvedBy","approvedAt","attachments": [] },
  "step4": { "status","plans": [], "implementationPlans": [], "isCapaEffective","remark","qaManager","attachments": [] }
}
```

Steps not started return `{}` for objects and `[]` for arrays, never null (R15.7). Step 3 repeats the CFT data by reference to `step2.members` (the client reads one place); the PQ Head still receives it in one response (R10).

Date shape (OQ15, ASSUMED): date-only fields are a string `"26 Dec 2026"`; event timestamps are an object `{"date","time"}` with `"04:30 PM"`. Null or zero gives `""` (R17.4). Formatting happens in the converter through `pkg/utils/date.go` only.

### Entities (`entity`)

- `DeviationRequest`: remove `IsRequestFeasible`, `FeasibilityRemark`, `RiskStatus`, `InvestigationRemark`, `CapaRemark`. `SupplierName`, `AffectedProcess` become `*string`, `ValidityTill` becomes `*time.Time` (NULL when omitted, R1.13). Add `PartNo`, `SerialNo` (input only), `PlantUUID`, `BuUUID`, `ProductUUID` carried for resolution.
- New `DeviationRequestPatch` (all pointer fields), `DeviationDetail`, `DeviationListItem`, `CftAssessment`, `ActionPlanInput`, `ActionPlanPatch`, `ApprovalDecision`, `EffectivenessDecision`, `CapaImplementation`. Placed in the existing `entity/DeviationRequest.go` and `entity/DeviationActionPlan.go`, no new entity files.
- `AttachmentInput.ActionPlanID int` becomes `ActionPlanUUID string`.

### Model (`model`)

`model.DeviationRequest`: drop the five fields. The existing `SELECT *` queries become explicit column lists, because the live table has no such columns and a `*` scan into a struct with missing columns fails otherwise. `DeviationRequestModelMap` is rebuilt for the list (see Listing). A `DeviationListRow` model holds the joined row.

### Attachment categories

| Category (client) | `attachment_type` | Route | Status |
|---|---|---|---|
| Specification/Drawing Reference | `DRAWING` | create, patch | ASSUMED per OQ7 |
| Reference Documents | `REF_DOCUMENT` | create, patch | ASSUMED per OQ7 |
| Reference Attachment | `IMMEDIATE_ACTION` | create, patch | **ASSUMED, weak**: only unused enum value (OQ7) |
| Feasibility | `FEASIBILITY` | assessment | ASSUMED |
| Validation | `RISK` | assessment | ASSUMED |
| Approval | `APPROVAL` | approval | per R11.5 |
| CAPA | `CAPA` | capa-implementation | per R12.8 |
| Effectiveness | `EFFECTIVENESS` | effectiveness | per R13.2 |

The client sends `attachmentTypes` (DB enum values). Each route has its own allow-list, so a client cannot upload `APPROVAL` through the create route. Per-member attribution uses `created_by`.

### Schema gaps and migrations (PENDING APPROVAL)

Nothing below is applied until the user approves it. The live DB is the reference (OQ21). Existing `deployments/migrations/up` already has **two files numbered `000002`**; `golang-migrate` rejects duplicate versions, and `schema_migrations` holds `1798540757`. A baseline decision (OQ16) comes first. Proposed new files continue at `000003` only after that.

| ID | Change | Needed for | Blocked by |
|---|---|---|---|
| M1 | Seed one row in `module_request_sequences` (`INSERT ... SELECT ... WHERE NOT EXISTS`) | R4.2, 4.7 | OQ2 |
| M2 | Unique keys `(deviation_request_id, step_name)` and `(deviation_workflow_steps_id, assigned_user_id)`. Pre-check for existing duplicates. | R18.10 | OQ16 |
| M3 | `deviation_requests.deviation_request_no` nullable (drafts have no number; UNIQUE allows many NULLs) | R4.4 | OQ16 |
| M4 | `users.uuid char(36)` unique, backfilled with `UUID()` | R14, 16 | OQ13 |
| M5 | `deviation_action_plan.responsible_department_id` FK; optional new `plan_type` value for investigation | R8.3, 8.11 | OQ5, OQ8 |
| M6 | `deviation_attachments.file_name`, `content_type`, `file_size` (nullable) | R3.10 | OQ6 |
| M7 | Indexes: steps `(deviation_request_id, sequence_no)`, step-users `(assigned_user_id)`, `(deviation_workflow_steps_id)`, cft members `(user_id)`, `(deviation_request_id)`, action plan `(deviation_request_id, plan_type)`. Check `SHOW CREATE TABLE` first, confirm with `EXPLAIN`. | R14.11 | none |
| M8 | Casbin rows (see Authorization) | R18.11 | OQ22 |

Fallbacks if not approved: M3 -> store `DRAFT/<uuid>` as placeholder number and render `""` for it (ASSUMED; changes only converter and one constant). M2 -> enforce the same rule by locking the request row first (already the lock order) and checking existence before insert. M6 -> `fileName` is `""` in the detail and returned only by the download endpoint from S3 metadata. Each migration has a one-line purpose comment and a down script that reverses it. M1's down deletes the row only when `dev = 0`.

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Reflection step: the draft and submit field checks are merged into one completeness check. Product fill and pointer semantics stay separate because they test different functions. All enum and remark validators form one check. Criteria that need a database (CFT SQL, visibility, query counts, workflow rows) are not properties; they are integration examples in the Testing Strategy.

### Property 1: Request number round trip

*For any* non-empty BU code, two-digit financial year and sequence `n >= 1`, parsing `FormatDeviationRequestNo(bu, fy, n)` returns the same three values, the string matches `DEV/{bu}/FY{fy}/{seq}`, and `{seq}` has at least three digits (zero-padded below 100).

**Validates: Requirements 4.1**

### Property 2: Sequence is gapless, unique and unchanged on failure

*For any* sequence of submission attempts against a fake counter, with a failure injected at any step of any attempt, the numbers of the successful attempts are pairwise distinct and consecutive starting at `last+1`, and a failed attempt leaves the counter equal to its value before the attempt.

**Validates: Requirements 1.10, 4.2, 4.3, 4.5**

### Property 3: Financial year follows the IST date

*For any* instant, `FinancialYearIST` depends only on the Asia/Kolkata calendar date, is non-decreasing in the instant, and changes value exactly at 00:00 IST on 1 April (ASSUMED rule, OQ19).

**Validates: Requirements 4.1**

### Property 4: Submission completeness

*For any* deviation request value and drawing-attachment count, `SubmissionErrors` reports exactly the required fields that are empty or invalid (including empty part and serial number with no product fallback) and reports the missing drawing when the count is zero; a request with no errors is accepted.

**Validates: Requirements 1.4, 1.5, 2.3**

### Property 5: Pointer semantics of update

*For any* update struct, the columns written are exactly those whose pointer is non-nil; a non-nil optional field with an empty string or zero value is written as that value (or NULL for optional date and text), a non-nil required field with an empty value is rejected with 400 and nothing is written, and no update names `uuid`, `created_by`, `deviation_request_no` or `created_at`.

**Validates: Requirements 1.13, 6.9, 6.14, 6.15**

### Property 6: Product part and serial fill

*For any* stored product value and supplied value, the product field is written if and only if the stored value is empty and the supplied value is non-empty; a non-empty stored value is never changed; a draft never writes the product row.

**Validates: Requirements 2.4, 2.5, 2.6, 2.7**

### Property 7: Plant and business unit are immutable after submission

*For any* request status and any stored and supplied plant and BU UUIDs, `GuardPlantBU` rejects with 400 if and only if the status is not `DRAFT` and a supplied value differs from the stored one; a supplied value equal to the stored one, or an omitted value, is accepted and writes nothing for that field.

**Validates: Requirements 6.10, 6.12, 6.13, 18.13**

### Property 8: Write guard follows request, step and user status

*For any* triple of request status, step status and step-user status, `GuardStepWrite` allows the write if and only if the request is `SUBMITTED`, the step is `PENDING` or `IN_PROGRESS`, and the user record is not `COMPLETED` or `REJECTED`; every other triple returns 409.

**Validates: Requirements 7.3, 8.9, 9.8, 11.3, 12.4, 13.7, 18.4, 18.5, 18.6, 18.7**

### Property 9: Step closes only when every member has completed

*For any* list of step-user statuses and any submission order, `StepShouldClose` is true if and only if the list is non-empty and every status is `COMPLETED`; applying member submissions one at a time in any order produces exactly one closing submission.

**Validates: Requirements 9.3, 9.7**

### Property 10: Attachment validation

*For any* set of new files, existing active counts per category and deletions, validation accepts if and only if every file has an allowed detected type and extension, is at most the size limit and non-empty, and no category exceeds 5 files after deletions and additions; a rejection names the category and stores nothing.

**Validates: Requirements 3.3, 3.4, 3.5, 3.6, 6.5, 6.16**

### Property 11: Attachment changes are atomic

*For any* update with new files and delete UUIDs, if any delete UUID does not belong to the request then no attachment is deleted and no row is inserted, and if any write fails after upload then exactly the keys uploaded by that request are deleted from storage.

**Validates: Requirements 3.13, 3.14, 6.6, 6.7, 6.16**

### Property 12: CFT selection yields one row per user

*For any* list of candidate CFT rows, `DedupeCFT` returns exactly one row per distinct user, and an empty result is rejected with 400 before any write.

**Validates: Requirements 5.2, 5.3, 5.4, 5.5**

### Property 13: Input validators reject every invalid decision

*For any* assessment, approval, effectiveness or action-plan input, the validator accepts if and only if every enum value is in its allowed set, every required remark or reason is non-blank, and every required plan field is present; a rejected input changes no state.

**Validates: Requirements 7.4, 7.5, 8.4, 8.6, 11.4, 11.8, 12.10, 13.1, 13.4**

### Property 14: Date formatting

*For any* non-zero instant, `FormatDateIST` returns the Asia/Kolkata date in `02 Jan 2006` form and `FormatTimeIST` returns the time in `03:04 PM` form, both parse back to the same IST date and minute; for the zero time both return the empty string.

**Validates: Requirements 17.1, 17.2, 17.4**

## Endpoints

Base path `/qms-core/deviation-request`, trailing-slash style kept. All path IDs are UUIDs. Route names beyond the five existing ones are **ASSUMED** (OQ12). Content type is JSON, or `multipart/form-data` with `data`, `attachments`, `attachmentTypes`, `actionPlanUuids` where files are allowed.

| Method | Path | Who (service check) | Success | Errors |
|---|---|---|---|---|
| POST | `/` | any authenticated user; `created_by` = session | 200, `data: {uuid, deviationRequestNo}` (number only if submitted) | 400 validation / limits / no CFT, 409 duplicate |
| PATCH | `/:id` | creator, status `DRAFT` | 200 | 400, 403, 404, 409 |
| GET | `/:id` | visible per Authorization | 200 step-wise detail | 400, 404 |
| GET | `/` | visible rows only | 200 `{totalRecords, noOfRecordsPerPage, deviationRequest[]}` | 400 bad filter JSON |
| DELETE | `/:id` | ASSUMED: creator, `DRAFT` only (OQ12) | 200 | 403, 404, 409 |
| GET | `/:id/attachments/:attachmentId` | visible per Authorization | 200 streamed file | 404 |
| PATCH | `/:id/feasibility-risk-assessment` | assigned CFT member | 200 | 400, 403, 404, 409 |
| POST | `/:id/action-plans` | assigned CFT member (Step 2) or QA Manager (Step 4 `IMPLEMENT_CAPA_PLAN`) | 200 `{uuid}` | 400, 403, 404, 409 |
| PATCH / DELETE | `/:id/action-plans/:planId` | creator of the record | 200 | 400, 403, 404, 409 |
| PATCH | `/:id/approval` | assigned PQ Head | 200 | 400, 403, 404, 409 |
| PATCH | `/:id/capa-implementation` | assigned QA Manager | 200 | 400, 403, 404, 409 |
| PATCH | `/:id/capa-effectiveness` | assigned QA Manager | 200 | 400, 403, 404, 409 |

Handlers follow the `web/User.go` template: reqID, decode and validate (`DecodeAndValidate` or the multipart helper), UUID check, one service call via `h.Options.<X>Service`, `httpUtils` response. Unknown JSON fields in multipart `data` stay rejected (existing `DisallowUnknownFields`). The acting user is never read from the body.

The create response returning `uuid` replaces the current `data: nil` (additive). Changing numeric `plantID/buID/productID` to UUID fields is a **breaking change, PENDING APPROVAL** (OQ14); the design assumes no deployed client and does not version the path. The attachment download endpoint replaces the inline base64 in `GET /:id` (also breaking; OQ6).

## Step Logic

### Create and submit (R1, R2, R4, R5)

1. Handler binds `DeviationRequest`; multipart or JSON. Service reads `session.UserID`, validates, validates files with the extended validator (`existing` counts are zero on create), uploads with `uploadAttachments`.
2. `status = DRAFT`: repo transaction inserts the request (number per M3 or placeholder), step 1 `IN_PROGRESS`, Initiator step-user `IN_PROGRESS`, attachment rows. No sequence read, no CFT rows, no email. The `products` row is not touched.
3. `status = SUBMITTED`: repo `submitInTx` in this order, all in one transaction: resolve plant, BU, product UUIDs and check `bu.plant`, `product.plant/bu` pairs (400); fill empty product part and serial number; re-run `SubmissionErrors` on the final row and the drawing count; resolve BU code (R4.8) and read the sequence row `FOR UPDATE`; `dev+1` in Go; `FormatDeviationRequestNo`; insert request with `SUBMITTED`; attachments; select CFT (`cft_members` where `module='DEVIATION_MGMT'`, `bu_id`, `status='ACTIVE'`, `deleted_at IS NULL`, user active, `deviation_type = request type OR deviation_type IS NULL` ASSUMED OQ3, plant not filtered per R5.1); `DedupeCFT`; zero rows -> rollback, 400, request stays absent (POST) or `DRAFT` (PATCH); bulk insert `deviation_cft_members`; step 1 `COMPLETED` with step-user `COMPLETED`; step 2 `PENDING` with one `PENDING` step-user per CFT member; `UPDATE module_request_sequences SET dev=?` last; commit.
4. After commit the service sends one `DEVIATION_REQUEST_REVIEW` email per CFT user, only if `IsEmailSendingEnabled == YES`; failures are logged only (R19). `SendNotification` is called with the member's own `entity.User` (the current code passes an empty `User{}`).

BU code (OQ1): a `map[businessUnitUUID or name]string` in `commonConstants` is **not** invented here. The values are a blocking input. Until answered, the BU code source is `business_units.code` (ASSUMED), and a NULL code (Safety Gloves) returns 400 with a generic message (R4.8).

### PATCH (R6)

Existing path with the lock on the request row. Order inside the transaction: `SELECT status, plant_id, bu_id, created_by ... FOR UPDATE` -> 404 if absent; creator check (403); `status != DRAFT` -> 409; `GuardPlantBU` applies for rows past `DRAFT` (a concurrent submit that wins the lock first makes this call fail with 409 per R6.3, and a differing plant/BU never reaches the write); verify every `deleteAttachmentUUIDs` belongs to the request, else 400 and nothing changes; count active attachments per type after deletions and compare with limits; update, delete, insert; if `status = SUBMITTED` continue into `submitInTx` on the same transaction. A concurrent second submit sees `SUBMITTED` after the lock and returns 409.

Field names: the brief calls the field `deleteAttachmentUUIDs` and OQ26 asks about `attachment_uuids`. The design keeps the JSON name `deleteAttachmentUuids` (lowerCamelCase per `api-guidelines.md`); a rename is a one-line change in the request struct and converter. Pending answer to OQ26.

### CFT assessment (R7, R9)

`SaveAssessment` in one transaction: lock request row, lock `FEASIBILITY_RISK_ASSESSMENT` step row, load own step-user and `deviation_cft_members` row (by `deviation_request_id` and `user_id`; none -> 403). `GuardStepWrite` (409). If the step is `PENDING` set it `IN_PROGRESS` with `started_at`; set the own step-user `IN_PROGRESS` if `PENDING`. Write only the own CFT row. Insert attachments typed `FEASIBILITY` or `RISK`.

On `submit = true`: `ValidateAssessment`; for `risk_status = HIGH` require at least one active `MITIGATION_PLAN` created by this user (`SELECT COUNT`); set own step-user `COMPLETED`; then, still under the step lock, `SELECT status FROM deviation_workflow_steps_users WHERE step_id=?` and apply `StepShouldClose`. If true: step `COMPLETED`, create step 3 `PENDING` (unique key M2 makes a second creation a 409), resolve PQ Head, insert one `PENDING` step-user. No PQ Head -> rollback, 409 (R9.5).

```mermaid
sequenceDiagram
  participant A as Member A tx
  participant B as Member B tx
  participant DB as MySQL
  A->>DB: lock request row, lock step 2 row
  B->>DB: lock request row (waits)
  A->>DB: A completed; others pending -> no close; COMMIT
  B->>DB: lock acquired, lock step 2 row
  B->>DB: B completed; all COMPLETED -> close, create step 3; COMMIT
```

PQ Head and QA Manager resolution (OQ4) is `ResolveRoleUser(ctx, tx, roleCode, plantID, buID)`. ASSUMED: the PQ Head role code is `PLANT_QUALITY_HEAD`, the QA role code is `QA_MANAGER`, a single active holder is selected (lowest `users.id`), and no plant or BU scope is applied because the scope table is unconfirmed. This is a placeholder rule and blocks production use.

### Action plans (R8, R12)

`AddActionPlan` and edits run under the same request and step locks and the same `GuardStepWrite`. Each plan has `uuid` (generated), `created_by` = session, `status = PENDING`. Responsible user must exist and be active (400); `target_date >= today IST` (ASSUMED, R8.6). Edit and delete require `created_by = session user` (403). Delete is a soft delete: `deleted_at = uuid.NewString()` (ASSUMED value fitting `char(36)`); every read filters `deleted_at IS NULL`. Per-member isolation (R9.9) follows from `created_by = ?` in every update predicate. Investigation/RCA storage and the department column are open (OQ5, OQ8); until answered, `ValidateActionPlan` accepts only `MITIGATION_PLAN` and `PREPARE_CAPA_PLAN` and the department is not persisted (the request is accepted and validated against `departments.uuid`, but there is nowhere to store it, so R8.4 and R8.11 are blocked).

### Approval (R11)

Lock request row, step 3 row; verify the session user has a step-user row on step 3 (403); `GuardStepWrite`; `ValidateApproval` (remark required for YES and NO, 400). YES: `approval_details`, `is_request_approved='YES'`, attachments `APPROVAL`, step and step-user `COMPLETED`, create step 4 `PENDING` plus QA Manager step-user (409 if unresolved). NO: `is_request_approved='NO'`, step and step-user `REJECTED`, request status `REJECTED`, no further step. Approved date and approved-by are derived from the completed step (OQ10 ASSUMED derivation, no new columns).

### CAPA implementation and effectiveness (R12, R13)

`SaveCapaImplementation`: lock request, step 4; verify QA assignment (403); `GuardStepWrite`; first save sets step and step-user `IN_PROGRESS`. For each `PlanUpdates` entry the SQL is `UPDATE deviation_action_plan SET implementation_date=?, remark=?, status=? WHERE uuid=? AND deviation_request_id=? AND plan_type IN ('MITIGATION_PLAN','PREPARE_CAPA_PLAN') AND deleted_at IS NULL`; zero rows affected -> 400 and rollback (R12.9). CFT-authored columns are never in the SET list (R12.6, Property 8 covers state; the SQL shape is checked in the integration test). `ImplementationPlans` insert or update `IMPLEMENT_CAPA_PLAN` rows created by the QA Manager. A link from an implementation row to the plan it implements is not stored (OQ9, would need a column).

`DecideEffectiveness`: lock request, step 4; QA assignment; `GuardStepWrite`; at least one `IMPLEMENT_CAPA_PLAN` row (ASSUMED, R13.5); remark required. YES: `is_capa_effective='YES'`, `effectiveness_remarks`, status `ACCEPTED`, step and step-user `COMPLETED`. NO: `is_capa_effective='NO'`, remark, status `REJECTED`, step and step-user `REJECTED`. After this the request is terminal, so `GuardStepWrite` returns 409 for every later write.

## Authorization and Role Resolution

- `middleware.Access()` stays enabled and unchanged; Casbin matcher unchanged. Route-level access uses the policy rows below.
- Services read the user only from `projectContext.GetSessionFromContext`; there is a nil-session guard returning 401. Body fields such as `createdBy` are removed from the API models.
- Step actions authorize by assignment rows (Step Logic). Roles only decide who can reach a route.
- Role constants go to `commonConstants`: `ROLE_CODE_INITIATOR = "INITIATOR"`, `ROLE_CODE_CFT` (exists), `ROLE_CODE_QA_MANAGER = "QA_MANAGER"`, `ROLE_CODE_PQ_HEAD` (ASSUMED `PLANT_QUALITY_HEAD`, OQ4). No numeric role IDs.
- Visibility for `GET /:id`, list and download (OQ11 ASSUMED, nothing beyond R14.4 to 14.6): a user sees a request if `created_by = user`, or the user has a `deviation_workflow_steps_users` row for it, or a `deviation_cft_members` row. Anyone else gets 404 (not 403) so existence is not revealed. `SUPER_ADMIN` and plant or BU scope get no extra visibility until OQ11 is answered.

### Casbin rows (PENDING APPROVAL, M8, access decision OQ22)

`casbin_policy` has no deviation rows today, so with `Access()` on every deviation route returns 401 until rows exist. Proposal only (sub = role code, obj uses `keyMatch4`):

| Role | obj | act |
|---|---|---|
| INITIATOR | `/qms-core/deviation-request/`, `/qms-core/deviation-request/{id}`, `/qms-core/deviation-request/{id}/attachments/{attachmentId}` | POST, GET, PATCH, DELETE (as applicable) |
| CFT | `/qms-core/deviation-request/`, `/{id}`, `/{id}/attachments/{attachmentId}`, `/{id}/feasibility-risk-assessment`, `/{id}/action-plans`, `/{id}/action-plans/{planId}` | GET, PATCH, POST, DELETE |
| PLANT_QUALITY_HEAD (ASSUMED) | list, detail, download, `/{id}/approval` | GET, PATCH |
| QA_MANAGER | list, detail, download, `/{id}/action-plans`, `/{id}/capa-implementation`, `/{id}/capa-effectiveness` | GET, POST, PATCH |

Delivered as a seed migration after approval; the exact column layout of `casbin_policy` is read from the live table first.

## Listing and Detail Queries

### List (R14): two queries per page, no N+1

`DeviationRequestModelMap` is replaced by a map whose `FieldName` values are qualified aliases (`dr.status`, `p.uuid`, `bu.uuid`, `dr.deviation_request_no`, `cs.step_name`, ...). `pkg/filter` emits `FieldName` verbatim, so no filter change is needed. Only whitelisted keys reach SQL; entity filters take UUIDs. Parameters are always `?`.

```sql
SELECT dr.uuid, dr.deviation_request_no, dr.type, dr.criticality, dr.status, dr.created_at,
       p.uuid, p.name, bu.uuid, bu.name, pr.uuid, pr.name,
       cu.uuid, cu.first_name, cu.last_name,
       cs.step_name, ap.completed_at, au.uuid, au.first_name, au.last_name
FROM deviation_requests dr
JOIN plants p ON p.id = dr.plant_id
JOIN business_units bu ON bu.id = dr.bu_id
JOIN products pr ON pr.id = dr.product_id
LEFT JOIN users cu ON cu.id = dr.created_by
LEFT JOIN deviation_workflow_steps cs ON cs.deviation_request_id = dr.id
     AND cs.sequence_no = (SELECT MAX(s.sequence_no) FROM deviation_workflow_steps s WHERE s.deviation_request_id = dr.id)
LEFT JOIN deviation_workflow_steps ap ON ap.deviation_request_id = dr.id
     AND ap.step_name = 'DEVIATION_APPROVAL' AND ap.status = 'COMPLETED'
LEFT JOIN deviation_workflow_steps_users apu ON apu.deviation_workflow_steps_id = ap.id AND apu.status = 'COMPLETED'
LEFT JOIN users au ON au.id = apu.assigned_user_id
WHERE dr.deleted_at IS NULL AND <whitelisted filters> AND <visibility predicate>
ORDER BY <whitelisted sort, default dr.created_at DESC> LIMIT ?, ?
```

Visibility predicate: `(dr.created_by = ? OR EXISTS (SELECT 1 FROM deviation_workflow_steps_users su JOIN deviation_workflow_steps st ON st.id = su.deviation_workflow_steps_id WHERE st.deviation_request_id = dr.id AND su.assigned_user_id = ?) OR EXISTS (SELECT 1 FROM deviation_cft_members m WHERE m.deviation_request_id = dr.id AND m.user_id = ?))`. The count query uses the same `FROM`, `WHERE` and parameters with `SELECT COUNT(DISTINCT dr.id)`. Pagination is always applied (page defaults to 1); the current "no page, filter or sort returns everything" branch is not carried over. `page` is bounded, `filtersJSON` and `sortOptionJSON` parse errors return 400. The approver join assumes one approver per step (the assumption behind R11); `COUNT(DISTINCT)` and a `GROUP BY dr.id` guard prevent duplicates if that changes. Numeric IDs are selected only for joins, never scanned into the response model.

Note: `users.uuid` (M4) is required for requested-by and approved-by UUIDs. Search by request number uses `dr.deviation_request_no LIKE`, a leading-wildcard scan on a bounded page; acceptable for the baseline volume and verified with `EXPLAIN`.

### Detail (R10, R15): fixed query count

`GET /:id` resolves the UUID and runs a constant number of queries, independent of the member count: (1) request with plant, BU, product, creator joins; (2) steps with step-users and user names; (3) CFT members with department and user; (4) action plans for the request with responsible user and department names; (5) active attachments with uploader name. Grouping into members is done in Go by `created_by` (plans, attachments) and `user_id` (assessment). The service then converts to `DeviationDetail`; empty steps get empty objects and arrays. Attachment bytes are not read.

## Attachment Handling (reuse)

- Parsing: generic `parseMultipartFiles` replaces the create-only parser; each handler decodes `data` into its own struct. The `MaxBytesReader` limit is `limits.MaxAttachments * MaxFileSizeBytes + 1 MiB` (existing formula). With 15 files of 100 MB this is about 1.5 GB per request. This is a risk to raise (OQ6): the server `readTimeout`/`writeTimeout` of 2 s in `config.yaml` cannot carry 100 MB uploads, and the timeouts are not applied by `router.Run` today. The design does not change server timeouts (separate requested change).
- Validation: `ValidateDeviationAttachments(files, limits, existing map[string]int)`. `DeviationAttachmentLimits` gains `MaxPerCategory int` (5) and `AllowedExtensions` (`.pdf .png .jpg .jpeg`). `AllowedContentTypes` narrows to `application/pdf`, `image/png`, `image/jpeg` (ASSUMED, OQ23); the OOXML branch and `text/plain` are removed for deviations. `MaxFileSizeBytes` comes from `MaxUploadSizeBytes` (must be 100 MB, OQ23). The `ActionPlanID != 0` rejection becomes: a non-empty `ActionPlanUUID` is rejected on create and resolved to the plan on later routes.
- Upload: `uploadAttachments(ctx, storage, bucket, validated, createdBy)` returns attachment rows and uploaded keys; used by both services (the brief says it exists; otherwise extract it from `CreateDeviationRequestWithAttachments`). The workflow service holds the same `FileStorage`, `BucketResolver` and limits via Wire.
- Storage rows: `insertDeviationAttachmentTx` inside the use-case transaction. On any repo error the service calls `cleanupObjects(uploaded)`. The soft-deleted objects stay in the bucket (OQ24).
- Download: `GET /:id/attachments/:attachmentId` resolves both UUIDs, checks visibility and that the attachment belongs to the request and is active, then streams `FileStorage.DownloadFile` to the response with `Content-Disposition`. Bucket and key are never returned.

## Notifications

All emails are sent by the service after `Commit`, using the committed result (CFT user IDs). A failed send is logged and ignored. `IsEmailSendingEnabled != YES` sends nothing. Only the CFT review email exists today. PQ Head and QA Manager emails (R19.4) need templates (OQ17), so the service gets a `notifyAssigned(ctx, purpose, users)` helper, and the two new purposes are defined as constants that are not sent until templates exist. Drafts send nothing.

## Date and Time

`pkg/utils/date.go` gains `FormatDateIST(t) string` (`02 Jan 2006`), `FormatTimeIST(t) string` (`03:04 PM`) and `FinancialYearIST(t) int`. The IST location is loaded once at package init (`sync.Once`) instead of per call, with the same fallback as the current function. Converters call these; repos and entities keep `time.Time` and `sql.NullTime`. Null or zero gives `""`. Date-only inputs (`targetDate`, `validityTill`) are parsed with `time.ParseInLocation("2006-01-02", v, IST)`; a bad value is 400.

## Error Handling

| Condition | Response |
|---|---|
| Invalid JSON, unknown field, validation failure, bad UUID, bad enum, empty required remark | 400, `ValidationErrorResponse` or `ResponseBadRequestError` (generic message) |
| Referenced UUID not found, foreign attachment or plan UUID, plant/BU/product mismatch, no CFT match | 400 |
| Plant or BU change after submission | 400 (R6.10) |
| Not the creator, not assigned | 403 |
| Request, step or attachment not found, not visible | 404 |
| Wrong status, terminal step or user, second submission, duplicate step (1062), deadlock after retry | 409 |
| Body over `MaxBytesReader` limit | 413 (existing) |
| Sequence row missing, no PQ/QA resolved at submission time of a later step (409), DB error, storage error | 500 generic, or 409 for the unresolved role |

The repo maps `sql.ErrNoRows` to 404, MySQL 1062 to 409, and logs everything else with the request ID and returns the generic message. Existing `GetDeviationRequestbyID` mapping of every error to 404 is not copied. No SQL, driver text, bucket or key reaches a client. `DecodeAndValidate` still returns a 500-class value for a bad body, so handlers keep answering 400.

## Testing Strategy

PBT applies to the pure rule functions listed above. It does not apply to SQL, locking, S3 or handler wiring, which use example and integration tests. Property tests use the standard library `testing/quick` (no new dependency, per `tech.md`), configured with `MaxCount: 100`. Each property test is a single test function with the comment `// Feature: deviation-management-workflow, Property N: <title>`. Introducing `rapid` or `gopter` for shrinking is a dependency proposal, not part of this design.

| Level | Scope | Approach |
|---|---|---|
| Unit (`service`) | Correctness Properties 1 to 14; submission, assessment, approval, CAPA orchestration | Table-driven, hand-written fakes for `DeviationRequestRepo`, `DeviationWorkflowRepo`, `DeviationAttachmentRepo`, `FileStorage`, `BucketResolver`, `CommunicationService`. Cases: success, not found, 400, 403, 409, repo error, boundary (5 and 6 files, 100 MB). Assert upload cleanup, email only after repo success, email error ignored. |
| API (`web`) | Every new or changed handler | `httptest`, `gin.TestMode`, fake services via `CoreHandlerRegistryOptions`. Assert status, envelope `code/status/message/data`, field errors, bad UUID, bad filter JSON, body with `createdBy` ignored, no internal ID key in JSON, no SQL text in errors. |
| Integration (`repo`) | SQL, transactions, locks | `//go:build integration`, dedicated test DB from environment variables, never the dev DB name in `config.yaml`. Each test creates UUID-named data and cleans up. Covers: submit rollback leaves `dev` unchanged, number format and uniqueness, CFT selection and dedupe SQL, soft-deleted rows excluded, plant/BU lock, foreign attachment UUID deletes nothing, detail and list query counts independent of member count (counting `sqlx` wrapper or query log), visibility predicate, duplicate step 1062 -> 409, `ErrNoRows` -> 404, migrations up then down on an empty DB when approved. |
| Concurrency | R9.7, R20.8, R4.5 | Integration test: N goroutines (for example 8) submit the final assessment for N members, and separately N goroutines submit requests; assert exactly one step 3 row, exactly one closing transaction, `dev` advanced by exactly the number of successes, numbers distinct. Run `go test -race -tags=integration ./services/core/repo/...`. |

Required checks before reporting: `gofmt -l <touched files>` empty, `go build ./...`, `go vet ./...`, `go test ./...` (and `-race`, `-tags=integration` only when a test database exists). Integration tests that cannot run are reported as a gap. Postman: `postman/Deviation_Workflow.postman_collection.json` and `.postman_environment.json` (new files, `base_url`, `auth_token` empty, `record_uuid`), requests in run order, final 404 check.

## Requirement Traceability

| Requirement | Design elements |
|---|---|
| 1 Create draft or submit | Step Logic: Create and submit; `submitInTx`; API models; Property 4 |
| 2 Part and serial | Property 6; `submitInTx` product fill; response `product.partNo/serialNo` |
| 3 Attachments | Attachment Handling; categories table; Properties 10, 11 |
| 4 Request number | Property 1, 2, 3; sequence locking; M1; OQ1, 2, 19 |
| 5 CFT population | Step Logic: submit step 3; `DedupeCFT`; Property 12 |
| 6 Update draft | Step Logic: PATCH; `GuardPlantBU`; Properties 5, 7, 11 |
| 7 CFT assessment | Step Logic: CFT assessment; `ValidateAssessment`; Properties 8, 13 |
| 8 Action plans | Step Logic: Action plans; soft delete marker; OQ5, 8 blockers |
| 9 Step 2 concurrency | Locking table and sequence diagram; Property 9; concurrency test |
| 10 Approval details | Detail query (5 queries); Step 3 detail section |
| 11 Approval | Step Logic: Approval; Property 8, 13 |
| 12 CAPA data | Step Logic: CAPA; update SQL shape; OQ9 |
| 13 Effectiveness | Step Logic: DecideEffectiveness; Property 13 |
| 14 List | Listing query; visibility predicate; `ModelMap` aliases |
| 15 Detail | Detail response; fixed query count |
| 16 UUIDs | Public identifiers; API models; reflection test; M4 |
| 17 Dates | Date and Time; Property 14 |
| 18 Authorization | Authorization section; Property 8; lock order; M2; Casbin rows |
| 19 Notifications | Notifications; after-commit send |
| 20 Reconciliation, tests | Baseline check; Components table; Testing Strategy; entity/model reconciliation |

## Open Question Dependencies

Each row states the assumed default used above and what stays blocked.

| OQ | Assumed default in this design | Blocks |
|---|---|---|
| 1 BU codes | Use `business_units.code`; NULL -> 400 | Final request number text (R4.6) |
| 2 Sequence | One global row, no FY reset, M1 seeds it | R4.2, 4.7 |
| 3 CFT select | `deviation_type` NULL = all types, plant not filtered, dedupe by lowest department | R5 |
| 4 PQ Head / QA | `PLANT_QUALITY_HEAD`, `QA_MANAGER`, lowest active user id, no scope | R9.4, 11.6 in production |
| 5 Investigation / RCA | Not stored; only the two plan types accepted | R8.3 |
| 6 Download / limits | Streaming download endpoint; metadata only in detail; timeouts untouched | R3.9, 3.10 |
| 7 Categories | Mapping table above; `IMMEDIATE_ACTION` for Reference Attachment | R3.2, 7.6 |
| 8 Department | Validated, not persisted | R8.4, 8.11, 10.2 |
| 9 QA on CFT rows | QA writes only `implementation_date`, `remark`, `status`; no link column | R12.6 |
| 10 Approved by/date | Derived from step | R14.2 |
| 11 Visibility | Creator, assigned, CFT only; 404 otherwise | R14.7, 15.8 |
| 12 Routes | Names in Endpoints table; one route with `submit` flag; DELETE creator+DRAFT | R7, 11, 12 routes |
| 13 User UUID | M4 adds `users.uuid` | R14.1, 16.1, user references |
| 14 Breaking change | No versioning | R16.8 |
| 15 Date shape | Date string; `{date,time}` for timestamps | R17.5 |
| 16 Migrations | Fallbacks listed under Schema gaps | R18.10, 4.4 |
| 17 Notifications | Only CFT email sent | R19.4 |
| 18 Audit log | `deviation_requests_logs` not written | Open; no design |
| 19 Financial year | April to March, label = end year, IST | Request number FY |
| 20 Resubmission | Not supported; `REJECTED` is terminal | None |
| 21 DB drift | `qms_test` is the reference; five columns removed from Go | R20.3 |
| 22 Casbin | Rows proposed, not applied | All routes under `Access()` |
| 23 Limits | Narrow allow-list to PDF/PNG/JPEG, 5 per category, 100 MB | R3.3 to 3.5 |
| 24 Retention | Objects kept after soft delete | R3.13 |
| 25 Plant/BU lock | No exceptions | R6.10 |
| 26 `attachment_uuids` | Keep `deleteAttachmentUuids` | Field name only |

Audit history (OQ18): `deviation_requests_logs` requires `item_code` and `batch_no` NOT NULL and a unique request number, so no writes are designed. Step rows, step-user timestamps and `created_by` provide the only history until OQ18 is answered.
