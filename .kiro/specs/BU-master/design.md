# Design Document

## Overview

BU Master adds CRUD, search, filter and pagination APIs for the `business_units` table to the `core` service. It mirrors the Plant Master implementation exactly: the same `web` handler → `service` → `repo` → MySQL layering, the same response envelope (`httpUtils.DataResponse` / `ErrorResponse`), the same error mapping, soft delete, a generated `uuid` as the public identifier, and the same file layout (`entity`, `model`, `internal/converter`, `apimodel/core`, `services/core/{repo,service,web}`, `deployments/migrations`, `postman`). No new dependencies are needed; `google/uuid`, `go-sql-driver/mysql`, `go-playground/validator`, `sqlx` and `gin` are already in `go.mod`.

A Business Unit (BU) belongs to exactly one Plant. Clients address plants by `plantUuid`; the internal `plant_id` (BIGINT) is never exposed. The service layer resolves `plantUuid` to the internal id through the existing `PlantRepo.GetPlantByUUID`, so the BU module depends on the Plant Master repo but never modifies Plant Master behavior, its migration, or its Postman files.

### Decisions and assumptions

| # | Topic | Decision | Basis |
|---|---|---|---|
| 1 | Route prefix | `/qms-core/api/v1/business-units`, as a `buRouter := coreRouter.Group("/api/v1/business-units")` next to the plants group, above the `DO NOT ADD CODE BELOW THIS LINE` marker. | Requirement 7.1: same prefix style as the existing plants group in `registry.go`. |
| 2 | Path key | The public `uuid` in `:uuid`, as Plant Master does. | Requirements 3, 5, 6. |
| 3 | Plant linkage | The handler receives `plantUuid`, the service resolves it via `PlantRepo.GetPlantByUUID` (404-mapped to 400 `plant not found`) and stores `plant_id`. Reads join `plants` to return `plantUuid`, `plantCode`, `plantName`. | Requirements 2.5, 3.1, 4.7. |
| 4 | Uniqueness of `code` among non-deleted rows | Generated column `active_code VARCHAR(50) GENERATED ALWAYS AS (IF(deleted_at IS NULL, code, NULL)) STORED` with `UNIQUE KEY`, exactly the `active_plant_code` technique from migration 000001. A soft-deleted code is reusable. | Requirement 1.3. |
| 5 | Unknown `plantUuid` on list | A well-formed `plantUuid` that matches no plant returns an empty list with `totalRecords: 0`, not an error. Only a malformed uuid returns 400. | Requirement 4.4 only mandates 400 for an invalid uuid; the requirements say nothing about a non-existent plant on list. Assumed. |
| 6 | `plantUuid` filter plumbing | Passed as a separate argument through `ListBUs(filter, plantUUID)` rather than extending the shared `filters.ListFilter` (which belongs to the generic filter machinery and is used by users/plants). | Keeps `pkg/filter` untouched. |
| 7 | `PUT` semantics | Full replace of the editable fields, same as Plant Master. `code`, `name`, `plantUuid` required; `status` defaults to ACTIVE when omitted; `description` set to NULL when omitted. | Requirement 5.1, Plant Master behavior. |
| 8 | Status values | `ACTIVE` / `INACTIVE`, uppercase, validated by binding tag `oneof`. Default ACTIVE. | Requirements 2.7, 2.8. |
| 9 | Assumed defaults | InnoDB, `utf8mb4`, `created_at`/`updated_at` defaults as in `plants`, default sort `id ASC`, collation `utf8mb4_0900_ai_ci` (case-insensitive code uniqueness). | Technical defaults matching plants. |
| 10 | Join shape | All BU reads select `business_units` joined to `plants` on `business_units.plant_id = plants.id`, selecting `plants.uuid AS plant_uuid`, `plants.plant_code AS plant_code`, `plants.plant_name AS plant_name`. A plant row can never be deleted while it owns BUs (`ON DELETE RESTRICT`), so the join never drops a BU. | Requirement 1.4. |

## Architecture

Request flow is identical to Plant Master: `web` handler → `service` → `repo` → MySQL. No layer is skipped. Types convert only in `internal/converter`: `apimodel` (HTTP) ↔ `entity` (domain) ↔ `model` (DB row). The BU service additionally depends on `PlantRepo` for `plantUuid` resolution.

```mermaid
flowchart LR
    Client --> Handler["web/BusinessUnit.go"]
    Handler -->|entity.BusinessUnit| Service["service/BusinessUnit.go"]
    Service -->|entity.BusinessUnit| Repo["repo/BusinessUnit.go"]
    Service -->|uuid string| PlantRepo["repo/Plant.go (PlantRepo)"]
    Repo -->|SQL + JOIN plants| DB[(MySQL business_units)]
    Handler -.-> Conv["internal/converter"]
    Repo -.-> Conv
    Handler -.-> Val["pkg/validation"]
    Repo -.-> Filter["pkg/filter"]
```

### Routes

Registered in `registry.go` above the `DO NOT ADD CODE BELOW THIS LINE` marker:

| Method | Path | Handler | Success |
|---|---|---|---|
| POST | `/qms-core/api/v1/business-units/` | `CreateBUHandler` | 201 |
| GET | `/qms-core/api/v1/business-units/` | `ListBUHandler` | 200 |
| GET | `/qms-core/api/v1/business-units/:uuid` | `GetBUByUUIDHandler` | 200 |
| PUT | `/qms-core/api/v1/business-units/:uuid` | `UpdateBUHandler` | 200 |
| DELETE | `/qms-core/api/v1/business-units/:uuid` | `DeleteBUHandler` | 200 |

Access control is unchanged from the plants group (`Access()` currently disabled in that block), so no Casbin rows are added.

## Components and Interfaces

### Files

| Layer | File | Change |
|---|---|---|
| Migration | `deployments/migrations/up/000002_create_business_units_table.up.sql`, `down/000002_create_business_units_table.down.sql` | New. Down: `DROP TABLE IF EXISTS business_units;`. |
| apimodel | `apimodel/core/request.go`, `response.go` | Add `BURequest`, `BUResponse`, `BUListResponse` above the marker. |
| entity | `entity/BusinessUnit.go` | New. |
| model | `model/BusinessUnit.go` | New: row struct (with joined plant columns) and `BUModelMap`. |
| converter | `internal/converter/ApiToEntity.go`, `EntityToApi.go`, `ModelToEntity.go` | Add BU converters above the marker. |
| repo | `services/core/repo/BusinessUnit.go` | New: `BURepoImpl`, `NewBURepoImpl`. |
| service | `services/core/service/BusinessUnit.go`, `repo.go`, `service.go` | New impl. Add `BURepo` and `BUService` interfaces above the marker. `BUServiceImpl` takes both `BURepo` and `PlantRepo`. |
| web | `services/core/web/BusinessUnit.go`, `registry.go` | New handlers. Add `BUService` to `CoreHandlerRegistryOptions` and the `buRouter` group. |
| wire | `services/core/app/wire.go`, `wire_gen.go` | Add `repo.NewBURepoImpl`, `wire.Bind(new(service.BURepo), new(*repo.BURepoImpl))`, `service.NewBUServiceImpl`, `wire.Bind(new(service.BUService), new(*service.BUServiceImpl))`. Regenerate with `wire`, never hand-edit. |
| postman | `postman/BU_Master.postman_collection.json`, `postman/BU_Master.postman_environment.json` | New. |
| tests | `internal/converter/BusinessUnit_test.go`, `services/core/service/BusinessUnit_test.go`, `services/core/web/BusinessUnit_test.go`, `services/core/repo/BusinessUnit_integration_test.go` | New, following the Plant test files. |
| docs | `README.md` | Add the routes. |

Plant Master files, its migration and its Postman files are not modified anywhere.

### Interfaces

```go
// service/repo.go
type BURepo interface {
	// CreateBU inserts the BU (entity.UUID and entity.PlantID must be set) and returns its uuid.
	CreateBU(ctx context.Context, bu entity.BusinessUnit) (string, errors.Response)
	GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response)
	// ListBUs returns the total matching count and one page of BUs.
	// plantUUID filters to one plant; empty string means no plant filter.
	ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, []entity.BusinessUnit, errors.Response)
	UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) errors.Response
	DeleteBU(ctx context.Context, uuid string) errors.Response
}

// service/service.go
type BUService interface {
	CreateBU(ctx context.Context, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response)
	ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, []entity.BusinessUnit, errors.Response)
	UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	DeleteBU(ctx context.Context, uuid string) errors.Response
}
```

`ctx` is first and all methods return `errors.Response` (nil on success). The service returns `entity` types, exactly as `PlantService` does.

### Handler behavior (`web/BusinessUnit.go`)

Mirrors `web/Plant.go` with the plant addition:

- **Create:** `http.MaxBytesReader` (64 KB), `validation.DecodeAndValidate` into `BURequest`; field-level 400 through `ValidationErrorResponse`. After binding, trim and re-check that `plantUuid`, `code` and `name` are not empty (all-whitespace is empty). Convert via `BUAPIToBUEntity`, call `BUService.CreateBU`, respond 201 `business unit created successfully`.
- **Get / Update / Delete:** trim `:uuid`, `uuid.Parse`; invalid returns 400 `invalid business unit uuid`. Update also binds and validates the body.
- **List:** same query parsing as Plant (`page` 1..100000, `search` max 100 chars, `filtersJSON` max 10 filters / 4096 bytes, `sortOptionJSON` 4096 bytes; malformed JSON returns 400). Additionally parse the optional `plantUuid` query parameter: if present and not a valid uuid, return 400 `invalid plant uuid`. Pass it to `BUService.ListBUs`. The list response key is `businessUnits`.
- Handlers never import `model`, never write JSON by hand, and never return SQL or driver text.

### Service behavior (`service/BusinessUnit.go`)

- **Create:** generate `uuid.NewString()`, default `Status` to `ACTIVE` when empty. Resolve the plant: `plantRepo.GetPlantByUUID(ctx, bu.PlantUUID)`; on error return 400 with message `plant not found` (the repo's 404 is remapped to a 400 validation error, because an unknown plant is a client-input problem, per requirement 2.5). Set `bu.PlantID = plant.ID`. Call `repo.CreateBU`, then `repo.GetBUByUUID` on the returned uuid and return the stored row.
- **Update:** same plant resolution (requirement 5.4, which also allows moving a BU to another plant), default status, `repo.UpdateBU`, then `repo.GetBUByUUID`.
- **Get, List, Delete:** pass through to the repo, with `plantUUID` forwarded on list. Log start and completion with the request ID (`core>service>bu: ...`).
- Business rules (default status, UUID, plant resolution) live here; SQL stays in the repo.

### Repo behavior (`repo/BusinessUnit.go`)

All SQL is parameterized with `*Context` calls and explicit columns. The joined read column list is a package constant:

```go
const buColumns = `bu.id, bu.uuid, bu.plant_id, bu.code, bu.name, bu.description, bu.status,
	bu.created_at, bu.updated_at, p.uuid AS plant_uuid, p.plant_code AS plant_code, p.plant_name AS plant_name`
const buFrom = ` FROM business_units bu INNER JOIN plants p ON bu.plant_id = p.id`
```

- **Create:** `INSERT INTO business_units (uuid, plant_id, code, name, description, status) VALUES (?, ?, ?, ?, ?, ?)`. Empty description stored as NULL (`buNullString`). MySQL 1062 maps to `ResponseConflictError("bu code already exists")`; note 1062 on the `active_code` key is the expected duplicate, on `uq_business_units_uuid` (practically impossible) the same 409 is acceptable. Other errors are logged and return a generic 500.
- **Get:** `SELECT <buColumns> FROM business_units bu INNER JOIN plants p ... WHERE bu.uuid = ? AND bu.deleted_at IS NULL`. `sql.ErrNoRows` → 404; other errors → generic 500.
- **Update:** `UPDATE business_units SET plant_id = ?, code = ?, name = ?, description = ?, status = ? WHERE uuid = ? AND deleted_at IS NULL`. 1062 → 409. MySQL reports 0 affected rows for unchanged values, so a 0 count triggers the same existence check (`SELECT 1 ... deleted_at IS NULL`) as Plant Master: row exists → success, otherwise 404.
- **Delete:** `UPDATE business_units SET deleted_at = CURRENT_TIMESTAMP WHERE uuid = ? AND deleted_at IS NULL`. Zero affected rows → 404.
- **List:**
  1. `WHERE bu.deleted_at IS NULL`.
  2. Filter clauses from `filterPkg.CreateFilterStr(filter.Filters, model.BUModelMap)`, dropping empty clauses, with the map columns qualified as `bu.code`, `bu.name`, `bu.status`, `bu.created_at` (the join requires qualifying; the `BUModelMap` entries carry the qualified `FieldName`, used only in this repo).
  3. Search: `(bu.code LIKE ? OR bu.name LIKE ?)` with `%term%`, term escaped for `\`, `%`, `_` (same replacer pattern as Plant).
  4. Plant filter: when `plantUUID` is not empty, add `bu.plant_id = (SELECT id FROM plants WHERE uuid = ? AND deleted_at IS NULL)`. A non-existent plant simply matches nothing (decision 5).
  5. Count with `SELECT COUNT(*)` using the same WHERE and args.
  6. Order with `filterPkg.CreateSortStr`; empty result falls back to `ORDER BY bu.id ASC`.
  7. Always paginate `LIMIT ?,?` with `(page-1) * NO_OF_RECORDS_PER_PAGE`, page 0 treated as 1.
  8. `SelectContext` into `[]model.BusinessUnit`.

## Data Models

### Table `business_units`

```sql
-- Create the business_units table for the BU Master feature.
-- Requires generated columns: MySQL 5.7+ or MariaDB 10.2+.
-- active_code is NULL for soft-deleted rows, so its UNIQUE index only applies
-- to active business units and a deleted code can be created again.
CREATE TABLE business_units (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid        CHAR(36)        NOT NULL,
  plant_id    BIGINT UNSIGNED NOT NULL,
  code        VARCHAR(50)     NOT NULL,
  name        VARCHAR(150)    NOT NULL,
  description TEXT            NULL,
  status      VARCHAR(20)     NOT NULL DEFAULT 'ACTIVE',
  created_at  TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  TIMESTAMP       NULL DEFAULT NULL,
  active_code VARCHAR(50) GENERATED ALWAYS AS (IF(deleted_at IS NULL, code, NULL)) STORED,
  PRIMARY KEY (id),
  UNIQUE KEY uq_business_units_uuid (uuid),
  UNIQUE KEY uq_business_units_active_code (active_code),
  KEY idx_business_units_plant_id (plant_id),
  KEY idx_business_units_code (code),
  KEY idx_business_units_name (name),
  KEY idx_business_units_status (status),
  KEY idx_business_units_deleted_at (deleted_at),
  CONSTRAINT fk_business_units_plant FOREIGN KEY (plant_id) REFERENCES plants (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

The `down` script is `DROP TABLE IF EXISTS business_units;`. The migration is applied only with user approval, on a database that already ran `000001`.

### Go types

```go
// entity/BusinessUnit.go
type BusinessUnit struct {
	ID          int64
	UUID        string
	PlantID     int64     // internal, resolved from PlantUUID by the service
	PlantUUID   string    // public plant identifier, set on read
	PlantCode   string    // joined on read
	PlantName   string    // joined on read
	Code        string
	Name        string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// model/BusinessUnit.go
type BusinessUnit struct {
	ID          int64          `db:"id"`
	UUID        string         `db:"uuid"`
	PlantID     int64          `db:"plant_id"`
	Code        string         `db:"code"`
	Name        string         `db:"name"`
	Description sql.NullString `db:"description"`
	Status      string         `db:"status"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
	DeletedAt   sql.NullTime   `db:"deleted_at"`
	PlantUUID   string         `db:"plant_uuid"`
	PlantCode   string         `db:"plant_code"`
	PlantName   string         `db:"plant_name"`
}

// BUModelMap is the whitelist of fields clients may filter and sort on.
// FieldName values are column-qualified because every list query joins plants.
var BUModelMap = map[string]FieldStruct{
	"Code":      {MySQLDatatype: "varchar", FieldName: "bu.code"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "bu.name"},
	"Status":    {MySQLDatatype: "varchar", FieldName: "bu.status"},
	"CreatedAt": {MySQLDatatype: "timestamp", FieldName: "bu.created_at"},
}
```

`deleted_at` and `plant_id` are excluded from the map so clients cannot read deleted rows or probe internal plant ids.

### API models (`apimodel/core`)

```go
type BURequest struct {
	PlantUUID   string `json:"plantUuid" binding:"required,uuid"`
	Code        string `json:"code" binding:"required,max=50"`
	Name        string `json:"name" binding:"required,max=150"`
	Description string `json:"description" binding:"omitempty"`
	Status      string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type BUResponse struct {
	UUID        string    `json:"uuid"`
	PlantUUID   string    `json:"plantUuid"`
	PlantCode   string    `json:"plantCode"`
	PlantName   string    `json:"plantName"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type BUListResponse struct {
	TotalRecords       int          `json:"totalRecords"`
	NoOfRecordsPerPage int          `json:"noOfRecordsPerPage"`
	BusinessUnits      []BUResponse `json:"businessUnits"`
}
```

- Create and Update share `BURequest`. The body binds to `apimodel` only.
- `description` has no `max` (TEXT column); the handler's 64 KB body limit bounds it, as Plant Master does.
- `status` is uppercase only; lowercase returns a validation error.
- Binding tags run before trimming, so the handler trims `plantUuid`, `code`, `name` and `status` after binding and re-checks emptiness; an all-whitespace value returns a validation error.
- The numeric `id` and `plant_id` are never exposed; `PlantUUID`/`PlantCode`/`PlantName` come from the join.

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Active code uniqueness

*For any* create or update request whose `code` equals the code of another non-deleted Business Unit, the API returns 409 and no data changes. *For any* Business Unit, after it is soft-deleted, its `code` can be created again successfully.

**Validates: Requirements 1.3, 2.6, 5.3**

### Property 2: Create then get round trip

*For any* valid create request, Get on the returned uuid returns the same `code`, `name`, `description` and `status` values, a generated valid uuid, status ACTIVE when none was sent, and the `plantUuid`, `plantCode`, `plantName` of the plant identified by the request's `plantUuid`.

**Validates: Requirements 2.1, 2.2, 2.7, 3.1, 4.7**

### Property 3: Plant must exist

*For any* create or update request whose `plantUuid` does not match a non-deleted plant, the API returns 400 with message `plant not found` and no Business Unit row is created or modified. *For any* existing Business Unit, an update with the `plantUuid` of a different valid plant moves it, and subsequent reads return the new plant's uuid, code and name.

**Validates: Requirements 2.5, 5.4**

### Property 4: Deleted and unknown invisibility

*For any* uuid that matches no Business Unit or matches a soft-deleted one, Get, Update and Delete return 404, and the uuid is absent from every list and from `totalRecords`. *For any* Business Unit, Delete succeeds once (the row's `deleted_at` is set) and a second Delete returns 404.

**Validates: Requirements 3.2, 4.6, 5.2, 6.1, 6.2**

### Property 5: List correctness

*For any* list request, every returned Business Unit is non-deleted, matches the status filter, the search term (in `code` or `name`, with `%` and `_` matched literally), and the `plantUuid` filter when supplied; `totalRecords` equals the number of non-deleted Business Units matching the same conditions; the page has at most `noOfRecordsPerPage` items; and no filter or sort field outside `BUModelMap` (`Code`, `Name`, `Status`, `CreatedAt`) reaches SQL.

**Validates: Requirements 4.1, 4.2, 4.3, 4.4, 4.5, 4.6**

### Property 6: Invalid input rejection

*For any* request where `plantUuid` is blank or not a valid uuid, `code` or `name` is blank after trimming or exceeds 50/150 characters, or `status` is neither ACTIVE nor INACTIVE, the API returns 400 and no Business Unit row is created or modified. This holds for both Create and Update.

**Validates: Requirements 2.3, 2.4, 2.8, 2.9, 3.3, 4.4, 5.4**

### Property 7: Idempotent update

*For any* existing non-deleted Business Unit, updating it with its current stored values succeeds, returns the same data, and leaves `plantUuid`, `code`, `name`, `description` and `status` unchanged.

**Validates: Requirements 5.1, 5.5**

## Error Handling

| Condition | Layer | Status | Message |
|---|---|---|---|
| Invalid JSON, missing/over-length `plantUuid`, `code`, `name`, bad `status` | handler | 400 | Field-level `{Field, Msg}` array through `ValidationErrorResponse` |
| Invalid `:uuid` path parameter | handler | 400 | `invalid business unit uuid` |
| Invalid `plantUuid` query parameter on list | handler | 400 | `invalid plant uuid` |
| Bad `page`, `search` length, `filtersJSON` or `sortOptionJSON` | handler | 400 | `invalid page`, `search is too long`, `invalid filters`, `invalid sort option` |
| `plantUuid` matches no non-deleted plant (create/update) | service | 400 | `plant not found` |
| BU not found or soft-deleted | repo | 404 | `errors.NOT_FOUND_ERROR` |
| Duplicate active `code` (MySQL 1062) | repo | 409 | `bu code already exists` |
| Any other database error | repo | 500 | `errors.INTERNAL_SERVER_ERROR` |

- The real error is logged once in the repo with the request ID; the client only gets a generic message. No SQL, driver text or stack traces reach a response (Property 8 in the Plant design is covered here by the API tests asserting error bodies are clean).
- Logging follows `core>layer>bu: action started|completed`, mirroring the plant log lines. Logs contain uuids and codes but not request bodies.
- The service remaps the plant 404 to a 400 before it reaches the handler, so the client sees a validation-style error for an unknown plant and a 404 only for unknown BUs.

## Testing Strategy

Follows `testing-guidelines.md` and the Plant Master test files: standard `testing`, table-driven, hand-written fakes, no new libraries. Property tests use Go's standard `testing` with randomized inputs generated in loops (at least 100 iterations each) because the project has no property-based testing library and none is added.

| Level | Target | Notes |
|---|---|---|
| Unit | `service/BusinessUnit_test.go` with fake `BURepo` and fake `PlantRepo` | Default status; UUID generated; unknown plant → 400 `plant not found`, no repo write; repo errors (404, 409, 500) propagate; create/update re-read the stored BU; plant move passes the new `PlantID`. |
| Unit | Converter tests (`internal/converter/BusinessUnit_test.go`) | Request → entity trimming; model (with joined plant columns) → entity; entity → response includes `plantUuid`/`plantCode`/`plantName`. |
| Unit | `web/BusinessUnit_test.go` with `httptest`, `gin.TestMode` and a fake `BUService` | Properties 2, 4, 6 at the API level: valid create (201, envelope, plant fields); blank/whitespace `plantUuid`/`code`/`name`; over-length values; bad `status`; invalid path uuid; invalid `plantUuid` query param; 404, 409, 500 from the service; bad `page`/`filtersJSON`; list pagination and totals; error bodies contain no SQL or driver text. |
| Property loops | In the unit/API test files, randomized table entries (100+ random codes, names, search terms, whitespace strings, uuids) drive Properties 1–7 | Generators must include `%`/`_` in search terms, unicode in names, and boundary lengths (50/51, 150/151). Each property test is tagged `// Feature: BU-master, Property N: <text>` in a comment. |
| Integration | `repo/BusinessUnit_integration_test.go`, `//go:build integration`, same env guards as the plant test (`QMS_TEST_DB_*`, name must contain "test") | Runs migrations 000001 then 000002 up; insert plant + BUs; duplicate active code → 409; soft delete then recreate same code succeeds; deleted rows excluded from get/list/update; update unchanged values succeeds; delete then get 404; status filter; search by code and name (with literal `%` and `_`); plantUuid list filter; plant move via update; FK RESTRICT blocks deleting a plant that owns BUs; sort whitelist; pagination counts; migration down drops the table. |
| Postman | `postman/BU_Master.postman_collection.json` + environment | Manual verification: Create Plant (or `plant_uuid` variable), Create BU (stores `bu_uuid`), List with search/status/plantUuid/pagination/sort, Get, Update, Delete, Get-after-delete (404), plus 400/404/409 cases with test scripts. |

Gaps to report if no test database is available: the repo SQL, the join, the generated-column uniqueness and the migration are verified only by the integration tests; they are skipped and the report says so.

Verification order after implementation: `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...`, `go test -tags=integration ./services/core/repo/...` when a test database exists, `wire` regeneration diff, and a final check that no Plant Master file, its migration or its Postman files were modified. Running the service for Postman (`make run-core`) and applying the migration need the user to run them manually.
