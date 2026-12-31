# Design Document

## Overview

This design extends the Functionality APIs in the core service so that one Functionality owns many Frontend Mappings (type URL or TAG). Create, Get, Update (PATCH) and Delete work on two tables, `functionalities` and `functionality_frontend_mappings`. List keeps its current behavior.

The design follows the existing layering `web` (handler) -> `service` -> `repo` -> MySQL, the type split `apimodel` / `entity` / `model`, and Wire wiring. It was derived from the current code in `services/core/{web,service,repo}/Functionality.go`, `services/core/web/registry.go`, `entity/Functionality.go`, `model/Functionality.go`, `apimodel/core/{request,response}.go`, `internal/converter/*.go`, and `services/core/repo/Module.go`.

### Findings in the current code that shape the design

| Area | Current behavior | Design consequence |
|---|---|---|
| `repo/Functionality.go` Create | `r.db.Exec` without context, no transaction, UUID taken from the request (`uUID` is `required`) | Use a transaction and `*Context` calls. UUIDs are generated in the service. |
| `repo/Functionality.go` Get | `SELECT *`; every error becomes 404 | Explicit columns; `sql.ErrNoRows` -> 404, other errors -> 500. |
| `repo/Functionality.go` PartialUpdate | No `deleted_at IS NULL`; success even if no row matches or no field is sent | Add `deleted_at IS NULL`; 404 when no row matches; 400 when nothing is sent. |
| `repo/Functionality.go` List | `SELECT *` with `deleted_at IS NULL` | Unchanged (Requirement 8.4). |
| `entity.Functionality` | Has `Module Module` (only `ID` is filled by converters) | Add `Module.UUID` and `FrontendMappings`. |
| `model.Functionality` | Has `ModuleID int`, no module UUID | Add `ModuleUUID sql.NullString` populated by a join in Get. |
| `repo/Module.go` | Lookup only by numeric ID, `SELECT *`, no `deleted_at` filter on Get | Add `GetModuleByUUID` with explicit columns and `deleted_at IS NULL`. |
| `apimodel` request | `uUID` and `moduleID` required; no enum or length checks | Replace with `moduleUUID`; add enum, UUID and non-blank validation. |
| Handler | `CreateFunctionalityHandler` returns `data: nil`; no DELETE handler | Return the created Functionality; add `DeleteFunctionalityHandler`. |
| Service | `FunctionalityServiceImpl` holds only `FunctionalityRepo` | Also hold `ModuleRepo` to resolve `moduleUUID`. |

### Assumptions carried from requirements.md

AD-1 to AD-9 and the open questions in `requirements.md` apply unchanged. Design-level decisions on AD-7 (unique key vs soft delete) and on the module compatibility question are in the Data Models and Open Items sections.

## Architecture

```mermaid
flowchart LR
    C[Client] --> H[web: Functionality handlers]
    H -->|apimodel to entity| CV[internal/converter]
    H --> S[service: FunctionalityServiceImpl]
    S --> MR[ModuleRepo.GetModuleByUUID]
    S --> FR[FunctionalityRepo]
    FR --> DB[(MySQL: functionalities, functionality_frontend_mappings)]
    MR --> DB2[(MySQL: modules)]
```

Responsibilities per layer:

| Layer | Responsibility in this feature |
|---|---|
| Handler | Parse and trim the path ID, decode and validate the body (binding tags), convert to `entity`, call one service method, convert the result to an API response. |
| Service | Generate UUIDs, resolve `moduleUUID`, enforce mapping rules (type, blank value, duplicates, "at least one updatable field"), call the repo. |
| Repo | Run all SQL, own transactions, reconcile mappings on update, map DB errors to `errors.Response`. |

Transaction boundaries are inside single repo methods (`CreateFunctionality`, `PartialUpdateFunctionality`, `DeleteFunctionality`). The service never opens a transaction.

### Request flows

Create:

```mermaid
sequenceDiagram
    participant H as Handler
    participant S as Service
    participant M as ModuleRepo
    participant R as FunctionalityRepo
    H->>S: CreateFunctionality(ctx, entity)
    S->>S: validate mappings, generate UUIDs
    S->>M: GetModuleByUUID(moduleUUID)
    M-->>S: Module or 404
    S->>R: CreateFunctionality(ctx, entity)
    R->>R: BEGIN, INSERT functionality, INSERT mappings, COMMIT
    R-->>S: functionality id
    S-->>H: entity with ids and UUIDs
```

Update runs the same validation and module lookup (only when `moduleUUID` is present), then one repo transaction: lock and check the Functionality row, update its fields, reconcile mappings.

## Components and Interfaces

### Route changes (`services/core/web/registry.go`)

Add one line above the `DO NOT ADD CODE BELOW THIS LINE` marker, inside the existing `functionalityRouter` group:

```go
functionalityRouter.DELETE("/:id", h.DeleteFunctionalityHandler)
```

Existing routes `POST /`, `PATCH /:id`, `GET /:id`, `GET /` are unchanged. `Access()`, CORS and Casbin matchers are not touched.

### Handlers (`services/core/web/Functionality.go`)

| Handler | Change |
|---|---|
| `CreateFunctionalityHandler` | Binds the new request, calls `CreateFunctionality`, returns `FunctionalityDetailResponse` in `data`. |
| `PartialUpdateFunctionalityHandler` | Binds the new update request, rejects `id <= 0`, passes the entity (nil vs empty mapping list preserved). |
| `GetFunctionalitybyIDHandler` | Returns `FunctionalityDetailResponse`; rejects `id <= 0`. |
| `ListFunctionalityHandler` | Unchanged. |
| `DeleteFunctionalityHandler` (new) | Parses and trims `:id`, rejects `id <= 0` with 400, calls `DeleteFunctionality`, responds with a success envelope and `data: nil`. |

Path ID parsing is shared by Get, Update and Delete through one small unexported helper `parseFunctionalityID(c) (int, bool)`. This is the third use of that code, so extraction follows the reuse rule.

### Service interface (`services/core/service/service.go`)

```go
type FunctionalityService interface {
	CreateFunctionality(ctx context.Context, functionality entity.Functionality) (entity.Functionality, errors.Response)
	PartialUpdateFunctionality(ctx context.Context, functionality entity.Functionality) errors.Response
	GetFunctionalitybyID(ctx context.Context, functionalityID int) (entity.Functionality, errors.Response)
	ListFunctionality(ctx context.Context, filter *filters.ListFilter) (int, []entity.Functionality, errors.Response)
	DeleteFunctionality(ctx context.Context, functionalityID int) errors.Response
}
```

`CreateFunctionality` changes its first return value from `int` to `entity.Functionality` so the handler can return the created record with all UUIDs without a second read. This is an internal interface change; only the handler and service implementation call it. `DeleteFunctionality` is added above the `DO NOT ADD CODE BELOW THIS LINE` marker.

### Repo interfaces (`services/core/service/repo.go`)

```go
type FunctionalityRepo interface {
	CreateFunctionality(ctx context.Context, functionality entity.Functionality) (int, errors.Response)
	PartialUpdateFunctionality(ctx context.Context, functionality entity.Functionality) errors.Response
	GetFunctionalitybyID(ctx context.Context, functionalityID int) (entity.Functionality, errors.Response)
	ListFunctionality(ctx context.Context, filter *filters.ListFilter) (int, []entity.Functionality, errors.Response)
	DeleteFunctionality(ctx context.Context, functionalityID int) errors.Response
	GetFunctionalityDetails(/* unchanged */) (*entity.Functionality, errors.Response)
}

type ModuleRepo interface {
	// existing methods unchanged
	GetModuleByUUID(ctx context.Context, moduleUUID string) (entity.Module, errors.Response)
}
```

`GetFunctionalityDetails` is left as is. No new caller uses it because it builds SQL by concatenation.

### Service implementation (`services/core/service/Functionality.go`)

```go
func NewFunctionalityServiceImpl(functionalityRepo FunctionalityRepo, moduleRepo ModuleRepo) (*FunctionalityServiceImpl, error)
```

Create algorithm:

1. `ValidateFrontendMappings(mappings)` returns a 400 `errors.Response` for a type outside {URL, TAG}, a blank trimmed value, or a duplicate (type, trimmed value) pair. The message names the index of the offending entry and never includes the value.
2. `moduleRepo.GetModuleByUUID`. A 404 from the repo becomes `ResponseBadRequestError("invalid moduleUUID")` and no write happens (Requirement 2.5). Other errors pass through.
3. Generate `UUID` for the Functionality and for each mapping with `github.com/google/uuid` (already a dependency).
4. Set `Module` (ID and UUID), trim string fields, and call `functionalityRepo.CreateFunctionality`.
5. Return the entity with `ID` set from the repo result.

Update algorithm:

1. If no scalar field is set and `FrontendMappings == nil`, return 400 (Requirement 4.12).
2. If `FrontendMappings != nil`, run `ValidateFrontendMappings`.
3. If `Module.UUID != ""`, resolve it as in Create.
4. Call `functionalityRepo.PartialUpdateFunctionality`.

Delete: pass through to `functionalityRepo.DeleteFunctionality`.

`ValidateFrontendMappings` lives in `services/core/service/FunctionalityValidation.go` as a pure function so it is table- and property-testable without fakes.

### Repo implementation (`services/core/repo/Functionality.go`)

All statements use `*Context` calls and explicit columns. Transactions use `db.BeginTxx(ctx, nil)` with `defer tx.Rollback()`.

Create:

```go
tx, err := r.db.BeginTxx(ctx, nil)
// INSERT INTO functionalities (uuid, functionality_name, module_id, api_endpoint, api_method, status, created_by, updated_by) VALUES (?,?,?,?,?,?,?,?)
// if len(mappings) > 0:
//   INSERT INTO functionality_frontend_mappings (uuid, functionality_id, mapping_type, frontend_mapping) VALUES (?,?,?,?),(?,?,?,?),...
//   (placeholder groups are repeated from a constant; values are bound as args)
// tx.Commit()
```

The multi-row insert keeps the statement count independent of the number of mappings and fails as one statement. Any error rolls back through the deferred `Rollback`.

Get (two statements, no per-mapping queries):

```sql
SELECT f.id, f.uuid, f.functionality_name, f.module_id, m.uuid AS module_uuid,
       f.api_endpoint, f.api_method, f.status, f.created_at, f.updated_at, f.created_by, f.updated_by
FROM functionalities f
JOIN modules m ON m.id = f.module_id
WHERE f.id = ? AND f.deleted_at IS NULL

SELECT id, uuid, functionality_id, mapping_type, frontend_mapping, created_at, updated_at
FROM functionality_frontend_mappings
WHERE functionality_id = ? AND deleted_at IS NULL
ORDER BY id
```

`sql.ErrNoRows` on the first statement returns 404. Other errors are logged and return a generic 500. The mapping list is always a non-nil slice so JSON encodes `[]`.

Update (one transaction):

1. `SELECT id FROM functionalities WHERE id = ? AND deleted_at IS NULL FOR UPDATE`. `ErrNoRows` -> 404. This serializes concurrent updates of the same Functionality.
2. Build the `SET` clause from non-empty scalar fields (existing pattern, columns are compile-time constants). If any field changed, run `UPDATE functionalities SET ... WHERE id = ? AND deleted_at IS NULL`.
3. If `FrontendMappings != nil`: read active mappings (`id, uuid, mapping_type, frontend_mapping`), call `planMappingChanges(existing, desired)`, and execute the plan in this order: soft-delete removed rows, update changed rows, insert new rows. Deleting first avoids a transient unique-key clash when a value is moved between mappings.
4. Commit.

`planMappingChanges` is a pure, unexported function in the repo package:

```go
type mappingPlan struct {
	Inserts []entity.FrontendMapping // no UUID in desired -> repo receives a generated UUID from the service
	Updates []entity.FrontendMapping // UUID matched to an existing row
	Deletes []string                 // UUIDs of existing rows absent from desired
}

func planMappingChanges(existing []entity.FrontendMapping, desired []entity.FrontendMapping) (mappingPlan, bool /*foreignUUID*/)
```

Rules: a desired entry without UUID is an insert; with a UUID found in `existing` is an update; with a UUID not in `existing` makes the function report a foreign UUID, and the repo returns a 400 and rolls back. Every existing UUID not mentioned in `desired` is a delete. An empty non-nil `desired` therefore deletes all rows.

Generated UUIDs for inserted mappings are assigned in the service before calling the repo, so the repo never generates identity values. The service marks "new" entries by assigning a UUID only to entries that have none, and keeps a flag `IsNew` on `entity.FrontendMapping` set by the converter when the request had no `uuid`. This keeps the repo plan independent of UUID generation.

Delete (one transaction):

```sql
UPDATE functionalities SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL
-- RowsAffected == 0 -> rollback, 404
UPDATE functionality_frontend_mappings SET deleted_at = CURRENT_TIMESTAMP WHERE functionality_id = ? AND deleted_at IS NULL
```

No `DELETE` statement exists in this feature (Requirement 5.8).

### DB error mapping (`services/core/repo/dbErrors.go`)

```go
func mapDBError(err error) errors.Response {
	if stdErrors.Is(err, sql.ErrNoRows) { return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR) }
	var me *mysql.MySQLError // github.com/go-sql-driver/mysql, already a dependency
	if stdErrors.As(err, &me) && me.Number == 1062 { return errors.ResponseConflictError(errors.CONFLICT_ERROR) }
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}
```

The real error is logged by the caller with the request ID before calling `mapDBError`. The constant name for the conflict message (`errors.CONFLICT_ERROR` above) is to be matched to `pkg/errors/constants.go` during implementation; if none exists, one is added there.

### Wire

`NewFunctionalityServiceImpl` gains a `ModuleRepo` parameter. `wire.go` must already bind `ModuleRepo` for `ModuleService`; this is verified during implementation. Then run `cd services/core/app && wire`. `wire_gen.go` is never edited by hand; if `wire` is not installed, that is reported.

### Validation (`apimodel/core/request.go`, `pkg/validation`)

| Field | Tags / rule |
|---|---|
| `functionalityName` | `required,notblank` |
| `apiEndpoint` | `required,notblank` |
| `apiMethod` | `required,oneof=GET POST PUT PATCH DELETE` |
| `moduleUUID` | `required,uuid` |
| `frontendMappings` | `omitempty,dive` |
| `frontendMappings[].mappingType` | `required,oneof=URL TAG` |
| `frontendMappings[].mappingValue` | `required,notblank` |
| `frontendMappings[].uuid` (update only) | `omitempty,uuid` |

`notblank` is a new custom validator that fails when the trimmed string is empty. It is registered in `pkg/validation` beside the email and phone validators, with a message in `validation-translations.go`. The `required` tag alone accepts whitespace-only strings, which is why it is needed. Maximum lengths (`max=`) are added once the live schema is known (AD-9). The service repeats the mapping rules (type, blank, duplicates) so PATCH and any non-HTTP caller get identical behavior (Requirement 4.11).

## Data Models

### API models (`apimodel/core`)

```go
type FrontendMappingRequest struct {
	UUID         string `json:"uuid" binding:"omitempty,uuid"`   // used by update only
	MappingType  string `json:"mappingType" binding:"required,oneof=URL TAG"`
	MappingValue string `json:"mappingValue" binding:"required,notblank"`
}

type Functionality struct { // create request (replaces uUID and moduleID)
	FunctionalityName string                   `json:"functionalityName" binding:"required,notblank"`
	ModuleUUID        string                   `json:"moduleUUID" binding:"required,uuid"`
	ApiEndpoint       string                   `json:"apiEndpoint" binding:"required,notblank"`
	ApiMethod         string                   `json:"apiMethod" binding:"required,oneof=GET POST PUT PATCH DELETE"`
	FrontendMappings  []FrontendMappingRequest `json:"frontendMappings" binding:"omitempty,dive"`
	// existing status / createdBy fields stay as they are today (AD-1)
}

type UpdateFunctionalityRequest struct {
	FunctionalityName string                    `json:"functionalityName" binding:"omitempty,notblank"`
	ModuleUUID        string                    `json:"moduleUUID" binding:"omitempty,uuid"`
	ApiEndpoint       string                    `json:"apiEndpoint" binding:"omitempty,notblank"`
	ApiMethod         string                    `json:"apiMethod" binding:"omitempty,oneof=GET POST PUT PATCH DELETE"`
	FrontendMappings  *[]FrontendMappingRequest `json:"frontendMappings" binding:"omitempty,dive"`
	// existing status / updatedBy fields stay as they are today (AD-1)
}

type FrontendMappingResponse struct {
	UUID         string `json:"uuid"`
	MappingType  string `json:"mappingType"`
	MappingValue string `json:"mappingValue"`
}

type FunctionalityDetailResponse struct { // Create and Get
	ID                int                       `json:"ID"`
	UUID              string                    `json:"uUID"`
	FunctionalityName string                    `json:"functionalityName"`
	ModuleID          int                       `json:"moduleID"`
	ModuleUUID        string                    `json:"moduleUUID"`
	ApiEndpoint       string                    `json:"apiEndpoint"`
	ApiMethod         string                    `json:"apiMethod"`
	Status            string                    `json:"status"`
	FrontendMappings  []FrontendMappingResponse `json:"frontendMappings"`
}
```

`FunctionalityResponse` and `FunctionalityListResponse` are not changed, so List keeps its shape. The update request uses a pointer to the slice so the converter can tell an omitted `frontendMappings` (nil pointer) from an empty list (non-nil, length 0). The detail response keeps `ID` and `moduleID` and adds `moduleUUID`, so existing readers of Get do not lose fields.

### Entities (`entity`)

```go
type FrontendMapping struct {
	ID              int
	UUID            string
	FunctionalityID int
	MappingType     string // "URL" or "TAG"
	MappingValue    string
	IsNew           bool   // true when the request carried no uuid
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// entity.Functionality gains:
//   FrontendMappings []FrontendMapping // nil = not supplied (update); non-nil empty = replace with none
// entity.Module is reused; Module.UUID is now populated for Functionality.
```

Constants for `URL`, `TAG` and the allowed HTTP methods go in `entity/commonConstants/constants.go` (UPPER_SNAKE, per conventions).

### DB models (`model`)

```go
type FunctionalityFrontendMapping struct {
	ID              int            `db:"id"`
	UUID            string         `db:"uuid"`
	FunctionalityID int            `db:"functionality_id"`
	MappingType     string         `db:"mapping_type"`
	MappingValue    string         `db:"frontend_mapping"`
	CreatedAt       sql.NullString `db:"created_at"`
	UpdatedAt       sql.NullString `db:"updated_at"`
}

// model.Functionality gains: ModuleUUID sql.NullString `db:"module_uuid"`
```

Adding a struct field that a `SELECT *` does not return is safe with sqlx, so List and `GetFunctionalityDetails` keep working. No `ModelMap` is added for mappings because mappings are never filtered or sorted from client input.

### Converters (`internal/converter`)

| Function | File | Purpose |
|---|---|---|
| `FunctionalityAPIToFunctionalityEntity` (changed) | `ApiToEntity.go` | Trims strings, sets `Module.UUID`, maps mappings with `IsNew = true`. |
| `UpdateFunctionalityAPIRequestToFunctionalityEntity` (changed) | `ApiToEntity.go` | Same; nil pointer -> nil slice, non-nil pointer -> non-nil slice; `IsNew = (uuid == "")`. |
| `FunctionalityEntityToFunctionalityDetailResponse` (new) | `EntityToApi.go` | Maps fields and mappings; always a non-nil mapping slice. |
| `FrontendMappingModelToFrontendMappingEntity` (new) | `ModelToEntity.go` | Row to entity. |
| `FunctionalityModelToFunctionalityEntity` (changed) | `ModelToEntity.go` | Fills `Module.ID` and `Module.UUID`. |

### Database schema (proposed; migration is created only after the live schema is provided, Requirement 6.9)

```sql
-- Create functionality_frontend_mappings to hold URL/TAG mappings per functionality.
CREATE TABLE functionality_frontend_mappings (
  id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid             CHAR(36)        NOT NULL,
  functionality_id INT             NOT NULL,   -- type must match functionalities.id (confirm from live schema)
  mapping_type     ENUM('URL','TAG') NOT NULL,
  frontend_mapping VARCHAR(500)    NOT NULL,   -- length assumed until live schema is known (AD-9)
  created_at       TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at       TIMESTAMP       NULL DEFAULT NULL,
  is_active        TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) VIRTUAL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_ffm_uuid (uuid),
  UNIQUE KEY uq_ffm_active (functionality_id, mapping_type, frontend_mapping, is_active),
  KEY idx_ffm_functionality_id (functionality_id),
  CONSTRAINT fk_ffm_functionality FOREIGN KEY (functionality_id) REFERENCES functionalities (id)
);
```

Decision on AD-7: a plain unique key on (`functionality_id`, `mapping_type`, `frontend_mapping`) would block re-adding a value after it was soft-deleted. The virtual column `is_active` is 1 for live rows and NULL for deleted rows. MySQL treats NULLs as distinct in a unique index, so only live rows are constrained. Alternatives: no database unique key (rely on the service check only, which leaves a race between concurrent requests), or physical delete (rejected by Requirement 5.8). Key length: with utf8mb4 the key is 4 bytes per character; 500 characters plus the other columns stays below the InnoDB 3072-byte limit, but this is re-checked against the real column length.

Migration number: `000002` is used twice in `deployments/migrations`. The design proposes `000003_create_functionality_frontend_mappings` and, only if the live `functionalities` table lacks `uuid` or `deleted_at`, `000004_alter_functionalities_add_uuid_deleted_at` (nullable columns, backfill of `uuid` in a separate statement). Both numbers and the baseline question stay open until the user confirms. Each up script starts with a one-line purpose comment and has a down script that reverses it. No migration is executed without approval.

## Error Handling

| Condition | Layer | Result |
|---|---|---|
| Invalid JSON, binding failure | Handler | 400, validation envelope with `{Field, Msg}` entries. The handler responds 400 even though `DecodeAndValidate` returns a 500-class error value. |
| Non-numeric, zero or negative `:id` | Handler | 400 `invalid functionality id`. |
| Unknown or deleted `moduleUUID` | Service | 400 `invalid moduleUUID`; no write. |
| Bad mapping type, blank value, duplicate mapping | Service | 400, message names the index only. |
| PATCH with no updatable field and no `frontendMappings` | Service | 400. |
| PATCH mapping `uuid` not owned by the Functionality | Repo | 400, transaction rolled back. |
| Functionality not found or soft-deleted (Get, Update, Delete) | Repo | 404. |
| MySQL error 1062 | Repo | 409. |
| Any other DB error | Repo | Real error logged with request ID, response is 500 with `INTERNAL_SERVER_ERROR`. |

Logging uses `pkg/log` with the request ID at the start and end of each method (`core>layer>functionality: <action> started|completed`). Log lines carry IDs and counts only, never names, endpoints or mapping values. Response messages never include `err.Error()` from `database/sql` or the driver.

## Testing Strategy

Tests follow `testing-guidelines.md`: standard `testing`, table-driven, hand-written fakes, `httptest`, files next to the code. Property tests use the standard library `testing/quick` (default 100 iterations, `MaxCount` raised where cheap) so no dependency is added. Each property test carries a comment tag `Feature: functionality-frontend-mappings, Property N: <title>`.

| Test type | Scope |
|---|---|
| Property tests | Pure logic: `ValidateFrontendMappings`, `planMappingChanges`, converters, ID parsing, `mapDBError`, UUID generation in the service (with fakes). |
| Service unit tests | Fake `FunctionalityRepo` and fake `ModuleRepo` (all interface methods implemented): create success, invalid input, unknown module (repo not called), duplicate mappings, repo error, update, delete. |
| Handler tests | `httptest` with a fake service, as in Requirement 9.2, including no SQL or driver text in error bodies. |
| Converter tests | Request-to-entity and entity-to-response for mappings, including nil vs empty list. |
| Integration tests (`//go:build integration`) | Create with many URL and TAG rows; create without mappings; rollback when a mapping insert fails; Get returns mappings; update add, change, remove; soft delete of Functionality and mappings; uniqueness with soft-deleted rows; `up` then `down` migration on an empty test database. These need a dedicated test database and are reported as not run if none exists. |

Transaction atomicity, foreign keys, the unique key and `deleted_at IS NULL` filters are SQL behavior and are covered by integration tests, not property tests.

## Correctness Properties

Each item below is a statement that must hold across all valid executions of the system. These statements connect the written requirements to automated tests.

Reflection on redundancy: the validation criteria for name, endpoint, method, module UUID, mapping type and mapping value (2.1 to 2.4, 2.6, 2.7, 4.11) reduce to one accept-iff-valid property over generated requests. Create-side and update-side UUID checks merge into one UUID property. Get, Create response and mapping conversion criteria (1.8, 3.1 to 3.4, 3.2) merge into one conversion property. Update criteria 4.2 to 4.7 and 4.8 merge into one reconciliation property with the foreign-UUID case as part of it. Atomicity, foreign keys, soft delete and migrations are integration tests and are not listed here.

### Property 1: Validation accepts exactly the valid requests

For any create or update request, validation succeeds if and only if every supplied field satisfies its rule: `functionalityName` and `apiEndpoint` are non-blank after trimming, `apiMethod` is one of GET, POST, PUT, PATCH, DELETE, `moduleUUID` is a valid UUID, every `mappingType` is exactly URL or TAG, and every `mappingValue` is non-blank after trimming. Strings made only of whitespace, lowercase variants such as `url`, and values outside the method set are rejected with HTTP 400.

**Validates: Requirements 2.1, 2.2, 2.3, 2.4, 2.6, 2.7, 4.11**

### Property 2: Duplicate mappings are rejected

For any list of mappings, `ValidateFrontendMappings` returns a 400 error if and only if two entries share the same `mappingType` and the same trimmed `mappingValue` (case-sensitive). Lists with all distinct (type, trimmed value) pairs, including the empty list, are accepted, and the error message does not contain any mapping value.

**Validates: Requirements 2.8, 1.7, 7.2**

### Property 3: Unknown module blocks all writes

For any valid create or update request whose `moduleUUID` the module repo reports as not found, the service returns HTTP status 400 and the functionality repo records zero write calls.

**Validates: Requirements 2.5, 4.10**

### Property 4: Generated identifiers are valid and unique

For any valid create request with any number of mappings, every UUID the service assigns (one for the Functionality and one per mapping) is a syntactically valid UUID and all assigned UUIDs in that request are pairwise distinct.

**Validates: Requirements 1.3**

### Property 5: Mapping conversion preserves content and order

For any Functionality entity with any list of mappings, converting it to the detail response yields a `frontendMappings` list of the same length and order, with each element carrying the same `uuid`, `mappingType` and `mappingValue`, and the list is non-nil (encodes as `[]`) when the entity has no mappings. For any create or update request, converting it to the entity preserves mapping order and trims `mappingValue`.

**Validates: Requirements 1.8, 3.1, 3.2, 3.3, 3.4**

### Property 6: Nil and empty mapping lists stay distinct

For any update request, an omitted `frontendMappings` converts to a nil entity list and a supplied empty list converts to a non-nil empty entity list.

**Validates: Requirements 4.6, 4.7**

### Property 7: Mapping reconciliation yields exactly the desired set

For any set of existing mappings (unique UUIDs) and any desired list whose UUIDs all belong to the existing set or are absent, `planMappingChanges` produces a plan such that: entries without a UUID are inserts, entries with an existing UUID are updates, every existing UUID not in the desired list is a delete, no UUID appears in more than one of the three groups, and applying the plan to the existing set yields a set equal to the desired list. When the desired list is empty and non-nil, all existing UUIDs are deleted. For any desired entry carrying a UUID outside the existing set, the function reports a foreign UUID and produces no plan.

**Validates: Requirements 4.2, 4.3, 4.4, 4.5, 4.7, 4.8**

### Property 8: Path IDs must be positive integers

For any string used as `:id`, the handler accepts it if and only if, after trimming, it parses as an integer greater than zero. All other strings (non-numeric, zero, negative, overflow, empty) produce HTTP 400 for Get, Update and Delete, and the service is not called.

**Validates: Requirements 3.6, 5.5**

### Property 9: Error responses never expose internals

For any error text returned by a fake repo or service for Create, Get, Update or Delete, the HTTP response body does not contain that text, and the body still has the standard envelope fields `code`, `status` and `message`.

**Validates: Requirements 1.5, 7.5, 8.2**

### Property 10: Database errors map to the correct status

For any error value, `mapDBError` returns 404 when the error wraps `sql.ErrNoRows`, 409 when it wraps a MySQL error numbered 1062, and 500 otherwise, and the returned message is the fixed generic message for that status regardless of the input error text.

**Validates: Requirements 2.10, 7.5, 7.6**

## Open Items (to resolve before implementation)

| Item | Design default | Needed from |
|---|---|---|
| Live `SHOW CREATE TABLE functionalities` (and `modules`) | Column types, `uuid` and `deleted_at` presence, `api_method` type, column lengths are assumed in the DDL sketch | User |
| Backward compatibility of `moduleID` and client-supplied `uUID` on create and update | Create and update accept `moduleUUID` only; `uUID` is generated. Gin ignores unknown JSON keys, so an old client sending `moduleID` receives a 400 for the missing `moduleUUID`. The Get response keeps `ID` and `moduleID` and adds `moduleUUID`. | User |
| Migration numbers (collision at `000002`) and baseline of the existing schema | `000003` and optional `000004` | User |
| Casbin policy for `DELETE /qms-core/functionality/{id}` | Row shape `sub=<role>`, `obj=/qms-core/functionality/{id}`, `act=DELETE`; roles undefined, so no seed is written | User, role matrix |
| `created_by` and `updated_by` are still read from the request body | Kept as is (AD-1). Deriving them from the session is a separate change. | User |
| Whether `updatedBy` is set on mapping-only updates | Not changed; mapping-only updates do not touch `functionalities.updated_by` | User |
