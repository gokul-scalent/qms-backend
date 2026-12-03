# Design Document

## Overview

Plant Master adds CRUD, search, filter and pagination APIs for the `plants` table to the `core` service. It mirrors the existing `User` domain across `web`, `service`, `repo`, `converter`, `model` and `apimodel`, and uses the existing envelope, error types, logging, validation and filter helpers. No new dependencies are needed (`google/uuid`, `go-sql-driver/mysql`, `go-playground/validator` and `sqlx` are already in `go.mod`).

### Decisions and assumptions

Items marked **Confirm** differ from the requirements text or touch an open decision. They need a user answer before the related task runs.

| # | Topic | Decision | Basis |
|---|---|---|---|
| 1 | Route prefix | `/qms-core/plants` instead of `/api/v1/plants`. | Requirement 7 allows adapting the prefix. `registry.go` and `api-guidelines.md` use `/qms-core`. **Confirm.** |
| 2 | Path `{id}` | The numeric `id` (BIGINT), as in `/qms-core/user/:id`. `uuid` is returned in responses but not used in paths. | Matches `User`. The Postman variable `plant_id` holds this value. **Confirm** if the public `uuid` should be the path key. |
| 3 | Deletion | Soft delete: set `deleted_at`. Every read and update adds `deleted_at IS NULL`. | `users` convention and database guidelines. |
| 4 | Unique `plant_code` and soft delete | A plain `UNIQUE` key on `plant_code`, as specified. A soft-deleted plant keeps its code reserved, so re-creating that code returns 409. | Follows the specification. **Confirm** whether deleted codes may be reused. If yes, the unique key must change (for example a generated column). |
| 5 | `PUT` semantics | Full replace of the editable fields. `plantCode` and `plantName` are required. Omitted optional fields are set to NULL. `status` defaults to ACTIVE when omitted. No `PATCH`. | `feature-implementation.md` section 4. |
| 6 | Access control | Routes are registered in the same place as `/user`, where `Access()` is currently disabled. Casbin rows depend on the role matrix, which is an open decision (`product.md` section 16). **Confirm** the roles and whether to ship a Casbin seed script. | Steering forbids inventing roles. |
| 7 | `deployments/` tree | Does not exist. Creating it and the migration scripts needs approval. **Confirm.** The Makefile hardcodes `root:password@…/qms_db`, which is not used. | `database-guidelines.md`. |
| 8 | Assumed defaults | InnoDB, `utf8mb4`, `utf8mb4_0900_ai_ci` collation (case-insensitive code uniqueness), `created_at`/`updated_at` default to `CURRENT_TIMESTAMP`, `updated_at` has `ON UPDATE CURRENT_TIMESTAMP`. Default sort `id ASC`. | Technical defaults, not business rules. |
| 9 | Contact number | Length-limited only (30). No format rule, because the requirements specify none. | Do not invent rules. |

## Architecture

Request flow: `web` handler → `service` → `repo` → MySQL. No layer is skipped. Types convert only in `internal/converter`: `apimodel` (HTTP) ↔ `entity` (domain) ↔ `model` (DB row).

```mermaid
flowchart LR
    Client --> Handler["web/Plant.go"]
    Handler -->|entity.Plant| Service["service/Plant.go"]
    Service -->|entity.Plant| Repo["repo/Plant.go"]
    Repo -->|SQL| DB[(MySQL plants)]
    Handler -.-> Conv["internal/converter"]
    Repo -.-> Conv
    Handler -.-> Val["pkg/validation"]
    Repo -.-> Filter["pkg/filter"]
```

### Routes

| Method | Path | Handler | Success |
|---|---|---|---|
| POST | `/qms-core/plants/` | `CreatePlantHandler` | 201 |
| GET | `/qms-core/plants/` | `ListPlantHandler` | 200 |
| GET | `/qms-core/plants/:id` | `GetPlantByIDHandler` | 200 |
| PUT | `/qms-core/plants/:id` | `UpdatePlantHandler` | 200 |
| DELETE | `/qms-core/plants/:id` | `DeletePlantHandler` | 200 |

Routes are added in `registry.go` above the `DO NOT ADD CODE BELOW THIS LINE` marker, as a `plantRouter := coreRouter.Group("/plants")`. The collection routes use `"/"`, matching `/user`.

## Components and Interfaces

### Files

| Layer | File | Change |
|---|---|---|
| Migration | `deployments/migrations/up/000001_create_plants_table.up.sql`, `down/000001_create_plants_table.down.sql` | New (needs approval, decision 7). |
| apimodel | `apimodel/core/request.go`, `apimodel/core/response.go` | Add `PlantRequest`, `PlantResponse`, `PlantListResponse` above the marker. |
| entity | `entity/Plant.go` | New. |
| model | `model/Plant.go` | New: `Plant` row struct and `PlantModelMap`. |
| converter | `internal/converter/ApiToEntity.go`, `EntityToApi.go`, `ModelToEntity.go` | Add Plant converters above the marker. |
| repo | `services/core/repo/Plant.go` | New: `PlantRepoImpl`, `NewPlantRepoImpl`. |
| service | `services/core/service/Plant.go`, `repo.go`, `service.go` | New impl. Add `PlantRepo` and `PlantService` interfaces above the marker. |
| web | `services/core/web/Plant.go`, `registry.go` | New handlers. Add `PlantService` to `CoreHandlerRegistryOptions` and the routes. |
| wire | `services/core/app/wire.go`, `wire_gen.go` | Add providers and `wire.Bind`. Regenerate with `wire`, never hand-edit. |
| docs | `README.md` | Add routes. |
| postman | `postman/Plant_Master.postman_collection.json`, `postman/Plant_Master.postman_environment.json` | New. |

### Interfaces

```go
// service/repo.go
type PlantRepo interface {
	CreatePlant(ctx context.Context, plant entity.Plant) (int64, errors.Response)
	GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response)
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, plant entity.Plant) errors.Response
	DeletePlant(ctx context.Context, id int64) errors.Response
}

// service/service.go
type PlantService interface {
	CreatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response)
	GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response)
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response)
	DeletePlant(ctx context.Context, id int64) errors.Response
}
```

`ctx` is first and all methods return `errors.Response` (nil on success). The service returns `entity` types, not `apimodel` (unlike `RolesService`).

### Handler behavior (`web/Plant.go`)

- **Create:** `validation.DecodeAndValidate` into `PlantRequest`. On error, respond 400 through `ValidationErrorResponse` (the helper returns a 500-class error, but the handler responds 400, as `CreateUserHandler` does). Trim strings, convert, call `PlantService.CreatePlant`, respond 201 with the created plant.
- **Get / Update / Delete:** trim `:id`, parse with `strconv.ParseInt`. A non-numeric or non-positive ID returns 400 `invalid plant id`. Update also validates the body.
- **List:** parse `page` (empty means 1; non-numeric, below 1 or above `MAX_PAGE` returns 400), `search` (trimmed, max 100 characters), `filtersJSON` (max 10 filters) and `sortOptionJSON`. Malformed JSON returns 400 (the `User` handler ignores these errors; new code must not). Then call `converter.FilterAPIRequestToFilterEntity` and the service.
- Success messages are lowercase sentences, for example `plant created successfully`.
- Handlers never import `model`, never write JSON by hand, and never return SQL or driver text.

### Service behavior (`service/Plant.go`)

- **Create:** generate `uuid.NewString()`, default `Status` to `ACTIVE` when empty, call `repo.CreatePlant`, then `repo.GetPlantByID` and return the stored plant.
- **Update:** call `repo.UpdatePlant`, then `repo.GetPlantByID`.
- **Get, List, Delete:** pass through to the repo. Log start and completion with the request ID.
- Business rules live here (default status, UUID). SQL stays in the repo. There are no cross-repo writes, so no transaction is needed.

### Repo behavior (`repo/Plant.go`)

All SQL is parameterized with `*Context` calls and explicit columns. The column list is a package constant.

- **Create:** `INSERT INTO plants (uuid, plant_code, ..., status) VALUES (?, ...)`. Optional empty strings are stored as NULL. MySQL error 1062 (`*mysql.MySQLError.Number`) maps to `ResponseConflictError("plant code already exists")`. Other errors are logged and return a generic 500.
- **Get:** `SELECT <cols> FROM plants WHERE id = ? AND deleted_at IS NULL`. `sql.ErrNoRows` maps to 404. Other errors return a generic 500.
- **Update:** `UPDATE plants SET plant_code=?, plant_name=?, ..., status=? WHERE id = ? AND deleted_at IS NULL`. 1062 maps to 409. MySQL reports 0 affected rows when the new values equal the stored ones, so when `RowsAffected()` is 0 the repo runs an existence check (`SELECT 1 ... deleted_at IS NULL`). If the row exists the update succeeds, otherwise it returns 404.
- **Delete:** `UPDATE plants SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`. Zero affected rows returns 404 (a changed `deleted_at` always counts as affected).
- **List:**
  1. `WHERE deleted_at IS NULL`.
  2. Add clauses from `filterPkg.CreateFilterStr(filter.Filters, model.PlantModelMap)`. `CreateFilterStr` can return empty strings for filters with no values or a wrong `btw` count, so the repo drops empty clauses before joining them.
  3. If `SearchString` is not empty, add `(plant_code LIKE ? OR plant_name LIKE ?)` with `%term%`. The term has `\`, `%` and `_` escaped so they match literally.
  4. Count with `SELECT COUNT(*) FROM plants WHERE ...` using the same arguments.
  5. Order with `filterPkg.CreateSortStr`. If the result is empty, use `ORDER BY id ASC`.
  6. Always paginate: `LIMIT ?,?` with `(page-1) * NO_OF_RECORDS_PER_PAGE` and `NO_OF_RECORDS_PER_PAGE`. Page 0 is treated as 1. This differs from `ListUser`, which returns all rows with no page or filter.
  7. Use `SelectContext` and `GetContext`. If rows are ever iterated manually, `defer rows.Close()` and check `rows.Err()`.

## Data Models

### Table `plants`

```sql
-- Create the plants master table for the Plant Master feature.
CREATE TABLE plants (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid           CHAR(36)        NOT NULL,
  plant_code     VARCHAR(50)     NOT NULL,
  plant_name     VARCHAR(150)    NOT NULL,
  description    TEXT            NULL,
  address        VARCHAR(255)    NULL,
  country        VARCHAR(100)    NULL,
  state          VARCHAR(100)    NULL,
  city           VARCHAR(100)    NULL,
  pincode        VARCHAR(20)     NULL,
  contact_person VARCHAR(150)    NULL,
  contact_email  VARCHAR(150)    NULL,
  contact_number VARCHAR(30)     NULL,
  status         VARCHAR(20)     NOT NULL DEFAULT 'ACTIVE',
  created_at     TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at     TIMESTAMP       NULL DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_plants_uuid (uuid),
  UNIQUE KEY uq_plants_plant_code (plant_code),
  KEY idx_plants_status (status),
  KEY idx_plants_plant_name (plant_name),
  KEY idx_plants_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

- The two unique keys come from the specification. The other three indexes serve the status filter, name sort and search, and the `deleted_at IS NULL` condition. Leading-wildcard `LIKE` cannot use an index, so search scans; this is acceptable for a plant master of limited size (assumption).
- A `CHECK (status IN ('ACTIVE','INACTIVE'))` constraint is not added, because `status` is validated in the handler. This is an assumed default and can be added if the database must enforce it.
- The `down` script is `DROP TABLE IF EXISTS plants;`. Both scripts are not run until the checks in `feature-implementation.md` section 3 pass and the user approves.

### Go types

```go
// entity/Plant.go
type Plant struct {
	ID            int64
	UUID          string
	PlantCode     string
	PlantName     string
	Description   string
	Address       string
	Country       string
	State         string
	City          string
	Pincode       string
	ContactPerson string
	ContactEmail  string
	ContactNumber string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// model/Plant.go
type Plant struct {
	ID            int64          `db:"id"`
	UUID          string         `db:"uuid"`
	PlantCode     string         `db:"plant_code"`
	PlantName     string         `db:"plant_name"`
	Description   sql.NullString `db:"description"`
	// Address, Country, State, City, Pincode, ContactPerson, ContactEmail, ContactNumber: sql.NullString
	Status        string         `db:"status"`
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at"`
	DeletedAt     sql.NullTime   `db:"deleted_at"`
}

var PlantModelMap = map[string]FieldStruct{
	"PlantCode": {MySQLDatatype: "varchar", FieldName: "plant_code"},
	"PlantName": {MySQLDatatype: "varchar", FieldName: "plant_name"},
	"Status":    {MySQLDatatype: "varchar", FieldName: "status"},
	"CreatedAt": {MySQLDatatype: "timestamp", FieldName: "created_at"},
}
```

`PlantModelMap` is the only set of fields a client can filter or sort on. Unknown fields and conditions are ignored by `CreateFilterStr`, as for users. `deleted_at` is excluded so clients cannot read deleted rows.

### API models (`apimodel/core`)

```go
type PlantRequest struct {
	PlantCode     string `json:"plantCode" binding:"required,max=50"`
	PlantName     string `json:"plantName" binding:"required,max=150"`
	Description   string `json:"description" binding:"omitempty"`
	Address       string `json:"address" binding:"omitempty,max=255"`
	Country       string `json:"country" binding:"omitempty,max=100"`
	State         string `json:"state" binding:"omitempty,max=100"`
	City          string `json:"city" binding:"omitempty,max=100"`
	Pincode       string `json:"pincode" binding:"omitempty,max=20"`
	ContactPerson string `json:"contactPerson" binding:"omitempty,max=150"`
	ContactEmail  string `json:"contactEmail" binding:"omitempty,email,max=150"`
	ContactNumber string `json:"contactNumber" binding:"omitempty,max=30"`
	Status        string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type PlantResponse struct {
	ID            int64     `json:"id"`
	UUID          string    `json:"uuid"`
	PlantCode     string    `json:"plantCode"`
	// ... same fields as the request, plus status
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type PlantListResponse struct {
	TotalRecords       int             `json:"totalRecords"`
	NoOfRecordsPerPage int             `json:"noOfRecordsPerPage"`
	Plants             []PlantResponse `json:"plants"`
}
```

- Create and Update share `PlantRequest`. Body binds to `apimodel` types only, never to `entity` or `model`.
- `description` has no `max` because the column is `TEXT`. A body-size limit is applied by the handler (assumed 64 KB via `http.MaxBytesReader`) to bound it.
- `status` is uppercase only. Lowercase input returns a validation error (assumed; the specification lists the values in uppercase).
- Binding tags run before any trimming, so the handler trims `plantCode`, `plantName`, `contactEmail` and `status` after binding and then re-checks that `plantCode` and `plantName` are not empty. An all-whitespace value returns a validation error.
- `PlantResponse` is an explicit type, so no internal fields are exposed (there are none sensitive in this table).
- The list response key is `plants`, following `totalRecords`, `noOfRecordsPerPage` and the item key used by `UserListResponse`.

## Error Handling

| Condition | Layer | Status | Message |
|---|---|---|---|
| Invalid JSON, missing or invalid field | handler | 400 | Field-level `{Field, Msg}` array through `ValidationErrorResponse` |
| Non-numeric or non-positive `:id` | handler | 400 | `invalid plant id` |
| Bad `page`, `filtersJSON` or `sortOptionJSON` | handler | 400 | `invalid page`, `invalid filters`, `invalid sort option` |
| Plant not found or soft-deleted | repo | 404 | `errors.NOT_FOUND_ERROR` |
| Duplicate `plant_code` (MySQL 1062) | repo | 409 | `plant code already exists` |
| Any other database error | repo | 500 | `errors.INTERNAL_SERVER_ERROR` |

- The real error is logged once in the repo with the request ID. The client only gets a generic message. No SQL, driver text or stack traces reach a response.
- Logging follows `core>layer>plant: action started|completed`. Logs contain IDs and codes but not request bodies.
- The request ID is empty unless `Access()` ran. The code tolerates this.

## Correctness Properties

*A property is a characteristic that holds for every valid execution of the system. Properties link the requirements to the automated tests.*

### Property 1: Unique plant code

*For any* two plants that are not soft-deleted, their `plant_code` values differ. A create, or an update to an existing code, returns 409 and leaves stored data unchanged.

**Validates: Requirements 2.5, 5.3**

### Property 2: Create then get round trip

*For any* valid create request, Get on the new ID returns the same field values, a generated UUID, and status ACTIVE when none was sent.

**Validates: Requirements 2.1, 2.2, 2.6, 3.1**

### Property 3: Status domain

*For any* stored plant, status is ACTIVE or INACTIVE. Any other value in a request is rejected with 400.

**Validates: Requirements 2.7**

### Property 4: Deleted plants are invisible

*For any* deleted plant, Get, Update and Delete on its ID return 404, and the plant is absent from every list and from `totalRecords`.

**Validates: Requirements 3.2, 4.5, 5.2, 6.2**

### Property 5: List bounds and totals

*For any* list request, the response has at most `noOfRecordsPerPage` items, and `totalRecords` equals the number of non-deleted plants matching the filters and search.

**Validates: Requirements 4.1, 4.2, 4.3**

### Property 6: Whitelisted filter and sort

*For any* filter or sort field outside `PlantModelMap`, the field is ignored and never reaches SQL.

**Validates: Requirements 4.4**

### Property 7: Idempotent update

*For any* existing plant, updating it with its current values succeeds and returns the same data.

**Validates: Requirements 5.1**

### Property 8: No internal leakage

*For any* error response, the body contains no SQL, driver text or stack trace.

**Validates: Requirements 2.5, 3.2, 6.2**

## Testing Strategy

Follows `testing-guidelines.md`: standard `testing`, table-driven, hand-written fakes, no new libraries.

| Level | Target | Notes |
|---|---|---|
| Unit | `service/Plant_test.go` with a fake `PlantRepo` | Default status, UUID generated, repo errors (404, 409, 500) propagate, create/update re-read the stored plant. |
| Unit | Converter tests | Request → entity trimming, nullable mapping, model → entity, entity → response. |
| API | `web/Plant_test.go` with `httptest`, `gin.TestMode` and a fake `PlantService` | Valid create; invalid JSON; missing `plantCode` or `plantName`; bad email; bad status; over-length values; non-numeric ID; 404, 409, 500 from the service; bad `page` or `filtersJSON`; envelope fields; error bodies contain no SQL or driver text. |
| Integration | `repo/Plant_integration_test.go`, `//go:build integration` | Needs a dedicated test database from environment variables. Covers insert and read-back, duplicate code → 409, soft-deleted rows excluded from get, list and update, update with unchanged values succeeds, delete then get returns 404, status filter, search by code and name (including `%` and `_` literals), sort whitelist, pagination counts, and migration `up` then `down` on an empty database. |

Gaps to report if no test database is available: the repo SQL and migration are verified only by the integration tests. They will not be run in that case, and the report will say so.

Verification order after implementation: `gofmt -l` on touched files, `go build ./...`, `go vet ./...`, `go test ./...`. API runs through Postman need the user to start the service (`make run-core` blocks) and approve the migration first.
