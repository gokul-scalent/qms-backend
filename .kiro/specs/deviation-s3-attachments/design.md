# Design Document: Deviation S3 Attachments

## Overview

Deviation create accepts multipart uploads. The service validates, uploads to the Deviation bucket, writes the request and attachment rows in one transaction, and deletes uploaded objects if the transaction fails. Deviation GET reads the attachment rows and downloads each object into the response as a base64 data URI.

Language: Go 1.23.8 (existing codebase). Layering follows `structure.md`: `web` → `service` → `repo`. No new dependency. No schema change. Wire providers are regenerated with `~/go/bin/wire` from `services/core/app`; `wire_gen.go` is never edited by hand.

### Findings from the current code

| Area | Current state | Consequence |
|---|---|---|
| `web/DeviationRequest.go` | Create decodes JSON only; no `createdBy`; no attachments | Add content-type branch. JSON branch stays byte-for-byte equivalent. |
| `service/DeviationRequest.go` | Holds only `DeviationRequestRepo` | Constructor gains attachment repo, `FileStorage`, bucket resolver, limits. |
| `repo/DeviationRequest.go` | `CreateDeviationRequest` uses `r.db.Exec` without ctx; `GetDeviationRequestbyID` uses `SELECT *` and maps every error to 404 | Add a transactional create method. Leave the existing method for the zero-attachment path. |
| `repo/DeviationAttachment.go` | Inserts `DeviationActionPlan.ID` directly (0 violates the FK); `GetDeviationAttachmentDetails` concatenates identifiers into SQL | New methods insert NULL for 0 and use parameterized SQL. The old methods are not called. |
| `internal/aws/s3` | One bucket in `Client`; `UploadFile(ctx,key,file)`, `DownloadFile(ctx,key)` | Bucket becomes a parameter; `DeleteFile` added. |
| Plant tests | `service/Plant_test.go` and `web/Plant_test.go` do not compile | Early repair task (user approved). |
| `Access()` | Disabled | No session in context. `created_by` is NULL. Authorization gap reported. |

## Architecture

```mermaid
flowchart LR
  C[Client] -->|multipart or JSON| H[web: DeviationRequest handler]
  H -->|entity.DeviationRequest + AttachmentInputs| S[service: DeviationRequestServiceImpl]
  S -->|UploadFile / DeleteFile / DownloadFile| F[FileStorage = s3.Client]
  S -->|CreateDeviationRequestWithAttachments tx| R[repo: DeviationRequest + DeviationAttachment]
  R --> DB[(MySQL)]
  F --> B[(Deviation bucket)]
```

### Create flow

1. Handler reads `Content-Type`. `application/json` follows the existing path. `multipart/form-data` follows the new path. Any other type returns 400 (as today: the JSON decode fails).
2. Handler wraps the body with `http.MaxBytesReader(Max_Request_Size)`, parses the form, decodes `data` strictly (`DisallowUnknownFields`) and validates with the existing validator, then builds `[]entity.AttachmentInput` (Body, Size, FileName, DeclaredType, AttachmentType, ActionPlanID).
3. Service validates the deviation request, then every attachment (count, size, detected type, extension rule). No side effects yet.
4. Service resolves the bucket, generates keys, uploads sequentially. On the first failure it deletes the keys already uploaded and returns.
5. Service calls one repo method that opens a transaction, inserts the deviation request, inserts each attachment, commits.
6. On any repo error the service deletes every uploaded key and returns the repo error (already generic).
7. With zero attachments the service skips steps 4 to 6 and calls the existing `CreateDeviationRequest` repo method.

### Get flow

1. Service loads the request (existing repo method).
2. Service calls `ListActiveByDeviationRequestID(ctx, id)`.
3. For each row: `DownloadFile(ctx, bucket, file_path)`, `io.ReadAll(io.LimitReader(body, max+1))`, close body, fail if length exceeds max.
4. Entity attachments carry the transient fields. The converter builds the `data:` URI.

Downloads run sequentially. The base64 response is held in memory (Open Question 9 in requirements).

## Components and Interfaces

### Form contract (multipart create)

| Part | Kind | Required | Meaning |
|---|---|---|---|
| `data` | text field | yes | JSON of the existing `coreAPIModel.DeviationRequest` |
| `attachments` | file field, repeated | no | files, in order |
| `attachmentTypes` | text field, repeated | yes when files exist | n-th value is the type of n-th file |
| `actionPlanIds` | text field, repeated | no | n-th value is the action plan of n-th file; empty string means none |

Parsing helper `parseDeviationMultipart(c) (*coreAPIModel.DeviationRequest, []entity.AttachmentInput, errors.Response)` lives in `web/DeviationRequest.go` (or `web/deviationMultipart.go`). Limits come from the handler registry options (`DeviationLimits`), not from globals.

Example:

```
curl -X POST http://localhost:8080/qms-core/deviation-request/ \
  -H "token: $TOKEN" \
  -F 'data={"title":"..."};type=application/json' \
  -F 'attachments=@evidence1.pdf' -F 'attachmentTypes=EVIDENCE' \
  -F 'attachments=@photo.png'     -F 'attachmentTypes=EVIDENCE'
```

(`EVIDENCE` is a placeholder. Real enum values are confirmed from the live schema, Open Question 4. The exact route path is read from `registry.go` during the README task.)

### `internal/aws/s3`

```go
type Client struct { api api; maxUploadSize int64 }          // bucket field removed

func (c *Client) UploadFile(ctx context.Context, bucket, key string, file entity.FileUpload) errors.Response
func (c *Client) DownloadFile(ctx context.Context, bucket, key string) (entity.FileDownload, errors.Response)
func (c *Client) DeleteFile(ctx context.Context, bucket, key string) errors.Response

func validateBucketName(bucket string) bool   // 3-63, [a-z0-9.-], starts/ends alnum
func sanitizeFileNameForMetadata(name string) string
func decodeFileNameFromMetadata(v string) string
```

- The `api` interface gains `DeleteObject`.
- `UploadFile` sets `Metadata: {"original-filename": sanitized}` when `file.FileName` is non-empty. The sanitizer removes bytes below 0x20 and 0x7F, truncates to 255 bytes on a rune boundary, then `url.PathEscape`s the result so the value is ASCII.
- `DownloadFile` reads `out.Metadata["original-filename"]` (the SDK lower-cases keys), `url.PathUnescape`s it, and falls back to "" on error.
- `DeleteFile` validates bucket and key, calls `DeleteObject`, maps errors with `mapAWSError`. A missing key returns nil because S3 `DeleteObject` succeeds for missing keys.
- `entity.FileDownload` gains `FileName string`.
- Logs: start/complete/failure with request ID. The bucket and key may appear in logs (as today for keys) but never in API responses. Metadata values and content are not logged.

### Config

```go
type ModuleBuckets struct {
    Deviation          string `mapstructure:"deviation"`
    DocumentManagement string `mapstructure:"documentManagement"`
    ChangeManagement   string `mapstructure:"changeManagement"`
    CSR                string `mapstructure:"csr"`
}
type Config struct {
    Region string; Endpoint string; UsePathStyle bool; MaxUploadSizeBytes int64
    Modules ModuleBuckets `mapstructure:"modules"`
}
type Module string
const ( ModuleDeviation Module = "deviation"; ModuleDocumentManagement Module = "documentManagement"
        ModuleChangeManagement Module = "changeManagement"; ModuleCSR Module = "csr" )
func (c Config) BucketForModule(m Module) (string, bool)
```

`validate()` requires region, `MaxUploadSizeBytes > 0` and `Modules.Deviation` non-empty. Other modules are validated at use time by `BucketForModule`.

The service must not import `internal/aws/s3`. The service defines a small interface and the app provides the adapter:

```go
// service/service.go (above the marker)
type BucketResolver interface { DeviationBucket() (string, bool) }
type DeviationAttachmentLimits struct {
    MaxAttachments int; MaxFileSizeBytes int64; AllowedContentTypes map[string]struct{}
}
```

`app/config.go` provides `NewDeviationBucketResolver(*awss3.Config) service.BucketResolver` and `NewDeviationAttachmentLimits(*awss3.Config) service.DeviationAttachmentLimits` (max size from `MaxUploadSizeBytes`; count and allow-list are constants in `service/constants.go`, labelled assumed).

### Service

```go
type DeviationRequestServiceImpl struct {
    deviationRequestRepo    DeviationRequestRepo
    deviationAttachmentRepo DeviationAttachmentRepo
    fileStorage             FileStorage
    buckets                 BucketResolver
    limits                  DeviationAttachmentLimits
}
func NewDeviationRequestServiceImpl(repo DeviationRequestRepo, attRepo DeviationAttachmentRepo,
    fs FileStorage, b BucketResolver, l DeviationAttachmentLimits) (*DeviationRequestServiceImpl, error)
```

Interface changes (above the DO NOT ADD markers):
- `FileStorage`: new signatures plus `DeleteFile`.
- `DeviationRequestService`: `CreateDeviationRequest(ctx, req entity.DeviationRequest)` is kept for JSON clients and the existing tests. Add `CreateDeviationRequestWithAttachments(ctx, req entity.DeviationRequest, files []entity.AttachmentInput) (int, errors.Response)`. `CreateDeviationRequest` delegates with nil files.
- `DeviationRequestRepo`: add `CreateDeviationRequestWithAttachments(ctx, req entity.DeviationRequest, attachments []entity.DeviationAttachment) (int, errors.Response)`.
- `DeviationAttachmentRepo`: add `ListActiveByDeviationRequestID(ctx, id int) ([]entity.DeviationAttachment, errors.Response)`.

Download helper `readAttachment(ctx, bucket, row) (entity.DeviationAttachment, errors.Response)` closes the body with `defer`.

### Repo

`CreateDeviationRequestWithAttachments` runs in one repo method (transaction stays inside the repo, per `database-guidelines`):

```go
tx, err := r.db.BeginTxx(ctx, nil)
defer tx.Rollback()
// INSERT deviation_requests (same columns as CreateDeviationRequest) via tx.ExecContext
// id := LastInsertId
// for each attachment: INSERT deviation_attachments (uuid, deviation_request_id, deviation_action_plan_id NULLIF, attachment_type, file_path, created_by NULL when 0)
// tx.Commit()
```

`DeviationRequestRepoImpl` already holds `*sqlx.DB`. To avoid a cross-repo import, the attachment insert is a private helper `insertDeviationAttachmentTx(ctx, tx, ...)` in `repo/DeviationAttachment.go` called from the request repo (same package). Error mapping: 1062 → 409, enum/data errors (MySQL 1265, 1366, 1292) → 400, FK error 1452 → 400, others → log and generic 500.

`ListActiveByDeviationRequestID`:

```sql
SELECT id, uuid, deviation_request_id, deviation_action_plan_id, attachment_type, file_path, created_by, created_at
FROM deviation_attachments
WHERE deviation_request_id = ? AND deleted_at IS NULL
ORDER BY id ASC LIMIT ?
```

The limit is a constant upper bound (assumed 100) to keep results bounded. An index on `deviation_request_id` is probably provided by the FK; the integration test or the schema dump confirms it (no migration is created by this feature).

### Entity, converters and API models

- `entity.AttachmentInput`: `Body io.Reader`, `Size int64`, `FileName`, `DeclaredType`, `AttachmentType`, `ActionPlanID int`. No `filePath`.
- `entity.DeviationAttachment` gains transient `FileName`, `ContentType string`, `Data []byte`.
- `entity.DeviationRequest` gains `Attachments []DeviationAttachment`.
- New `coreAPIModel.DeviationRequestAttachmentResponse{UUID "uUID", AttachmentType, DeviationActionPlanID *int "deviationActionPlanId,omitempty", FileName "fileName,omitempty", ContentType, FileData}`.
- `DeviationRequestResponse` gains `Attachments []DeviationRequestAttachmentResponse` with `json:"attachments"`. The converter always sets a non-nil slice for the single GET. The List converter path leaves it nil, and the list response type is left unchanged so List output does not change (if the shared type would add `"attachments": null` to list items, use `omitempty` and set an empty slice only in the GET converter).
- Converter function `DeviationAttachmentEntityToDeviationRequestAttachmentResponse` builds `fileData` with `base64.StdEncoding`.

### Error mapping summary

| Cause | Status |
|---|---|
| Bad `data`, count mismatch, bad type, bad plan ID, validator rejection | 400 |
| Body above Max_Request_Size | 413 |
| S3 object missing on GET | 404 (generic text) |
| S3, DB, cleanup, bucket not configured | 500 generic |

## Data Models

No table or column changes. `deviation_attachments` columns used: `id`, `uuid`, `deviation_request_id`, `deviation_action_plan_id` (nullable), `attachment_type`, `file_path` (object key), `created_by`, `created_at`, `deleted_at`.

S3 object: key `deviation/<uuid v4>`, `Content-Type` = detected type, user metadata `original-filename` (ASCII, URL-escaped).

## Error Handling

- Real errors are logged once with the request ID where first caught. Client messages are generic.
- Cleanup runs with a context detached from request cancellation (`context.WithoutCancel(ctx)` plus a 10 s timeout) so a client disconnect does not skip deletion. Cleanup failures are logged and do not change the response.
- A panic-free path: all parse results are checked.
- `Access()` is untouched. No session means `created_by` is NULL.

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Multipart parsing pairs fields or rejects

For any list of files, attachment types and action plan ID values, the parser returns attachments whose n-th element has the n-th type and n-th plan ID when the counts match and every value is valid, and returns a 400 error otherwise (type count mismatch, plan ID count mismatch, non-positive-integer plan ID, invalid type format).

**Validates: Requirements 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.9**

### Property 2: Validation failure has no side effects

For any create request containing at least one file that is over the size limit, empty, of a disallowed detected type, or more files than Max_Attachments, the service returns 400 and makes zero upload, delete and database calls.

**Validates: Requirements 2.1, 2.2, 2.4, 2.7**

### Property 3: Keys and bucket selection

For any set of valid files with any original names, every uploaded key matches `^deviation/[0-9a-f-]{36}$`, all keys are distinct, no key contains the original name, every upload targets the configured Deviation bucket, and the upload content type equals the detected content type.

**Validates: Requirements 2.5, 3.1, 3.2**

### Property 4: File name metadata round trip

For any string, the sanitized metadata value is ASCII, has no control characters, is at most the bounded length, and decoding it yields the input with control characters removed and truncated to the bound.

**Validates: Requirements 3.3, 3.4, 6.6**

### Property 5: Cleanup invariant

For any number of files n and any failure point (the k-th upload, or the database transaction), the set of keys passed to `DeleteFile` equals the set of keys successfully uploaded, each deleted once, no other key is deleted, and the database is written only when all uploads succeeded.

**Validates: Requirements 3.5, 4.6, 4.9**

### Property 6: Attachment row mapping

For any set of valid files, types, optional plan IDs and session or no session, the attachment rows passed to the repo carry the generated keys as `file_path`, the submitted types, the plan ID or none, and `created_by` equal to the session user or none.

**Validates: Requirements 4.2, 4.3, 4.4**

### Property 7: Download round trip without leakage

For any set of stored attachments with arbitrary bytes, content types and file names, the response `fileData` decodes to the original bytes, `contentType` and `fileName` match, and the serialized response contains neither the bucket name nor any object key.

**Validates: Requirements 5.2, 5.4, 5.6, 8.1**

### Property 8: Bucket name validation

For any string, `validateBucketName` returns true exactly when the string is 3 to 63 characters of lowercase letters, digits, dots and hyphens that starts and ends with a letter or digit, and no SDK call is made otherwise.

**Validates: Requirements 6.3**

### Property 9: Module bucket resolution and config validation

For any module bucket map, `validate()` succeeds exactly when region is set, the size limit is positive and the Deviation bucket is non-empty, and `BucketForModule` returns (bucket, true) exactly for modules whose value is non-empty.

**Validates: Requirements 7.2, 7.3, 7.4**

## Testing Strategy

Standard `testing` only, table-driven, hand-written fakes, no new libraries. Property tests use `testing/quick` or a seeded `math/rand` loop of at least 100 iterations and carry the tag `Feature: deviation-s3-attachments, Property N: <title>`.

| Layer | Tests |
|---|---|
| `internal/aws/s3` | Properties 4 and 8; examples for per-call bucket, `DeleteFile`, metadata write/read; run with `-race` |
| `internal/aws/s3` config | Property 9 (update the existing config property test) |
| `service` | Properties 2, 3, 5, 6, 7 with fakes; examples for ordering, download failure, missing records, oversized object, bucket unavailable |
| `web` | Property 1 for the parser; `httptest` examples for JSON path, multipart success, missing type, invalid type, bad `data`, count mismatch, 413 |
| `repo` | Integration tests behind `//go:build integration` (transaction commit and rollback, NULL plan ID, soft-deleted rows excluded, FK/enum error mapping). If no test database exists, the report names the gap. |
| Authorization | Not applicable. No authorization exists and none is faked. Reported as a gap. |

Property-based testing is not used for SQL, wiring, config template or README work.
