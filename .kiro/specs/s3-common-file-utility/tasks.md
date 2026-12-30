# Implementation Plan: S3 Common File Utility

## Overview

Build the shared storage utility in `internal/aws/s3` (Go) with `UploadFile` and `DownloadFile`, the `entity.FileUpload` and `entity.FileDownload` types, HTTP helpers in `pkg/utils/file.go`, the `service.FileStorage` interface, config, and Wire providers. The work starts with a gate task that confirms the AWS SDK dependency approval before `go.mod` changes.

Out of scope until the user answers the open items (see requirements.md, Open Items): `DeleteFile` (OI-2), choosing and changing a first adopting module, its routes, handlers, repo methods and Casbin rows (OI-3), legacy `file_path` URL migration (OI-4), removing `filePath` from the attachment API and adding file metadata columns (OI-5), and per-module file type or size limits (OI-6). Requirements 9 and 10 apply to the adopting module and have no task here.

The design does not use a property-based testing library. Each correctness property is a table-driven test plus a loop of inputs from `math/rand` with a fixed seed (at least 100 iterations), tagged `Feature: s3-common-file-utility, Property N`. Only the standard `testing` package is used.

## Tasks

- [x] 1. Confirm SDK dependency approval and add the pinned dependency
  - [x] 1.1 Obtain explicit user approval for the AWS SDK for Go v2 dependency
    - Use the user_input tool to ask whether `github.com/aws/aws-sdk-go-v2`, `config`, `service/s3` and `smithy-go` are approved, and whether the proposed version pin is acceptable
    - Present the alternatives from design decision 1: hand-written SigV4 over `net/http`, MinIO client, `aws-sdk-go` v1
    - If approval is not given, stop the remaining tasks and report; do not edit `go.mod`
    - _Requirements: 11.1, OI-1_
  - [x] 1.2 Add the approved dependencies with a Go 1.23-compatible pin
    - Choose module versions whose own `go.mod` says `go 1.23` or lower (design decision 2; for example `service/s3@v1.89.2`, `config@v1.31.17`) and run `go get` for each
    - Run `go mod tidy`, then review the `go.mod` and `go.sum` diff
    - Confirm the `go` and `toolchain` lines in `go.mod` are unchanged; if they changed, revert and choose older versions
    - No other new dependency and no test library
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5_

- [x] 2. Add the file entities and the S3 config
  - [x] 2.1 Create `entity/File.go`
    - Define `FileUpload` (`Body io.Reader`, `Size int64`, `ContentType string`, `FileName string`) and `FileDownload` (`Body io.ReadCloser`, `ContentType string`, `ContentLength int64`, `LastModified time.Time`) with doc comments
    - _Requirements: 1.1, 2.1, 2.2_
  - [x] 2.2 Create `internal/aws/s3/config.go`
    - Define `Config` with `mapstructure` tags `region`, `bucket`, `endpoint`, `usePathStyle`, `maxUploadSizeBytes`
    - Add a validate function that fails when `Region` or `Bucket` is empty or `MaxUploadSizeBytes <= 0`
    - No credential fields
    - _Requirements: 6.1, 6.2, 6.6, 6.8_
  - [x] 2.3 Write property test for config validation
    - **Property 10: Config validation**
    - Table and random `Config` values in `internal/aws/s3/config_test.go`; error returned exactly when `Region` or `Bucket` is empty or `MaxUploadSizeBytes <= 0`
    - **Validates: Requirements 6.2**

- [x] 3. Implement object key generation and validation
  - [x] 3.1 Create `internal/aws/s3/key.go`
    - Implement `validateObjectKey` with the rules in Requirement 3.7 (non-empty, at most 512 bytes, characters `A-Za-z0-9-_./`, no leading `/`, no `//` or `://`, no empty, `.` or `..` segment)
    - Implement `BuildObjectKey(prefix, originalFileName)` returning `<prefix>/<uuid v4><ext>`, where `<ext>` is the lower-case `a-z0-9` extension of at most 10 characters or empty; a prefix that fails validation returns a 400 `errors.Response`
    - Use the existing `github.com/google/uuid`
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.9_
  - [x] 3.2 Write property test for key safety
    - **Property 5: Generated keys are safe, valid and unrelated to the file name**
    - Names with `../`, spaces, unicode, no extension, upper-case and over-long extensions, in `internal/aws/s3/key_test.go`
    - **Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.9**
  - [x] 3.3 Write property test for key uniqueness
    - **Property 6: Generated keys are unique**
    - **Validates: Requirements 3.5**
  - [x] 3.4 Write property test for key validation rules
    - **Property 7: Key validation matches the rules and blocks SDK calls** (rule part: `validateObjectKey` equals the Requirement 3.7 rules for generated strings; the no-SDK-call part is covered in task 4.9)
    - **Validates: Requirements 3.6, 3.7**

- [x] 4. Implement the S3 client
  - [x] 4.1 Create `internal/aws/s3/errors.go`
    - Implement `mapAWSError`: `NoSuchKey`, `NotFound` (typed, or `smithy.APIError` code `NoSuchKey` / `NotFound`) to 404 with `errors.NOT_FOUND_ERROR`; `context.DeadlineExceeded` to `errors.NewResponseError(http.StatusGatewayTimeout, errors.GATEWAY_TIMEOUT_ERROR)`; everything else to 500 with `errors.INTERNAL_SERVER_ERROR`
    - Messages must not contain AWS text, bucket or key
    - `GATEWAY_TIMEOUT_ERROR` and `NewResponseError` already exist in `pkg/errors`; do not edit that package
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.6_
  - [x] 4.2 Write property test for error mapping
    - **Property 8: Storage errors map to safe responses**
    - `internal/aws/s3/errors_test.go` with constructed `types.NoSuchKey`, `types.NotFound`, a generic `smithy.GenericAPIError`, `context.DeadlineExceeded`, and random error text; assert status, message, and that no message contains the error text, bucket or key
    - **Validates: Requirements 5.1, 5.2, 5.3, 5.4**
  - [x] 4.3 Create `internal/aws/s3/client.go`
    - Define the unexported `api` interface (`PutObject`, `GetObject`) and `Client` (`api`, `bucket`, `maxUploadSize`)
    - `NewClient(cfg *Config) (*Client, error)`: validate config, load the AWS default credential chain with `config.LoadDefaultConfig` and `cfg.Region`, apply `Endpoint` and `UsePathStyle` when set, make no network call
    - `UploadFile`: validate key, nil body, size range; default content type `application/octet-stream`; `PutObject` with bucket, key, body, `ContentLength`, `ContentType`; no ACL; do not close the body; map errors with `mapAWSError`
    - `DownloadFile`: validate key; `GetObject`; content length -1 when absent; content type default; return an empty `FileDownload` with a nil `Body` on error
    - Log with `pkg/log` as `core>internal>aws>s3: <action> started|completed`, the request ID from `pkg/context` (empty is fine), log the real error once, key only in error logs
    - Import only `entity`, `pkg/errors`, `pkg/log`, `pkg/context`, the standard library and the SDK
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 3.8, 4.1, 4.2, 4.5, 5.5, 5.6, 6.3, 6.4, 6.5, 8.3, 8.4, 12.1, 12.2, 12.3, 12.4_
  - [x] 4.4 Write property test for upload to storage
    - **Property 1: Valid upload reaches storage unchanged**
    - Fake `api` records calls in `internal/aws/s3/client_test.go`; assert one `PutObject` with bucket, key, `ContentLength` and content type (default when empty)
    - **Validates: Requirements 1.1, 1.2, 1.6, 1.7**
  - [x] 4.5 Write property test for invalid upload input
    - **Property 2: Invalid upload input is rejected before any SDK call**
    - Nil body, size <= 0, size over the limit; assert 400 and zero fake calls
    - **Validates: Requirements 1.3, 1.4, 1.5**
  - [x] 4.6 Write property test for download metadata
    - **Property 3: Download maps stored metadata**
    - Random bytes, present or absent content type and length, last-modified; assert bytes, length or -1, type or default, and time
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4**
  - [x] 4.7 Write property test for failed downloads
    - **Property 9: Failed download returns no open body**
    - Random SDK errors and invalid keys; assert nil `Body`
    - **Validates: Requirements 2.5, 2.6**
  - [x] 4.8 Write property test for the upload and download round trip
    - **Property 4: Upload then download round trip**
    - In-memory fake `api` that stores and returns bytes; random byte sequences within the size limit
    - **Validates: Requirements 1.1, 2.1, 13.2**
  - [x] 4.9 Write property test for invalid keys at the client
    - **Property 7: Key validation matches the rules and blocks SDK calls** (client part)
    - Invalid keys passed to `UploadFile` and `DownloadFile` return 400 with zero fake calls
    - **Validates: Requirements 3.8**

- [x] 5. Checkpoint - Ensure all tests pass
  - Run `gofmt -l` on touched files, `go build ./...`, `go vet ./...` and `go test ./internal/aws/s3/...`; ask the user if questions arise.

- [x] 6. Add the HTTP file helpers
  - [x] 6.1 Create `pkg/utils/file.go`
    - `DetectContentType(f io.ReadSeeker) (string, error)`: sniff the first 512 bytes with `http.DetectContentType`, seek back to 0
    - `StreamFileResponse(c *gin.Context, f entity.FileDownload, fileName string)`: set `Content-Type`, `Content-Length` when known, RFC 6266 `Content-Disposition: attachment` (use `mime.FormatMediaType`, which emits the `filename*` form for non-ASCII; strip CR and LF first), `X-Content-Type-Options: nosniff`, `Cache-Control: private, no-store`; copy with a fixed-size buffer; log the error and abort the connection when the copy fails after headers; do not close `Body`
    - Use the key's last segment as the file name when `fileName` is empty (the caller supplies the key-derived name through a small exported helper or parameter, as designed)
    - _Requirements: 4.3, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 7.8_
  - [x] 6.2 Write property test for content type detection
    - **Property 11: Content type detection preserves the reader**
    - `pkg/utils/file_test.go`; random bytes; non-empty type and reader back at position 0
    - **Validates: Requirements 7.1**
  - [x] 6.3 Write property test for header injection
    - **Property 12: Content-Disposition cannot be injected**
    - Names with quotes, CR, LF, semicolons and non-ASCII; `httptest` recorder; header has no raw CR or LF, starts with `attachment`, decodes back to the name
    - **Validates: Requirements 7.2, 7.4**
  - [x] 6.4 Write property test for streaming
    - **Property 13: Streaming preserves bytes**
    - Random byte sequences, including ones larger than the copy buffer; body equals input; `Content-Length` equals the length when known; other headers per Requirement 7.2
    - **Validates: Requirements 7.3, 7.6**

- [x] 7. Wire the utility into the application
  - [x] 7.1 Add the `FileStorage` interface to `services/core/service/service.go`
    - Declare `UploadFile(ctx, key string, file entity.FileUpload) errors.Response` and `DownloadFile(ctx, key string) (entity.FileDownload, errors.Response)` above the `DO NOT ADD CODE BELOW THIS LINE` marker; keep the marker last
    - Do not add a new service, handler, route or repo method
    - _Requirements: 8.1, 8.2, 8.7_
  - [x] 7.2 Add config to `services/core/app/config.go` and `config.yaml.template`
    - Add field `AWSS3 s3.Config` with `mapstructure:"awsS3"` and `NewS3Config() *s3.Config`
    - Add the `awsS3` section to `config.yaml.template` with placeholders only (`region`, `bucket`, `endpoint: ""`, `usePathStyle: false`, `maxUploadSizeBytes: 26214400`, labeled as an assumed default)
    - Do not edit `config.yaml`, change `initConfig` behavior, or enable env overrides
    - _Requirements: 6.1, 6.7, 8.8_
  - [x] 7.3 Register providers in `services/core/app/wire.go` and regenerate
    - Add `NewS3Config`, `s3.NewClient` and `wire.Bind(new(service.FileStorage), new(*s3.Client))` above the marker
    - Run `cd services/core/app && wire`; if `wire` is not on PATH, try `~/go/bin/wire`; if missing, report the blocker and do not hand-edit `wire_gen.go`
    - Note: Wire only builds `*s3.Client` when a provider set consumer needs it; if Wire rejects an unused provider, report it and ask rather than adding a consumer
    - Run `go build ./...`
    - _Requirements: 8.5, 8.6, 8.8_

- [x] 8. Integration test and documentation
  - [x] 8.1 Write the integration round-trip test
    - `internal/aws/s3/client_integration_test.go` with `//go:build integration`; read endpoint, bucket and region from environment variables for a dedicated test bucket or LocalStack/MinIO; upload then download and compare bytes; use a unique key prefix; clean up with the SDK client directly in the test file, not through the utility
    - If no bucket or endpoint is available, do not run it and state that in the report
    - _Requirements: 13.2, 13.3_
  - [x] 8.2 Update `README.md`
    - Document the `awsS3` config keys, the required IAM permissions (`s3:PutObject`, `s3:GetObject` on the bucket objects; no delete or list), the default credential chain, and local setup with an AWS profile or LocalStack/MinIO endpoint
    - _Requirements: 13.4_

- [x] 9. Final checkpoint - Ensure all tests pass
  - Run `gofmt -l` on touched files (empty output), `go build ./...`, `go vet ./...`, `go test ./...`; check `go list -deps ./internal/aws/s3` shows no import of `service`, `web`, `repo`, `model` or `apimodel` (Property 14); confirm `go.mod` `go` and `toolchain` lines are unchanged and `git status` shows only intended files. Report actual results, including packages with no tests and any command that could not run. Ask the user if questions arise.
  - _Requirements: 8.3, 11.2, 13.5_

## Notes

- Tasks marked with `*` are optional and can be skipped for faster MVP.
- Task 1.1 is a gate: no later task may run until the SDK dependency is approved.
- No task changes any module (deviation attachments or otherwise), routes, Casbin rows, migrations or `apimodel`; those depend on open items OI-2 to OI-6.
- Property 14 is verified in the final checkpoint with `go list`, not as a randomized test.
- Each property test is tagged `Feature: s3-common-file-utility, Property N`.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2"] },
    { "id": 2, "tasks": ["2.1", "2.2"] },
    { "id": 3, "tasks": ["2.3", "3.1", "4.1"] },
    { "id": 4, "tasks": ["3.2", "4.2", "4.3"] },
    { "id": 5, "tasks": ["3.3", "4.4"] },
    { "id": 6, "tasks": ["3.4", "4.5"] },
    { "id": 7, "tasks": ["4.6"] },
    { "id": 8, "tasks": ["4.7"] },
    { "id": 9, "tasks": ["4.8"] },
    { "id": 10, "tasks": ["4.9"] },
    { "id": 11, "tasks": ["5"] },
    { "id": 12, "tasks": ["6.1", "7.1", "7.2"] },
    { "id": 13, "tasks": ["6.2", "7.3"] },
    { "id": 14, "tasks": ["6.3"] },
    { "id": 15, "tasks": ["6.4"] },
    { "id": 16, "tasks": ["8.1", "8.2"] },
    { "id": 17, "tasks": ["9"] }
  ]
}
```
