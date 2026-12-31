# Requirements Document

## Introduction

This feature completes the Deviation / Non-Conformance (NC) module in the `core` service. The module is a four-step workflow: (1) Deviation Request, (2) Feasibility and Risk Assessment, (3) Deviation Approval, (4) CAPA Implementation. It extends the existing deviation code. It does not recreate it.

This document was written after inspecting the code (`services/core/web/DeviationRequest.go`, `registry.go`, `service/`, `repo/`, `entity/`, `model/`, `internal/converter/`, `apimodel/core/request.go`, `deployments/migrations/`) and the live local database `qms_test` (read-only `SHOW CREATE TABLE` and `SELECT`). The schema facts below come from that database. They are not assumed.

### Current state (verified)

- Routes exist under `/qms-core/deviation-request`: `POST /`, `PATCH /:id`, `DELETE /:id`, `GET /:id`, `GET /`. The fifth API is `DELETE`. `Access()` is enabled in `registry.go`.
- Only `repo`, `entity`, `model` and converters exist for the other tables. There are no service, handler or route for them, and the repos only expose create, get-by-id and get-details for attachments, CFT members, workflow steps, workflow-step users and logs.
- Existing handlers use numeric path IDs (`strconv.Atoi`), ignore the session, ignore `json.Unmarshal` errors on list filters, set no `uuid` or status, and have no ownership or status checks. The list query is `SELECT *` with no joins.
- Existing `CreateDeviationRequest` writes columns that no longer exist in the live `deviation_requests` table (`is_request_feasible`, `feasibility_remark`, `risk_status`, `investigation_remark`, `capa_remark`). The existing insert and `SELECT *` model scan fail against the live schema until the Go model is reconciled.
- Attachment handling exists for create and read. `POST /` accepts `multipart/form-data` (`data`, `attachments`, `attachmentTypes`, `actionPlanIds`; parsed in `web/deviationMultipart.go`). `service.ValidateDeviationAttachments` checks count, size and detected content type. `DeviationRequestServiceImpl` uploads through `FileStorage` (S3 client in `internal/aws/s3`) to the Deviation bucket under the key `deviation/<uuid v4>`, and `insertDeviationAttachmentTx` writes the `deviation_attachments` rows in the request transaction. Uploaded objects are deleted when a later step fails. `GET /:id` downloads each active attachment and returns it inline (`DeviationRequestAttachmentResponse`) without the file path. `deviation_attachments` has no separate repo-level update or delete method.
- The existing limits are a total of `DEFAULT_DEVIATION_MAX_ATTACHMENTS` (10) files per request, `MaxUploadSizeBytes` from the S3 config, and an allow-list of detected types that also includes `text/plain` and OOXML (zip). These are assumed defaults and differ from the per-category rules in Requirement 3.
- The existing PATCH is also the attachment-management path: it accepts JSON or `multipart/form-data`, adds files through the same upload code as create, and soft-deletes attachments listed in `deleteAttachmentUUIDs`. It reads the current status under a row lock and refuses to change `plant_id` or `bu_id` once the status is not `DRAFT`. The PATCH body (`UpdateDeviationRequestRequest`) uses pointer fields. The create body uses pointers for Supplier, Requested Validity Till and Affected Process/Operation.
- There is no financial-year helper. `pkg/utils/date.go` only has `ConvertDBDateTimeToHumanReadableIST` (format `02 Jan 2006, 03:04 PM`, Asia/Kolkata).
- The email service (`CommunicationService.SendNotification`) only handles `DEVIATION_REQUEST_REVIEW` for a user with role code `CFT`, using `SAMPLE_TEMPLATE`.
- The only deviation-related migrations in `deployments/migrations` are for plants and business units. The deviation tables are not version-controlled.

### Live schema facts used by this spec

| Table | Relevant facts |
|---|---|
| `deviation_requests` | `uuid` (unique), `deviation_request_no` NOT NULL and UNIQUE, `type` enum(`DESIGN`,`SUPPLIER`,`RAW_MATERIAL`,`PROCESS`,`OTHER`), `criticality` enum(`CRITICAL`,`NON_CRITICAL`), `is_request_approved` and `is_capa_effective` enum(`YES`,`NO`), `approval_details`, `effectiveness_remarks`, `status` enum(`DRAFT`,`SUBMITTED`,`ACCEPTED`,`REJECTED`), `created_by`, FKs to plant, BU, product. No part/serial columns, no approved-by/approved-at columns. |
| `deviation_action_plan` | `uuid`, `plan_type` enum(`MITIGATION_PLAN`,`PREPARE_CAPA_PLAN`,`IMPLEMENT_CAPA_PLAN`), `root_cause`, `action_plan`, `target_date`, `implementation_date`, `remark`, `status` enum(`PENDING`,`IN_PROGRESS`,`COMPLETED`), `responsible_user` (FK users), `created_by` (FK users), `deleted_at` is `char(36)`. No department column, no CFT-member link, no parent-plan link. |
| `deviation_attachments` | `uuid`, `deviation_request_id`, nullable `deviation_action_plan_id`, `attachment_type` enum(`DRAWING`,`REF_DOCUMENT`,`IMMEDIATE_ACTION`,`FEASIBILITY`,`RISK`,`INVESTIGATION`,`CAPA`,`APPROVAL`,`EFFECTIVENESS`), `file_path` text, `created_by`. No CFT-member link, no original file name, size or MIME type. |
| `deviation_cft_members` | No `uuid`, no status. Columns: `deviation_request_id`, `department_id`, `user_id`, `is_request_feasible` (`YES`/`NO`), `feasibility_remark`, `risk_status` (`HIGH`/`LOW`), `is_validation_required` (`YES`/`NO`), `validation_remark`. |
| `deviation_workflow_steps` | `step_name` enum(`DEVIATION_REQUEST`,`FEASIBILITY_RISK_ASSESSMENT`,`DEVIATION_APPROVAL`,`CAPA_IMPLEMENTATION`), `sequence_no`, `status` enum(`PENDING`,`IN_PROGRESS`,`COMPLETED`,`REJECTED`), `started_at`, `completed_at`. No `uuid`, no unique key on (request, step). |
| `deviation_workflow_steps_users` | `assigned_user_id`, `status` enum(`PENDING`,`IN_PROGRESS`,`COMPLETED`,`REJECTED`), `assigned_at`, `completed_at`. No unique key on (step, user). |
| `cft_members` | `plant_id`, `bu_id`, `user_id`, `department_id`, `module` enum(`CANGE_MGMT`,`CSR_MGMT`,`DOCUMENT_MGMT`,`DEVIATION_MGMT`) (the live spelling is `CANGE_MGMT`), nullable `deviation_type`, `status` (`ACTIVE`/`INACTIVE`), `deleted_at`. The table is empty. |
| `module_request_sequences` | Columns `csr`, `cms`, `dev`, `dms`, `copq` (int, default 0). No key or id column. The table has zero rows. |
| `deviation_requests_logs` | Snapshot of a request with NOT NULL `item_code` and `batch_no` and a unique `deviation_request_no`. |
| `roles` | Verified codes: `INITIATOR`, `CFT`, `QA_MANAGER`, `PQ_MANAGER`, `PLANT_QUALITY_HEAD`, `SUPER_ADMIN` and others. |
| `business_units` | Verified names and codes: EPD India `1111`, GMD-IP India `1221`, GMD-CA India `1231`, Safety Gloves `NULL`, EBU India `1211`, Transformer India `1311`, Busbar India `1411`, EBU Poland `2211`. |
| `users` | No `uuid` column. |
| `user_plant_roles` | Referenced by `repo/User.go`, but the table does not exist in `qms_test`. |

## Glossary

- **Deviation_Module**: The set of handlers, services and repositories that implement the deviation workflow in the `core` service.
- **Deviation_Request**: A row in `deviation_requests`. Identified externally by its `uuid`.
- **Initiator**: The user who created a Deviation_Request (`deviation_requests.created_by`). The role code `INITIATOR` exists in `roles`.
- **CFT_Member**: A user assigned to a Deviation_Request in `deviation_cft_members`. The role code `CFT` exists in `roles`.
- **PQ_Head**: The approver of the Deviation_Approval step. The `roles` row `PLANT_QUALITY_HEAD` is the proposed match (see Open Question 4).
- **QA_Manager**: The user with role code `QA_MANAGER` who runs the CAPA_Implementation step.
- **Workflow_Step**: A row in `deviation_workflow_steps` for one of `DEVIATION_REQUEST`, `FEASIBILITY_RISK_ASSESSMENT`, `DEVIATION_APPROVAL`, `CAPA_IMPLEMENTATION`.
- **Step_User_Record**: A row in `deviation_workflow_steps_users` linking a Workflow_Step to an assigned user with a status.
- **Action_Plan_Record**: A row in `deviation_action_plan` with `plan_type` `MITIGATION_PLAN`, `PREPARE_CAPA_PLAN` or `IMPLEMENT_CAPA_PLAN`.
- **Attachment**: A row in `deviation_attachments`.
- **Request_Number**: The business identifier in `deviation_request_no`, format `DEV/{BU_CODE}/FY{FY}/{SEQ}`.
- **Sequence_Row**: The row in `module_request_sequences` whose `dev` column holds the last used number.
- **Envelope**: The standard response `{code, status, message, data}` written through `pkg/utils`.
- **Session_User**: The authenticated user from `projectContext.GetSessionFromContext`.
- **Draft**: A Deviation_Request with `status = DRAFT`.
- **Submitted_Request**: A Deviation_Request whose status is `SUBMITTED` or any later status (`ACCEPTED`, `REJECTED`), that is, any status other than `DRAFT`.
- **Optional_Field**: A request-body field the client may omit. In Go request structs it is a pointer, so nil means "not sent" and a non-nil pointer to an empty or zero value means "sent as empty or zero".

## Requirements

### Requirement 1: Create a deviation request (draft or submitted)

**User Story:** As an Initiator, I want to save a deviation request as a draft or submit it, so that I can finish the details before the CFT reviews it.

#### Acceptance Criteria

1. WHEN the Initiator sends `POST /qms-core/deviation-request/` with `status = DRAFT`, THE Deviation_Module SHALL insert the Deviation_Request with status `DRAFT`, set `created_by` from the Session_User, generate a `uuid`, and insert no CFT_Member rows.
2. WHEN a Draft is created, THE Deviation_Module SHALL insert a `DEVIATION_REQUEST` Workflow_Step with sequence 1 and status `IN_PROGRESS`, and a Step_User_Record for the Initiator with status `IN_PROGRESS`, in the same transaction as the request insert.
3. WHEN a Draft is created, THE Deviation_Module SHALL send no email.
4. WHEN the Initiator sends `status = SUBMITTED`, THE Deviation_Module SHALL validate that Deviation Type, Description, Plant, Business Unit, Criticality, Product, Part Number, Serial Number, Affected Quantity, Required Condition, Actual Deviation, Reason/Justification, Potential Impact and Reference Comment are present and valid.
5. WHEN the Initiator sends `status = SUBMITTED`, THE Deviation_Module SHALL validate that at least one Specification/Drawing Reference Attachment is present.
6. THE Deviation_Module SHALL accept Deviation Type values `DESIGN`, `SUPPLIER`, `RAW_MATERIAL`, `PROCESS` and `OTHER`, and Criticality values `CRITICAL` and `NON_CRITICAL`, matching the live enums.
7. THE Deviation_Module SHALL treat Supplier, Requested Validity Till and Affected Process/Operation as optional.
8. IF the Plant UUID, Business Unit UUID or Product UUID does not resolve to an active record, THEN THE Deviation_Module SHALL return a 400 response with a field-level message.
9. IF the Business Unit does not belong to the selected Plant, or the Product does not belong to the selected Plant and Business Unit, THEN THE Deviation_Module SHALL return a 400 response.
10. WHEN a submission is accepted, THE Deviation_Module SHALL perform the request insert, workflow, CFT and step-user writes in one transaction and roll back all of them if any write fails.
11. IF the body is not valid JSON or a field fails validation, THEN THE Deviation_Module SHALL return a 400 response through `ValidationErrorResponse` and no database write SHALL occur.
12. WHEN a Deviation_Request is created, THE Deviation_Module SHALL return the new request `uuid` in the response `data`.
13. THE Deviation_Module SHALL declare Supplier, Requested Validity Till and Affected Process/Operation as pointer fields in the create request struct, and SHALL store NULL for an omitted value instead of an empty string or a zero date.

### Requirement 2: Product part number and serial number

**User Story:** As an Initiator, I want the part and serial number filled from the selected product, so that I only type values that are missing.

#### Acceptance Criteria

1. WHEN the Initiator selects a Product, THE Deviation_Module SHALL return the product `part_no` and `product_serial_no` so the client can prefill them.
2. WHEN the selected Product has an empty `part_no` or `product_serial_no`, THE Deviation_Module SHALL accept manually entered values for the empty field.
3. WHEN a request is submitted, THE Deviation_Module SHALL require a non-empty Part Number and a non-empty Serial Number, from the product or from the request body.
4. WHEN a request is submitted and the Product `part_no` is empty and the body supplies a Part Number, THE Deviation_Module SHALL write that value to `products.part_no` in the same transaction.
5. WHEN a request is submitted and the Product `product_serial_no` is empty and the body supplies a Serial Number, THE Deviation_Module SHALL write that value to `products.product_serial_no` in the same transaction.
6. WHILE a Product field already holds a non-empty value, THE Deviation_Module SHALL leave that field unchanged, whatever the request body contains.
7. WHEN a Draft is saved, THE Deviation_Module SHALL leave the `products` row unchanged.

### Requirement 3: Attachments on the request

**User Story:** As an Initiator, I want to attach drawings and reference files, so that the CFT can review the evidence.

#### Acceptance Criteria

1. THE Deviation_Module SHALL accept Attachments in three request categories: Specification/Drawing Reference, Reference Documents and Reference Attachment.
2. THE Deviation_Module SHALL store each request Attachment in `deviation_attachments` with the `attachment_type` chosen under Open Question 7, its `file_path`, and `created_by` set to the Session_User.
3. THE Deviation_Module SHALL accept at most 5 files per category per request.
4. THE Deviation_Module SHALL accept only PDF, PNG, JPG and JPEG files, checking the file extension and the detected content type.
5. THE Deviation_Module SHALL accept files of at most 100 MB each.
6. IF a file has a disallowed type, exceeds 100 MB, or would take a category above 5 files, THEN THE Deviation_Module SHALL return a 400 response naming the category and the rule, and SHALL store no file from that request.
7. WHEN a Deviation_Request is submitted, THE Deviation_Module SHALL require at least one Specification/Drawing Reference Attachment.
8. THE Deviation_Module SHALL treat Reference Documents and Reference Attachment as optional.
9. THE Deviation_Module SHALL reuse the existing upload mechanism (`FileStorage`, the Deviation bucket and the `deviation/<uuid v4>` object key) and SHALL add no new storage dependency without a prior proposal.
10. THE Deviation_Module SHALL return Attachments with their `uuid`, category, file name and a download reference, and SHALL NOT return the internal `id`.
11. THE Deviation_Module SHALL implement the per-category count, the PDF/PNG/JPG/JPEG allow-list and the 100 MB limit by extending `ValidateDeviationAttachments` and `DeviationAttachmentLimits`, and SHALL NOT add a second validator or a second upload path (limit values: see Open Question 23).
12. THE Deviation_Module SHALL upload, store and read request Attachments through the existing multipart parsing, `uploadAttachments`, `insertDeviationAttachmentTx`, `ListActiveByDeviationRequestID` and `softDeleteDeviationAttachmentsTx`, and SHALL reuse them for the feasibility, validation, approval, CAPA and effectiveness attachments of later steps.
13. WHEN an Attachment is deleted, THE Deviation_Module SHALL soft-delete the `deviation_attachments` row (`deleted_at`) and SHALL exclude it from every read, and SHALL keep the stored object so the history stays traceable (see Open Question 24).
14. WHEN a database write fails after files were uploaded, THE Deviation_Module SHALL delete the objects uploaded by that request and SHALL return no storage detail (bucket, key or driver text) to the client.

### Requirement 4: Request number generation

**User Story:** As a quality user, I want each submitted deviation to get a unique number, so that I can trace it.

#### Acceptance Criteria

1. THE Deviation_Module SHALL provide one reusable function that takes a Business Unit code and a sequence number and returns `DEV/{BU_CODE}/FY{FY}/{SEQ}` with `{SEQ}` zero-padded to three digits (for example `DEV/EPD/FY26/001`).
2. WHEN a request is submitted, THE Deviation_Module SHALL, in one transaction, lock the Sequence_Row, read `dev`, add 1 in Go, build the Request_Number, insert the Deviation_Request, and update `dev` only after the insert succeeds.
3. IF any step of the submission transaction fails, THEN THE Deviation_Module SHALL roll back, leaving `dev` unchanged.
4. WHEN a Draft is created or edited, THE Deviation_Module SHALL NOT read or change `dev`.
5. WHEN two submissions run at the same time, THE Deviation_Module SHALL give them different sequence numbers with no gap and no duplicate.
6. THE Deviation_Module SHALL define Business Unit code constants in the existing constants file for EPD India, GMD-IP India, GMD-CA India, Safety Gloves, EBU India, Transformer India, Busbar India and EBU Poland, using the values confirmed under Open Question 1.
7. IF the Sequence_Row does not exist, THEN THE Deviation_Module SHALL return a 500 response with a generic message and log the cause (see Open Question 2).
8. IF a Business Unit has no mapped code constant, THEN THE Deviation_Module SHALL return a 400 or 500 response as decided under Open Question 1 and SHALL NOT generate a number.

### Requirement 5: CFT auto-population on submission

**User Story:** As an Initiator, I want the right CFT members assigned automatically, so that I do not pick reviewers by hand.

#### Acceptance Criteria

1. WHEN a request is submitted, THE Deviation_Module SHALL select members from `cft_members` where `module = DEVIATION_MGMT`, `bu_id` equals the request Business Unit, the member `deviation_type` matches the request type as decided under Open Question 3, `status = ACTIVE`, and `deleted_at IS NULL`.
2. WHEN members are selected, THE Deviation_Module SHALL insert one `deviation_cft_members` row per member with `user_id` and `department_id`.
3. IF the selected user is inactive or soft-deleted, THEN THE Deviation_Module SHALL exclude that member.
4. IF no CFT member matches, THEN THE Deviation_Module SHALL reject the submission with a 400 response and SHALL leave the request as a Draft.
5. IF the same user matches more than once, THEN THE Deviation_Module SHALL create one row for that user only (see Open Question 3).
6. WHEN a request is submitted, THE Deviation_Module SHALL create a `FEASIBILITY_RISK_ASSESSMENT` Workflow_Step with sequence 2 and status `PENDING`, and one Step_User_Record with status `PENDING` for each CFT_Member.
7. WHEN a request is submitted, THE Deviation_Module SHALL set the `DEVIATION_REQUEST` step and the Initiator Step_User_Record to `COMPLETED` with `completed_at`, and set the request status to `SUBMITTED`.

### Requirement 6: Update a draft

**User Story:** As an Initiator, I want to edit my draft and manage its attachments, so that I can correct it before submission.

#### Acceptance Criteria

1. WHEN `PATCH /qms-core/deviation-request/:id` is called, THE Deviation_Module SHALL validate that `:id` is a UUID and resolve it to the internal ID in the backend.
2. IF the Session_User is not the creator, THEN THE Deviation_Module SHALL return 403.
3. IF the request status is not `DRAFT`, THEN THE Deviation_Module SHALL return 409 and change nothing.
4. IF the UUID does not exist or is soft-deleted, THEN THE Deviation_Module SHALL return 404.
5. WHEN the body contains new files, THE Deviation_Module SHALL add them under the Requirement 3 limits, counting files already stored in that category.
6. WHEN the body contains an array of Attachment UUIDs to delete, THE Deviation_Module SHALL soft-delete only attachments that belong to this request and verify every UUID before deleting any.
7. IF any Attachment UUID does not belong to this request, THEN THE Deviation_Module SHALL return 400 and delete nothing.
8. WHEN the status in the body is `SUBMITTED`, THE Deviation_Module SHALL run the full submission flow of Requirements 1, 2, 4 and 5 in one transaction and SHALL reject a second submission of the same request with 409.
9. THE Deviation_Module SHALL NOT change `uuid`, `created_by`, `deviation_request_no` or `created_at` on update.
10. WHILE a Deviation_Request is a Submitted_Request, THE Deviation_Module SHALL NOT change its `plant_id` or `bu_id`, and SHALL return 400 with a generic message when an update names a Plant or Business Unit that differs from the stored one. An update that repeats the stored value SHALL be accepted and SHALL write nothing for that field.
11. THE Deviation_Module SHALL enforce AC 10 in the repository, in the same transaction as the update, after locking the request row (`SELECT ... FOR UPDATE`), so that a concurrent submission or a direct call to the service cannot bypass it, and SHALL NOT rely on handler validation alone.
12. WHILE a Deviation_Request is a Submitted_Request, THE Deviation_Module SHALL keep every other field editable only as far as the existing workflow rules allow (AC 3 and Requirements 7 to 13), and SHALL NOT widen or narrow those rules because of AC 10.
13. WHEN the same update changes the status from `DRAFT` to `SUBMITTED` and also changes Plant or Business Unit, THE Deviation_Module SHALL apply the change, because the request is still a Draft when the row is locked.
14. THE Deviation_Module SHALL declare every field of the update request struct as a pointer, SHALL treat nil as "not sent" and leave the column unchanged, and SHALL write a non-nil Optional_Field even when it is an empty string or a zero value.
15. WHEN a field is required in the database (for example Description, Plant, Business Unit, Product, Affected Quantity, Required Condition, Actual Deviation, Reason/Justification, Potential Impact, Reference Comment), THE Deviation_Module SHALL reject a sent empty value with 400 instead of clearing the column.
16. WHEN the update contains new files or `deleteAttachmentUUIDs`, THE Deviation_Module SHALL apply the field update, the attachment deletions and the new attachment rows in one transaction, and SHALL check the Requirement 3 limits against the active attachments after the change.
17. WHEN the update has neither new files nor attachment UUIDs, THE Deviation_Module SHALL use the existing update path and SHALL NOT start an upload.

### Requirement 7: Feasibility and risk assessment by CFT members

**User Story:** As a CFT member, I want to record feasibility and risk for my part of the request, so that the approver sees my independent assessment.

#### Acceptance Criteria

1. WHEN a CFT member calls `PATCH /qms-core/deviation-request/:id/feasibility-risk-assessment` (route name pending Open Question 12), THE Deviation_Module SHALL confirm that the Session_User is a CFT_Member of that request.
2. IF the Session_User is not an assigned CFT_Member of the request, THEN THE Deviation_Module SHALL return 403.
3. IF the `FEASIBILITY_RISK_ASSESSMENT` step is not `PENDING` or `IN_PROGRESS`, THEN THE Deviation_Module SHALL return 409.
4. THE Deviation_Module SHALL accept `is_request_feasible` values `YES` and `NO`, and require `feasibility_remark` for both values (details when `YES`, rejection reason when `NO`).
5. THE Deviation_Module SHALL accept `risk_status` values `HIGH` and `LOW`, `is_validation_required` values `YES` and `NO`, and require `validation_remark` for both risk values.
6. THE Deviation_Module SHALL accept optional feasibility attachments and optional validation attachments under the Requirement 3 file rules, using the `attachment_type` values chosen under Open Question 7.
7. THE Deviation_Module SHALL write the assessment only into the Session_User's own `deviation_cft_members` row.
8. WHEN `risk_status = HIGH`, THE Deviation_Module SHALL require at least one `MITIGATION_PLAN` Action_Plan_Record from that member before final submission.
9. WHEN a CFT member saves the assessment before final submission, THE Deviation_Module SHALL keep the member's own Step_User_Record as `IN_PROGRESS` and SHALL NOT mark the step `COMPLETED`.
10. WHEN a CFT member makes the final submission, THE Deviation_Module SHALL require all mandatory assessment fields, set that member's Step_User_Record to `COMPLETED` with `completed_at`, and reject any further change by that member with 409.

### Requirement 8: Action plan records by CFT members

**User Story:** As a CFT member, I want to add, edit and remove mitigation, investigation and CAPA plan records, so that my corrective thinking is captured before approval.

#### Acceptance Criteria

1. WHILE `risk_status = HIGH`, THE Deviation_Module SHALL let a CFT member add, edit and delete multiple `MITIGATION_PLAN` records.
2. THE Deviation_Module SHALL let a CFT member add, edit and delete multiple `PREPARE_CAPA_PLAN` records.
3. THE Deviation_Module SHALL let a CFT member add, edit and delete Investigation and Root Cause Analysis records, stored as decided under Open Question 5.
4. THE Deviation_Module SHALL require `root_cause`, `action_plan`, `responsible_user`, responsible department and `target_date` on every such record.
5. IF the responsible user does not exist or is inactive, THEN THE Deviation_Module SHALL return 400.
6. IF `target_date` is earlier than the current date, THEN THE Deviation_Module SHALL return 400 (assumed default, to be confirmed).
7. THE Deviation_Module SHALL set `created_by` to the Session_User and SHALL identify each record by its `uuid`.
8. IF the Session_User did not create a record, THEN THE Deviation_Module SHALL return 403 on edit or delete.
9. IF the member's Step_User_Record is `COMPLETED`, or the step is not `PENDING`/`IN_PROGRESS`, THEN THE Deviation_Module SHALL return 409 on add, edit and delete.
10. WHEN a record is deleted, THE Deviation_Module SHALL soft-delete it, using a value that fits the `deleted_at char(36)` column, and SHALL exclude it from every read.
11. THE Deviation_Module SHALL store the responsible department as decided under Open Question 8.

### Requirement 9: Step 2 workflow control and concurrency

**User Story:** As a quality manager, I want the assessment step to close only when every CFT member has submitted, so that nothing is skipped or duplicated.

#### Acceptance Criteria

1. WHEN the first CFT member starts work, THE Deviation_Module SHALL set the `FEASIBILITY_RISK_ASSESSMENT` step to `IN_PROGRESS` with `started_at` and set only that member's Step_User_Record to `IN_PROGRESS`.
2. WHEN another CFT member starts work, THE Deviation_Module SHALL set only that member's Step_User_Record to `IN_PROGRESS` and leave the step `IN_PROGRESS`.
3. WHEN the last CFT member submits, THE Deviation_Module SHALL set the step to `COMPLETED` with `completed_at`, set every Step_User_Record of that step to `COMPLETED`, and create a `DEVIATION_APPROVAL` step with sequence 3 and status `PENDING`.
4. WHEN the `DEVIATION_APPROVAL` step is created, THE Deviation_Module SHALL create one `PENDING` Step_User_Record for the PQ_Head resolved as decided under Open Question 4.
5. IF no PQ_Head can be resolved, THEN THE Deviation_Module SHALL roll back the closing submission and return 409 with a generic message.
6. THE Deviation_Module SHALL run each member submission and the step-closing check in one transaction that locks the Workflow_Step row (`SELECT ... FOR UPDATE`) before reading the other members' statuses.
7. WHEN two members submit at the same time, THE Deviation_Module SHALL serialize them so that each member's data is kept, exactly one transaction closes the step, and exactly one `DEVIATION_APPROVAL` step is created.
8. IF a member submits a second time, THEN THE Deviation_Module SHALL return 409 and change nothing.
9. THE Deviation_Module SHALL never let one member's request change another member's `deviation_cft_members` row, Action_Plan_Record or Attachment.

### Requirement 10: Approval details for the PQ Head

**User Story:** As a PQ Head, I want to see every CFT assessment in one response, so that I can decide with full information.

#### Acceptance Criteria

1. WHEN the PQ_Head or a user permitted under Requirement 18 calls `GET /qms-core/deviation-request/:id`, THE Deviation_Module SHALL return, per CFT member: member name, department name and UUID, feasibility status, feasibility remark and attachments, risk status, validation-required flag, validation remark and attachments.
2. THE Deviation_Module SHALL return under each CFT member that member's `MITIGATION_PLAN` records, Investigation/RCA records and `PREPARE_CAPA_PLAN` records, each with `uuid`, root cause, action plan, responsible user name, responsible department, and target date.
3. THE Deviation_Module SHALL associate every record and attachment with the CFT member who created it, using `created_by`.
4. THE Deviation_Module SHALL load all CFT assessment data with a bounded number of queries independent of the member count (no N+1).

### Requirement 11: Approval decision

**User Story:** As a PQ Head, I want to approve or reject the deviation, so that only approved deviations move to CAPA.

#### Acceptance Criteria

1. WHEN `PATCH /qms-core/deviation-request/:id/approval` is called (route name pending Open Question 12), THE Deviation_Module SHALL confirm that the Session_User has an assigned Step_User_Record on the `DEVIATION_APPROVAL` step of that request.
2. IF the Session_User is not the assigned PQ_Head, THEN THE Deviation_Module SHALL return 403.
3. IF the `DEVIATION_APPROVAL` step is not `PENDING` or `IN_PROGRESS`, THEN THE Deviation_Module SHALL return 409.
4. THE Deviation_Module SHALL accept `is_request_approved` values `YES` and `NO` only.
5. WHEN `is_request_approved = YES`, THE Deviation_Module SHALL require an approval remark, accept optional attachments of type `APPROVAL`, store the remark in `approval_details`, set the step and the PQ_Head Step_User_Record to `COMPLETED`, and create a `CAPA_IMPLEMENTATION` step with sequence 4 and status `PENDING`.
6. WHEN the `CAPA_IMPLEMENTATION` step is created, THE Deviation_Module SHALL create one `PENDING` Step_User_Record for the QA_Manager resolved as decided under Open Question 4.
7. WHEN `is_request_approved = NO`, THE Deviation_Module SHALL require a rejection reason, store it in `approval_details`, set the step to `REJECTED`, set the PQ_Head Step_User_Record to `REJECTED`, set the request status to `REJECTED`, and create no further step.
8. IF the remark or reason is empty, THEN THE Deviation_Module SHALL return 400 and change nothing.
9. THE Deviation_Module SHALL run the decision, the status changes and the next-step creation in one transaction with the step row locked, so a repeated call returns 409 and creates no second next step.

### Requirement 12: CAPA implementation data

**User Story:** As a QA Manager, I want to record how each planned action was implemented without losing what the CFT entered, so that the plan and the result stay traceable.

#### Acceptance Criteria

1. WHEN the QA_Manager reads the request by UUID, THE Deviation_Module SHALL return the existing `MITIGATION_PLAN` and `PREPARE_CAPA_PLAN` records with root cause, action plan, responsible user name and department, and target date.
2. WHEN `PATCH /qms-core/deviation-request/:id/capa-implementation` is called (route name pending Open Question 12), THE Deviation_Module SHALL confirm that the Session_User is the assigned QA_Manager on the `CAPA_IMPLEMENTATION` step.
3. IF the Session_User is not the assigned QA_Manager, THEN THE Deviation_Module SHALL return 403.
4. IF the `CAPA_IMPLEMENTATION` step is not `PENDING` or `IN_PROGRESS`, THEN THE Deviation_Module SHALL return 409.
5. WHEN the QA_Manager first saves CAPA data, THE Deviation_Module SHALL set the step and the QA_Manager Step_User_Record to `IN_PROGRESS`.
6. WHEN the QA_Manager adds implementation information to an existing `MITIGATION_PLAN` or `PREPARE_CAPA_PLAN` record, THE Deviation_Module SHALL write only to that record's `implementation_date`, `remark` and `status` columns, and SHALL leave `root_cause`, `action_plan`, `responsible_user`, `target_date` and `created_by` unchanged (see Open Question 9).
7. THE Deviation_Module SHALL let the QA_Manager add and update multiple `IMPLEMENT_CAPA_PLAN` records with `root_cause`, `action_plan`, responsible user, responsible department, `target_date`, `implementation_date`, `status` and `remark`.
8. THE Deviation_Module SHALL accept optional attachments of type `CAPA` on implementation records.
9. THE Deviation_Module SHALL reject an Action_Plan_Record UUID that does not belong to the request with 400.
10. THE Deviation_Module SHALL accept the Action_Plan_Record `status` values `PENDING`, `IN_PROGRESS` and `COMPLETED` only.

### Requirement 13: CAPA effectiveness decision

**User Story:** As a QA Manager, I want to declare the CAPA effective or not, so that the deviation is closed or rejected.

#### Acceptance Criteria

1. THE Deviation_Module SHALL accept `is_capa_effective` values `YES` and `NO` only and store the value in `deviation_requests.is_capa_effective`.
2. WHEN `is_capa_effective = YES`, THE Deviation_Module SHALL require an effectiveness remark, store it in `effectiveness_remarks`, accept optional attachments of type `EFFECTIVENESS`, set the request status to `ACCEPTED`, set the `CAPA_IMPLEMENTATION` step to `COMPLETED`, and set the QA_Manager Step_User_Record to `COMPLETED`.
3. WHEN `is_capa_effective = NO`, THE Deviation_Module SHALL require a rejection reason, store it in `effectiveness_remarks`, set the request status to `REJECTED`, set the step to `REJECTED`, and set the QA_Manager Step_User_Record to `REJECTED`.
4. IF the remark or reason is empty, THEN THE Deviation_Module SHALL return 400 and change nothing.
5. WHEN a final effectiveness decision is requested, THE Deviation_Module SHALL require that at least one `IMPLEMENT_CAPA_PLAN` record exists (assumed default, to be confirmed).
6. THE Deviation_Module SHALL run the decision in one transaction with the step row locked, so a repeated call returns 409.
7. IF the request is `ACCEPTED` or `REJECTED`, THEN THE Deviation_Module SHALL reject every further write to it with 409.

### Requirement 14: Listing API

**User Story:** As a user, I want a list of the deviations relevant to me, so that I can find my pending work.

#### Acceptance Criteria

1. WHEN `GET /qms-core/deviation-request/` is called, THE Deviation_Module SHALL return for each request: request UUID, request number, plant UUID and name, business unit UUID and name, product UUID and name, requested-by UUID and name, status, current workflow step, requested date, approved date, approved-by UUID and name (see Open Question 10).
2. THE Deviation_Module SHALL derive approved date and approved-by from the completed `DEVIATION_APPROVAL` step and its Step_User_Record, and return empty values when not approved.
3. THE Deviation_Module SHALL derive the current workflow step as the highest-sequence Workflow_Step of the request.
4. WHILE the Session_User is an Initiator, THE Deviation_Module SHALL return only that user's own requests.
5. WHILE the Session_User is an assigned CFT_Member, THE Deviation_Module SHALL return the requests where the user is assigned.
6. WHILE the Session_User is the assigned PQ_Head or QA_Manager, THE Deviation_Module SHALL return the requests where the user is assigned on the approval or CAPA step.
7. WHERE the visibility of other roles (for example `SUPER_ADMIN`, plant or BU wide) applies, THE Deviation_Module SHALL apply the rule decided under Open Question 11.
8. THE Deviation_Module SHALL paginate with `page`, `filtersJSON`, `sortOptionJSON` and a whitelisted `DeviationRequestModelMap`, with page size `commonConstants.NO_OF_RECORDS_PER_PAGE`, and return the existing list envelope `{totalRecords, noOfRecordsPerPage, <items>}`.
9. IF `filtersJSON` or `sortOptionJSON` is not valid JSON, THEN THE Deviation_Module SHALL return 400.
10. THE Deviation_Module SHALL support search by request number and filter by status, type, criticality, plant, business unit and current step, using UUIDs for entity filters.
11. THE Deviation_Module SHALL return the list with a fixed number of queries per page (joins or `IN` fetches, no N+1), always bounded by `LIMIT`.
12. THE Deviation_Module SHALL NOT return internal numeric IDs.

### Requirement 15: Detail API

**User Story:** As a user, I want one response that shows the full state of a deviation step by step, so that the UI can render each stage.

#### Acceptance Criteria

1. WHEN `GET /qms-core/deviation-request/:id` is called with a UUID, THE Deviation_Module SHALL return a step-wise response and overall workflow information.
2. THE Deviation_Module SHALL return for Step 1: request details, plant, business unit, product with part and serial number, Initiator, Attachments, CFT members and the step status.
3. THE Deviation_Module SHALL return for Step 2: each CFT member's assessment, plan records and individual Step_User_Record status.
4. THE Deviation_Module SHALL return for Step 3: all CFT information, the approval decision, remark, attachments, PQ_Head and status.
5. THE Deviation_Module SHALL return for Step 4: existing plans, implementation information, `IMPLEMENT_CAPA_PLAN` records, attachments, the effectiveness decision, the QA_Manager and status.
6. THE Deviation_Module SHALL return overall workflow information: each step's name, sequence, status, current step, and assigned users with their statuses.
7. THE Deviation_Module SHALL return an empty object or empty array, not null, for a step that has not started.
8. IF the Session_User may not view the request under Requirement 14, THEN THE Deviation_Module SHALL return 404 or 403 as decided under Open Question 11.
9. THE Deviation_Module SHALL load the detail with a bounded number of queries.

### Requirement 16: UUID and response rules

**User Story:** As a frontend developer, I want stable public identifiers, so that no internal ID leaks.

#### Acceptance Criteria

1. THE Deviation_Module SHALL use UUIDs in every path parameter and request body reference (plant, business unit, product, department, responsible user, plan record, attachment) and resolve them to internal IDs in the backend.
2. THE Deviation_Module SHALL NOT return any numeric database ID in any response.
3. THE Deviation_Module SHALL NOT change a UUID on update.
4. IF a path or body value is not a valid UUID, THEN THE Deviation_Module SHALL return 400.
5. THE Deviation_Module SHALL verify that every referenced UUID belongs to the request or to the allowed master data before using it.
6. WHERE a table has no `uuid` column (users, CFT members, workflow steps), THE Deviation_Module SHALL use the approach chosen under Open Question 13.
7. THE Deviation_Module SHALL bind request bodies to `apimodel` types and SHALL NOT bind to `entity` or `model` types.
8. THE Deviation_Module SHALL replace the numeric `PlantID`, `BuID` and `ProductID` fields in the existing `DeviationRequest` API model with UUID fields, treated as a breaking change per Open Question 14.

### Requirement 17: Date and time presentation

**User Story:** As a user, I want readable dates, so that I can read the screen without conversion.

#### Acceptance Criteria

1. THE Deviation_Module SHALL format response dates as `02 Jan 2006` (for example `26 Dec 2026`) and times as `03:04 PM` (for example `04:30 PM`).
2. THE Deviation_Module SHALL convert database datetimes to Asia/Kolkata, the zone already used by `pkg/utils/date.go`, and SHALL format only in the response layer.
3. THE Deviation_Module SHALL keep database values in their native `datetime` type.
4. WHEN a date is null or zero, THE Deviation_Module SHALL return an empty string.
5. THE Deviation_Module SHALL return date-only fields (target date, implementation date, validity) as a date, and event timestamps (created, completed) as date and time in separate fields or one combined string as decided under Open Question 15.
6. THE Deviation_Module SHALL reuse or extend the helper in `pkg/utils/date.go` without duplicating it.

### Requirement 18: Authorization and workflow integrity

**User Story:** As a compliance owner, I want each action restricted to the right person and step, so that the workflow cannot be bypassed.

#### Acceptance Criteria

1. THE Deviation_Module SHALL take the acting user from the Session_User and SHALL NOT read user identity or role from the request body.
2. THE Deviation_Module SHALL check authorization using the existing `middleware.Access()`, the Casbin policy and the role codes in `roles`, and SHALL NOT hard-code numeric role IDs.
3. THE Deviation_Module SHALL define role code constants for Initiator, CFT, PQ Head and QA Manager in `entity/commonConstants/constants.go` using the verified codes (`INITIATOR`, `CFT`, `QA_MANAGER`, and the PQ Head code chosen under Open Question 4).
4. THE Deviation_Module SHALL check the request status, the Workflow_Step status and the Step_User_Record status before every write.
5. THE Deviation_Module SHALL permit only forward transitions: step 2 only after step 1 is `COMPLETED`, step 3 only after step 2 is `COMPLETED`, step 4 only after step 3 is `COMPLETED`.
6. IF a Workflow_Step or Step_User_Record is `COMPLETED` or `REJECTED`, THEN THE Deviation_Module SHALL return 409 on every write to it.
7. THE Deviation_Module SHALL keep the request status consistent with the workflow: `DRAFT` while step 1 is `IN_PROGRESS`, `SUBMITTED` from submission until a final decision, `REJECTED` after a rejection at step 3 or 4, `ACCEPTED` after an effective CAPA.
8. THE Deviation_Module SHALL run every multi-table write in a single transaction with `defer tx.Rollback()`.
9. THE Deviation_Module SHALL use parameterized queries and only whitelisted identifiers.
10. THE Deviation_Module SHALL add a unique key on (`deviation_request_id`, `step_name`) in `deviation_workflow_steps` and on (`deviation_workflow_steps_id`, `assigned_user_id`) in `deviation_workflow_steps_users`, to make duplicate step creation impossible at database level, subject to Open Question 16.
11. THE Deviation_Module SHALL deliver the Casbin policy rows for the new routes as a migration or documented seed, after confirmation, and SHALL NOT change the Casbin matcher.
12. THE Deviation_Module SHALL return generic error messages and SHALL NOT return SQL, driver text or stack traces.
13. THE Deviation_Module SHALL treat `plant_id` and `bu_id` as immutable once the request is a Submitted_Request (Requirement 6, AC 10 and 11) for every write path that updates `deviation_requests`, including the paths added for Requirements 7 to 13.

### Requirement 19: Notifications

**User Story:** As a CFT member, PQ Head or QA Manager, I want an email when work is assigned to me, so that I act on time.

#### Acceptance Criteria

1. WHEN a request is submitted, THE Deviation_Module SHALL send the existing `DEVIATION_REQUEST_REVIEW` email to each assigned CFT_Member through `CommunicationService`, using the member's own user data.
2. WHEN a Draft is saved, THE Deviation_Module SHALL send no email.
3. WHILE `IsEmailSendingEnabled` is not `YES`, THE Deviation_Module SHALL send no email.
4. WHEN the `DEVIATION_APPROVAL` or `CAPA_IMPLEMENTATION` step is created, WHERE templates are provided under Open Question 17, THE Deviation_Module SHALL email the assigned PQ_Head or QA_Manager.
5. IF an email fails to send, THEN THE Deviation_Module SHALL log the error and SHALL NOT roll back or fail the workflow transaction.
6. THE Deviation_Module SHALL send emails only after the database transaction commits.
7. THE Deviation_Module SHALL NOT include tokens or passwords in any email.

### Requirement 20: Existing code reconciliation and quality gates

**User Story:** As a maintainer, I want the new work to fit the existing code and be tested, so that the module stays maintainable.

#### Acceptance Criteria

1. THE Deviation_Module SHALL extend the existing files (`web/DeviationRequest.go`, `service/DeviationRequest.go`, `repo/*Deviation*.go`, converters, `apimodel/core/request.go` and `response.go`) and SHALL NOT create duplicate functions.
2. THE Deviation_Module SHALL add a new file only where no existing file owns the concern, and SHALL name that file in the plan.
3. THE Deviation_Module SHALL reconcile `model.DeviationRequest`, `entity.DeviationRequest`, the converters and the repo SQL with the live `deviation_requests` columns, removing the five dropped columns (see Open Question 16).
4. THE Deviation_Module SHALL write new SQL with explicit columns, `*Context` calls, `deleted_at IS NULL`, `sql.ErrNoRows` mapped to 404 and MySQL error 1062 mapped to 409.
5. THE Deviation_Module SHALL add Wire providers for any new repo or service and regenerate `wire_gen.go` with `wire`, never by hand.
6. THE Deviation_Module SHALL add a doc comment to each new function.
7. THE Deviation_Module SHALL add table-driven unit tests with fakes for the service rules and `httptest` tests for each new or changed handler, and an integration test behind `//go:build integration` for the transactions, locking and SQL, run only against a dedicated test database.
8. THE Deviation_Module SHALL include a concurrency test that submits for the same step from several goroutines and asserts one step closure and one next-step row, run with `go test -race`.
9. THE Deviation_Module SHALL pass `gofmt -l` on touched files, `go build ./...`, `go vet ./...` and `go test ./...`, and the final report SHALL list the results actually observed.
10. THE Deviation_Module SHALL add no new dependency without a prior proposal.
11. THE Deviation_Module SHALL update the README route list and `postman/` assets for the new routes.
12. THE Deviation_Module SHALL cover the Plant/BU restriction (Draft allowed; Submitted_Request with a different value rejected; same value accepted; missing request returns 404), the pointer semantics (not sent, sent empty, sent value) and the attachment add and delete rules (foreign UUID rejected with nothing deleted, limit counted after deletions, uploaded objects removed when the write fails) with tests.

## Open Questions

Each item must be answered before the design is finalized. Nothing here has been invented. Where a proposal is shown, it is only a suggestion.

1. **BU codes for the request number.** The example uses `EPD`, but `business_units.code` holds `1111` for EPD India, and Safety Gloves has `NULL`. Which value goes into `{BU_CODE}`: the numeric DB codes, or short abbreviations (`EPD`, `GMD-IP`, `GMD-CA`, ...)? What are the abbreviations for the eight units, and what is the code for Safety Gloves? What should happen for a BU with no mapped code?
2. **Sequence row.** `module_request_sequences` has no rows and no key column. Should a migration insert the single row (`dev = 0`)? Is there one global sequence, or one per BU or per financial year? Does `dev` reset each financial year?
3. **CFT selection.** `cft_members.deviation_type` is nullable. Does `NULL` mean "all types"? Must the plant also match (the table has `plant_id`)? What happens when a user appears in several departments? The live enum value is `CANGE_MGMT` (typo); no change is proposed, only noted.
4. **PQ Head and QA Manager resolution.** Both `PLANT_QUALITY_HEAD` and `PQ_MANAGER` exist. Which code is the "PQ Head"? How is the right person chosen when several users hold the role: by plant, by BU, or first match? `user_roles` has no plant scope, and `user_plant_roles` (used in `repo/User.go`) is absent from the `qms_test` database. Which database and table is authoritative? Is the Session `Role` string a single active role?
5. **Investigation and Root Cause Analysis records.** The `plan_type` enum has no investigation type, and the `investigation_remark` column no longer exists on `deviation_requests`. Should the Investigation/RCA be a plan type (needs an enum migration), a `PREPARE_CAPA_PLAN` row, or a free-text field on `deviation_cft_members` (needs a column)?
6. **File upload.** S3 upload, key generation and content-type detection already exist (see Current state). `file_path` holds the object key. Who may download which attachment, and does the inline base64 response in `GET /:id` stay, given a 100 MB per-file limit and up to 15 files per request? Is a 100 MB limit compatible with the server's `readTimeout` and `writeTimeout` of 2 seconds in `config.yaml`?
7. **Attachment categories to `attachment_type`.** Proposed (to confirm): Specification/Drawing Reference = `DRAWING`, Reference Documents = `REF_DOCUMENT`, feasibility attachments = `FEASIBILITY`, validation attachments = `RISK`, approval = `APPROVAL`, CAPA = `CAPA`, effectiveness = `EFFECTIVENESS`. "Reference Attachment" has no obvious type (`IMMEDIATE_ACTION` is the only unused one). Which type, if any, does it use? Attachments have no CFT-member link, so per-member attribution relies on `created_by`.
8. **Responsible department.** `deviation_action_plan` has no department column. Options: derive it from the responsible user's `cft_members` or `deviation_cft_members` row, or add a `responsible_department_id` column. A user can sit in several departments and the responsible user may not be a CFT member. Which option?
9. **QA Manager implementation data on CFT rows.** `implementation_date`, `remark` and `status` already exist on `deviation_action_plan` and the CFT flow does not use them, so no schema change appears needed. The CFT `status` default is `PENDING`. Is it acceptable that a CFT record's `status` and `remark` are later used by the QA Manager? Is an implementation attachment tied to the row via `deviation_action_plan_id` enough? Is a link from an `IMPLEMENT_CAPA_PLAN` record to the plan it implements needed (needs a column)?
10. **Approved date and approved-by.** `deviation_requests` has no such columns. Is deriving them from the `DEVIATION_APPROVAL` step acceptable, or should columns be added? For a rejected request, are they empty or filled?
11. **Visibility beyond the stated roles.** What do `SUPER_ADMIN`, plant heads, BU quality leads and department heads see? Are plant and BU scopes applied? Is a user outside the allowed set answered with 403 or 404?
12. **Route names.** `/:id/feasibility-risk-assessment`, `/:id/approval`, `/:id/capa-implementation` are suggestions. Confirm them, and confirm whether actions such as "save" and "final submit" use one route with a flag or two routes. Confirm whether the existing `DELETE /:id` stays, and whether it may be used for non-drafts.
13. **UUIDs for users, CFT members and workflow steps.** `users` has no `uuid`. Requested-by, approved-by and responsible user need public identifiers. Options: add `users.uuid` (migration, backfill, breaking nothing), or return another stable identifier. CFT members and steps are only returned nested, so they may need no UUID.
14. **Breaking API change.** The existing `POST` and `PATCH` bodies use numeric `plantID`, `buID`, `productID`. Moving to UUIDs changes the contract. Is there a deployed client? If so, should the change be versioned?
15. **Date format detail.** Should the time be a separate field from the date? Existing `ConvertDBDateTimeToHumanReadableIST` returns `02 Jan 2006, 03:04 PM`. Confirm the preferred shape.
16. **Schema changes and migrations.** The deviation tables have no migration files, and `schema_migrations` holds version `1798540757`, which does not match the repo's sequence. Should a baseline migration be created first? Which of these gaps get a migration: unique keys on steps and step-users, the sequence row, the `uuid` on users, the department column, an investigation plan type? Request-number uniqueness also needs a rule for drafts, because `deviation_request_no` is NOT NULL and UNIQUE (a draft needs a placeholder, a nullable column, or a draft-number scheme). No schema change is made before approval.
17. **Notifications.** Only the CFT review email exists. Are separate templates and subjects needed for PQ Head, QA Manager, Initiator (rejection or acceptance) and reminders? What are the escalation rules? The product rules mention CAPA targets of 10 days for critical and 15 days for non-critical deviations; should the system enforce them on `target_date`?
18. **Audit log.** `deviation_requests_logs` is a snapshot table with NOT NULL `item_code` and `batch_no`. When must a row be written (each status change, each submission)? What fill values apply to `item_code` and `batch_no`? Is `products.batch_no` the source?
19. **Financial year.** No project convention exists in code. Is it April to March (FY26 = 1 Apr 2026 to 31 Mar 2027, or 2025-26)? Is the date taken at submission time in Asia/Kolkata?
20. **Sending a rejected request back.** The requirements stop at `REJECTED` and `ACCEPTED`. Can an Initiator revise and resubmit a rejected request, and is a rejected-by-CFT path (`is_request_feasible = NO`) a block, an advisory, or a trigger for rejection at step 2?
21. **Existing live DB drift.** Confirm the live `qms_test` schema is the reference, and that the five dropped `deviation_requests` columns should be removed from the Go code rather than re-added to the table.
22. **Casbin and `Access()`.** `Access()` is enabled in `registry.go`, and `casbin_policy` holds 36 rows with none for deviation routes. Confirm which roles get which routes (the policy rows are access decisions, not derived from this spec).
23. **Attachment limits.** The existing code allows 10 files in total and also accepts `text/plain` and OOXML files. The requirement is 5 files per category, PDF/PNG/JPG/JPEG only, 100 MB each. Should the existing allow-list be narrowed for the deviation module, and is `MaxUploadSizeBytes` in the S3 config set to 100 MB?
24. **Deleted attachment objects.** Deleted attachments are soft-deleted in the database and their objects stay in the bucket. Is that retention acceptable, or should objects be removed after a retention period?
25. **Plant and BU lock scope.** The restriction applies from `SUBMITTED` onward and also to `ACCEPTED` and `REJECTED`. Is a controlled change of Plant or Business Unit ever needed (for example by an administrator or on resubmission after rejection, see Open Question 20)? The request number contains the BU code, so a later change would also affect it.
