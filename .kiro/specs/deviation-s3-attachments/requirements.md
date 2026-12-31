# Requirements Document

## Introduction

This feature adds file attachments to Deviation Management (QMS module NC). A user creates a deviation request together with files in one multipart request. The backend stores each file in the private Deviation S3 bucket and records it in the existing table `deviation_attachments`. `GET` of a single deviation request returns its attachments with file content inline.

The feature reuses the common S3 utility in `internal/aws/s3` (spec `s3-common-file-utility`). That utility is refactored so the bucket is passed per call, and a `DeleteFile` operation is added for compensating cleanup only. Bucket names move from a single `awsS3.bucket` key to a per-module map.

Scope limits:
- No schema change and no migration. `deviation_attachments.file_path` holds the object key.
- The original file name is stored as S3 object user metadata.
- The list endpoint is unchanged and returns no attachment data.
- No presigned or public URLs. Bucket names and object keys are never returned by the API.
- No authorization rules are invented. See Open Questions.

Product traceability: NC module, capabilities "reasons and evidence" and "full traceability" (`product.md`, section 5). Deviation-specific roles, approval hierarchy and per-deviation visibility are open decisions (`product.md`, section 16) and are not part of this feature.

## Glossary

- **Deviation_Service**: `DeviationRequestServiceImpl` in `services/core/service`.
- **Deviation_Handler**: `CreateDeviationRequestHandler` and `GetDeviationRequestbyIDHandler` in `services/core/web`.
- **Deviation_Repo**: `DeviationRequestRepoImpl` and `DeviationAttachmentRepoImpl` in `services/core/repo`.
- **S3_Client**: the `Client` type in `internal/aws/s3`, exposed to services through the `FileStorage` interface.
- **S3_Config**: the `Config` type in `internal/aws/s3`, loaded from the `awsS3` key of `config.yaml`.
- **Module_Bucket**: the S3 bucket name configured for one module under `awsS3.modules`. Modules are Deviation, DocumentManagement, ChangeManagement and CSR.
- **Deviation_Bucket**: the Module_Bucket for the Deviation module.
- **Object_Key**: the S3 object name, `deviation/<uuid v4>`, stored in `deviation_attachments.file_path`.
- **Attachment_Part**: one uploaded file in a multipart create request, with its attachment type and optional action plan ID.
- **Attachment_Type**: the value stored in `deviation_attachments.attachment_type` (an enum column).
- **Attachment_Validator**: the service-layer logic that checks count, size, declared type and detected content type of each Attachment_Part.
- **Detected_Content_Type**: the MIME type returned by `http.DetectContentType` on the first 512 bytes of a file.
- **Allowed_Content_Types**: the allow-list of Detected_Content_Type values (assumed default, see Open Questions).
- **Max_Attachments**: the maximum number of Attachment_Parts per create request (assumed default 10).
- **Max_Upload_Size**: `awsS3.maxUploadSizeBytes`, the per-file size limit.
- **Max_Request_Size**: the total multipart body limit, `Max_Attachments * Max_Upload_Size` plus 1 MiB for the JSON part (assumed default).
- **Compensating_Cleanup**: best-effort deletion of already-uploaded objects after a later step fails.
- **Original_Filename_Metadata**: the S3 user-metadata key `original-filename` holding a sanitized, URL-encoded original file name.
- **Session_User**: the user ID from `projectContext.GetSessionFromContext`.

## Requirements

### Requirement 1: Multipart create contract

**User Story:** As a quality engineer, I want to create a deviation request and attach evidence files in one request, so that evidence is stored together with the deviation.

#### Acceptance Criteria

1. WHEN a create request has the content type `application/json`, THE Deviation_Handler SHALL process the request as it does today and create the deviation request with no attachments.
2. WHEN a create request has the content type `multipart/form-data`, THE Deviation_Handler SHALL read the deviation JSON from the form field `data`, the files from the repeated file field `attachments`, the attachment types from the repeated form field `attachmentTypes`, and the optional action plan IDs from the repeated form field `actionPlanIds`.
3. WHEN a multipart create request is received, THE Deviation_Handler SHALL pair the n-th `attachments` file with the n-th `attachmentTypes` value and the n-th `actionPlanIds` value.
4. IF the number of `attachmentTypes` values differs from the number of `attachments` files, THEN THE Deviation_Handler SHALL respond with HTTP 400.
5. IF the `actionPlanIds` field is present and its number of values differs from the number of `attachments` files, THEN THE Deviation_Handler SHALL respond with HTTP 400.
6. WHEN an `actionPlanIds` value is the empty string or the field is absent, THE Deviation_Handler SHALL treat the attachment as not linked to an action plan.
7. IF an `actionPlanIds` value is not a positive integer, THEN THE Deviation_Handler SHALL respond with HTTP 400.
8. IF the `data` field is missing, is not valid JSON, contains unknown fields, or fails the validation rules of the existing deviation request model, THEN THE Deviation_Handler SHALL respond with HTTP 400 and the standard validation envelope.
9. IF an `attachmentTypes` value is empty, longer than 50 characters, or contains characters other than letters, digits, underscore, space and hyphen, THEN THE Deviation_Handler SHALL respond with HTTP 400.
10. THE Deviation_Handler SHALL limit the multipart body to Max_Request_Size and SHALL respond with HTTP 413 when the body exceeds it.
11. THE Deviation_Handler SHALL ignore any client-supplied `createdBy`, `filePath`, bucket or object key value.
12. WHERE a multipart request contains no `attachments` file, THE Deviation_Handler SHALL create the deviation request with no attachments.

### Requirement 2: Attachment validation

**User Story:** As a system owner, I want uploaded files checked before they are stored, so that unsafe or oversized files are rejected.

#### Acceptance Criteria

1. IF a create request contains more than Max_Attachments Attachment_Parts, THEN THE Attachment_Validator SHALL reject the request with HTTP 400 before any upload.
2. IF an Attachment_Part is empty or larger than Max_Upload_Size, THEN THE Attachment_Validator SHALL reject the request with HTTP 400 before any upload.
3. WHEN an Attachment_Part is validated, THE Attachment_Validator SHALL compute the Detected_Content_Type from the first 512 bytes of the file content.
4. IF the Detected_Content_Type is not in Allowed_Content_Types, THEN THE Attachment_Validator SHALL reject the request with HTTP 400 before any upload.
5. THE Attachment_Validator SHALL use the Detected_Content_Type, not the client-declared content type, as the content type stored with the object.
6. THE Deviation_Service SHALL validate the deviation request fields before it validates any Attachment_Part.
7. THE Deviation_Service SHALL validate all Attachment_Parts before it uploads the first file.
8. WHEN an action plan ID is supplied for an Attachment_Part, THE Deviation_Service SHALL accept the ID only if the action plan exists, is not soft-deleted, and belongs to the deviation request being created or returned. IF the action plan does not satisfy these conditions, THEN THE Deviation_Service SHALL respond with HTTP 400. (Because the deviation request does not yet exist during create, a create request with an action plan ID is rejected with HTTP 400. See Open Questions.)

### Requirement 3: Upload and key generation

**User Story:** As a security reviewer, I want object keys generated by the backend, so that clients cannot choose storage paths.

#### Acceptance Criteria

1. WHEN an Attachment_Part is uploaded, THE Deviation_Service SHALL generate the Object_Key as `deviation/` followed by a new UUID v4, with no file extension and no part of the original file name.
2. THE Deviation_Service SHALL obtain the Deviation_Bucket from the S3_Config module resolver and SHALL NOT contain a hardcoded bucket name.
3. WHEN an Attachment_Part is uploaded, THE S3_Client SHALL store the Detected_Content_Type as the object content type and the Original_Filename_Metadata as object user metadata.
4. WHEN the original file name is stored as metadata, THE S3_Client SHALL remove control characters including CR and LF, truncate the name to 255 bytes, and URL-encode it so the stored value is ASCII.
5. IF an upload of any Attachment_Part fails, THEN THE Deviation_Service SHALL perform Compensating_Cleanup for every object uploaded earlier in the same request, SHALL NOT write to the database, and SHALL respond with a generic error that contains no bucket, key or SDK text.
6. THE Deviation_Service SHALL upload all files before it starts the database transaction.

### Requirement 4: Transactional persistence

**User Story:** As a quality engineer, I want a deviation and its attachment records saved together, so that no deviation has missing or partial attachment records.

#### Acceptance Criteria

1. WHEN all uploads succeed, THE Deviation_Repo SHALL insert the deviation request row and all attachment rows in one database transaction using the request context.
2. THE Deviation_Repo SHALL insert each attachment row with the new deviation request ID, the Attachment_Type, `file_path` equal to the Object_Key, a new UUID, and `created_by` equal to the Session_User.
3. WHERE an attachment has no action plan, THE Deviation_Repo SHALL insert NULL into `deviation_action_plan_id`.
4. IF no session exists in the request context, THEN THE Deviation_Service SHALL set `created_by` to NULL and SHALL NOT read `created_by` from the request body.
5. IF any insert or the commit fails, THEN THE Deviation_Repo SHALL roll back the transaction and return a generic 500 error without SQL or driver text.
6. IF the transaction fails after a successful upload, THEN THE Deviation_Service SHALL call `DeleteFile` for every uploaded Object_Key and SHALL log each cleanup failure with the request ID.
7. IF an Attachment_Type value is rejected by the database enum, THEN THE Deviation_Repo SHALL return HTTP 400 and THE Deviation_Service SHALL perform Compensating_Cleanup.
8. WHEN a create request has no attachments, THE Deviation_Service SHALL create the deviation request with the same result as before this feature.
9. THE Deviation_Service SHALL NOT call `DeleteFile` for any object other than one uploaded in the current request.

### Requirement 5: Retrieval with attachments

**User Story:** As a quality engineer, I want to open a deviation and see its attachments, so that I can review the evidence.

#### Acceptance Criteria

1. WHEN `GetDeviationRequestbyID` succeeds, THE Deviation_Service SHALL load the active attachment records of that deviation request with `deleted_at IS NULL`, using a parameterized query and the request context.
2. FOR EACH attachment record, THE Deviation_Service SHALL download the object from the Deviation_Bucket using `file_path` as the key, read at most Max_Upload_Size + 1 bytes, and close the body.
3. IF an object exceeds Max_Upload_Size bytes when read, THEN THE Deviation_Service SHALL fail the request with a generic HTTP 500 error.
4. THE Deviation_Handler SHALL return an `attachments` array in the deviation response, each item containing `uUID`, `attachmentType`, `deviationActionPlanId` (omitted when none), `fileName` (omitted when unknown), `contentType`, and `fileData` as `data:<contentType>;base64,<content>`.
5. WHEN a deviation request has no active attachment records, THE Deviation_Handler SHALL return an empty `attachments` array.
6. THE Deviation_Handler SHALL NOT include the bucket name, Object_Key, `file_path` or any URL in any response.
7. IF the S3 object for one attachment cannot be downloaded, THEN THE Deviation_Service SHALL log the failure with the request ID and fail the whole request with the error mapped by the S3_Client (404 for a missing object, otherwise a generic 500).
8. WHEN `ListDeviationRequest` is called, THE Deviation_Service SHALL return no attachment records and SHALL NOT call S3.
9. THE Deviation_Handler SHALL keep every existing field of the deviation response unchanged.

### Requirement 6: Dynamic bucket in the common S3 utility

**User Story:** As a developer of another module, I want to pass a bucket per call, so that each module uses its own bucket through one client.

#### Acceptance Criteria

1. THE S3_Client SHALL provide `UploadFile(ctx, bucket, key, file)`, `DownloadFile(ctx, bucket, key)` and `DeleteFile(ctx, bucket, key)`, each returning `errors.Response`.
2. THE S3_Client SHALL reuse one SDK client created once in `NewClient`.
3. IF the bucket is empty, shorter than 3 or longer than 63 characters, contains characters other than lowercase letters, digits, dots and hyphens, or does not start and end with a letter or digit, THEN THE S3_Client SHALL return HTTP 400 without calling the SDK.
4. WHEN a key fails `validateObjectKey`, THE S3_Client SHALL return HTTP 400 without calling the SDK.
5. WHEN `DeleteFile` succeeds or the object does not exist, THE S3_Client SHALL return nil.
6. WHEN `DownloadFile` succeeds, THE S3_Client SHALL return the content type from the object and the `original-filename` metadata value, URL-decoded, in `FileDownload.FileName`.
7. THE S3_Client SHALL keep the existing size limit, default content type, error mapping and request-ID logging, and SHALL NOT log credentials, file content or metadata values.
8. THE `FileStorage` interface, all fakes and all existing tests in `internal/aws/s3` SHALL be updated to the new signatures without removing or weakening any assertion.
9. THE `internal/aws/s3` package SHALL NOT import `service`, `web`, `repo`, `model` or `apimodel`.

### Requirement 7: Module bucket configuration

**User Story:** As an operator, I want one bucket per module in configuration, so that I can deploy each module's storage separately.

#### Acceptance Criteria

1. THE S3_Config SHALL contain `region`, `endpoint`, `usePathStyle`, `maxUploadSizeBytes` and `modules` with the keys `deviation`, `documentManagement`, `changeManagement` and `csr`, and SHALL NOT contain the former `bucket` key.
2. THE S3_Config SHALL provide `BucketForModule(module) (string, bool)` that returns the configured bucket and true only when the value is non-empty.
3. WHEN the application starts, THE S3_Config validation SHALL require `region`, `maxUploadSizeBytes` greater than 0, and a non-empty `modules.deviation`.
4. WHERE `modules.documentManagement`, `modules.changeManagement` or `modules.csr` is empty, THE S3_Config validation SHALL accept the configuration, and a call to `BucketForModule` for that module SHALL return false.
5. IF `BucketForModule` returns false when a service needs a bucket, THEN THE service SHALL respond with a generic HTTP 500 error and log the module name.
6. THE `config.yaml.template` SHALL contain only placeholder bucket values labelled as examples, and no credentials.
7. THE S3_Client SHALL obtain credentials only from the SDK default credential chain.

### Requirement 8: Security and data exposure

**User Story:** As a security reviewer, I want attachment handling to leak nothing internal, so that storage details and file names cannot be abused.

#### Acceptance Criteria

1. THE Deviation_Handler SHALL return error messages that contain no SQL, driver text, SDK text, bucket name or Object_Key.
2. THE Deviation_Service SHALL NOT log file content, base64 data, or metadata values.
3. THE Deviation_Service SHALL NOT use `GetDeviationAttachmentDetails` in the new flow.
4. THE Deviation_Handler SHALL NOT bind the client-settable `apimodel.DeviationAttachment.filePath` in the new flow.
5. WHEN `Access()` is disabled, THE feature SHALL add no code that enables, disables or bypasses `Access()` or changes Casbin matchers.

### Requirement 9: Tests and baseline repair

**User Story:** As a maintainer, I want the new behavior tested and the existing Plant tests compiling, so that `go test ./...` is reliable.

#### Acceptance Criteria

1. THE test suite SHALL update `services/core/service/Plant_test.go` and `services/core/web/Plant_test.go` to the current Plant signatures without deleting or weakening any test.
2. THE Deviation_Service tests SHALL use hand-written fakes and cover: single and multiple attachments, bucket selection, unique keys without the original name, attachment row fields, S3 upload failure with cleanup, S3 download failure, database failure with cleanup of every key, invalid file type, oversized file, too many files, soft-deleted attachments excluded, empty attachment list, and absence of bucket or key in the response.
3. THE Deviation_Handler tests SHALL use `httptest` and cover the unchanged JSON path and the multipart path with success, a missing attachment type, an invalid attachment type, an invalid `data` field and a count mismatch.
4. THE S3_Client tests SHALL cover bucket validation, per-call bucket selection, `DeleteFile`, metadata write and read, and SHALL pass with `go test -race`.
5. THE repository SQL SHALL be covered by an integration test behind `//go:build integration` against a dedicated test database, or the final report SHALL state the gap.
6. THE final report SHALL list each command run and its actual result.

### Requirement 10: Documentation

**User Story:** As a developer or API client author, I want the contract documented, so that I can call and operate the feature.

#### Acceptance Criteria

1. THE README SHALL document the multipart create contract with a request example and a `curl` example.
2. THE README SHALL document the GET response with attachments, including a response example and the base64 size note.
3. THE README SHALL document the `awsS3.modules` configuration and the IAM permissions `s3:PutObject`, `s3:GetObject` and `s3:DeleteObject` on each Module_Bucket, and SHALL state that this supersedes the earlier "no delete permission" guidance (OI-2).
4. THE README SHALL state that no schema change or migration is required.

## Open Questions and Assumed Defaults

Assumed defaults are technical proposals, not confirmed business requirements.

| # | Item | Assumed default | Status |
|---|---|---|---|
| 1 | Allowed file types | `application/pdf`, `image/png`, `image/jpeg`, `text/plain; charset=utf-8`, and OOXML (`.docx`, `.xlsx`). `http.DetectContentType` reports OOXML and ZIP as `application/zip`, so the allow-list accepts `application/zip` and an additional check on the declared file extension (`.docx`, `.xlsx`) is applied. | Unconfirmed. Business must confirm the list. |
| 2 | Max attachments per request | 10 | Assumed |
| 3 | Max request size | `Max_Attachments * Max_Upload_Size + 1 MiB` | Assumed |
| 4 | Attachment_Type values | `attachment_type` is an enum. The allowed values are not in the repository. Until confirmed from the live schema (`SHOW CREATE TABLE deviation_attachments`), the handler checks format only (Requirement 1.9) and the database rejects invalid values (Requirement 4.7). | Open |
| 5 | Missing S3 object on GET | Fail the whole request (404 for a missing object, otherwise 500). A partial response could hide missing evidence. | Assumed |
| 6 | Action plan ID on create | The action plan belongs to a deviation request that does not exist yet, so create rejects `actionPlanIds` with a non-empty value. The column and response field remain for later flows. | Assumed. Confirm whether attachments can be added to an existing request through another endpoint. |
| 7 | Authorization | No per-deviation authorization exists and `Access()` is disabled in `registry.go`. Any caller can create and read attachments. Roles, plant and business-unit visibility are open decisions (`product.md`, section 16). No rules are invented. | Gap, to be reported |
| 8 | `created_by` | Taken from the session. NULL when no session exists (all requests while `Access()` is disabled). | Assumed |
| 9 | Base64 response size | A response with 10 files of Max_Upload_Size is about 1.33 times the raw size and is held in memory. Recommended future work: a streaming download endpoint per attachment. Not part of this feature. | Risk noted |
| 10 | Optional modules | `documentManagement`, `changeManagement` and `csr` buckets are optional at startup and checked when used. Buckets are not assumed to exist. | Assumed |
| 11 | Original file name | Stored as S3 metadata. S3 metadata is not queryable and is lost if the object is rewritten without it. A `file_name` column would be more durable but needs a migration. | Accepted by user |
| 12 | IAM | `s3:DeleteObject` is added for compensating cleanup only. | Approved |
