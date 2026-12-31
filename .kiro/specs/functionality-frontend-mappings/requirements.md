# Requirements Document

## Introduction

This feature extends the existing Functionality APIs in the core service (`/qms-core/functionality`) so that one Functionality can own multiple Frontend Mappings. Data is stored in two tables: `functionalities` and `functionality_frontend_mappings`. A Frontend Mapping is either a URL or a TAG that identifies where the Functionality appears in the frontend. The Create, Get, Update and Delete operations are covered. The List operation keeps its current behavior.

Existing routes, the response envelope, and the layering (handler, service, repo) are preserved. Public identifiers in request and response bodies are UUIDs. Path parameters stay numeric.

### Assumed Defaults (not confirmed by the business; to be confirmed before design sign-off)

- AD-1: The existing `status`, `created_by` and `updated_by` columns of `functionalities` are kept.
- AD-2: The request field `mappingValue` is stored in the column `frontend_mapping`.
- AD-3: Two mappings are duplicates when their `mappingType` and trimmed `mappingValue` are equal (case-sensitive comparison).
- AD-4: A Functionality may be created with an empty or omitted `frontendMappings` list.
- AD-5: In an Update, a supplied `frontendMappings` list replaces the full set of mappings, matched by mapping UUID. An omitted list leaves mappings unchanged.
- AD-6: Allowed `apiMethod` values are GET, POST, PUT, PATCH and DELETE.
- AD-7: A database unique key on (`functionality_id`, `mapping_type`, `frontend_mapping`) is proposed. Its interaction with soft delete is decided in design.
- AD-8: The new DELETE route is added as a protected route. Casbin policy rows are delivered as a migration or seed script only after confirmation. `Access()` is not enabled by this feature.
- AD-9: Maximum lengths for `functionalityName`, `apiEndpoint` and `mappingValue` are taken from the live schema once it is available.

### Open Questions

- The live `SHOW CREATE TABLE functionalities` output is needed to confirm which of `uuid` and `deleted_at` exist and the `api_method` data type.
- The existing request and response fields `moduleID` (integer) and `uUID` conflict with the requested `moduleUUID`. Whether `moduleID` remains accepted for backward compatibility is to be confirmed.
- The role and plant permissions for the new DELETE route are not defined.
- The `deployments/migrations` numbering has a collision at `000002`. The number for the new migrations is to be confirmed.

## Glossary

- **Functionality_API**: The HTTP handlers under `/qms-core/functionality` in the core service.
- **Functionality_Service**: The service-layer component that applies business rules for Functionality operations.
- **Functionality_Repo**: The repository-layer component that runs SQL for `functionalities` and `functionality_frontend_mappings`.
- **Functionality**: A record in `functionalities` with `id`, `uuid`, `functionality_name`, `module_id`, `api_endpoint`, `api_method`, `created_at`, `updated_at` and `deleted_at`.
- **Frontend_Mapping**: A record in `functionality_frontend_mappings` with `id`, `uuid`, `functionality_id`, `frontend_mapping`, `mapping_type`, `created_at`, `updated_at` and `deleted_at`.
- **Mapping_Type**: The value `URL` or `TAG`.
- **Mapping_Value**: The request and response field `mappingValue`, stored in the column `frontend_mapping`.
- **Module**: A record in the `modules` table, identified publicly by its UUID.
- **Module_UUID**: The `moduleUUID` field holding the UUID of a Module.
- **Soft_Delete**: Setting `deleted_at` to the current time instead of removing the row.
- **Response_Envelope**: The JSON object `{code, status, message, data}` used by all existing responses.
- **Request_ID**: The identifier read from the request context and written to each log entry.

## Requirements

### Requirement 1: Atomic create with frontend mappings

**User Story:** As a QMS administrator, I want to create a Functionality together with its frontend mappings in one request, so that the Functionality is never saved without the mappings I requested.

#### Acceptance Criteria

1. WHEN a valid create request is received at `POST /qms-core/functionality/`, THE Functionality_API SHALL accept the fields `functionalityName`, `moduleUUID`, `apiEndpoint`, `apiMethod` and `frontendMappings`, where each mapping has `mappingType` and `mappingValue`.
2. WHEN a valid create request is received, THE Functionality_Repo SHALL insert the Functionality row and all Frontend_Mapping rows within one database transaction.
3. WHEN a valid create request is received, THE Functionality_Service SHALL generate a UUID for the Functionality and a UUID for each Frontend_Mapping.
4. IF any Frontend_Mapping insert fails, THEN THE Functionality_Repo SHALL roll back the transaction so that no Functionality row and no Frontend_Mapping row from that request remains.
5. IF the Functionality insert fails, THEN THE Functionality_Repo SHALL roll back the transaction and return a generic error without database or driver text.
6. WHEN a create request contains several mappings with Mapping_Type URL and several with Mapping_Type TAG, THE Functionality_Repo SHALL store every one of them linked to the new Functionality.
7. WHEN a create request contains an empty or omitted `frontendMappings` list, THE Functionality_Service SHALL create the Functionality with zero Frontend_Mapping rows (assumed default AD-4).
8. WHEN a Functionality is created, THE Functionality_API SHALL respond with the Response_Envelope, a success status, and the created Functionality including its UUID and its mappings with their UUIDs.

### Requirement 2: Input validation

**User Story:** As a QMS administrator, I want invalid Functionality input rejected with clear field errors, so that only correct data is stored.

#### Acceptance Criteria

1. IF `functionalityName` is missing or empty after trimming whitespace, THEN THE Functionality_API SHALL respond with HTTP 400 and a field-level validation error for `functionalityName`.
2. IF `apiEndpoint` is missing or empty after trimming whitespace, THEN THE Functionality_API SHALL respond with HTTP 400 and a field-level validation error for `apiEndpoint`.
3. IF `apiMethod` is not one of GET, POST, PUT, PATCH or DELETE, THEN THE Functionality_API SHALL respond with HTTP 400 and a field-level validation error for `apiMethod` (assumed default AD-6).
4. IF `moduleUUID` is missing or is not a valid UUID, THEN THE Functionality_API SHALL respond with HTTP 400 and a field-level validation error for `moduleUUID`.
5. IF `moduleUUID` is a valid UUID that matches no non-deleted Module, THEN THE Functionality_Service SHALL return an error with HTTP status 400 and SHALL NOT insert any row.
6. IF a `mappingType` is not exactly URL or TAG, THEN THE Functionality_API SHALL respond with HTTP 400 and a field-level validation error for `mappingType`.
7. IF a `mappingValue` is empty after trimming whitespace, THEN THE Functionality_API SHALL respond with HTTP 400 and a field-level validation error for `mappingValue`.
8. IF two entries in `frontendMappings` have the same `mappingType` and the same trimmed `mappingValue`, THEN THE Functionality_API SHALL respond with HTTP 400 identifying the duplicate entry (assumed default AD-3).
9. IF the request body is not valid JSON, THEN THE Functionality_API SHALL respond with HTTP 400 using the Response_Envelope.
10. IF the Functionality_Repo reports a duplicate-key violation, THEN THE Functionality_API SHALL respond with HTTP 409.

### Requirement 3: Get with frontend mappings

**User Story:** As a QMS administrator, I want to read a Functionality with its frontend mappings, so that I can see every URL and tag it is attached to.

#### Acceptance Criteria

1. WHEN a request is received at `GET /qms-core/functionality/:id` with a numeric `:id` of an existing non-deleted Functionality, THE Functionality_API SHALL respond with the Functionality and its non-deleted Frontend_Mappings in `frontendMappings`.
2. WHEN a Functionality has no non-deleted Frontend_Mappings, THE Functionality_API SHALL respond with `frontendMappings` as an empty list.
3. THE Functionality_API SHALL include in each returned mapping its `uuid`, `mappingType` and `mappingValue`.
4. THE Functionality_API SHALL include in the returned Functionality its `uuid`, `functionalityName`, `moduleUUID`, `apiEndpoint` and `apiMethod`.
5. THE Functionality_Repo SHALL read Frontend_Mappings with one query per Functionality read, using the Functionality identifier, and SHALL exclude rows where `deleted_at` is set.
6. IF `:id` is not a positive integer, THEN THE Functionality_API SHALL respond with HTTP 400.
7. IF no non-deleted Functionality matches `:id`, THEN THE Functionality_API SHALL respond with HTTP 404.
8. IF a database error other than no-rows occurs while reading, THEN THE Functionality_API SHALL respond with HTTP 500 and a generic message.

### Requirement 4: Update with mapping changes

**User Story:** As a QMS administrator, I want to update a Functionality and add, change or remove its frontend mappings, so that the mappings stay current.

#### Acceptance Criteria

1. WHEN a valid request is received at `PATCH /qms-core/functionality/:id`, THE Functionality_Repo SHALL apply the Functionality field changes and all mapping changes within one database transaction.
2. WHEN a PATCH request contains `frontendMappings`, THE Functionality_Service SHALL treat the list as the complete desired set of mappings (assumed default AD-5).
3. WHEN a mapping in the list has no `uuid`, THE Functionality_Repo SHALL insert it as a new Frontend_Mapping with a generated UUID.
4. WHEN a mapping in the list has a `uuid` that belongs to the Functionality, THE Functionality_Repo SHALL update its `mapping_type` and `frontend_mapping`.
5. WHEN an existing non-deleted Frontend_Mapping of the Functionality is absent from the list, THE Functionality_Repo SHALL Soft_Delete it.
6. WHEN a PATCH request omits `frontendMappings`, THE Functionality_Repo SHALL leave all Frontend_Mappings unchanged.
7. WHEN a PATCH request sends an empty `frontendMappings` list, THE Functionality_Repo SHALL Soft_Delete all non-deleted Frontend_Mappings of the Functionality.
8. IF a mapping in the list carries a `uuid` that does not belong to the Functionality, THEN THE Functionality_API SHALL respond with HTTP 400 and no change SHALL be persisted.
9. IF any statement in the update fails, THEN THE Functionality_Repo SHALL roll back the transaction so that neither Functionality fields nor mappings change.
10. WHEN a PATCH request supplies `moduleUUID`, THE Functionality_Service SHALL validate it by the rules in Requirement 2 before updating.
11. THE Functionality_Service SHALL apply the same field and mapping validation rules to PATCH as to create for every field present in the request.
12. IF the request body contains no updatable field, THEN THE Functionality_API SHALL respond with HTTP 400.
13. IF no non-deleted Functionality matches `:id`, THEN THE Functionality_API SHALL respond with HTTP 404.
14. THE Functionality_Repo SHALL include `deleted_at IS NULL` in every Functionality and Frontend_Mapping update statement.

### Requirement 5: Soft delete

**User Story:** As a QMS administrator, I want to delete a Functionality and its mappings, so that retired Functionalities no longer appear.

#### Acceptance Criteria

1. THE Functionality_API SHALL expose `DELETE /qms-core/functionality/:id`, registered above the `DO NOT ADD CODE BELOW THIS LINE` marker in `registry.go`.
2. WHEN a delete request is received for an existing non-deleted Functionality, THE Functionality_Repo SHALL Soft_Delete the Functionality and all its non-deleted Frontend_Mappings within one database transaction.
3. IF any statement in the delete fails, THEN THE Functionality_Repo SHALL roll back the transaction so that no row is changed.
4. WHEN a Functionality is soft-deleted, THE Functionality_API SHALL stop returning it from Get and List.
5. IF `:id` is not a positive integer, THEN THE Functionality_API SHALL respond with HTTP 400.
6. IF no non-deleted Functionality matches `:id`, THEN THE Functionality_API SHALL respond with HTTP 404.
7. WHEN a delete succeeds, THE Functionality_API SHALL respond with the Response_Envelope and a success status.
8. THE Functionality_API SHALL NOT physically remove any Functionality or Frontend_Mapping row.

### Requirement 6: Migrations

**User Story:** As a database owner, I want versioned migrations for the new table and the changed columns, so that the schema is reproducible and reversible.

#### Acceptance Criteria

1. THE Functionality_Repo SHALL rely on a table `functionality_frontend_mappings` with columns `id`, `uuid`, `functionality_id`, `frontend_mapping`, `mapping_type`, `created_at`, `updated_at` and `deleted_at`.
2. THE migration SHALL define `functionality_id` as a foreign key to `functionalities.id`.
3. THE migration SHALL restrict `mapping_type` to the values URL and TAG.
4. THE migration SHALL define a unique constraint on `uuid` and an index on `functionality_id`.
5. WHERE the live `functionalities` table lacks `uuid` or `deleted_at`, THE migration SHALL add them as nullable or defaulted columns and backfill `uuid` for existing rows.
6. THE migration set SHALL include a matching down script that reverses the up script.
7. THE migration SHALL begin with a one-line comment stating its purpose.
8. THE migration scripts SHALL NOT be executed against any database without explicit user approval.
9. THE migration SHALL be created only after the live `functionalities` schema has been provided.

### Requirement 7: Logging and error handling

**User Story:** As an operator, I want safe logging and error handling, so that diagnostics are available without leaking data.

#### Acceptance Criteria

1. THE Functionality_API, Functionality_Service and Functionality_Repo SHALL write each log entry with the Request_ID.
2. THE Functionality_API, Functionality_Service and Functionality_Repo SHALL log operation start, completion and failure without logging mapping values, endpoint values or Functionality names.
3. THE Functionality_Repo SHALL use parameterized SQL with the request context for every statement.
4. THE Functionality_Repo SHALL select explicit column names in every new query.
5. IF a database error occurs, THEN THE Functionality_API SHALL return a generic message without SQL text, driver text or stack traces.
6. IF `sql.ErrNoRows` occurs, THEN THE Functionality_Repo SHALL return a 404 error. IF MySQL error 1062 occurs, THEN THE Functionality_Repo SHALL return a 409 error. IF any other database error occurs, THEN THE Functionality_Repo SHALL return a 500 error.

### Requirement 8: Backward compatibility

**User Story:** As an existing API client developer, I want existing routes and response conventions preserved, so that current integrations keep working.

#### Acceptance Criteria

1. THE Functionality_API SHALL keep the routes `POST /`, `PATCH /:id`, `GET /:id` and `GET /` under `/qms-core/functionality`.
2. THE Functionality_API SHALL respond through the Response_Envelope using `pkg/utils` helpers only.
3. THE Functionality_API SHALL keep numeric `:id` path parameters and expose UUIDs only in request and response bodies (assumed default for the skipped clarification).
4. THE Functionality_API SHALL keep the list query parameters `page`, `filtersJSON` and `sortOptionJSON` and the list response shape.
5. THE Functionality_API SHALL NOT enable, disable or change `Access()`, CORS or Casbin matchers.
6. THE Functionality_API SHALL return API models only and SHALL NOT serialize `model` types.
7. THE Functionality_Service SHALL return `entity` types and `errors.Response` values.
8. THE Functionality_API SHALL document in the README the DELETE route, its access level, and the changed request and response fields.

### Requirement 9: Tests and verification

**User Story:** As a developer, I want automated tests and verification results, so that the behavior is proven and regressions are caught.

#### Acceptance Criteria

1. THE test suite SHALL include table-driven service tests with fake repositories covering create success, invalid input, unknown Module_UUID, duplicate mappings, repo error, update, and delete.
2. THE test suite SHALL include `httptest` handler tests covering valid create, invalid JSON, missing required fields, invalid `apiMethod`, invalid `mappingType`, empty `mappingValue`, non-numeric `:id`, not found and conflict, and SHALL assert that error responses contain no SQL or driver text.
3. THE test suite SHALL include converter tests for request-to-entity and entity-to-response conversion of mappings.
4. WHERE a dedicated test database is available, THE test suite SHALL include `//go:build integration` tests for: create with multiple URLs and TAGs, create without mappings, rollback when a mapping insert fails, Get returning mappings, update add/change/remove, and soft delete of mappings.
5. IF no test database is available, THEN THE final report SHALL state the integration tests as not run and name the gap.
6. WHEN implementation is complete, THE developer SHALL run `gofmt -l` on touched files, `goimports` where installed, `go build ./...`, `go vet ./...` and `go test ./...` and report the actual results.
