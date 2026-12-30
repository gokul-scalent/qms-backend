# Implementation Plan: Deviation S3 Attachments

## Overview

Language: Go 1.23.8. Work proceeds in dependency order: repair the broken Plant tests, refactor the common S3 utility (dynamic bucket, `DeleteFile`, metadata, module config), add entity and converter types, add repo methods, build the service flows, add the handler, wire, document, and verify. No schema change and no migration. `wire_gen.go` is regenerated with `~/go/bin/wire` from `services/core/app` and never edited by hand. Run `gofmt -l` only on touched files. No new dependency is added. Do not enable or disable `Access()`.

## Tasks

- [x] 1. Repair the broken Plant tests (approved baseline fix)
  - [x] 1.1 Update `services/core/service/Plant_test.go` to current signatures
    - `NewPlantServiceImpl(PlantRepo, CommonFunctionRepo)`, string IDs for `UpdatePlant` and `DeletePlant`, four return values for `ListPlants`
    - Update the fakes to match the interfaces in `service/repo.go`. Do not delete, skip or weaken any test case.
    - _Requirements: 9.1_
  - [x] 1.2 Update `services/core/web/Plant_test.go` to current signatures
    - Fix `fakePlantService` (`DeletePlant` takes a string ID, `ListPlants` returns four values) to satisfy `service.PlantService`
    - Do not delete, skip or weaken any test case.
    - _Requirements: 9.1_

- [x] 2. Refactor the common S3 utility
  - [x] 2.1 Add module bucket configuration and `FileName` on downloads
    - In `internal/aws/s3/config.go`: remove `Bucket`; add `ModuleBuckets` struct, `Config.Modules`, `Module` type with constants `ModuleDeviation`, `ModuleDocumentManagement`, `ModuleChangeManagement`, `ModuleCSR`, and `Config.BucketForModule(Module) (string, bool)`
    - Update `validate()`: require region, `MaxUploadSizeBytes > 0`, non-empty `Modules.Deviation`; other modules optional
    - In `entity/File.go`: add `FileName string` to `FileDownload`
    - _Requirements: 6.6, 7.1, 7.2, 7.3, 7.4_
  - [x] 2.2 Make the client bucket-per-call and add `DeleteFile`
    - In `internal/aws/s3/client.go`: remove the `bucket` field; add `DeleteObject` to the `api` interface; change `UploadFile(ctx, bucket, key, file)` and `DownloadFile(ctx, bucket, key)`; add `DeleteFile(ctx, bucket, key) errors.Response` that returns nil for a missing key
    - Add `validateBucketName` (3 to 63 characters, `[a-z0-9.-]`, starts and ends with a letter or digit) and call it before the SDK in all three methods; return HTTP 400 on failure
    - Add `sanitizeFileNameForMetadata` (strip control characters including CR/LF, truncate to 255 bytes on a rune boundary, `url.PathEscape`) and `decodeFileNameFromMetadata`; write `original-filename` metadata on upload when `file.FileName` is set; read it into `FileDownload.FileName` on download
    - Keep the single SDK client initialization, size limit, default content type, `mapAWSError`, request-ID logging; never log content or metadata values
    - Update the `FileStorage` interface in `services/core/service/service.go` (above the DO NOT ADD marker) to the three new signatures
    - `internal/aws/s3` must not import `service`, `web`, `repo`, `model` or `apimodel`
    - _Requirements: 3.3, 3.4, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.9_
  - [x] 2.3 Update all existing S3 tests and fakes to the new signatures
    - Edit `client_test.go`, `client_integration_test.go`, `config_test.go`, `key_test.go` and `errors_test.go` as needed; replace `Config.Bucket` with `Modules.Deviation`; keep `S3_TEST_BUCKET` for the integration test and pass it as the bucket argument
    - Add a `DeleteObject` method to the fake `api`
    - Grep the whole module for other `FileStorage` implementations or fakes and update them
    - Do not remove or weaken any existing assertion
    - _Requirements: 6.8_
  - [x]* 2.4 Write property tests for bucket and file-name rules
    - **Property 4: File name metadata round trip**
    - **Property 8: Bucket name validation**
    - **Validates: Requirements 3.3, 3.4, 6.3, 6.6**
  - [x]* 2.5 Write the property test for module bucket resolution and config validation
    - **Property 9: Module bucket resolution and config validation**
    - Extend the existing config property test in `config_test.go`
    - **Validates: Requirements 7.2, 7.3, 7.4**
  - [x]* 2.6 Write unit tests for the client changes
    - Per-call bucket reaches the SDK input; `DeleteFile` success, missing key and error mapping; invalid bucket and key make no SDK call; metadata written on upload and read on download; run with `go test -race ./internal/aws/s3/...`
    - _Requirements: 6.1, 6.4, 6.5, 6.6, 6.7, 9.4_

- [x] 3. Application configuration
  - [x] 3.1 Update app config, template and adapters
    - `services/core/app/config.go`: add `NewDeviationBucketResolver(*awss3.Config) service.BucketResolver` and `NewDeviationAttachmentLimits(*awss3.Config) service.DeviationAttachmentLimits`; keep `NewS3Config`
    - Define `BucketResolver` and `DeviationAttachmentLimits` in `services/core/service/DeviationAttachmentTypes.go` (new file) so the service does not import `internal/aws/s3`
    - `services/core/app/config.yaml.template`: replace `awsS3.bucket` with `modules.{deviation, documentManagement, changeManagement, csr}` placeholder values labelled as examples; no credentials
    - _Requirements: 3.2, 7.1, 7.5, 7.6, 7.7_

- [x] 4. Entity, API model and converters
  - [x] 4.1 Add entity and API types
    - `entity/File.go` or `entity/DeviationAttachment.go`: add `AttachmentInput` (Body, Size, FileName, DeclaredType, AttachmentType, ActionPlanID); add transient `FileName`, `ContentType`, `Data []byte` to `DeviationAttachment`
    - `entity/DeviationRequest.go`: add `Attachments []DeviationAttachment`
    - `apimodel/core/response.go`: add `DeviationRequestAttachmentResponse` (`uUID`, `attachmentType`, `deviationActionPlanId` omitempty, `fileName` omitempty, `contentType`, `fileData`) and an `Attachments` field with `json:"attachments,omitempty"` on `DeviationRequestResponse` so the list output does not change
    - _Requirements: 1.11, 5.4, 5.8, 5.9, 8.4_
  - [x] 4.2 Add converters
    - `internal/converter/EntityToApi.go`: convert entity attachments to responses, build `fileData` as `data:<contentType>;base64,<content>`, and set a non-nil `attachments` slice in the single-GET converter only; never map `FilePath`
    - `internal/converter/ModelToEntity.go`: add a model-to-entity conversion for the list-by-request rows if the existing one is not sufficient
    - Add table-driven converter tests in `internal/converter/DeviationAttachment_test.go`
    - _Requirements: 5.4, 5.5, 5.6, 5.9_

- [x] 5. Repository layer
  - [x] 5.1 Add the active-attachment list method and the transactional attachment insert helper
    - `service/repo.go` (above the marker): add `ListActiveByDeviationRequestID(ctx, id int) ([]entity.DeviationAttachment, errors.Response)` to `DeviationAttachmentRepo`
    - `repo/DeviationAttachment.go`: implement it with a parameterized query, explicit columns, `deleted_at IS NULL`, `ORDER BY id`, bounded `LIMIT`, `SelectContext`; add private `insertDeviationAttachmentTx(ctx, tx, ...)` that inserts NULL for a zero action plan ID or zero `created_by`, using `ExecContext`
    - Map DB errors: 1062 to 409, 1452/1265/1366/1292 to 400, others logged and generic 500
    - Do not use or modify `GetDeviationAttachmentDetails`
    - _Requirements: 4.2, 4.3, 4.7, 5.1, 8.3_
  - [x] 5.2 Add the transactional create method
    - `service/repo.go` (above the marker): add `CreateDeviationRequestWithAttachments(ctx, req, attachments) (int, errors.Response)` to `DeviationRequestRepo`
    - `repo/DeviationRequest.go`: `BeginTxx(ctx, nil)`, `defer tx.Rollback()`, insert the request with the same columns as `CreateDeviationRequest` using `tx.ExecContext`, insert each attachment through `insertDeviationAttachmentTx`, commit; return generic errors only
    - Leave the existing `CreateDeviationRequest` unchanged
    - _Requirements: 4.1, 4.2, 4.5, 4.7, 4.8_
  - [x]* 5.3 Write repo integration tests
    - New file `repo/DeviationAttachment_integration_test.go` with `//go:build integration`, dedicated test database from environment variables, own data with UUIDs, cleanup
    - Cover commit with attachments, rollback when an attachment insert fails (no request row remains), NULL action plan, soft-deleted attachments excluded, enum or FK error mapping
    - If no test database is available, record the gap in the final report
    - _Requirements: 4.1, 4.3, 4.5, 5.1, 9.5_

- [x] 6. Service layer
  - [x] 6.1 Add the service interface changes, constants and attachment validator
    - `service/service.go` (above the marker): add `CreateDeviationRequestWithAttachments(ctx, req, files []entity.AttachmentInput) (int, errors.Response)` to `DeviationRequestService`; update the existing fakes of this interface in `web` tests
    - `service/constants.go`: `DEVIATION_MAX_ATTACHMENTS = 10` and the allow-list, both commented as assumed and unconfirmed
    - `service/DeviationAttachmentValidator.go`: validate count, empty and oversized files, read the first 512 bytes with `http.DetectContentType`, check the allow-list and, for `application/zip`, the `.docx`/`.xlsx` extension; return a reader that replays the sniffed bytes; reject any non-empty action plan ID on create
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.8_
  - [x] 6.2 Implement the create flow
    - `service/DeviationRequest.go`: extend the struct and `NewDeviationRequestServiceImpl(repo, attRepo, fileStorage, buckets, limits)`
    - `CreateDeviationRequestWithAttachments`: validate request fields, then all files, resolve the bucket (500 with module log if missing), generate `deviation/<uuid v4>` keys, upload sequentially with the sniffed type and original file name, then call the repo transaction method with `created_by` from `projectContext.GetSessionFromContext` (none when absent)
    - Compensating cleanup helper: delete exactly the keys uploaded in this request, using `context.WithoutCancel` plus a 10 second timeout, log failures with the request ID, never change the response
    - On an upload failure, clean up earlier keys and make no DB call. On a repo failure, clean up every key.
    - `CreateDeviationRequest` delegates with no files and keeps the existing non-transactional repo path when there are no attachments
    - _Requirements: 2.6, 2.7, 3.1, 3.2, 3.5, 3.6, 4.1, 4.2, 4.4, 4.6, 4.7, 4.8, 4.9, 8.1, 8.2_
  - [x] 6.3 Implement the get flow
    - `GetDeviationRequestbyID`: after the existing fetch, call `ListActiveByDeviationRequestID`, download each object from the Deviation bucket, read with `io.LimitReader(max+1)`, close the body, fail with a generic 500 when over the limit, return the S3-mapped error (404 for missing) otherwise, fill `Attachments` including `FileName` and `ContentType`
    - `ListDeviationRequest` stays unchanged and makes no attachment or S3 call
    - _Requirements: 5.1, 5.2, 5.3, 5.7, 5.8, 8.2_
  - [x]* 6.4 Write service tests for the create flow
    - New files `service/deviationFakes_test.go` (fake repos, fake `FileStorage` that records calls and buckets, fake resolver) and `service/DeviationRequest_create_test.go`
    - **Property 2: Validation failure has no side effects**
    - **Property 3: Keys and bucket selection**
    - **Property 5: Cleanup invariant**
    - **Property 6: Attachment row mapping**
    - Table-driven examples: one attachment, several attachments, validation before upload order, upload failure with no DB write, DB failure with cleanup of every key, invalid file type, oversized file, too many files, no files uses the old path, bucket not configured, action plan ID rejected on create
    - **Validates: Requirements 2.1, 2.2, 2.4, 2.5, 2.6, 2.7, 3.1, 3.2, 3.5, 3.6, 4.2, 4.3, 4.4, 4.6, 4.8, 4.9**
  - [x]* 6.5 Write service tests for the get flow
    - New file `service/DeviationRequest_get_test.go` using the fakes from 6.4
    - **Property 7: Download round trip without leakage**
    - Examples: multiple attachments, missing attachment records give an empty list, repo returns only active rows (fake asserts `deleted_at` filtering is the repo's job; the SQL itself is covered by 5.3 or reported as a gap), S3 download failure, missing S3 object gives 404, object over the size limit, List makes no S3 call
    - Authorization tests are not written: no authorization exists, and the gap is reported
    - **Validates: Requirements 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 5.8, 8.1**

- [x] 7. HTTP handler
  - [x] 7.1 Implement the multipart parser
    - New file `services/core/web/deviationMultipart.go`: `parseDeviationMultipart` reads `data` (strict JSON, existing validation), repeated `attachments`, `attachmentTypes`, `actionPlanIds`; pairs by index; checks counts, plan ID format and type format (length 1 to 50, letters, digits, underscore, space, hyphen); returns `entity.AttachmentInput` values with open file readers; closes the form on return
    - Return 400 on any violation. Do not read `createdBy`, `filePath`, bucket or key from the client.
    - _Requirements: 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 1.11, 1.12, 8.4_
  - [x] 7.2 Update the create and get handlers and registry options
    - `web/DeviationRequest.go`: branch on `Content-Type`; JSON keeps today's code path; multipart applies `http.MaxBytesReader(Max_Request_Size)` (413 on overflow), calls the parser and `CreateDeviationRequestWithAttachments`, and responds with the existing success message
    - Get handler returns the response with `attachments`
    - `web/registry.go`: add the request size limit to the options struct above the marker
    - Do not change `Access()`, CORS or Casbin
    - _Requirements: 1.1, 1.2, 1.8, 1.10, 5.4, 5.5, 5.6, 5.9, 8.1, 8.5_
  - [x]* 7.3 Write the parser property test
    - New file `web/deviationMultipart_test.go`
    - **Property 1: Multipart parsing pairs fields or rejects**
    - **Validates: Requirements 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.9**
  - [x]* 7.4 Write handler API tests
    - New file `web/DeviationRequest_attachments_test.go` with `httptest`, `gin.TestMode`, a fake `DeviationRequestService`
    - JSON create unchanged, multipart success, missing attachment type, invalid attachment type, invalid or missing `data`, count mismatch, body over the limit gives 413, GET response contains `attachments`, error bodies contain no SQL, SDK text, bucket or key; assert the envelope fields
    - _Requirements: 1.1, 1.4, 1.8, 1.9, 1.10, 5.4, 8.1, 9.3_

- [x] 8. Dependency injection
  - [x] 8.1 Update Wire providers and regenerate
    - `services/core/app/wire.go` (above the marker): add `NewDeviationBucketResolver`, `NewDeviationAttachmentLimits`, request size option provider as needed; keep `wire.Bind(new(service.FileStorage), new(*awss3.Client))`; confirm `DeviationAttachmentRepo` is bound
    - Run `cd services/core/app && ~/go/bin/wire`. Never edit `wire_gen.go` by hand. If `wire` fails, report the blocker.
    - _Requirements: 3.2, 7.1_

- [x] 9. Checkpoint - Ensure all tests pass
  - Run `go build ./...` and `go test ./internal/aws/s3/... ./internal/converter/... ./services/core/...`. Ensure all tests pass, ask the user if questions arise.

- [x] 10. Documentation
  - [x] 10.1 Update README
    - Multipart create contract, field table, `curl` example and request/response examples; GET response with `attachments` and the base64 size note; `awsS3.modules` configuration; IAM permissions `s3:PutObject`, `s3:GetObject`, `s3:DeleteObject` on each module bucket, noting this supersedes the earlier "no delete" guidance (OI-2); statement that no schema change or migration is needed; open questions and assumed defaults (file types, Max_Attachments, missing object, authorization gap, streaming endpoint suggestion)
    - Confirm the exact route paths from `registry.go` before writing examples
    - _Requirements: 10.1, 10.2, 10.3, 10.4_

- [x] 11. Verification
  - [x] 11.1 Run the verification commands and record results
    - `gofmt -l` on touched files only (output must be empty)
    - `go build ./...`, `go vet ./...`, `go test ./...`, `go test -race ./internal/aws/s3/...`
    - `go test -tags=integration ./...` only when a dedicated test database and test bucket are available; otherwise name the gap
    - Report the exact outcome of each command, including packages with no tests. Do not skip or weaken tests.
    - _Requirements: 9.4, 9.5, 9.6_

- [x] 12. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise. Then give the final summary: files changed, database impact (none), upload flow, download flow, tests executed with results, authorization gap, assumed defaults, and pending items.
  - _Requirements: 9.6_

## Notes

- Tasks marked with `*` are optional test sub-tasks. The steering rules in `testing-guidelines.md` still require tests for new logic, so skip them only with an explicit note in the report.
- Each task references specific requirements for traceability.
- Property tests use `testing/quick` or a seeded loop of at least 100 iterations and the tag `Feature: deviation-s3-attachments, Property N: <title>`.
- Task 1 is independent of the feature and unblocks `go test` in the `service` and `web` packages.
- Tasks 2.1 and 2.2 leave the `internal/aws/s3` package non-compiling between them. Do them back to back.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2"] },
    { "id": 1, "tasks": ["2.1"] },
    { "id": 2, "tasks": ["2.2"] },
    { "id": 3, "tasks": ["2.3"] },
    { "id": 4, "tasks": ["2.4", "2.5", "2.6"] },
    { "id": 5, "tasks": ["3.1", "4.1"] },
    { "id": 6, "tasks": ["4.2", "5.1"] },
    { "id": 7, "tasks": ["5.2", "6.1", "7.1"] },
    { "id": 8, "tasks": ["5.3", "6.2"] },
    { "id": 9, "tasks": ["6.3", "7.2", "7.3"] },
    { "id": 10, "tasks": ["6.4", "7.4", "8.1"] },
    { "id": 11, "tasks": ["6.5"] },
    { "id": 12, "tasks": ["9"] },
    { "id": 13, "tasks": ["10.1"] },
    { "id": 14, "tasks": ["11.1"] },
    { "id": 15, "tasks": ["12"] }
  ]
}
```
