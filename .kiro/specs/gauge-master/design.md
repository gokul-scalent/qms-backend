# Design Document

## Overview
Gauge Master is added to the `core` service by mirroring the Plant domain: `web` handler, `service`, `repo`, converters, `ModelMap` whitelist, Wire providers and a numbered migration. No new pattern is introduced. Business rules are in `requirements.md`; this file covers the how.

## Existing conventions reused
| Area | Convention (from Plant) |
|---|---|
| Layers | `web/GaugeMaster.go` → `service/GaugeMaster.go` → `repo/GaugeMaster.go`; interfaces in `service/service.go` and `service/repo.go`, above the `DO NOT ADD CODE BELOW THIS LINE` marker |
| Types | `apimodel/core` ↔ `entity` ↔ `model`, converted in `internal/converter` |
| Routes | `coreRouter.Group("/api/v1/gauge-registration/gauges")`, trailing-slash style (`"/"`) |
| Pagination | `page`, `search`, `filtersJSON`, `sortOptionJSON`; fixed size `NO_OF_RECORDS_PER_PAGE` |
| Errors | `errors.Response`, `httpUtils` envelope, MySQL 1062 → 409, 1452 → 400 |
| Logging | `core>layer>gauge: action started/completed` with request ID |
| Migrations | `deployments/migrations/{up,down}/YYYYMMDDHHMMSS_name.{up,down}.sql` (timestamp prefix, set when the file is created) |
| Tests | Table-driven, hand-written fakes, `httptest`; integration behind `//go:build integration` |

### Routes
Under `/qms-core/api/v1/gauge-registration/gauges`. Registered in this order so `dropdown` is not read as a uuid:

| Method | Path | Handler |
|---|---|---|
| POST | `/` | CreateGaugeMasterHandler |
| GET | `/` | ListGaugeMasterHandler |
| GET | `/dropdown` | ListGaugeMasterDropdownHandler |
| GET | `/:uuid` | GetGaugeMasterHandler |
| PUT | `/:uuid` | UpdateGaugeMasterHandler |
| DELETE | `/:uuid` | DeleteGaugeMasterHandler |

Access: public today (the `Access()` middleware is commented out in `registry.go` and is not changed here). No Casbin rows are delivered (D8). When `Access()` is enabled, the policy rows for these six routes must be added; this is listed under open items.

## Data model

### Migration `<YYYYMMDDHHMMSS>_create_gauge_master.up.sql`
```sql
-- Create gauge_master (gauge registry) and gauge_id_sequences (race-safe serial counters).
CREATE TABLE gauge_master (
  id                           INT UNSIGNED    NOT NULL AUTO_INCREMENT,
  uuid                         CHAR(36)        NOT NULL,
  gauge_id                     VARCHAR(60)     NOT NULL,
  gauge_desc                   VARCHAR(200)    NOT NULL,
  plant_id                     INT UNSIGNED    NOT NULL,
  bu_id                        INT UNSIGNED    NOT NULL,
  gauge_type                   ENUM('VARIABLE','ATTRIBUTE') NOT NULL,
  go_nogo                      ENUM('YES','NO') NOT NULL,
  gauge_location               ENUM('Incoming','In-process','Supplier','Production') NOT NULL,
  make                         VARCHAR(200)    NULL,
  model                        VARCHAR(200)    NULL,
  sr_no                        VARCHAR(200)    NULL,
  standards                    VARCHAR(200)    NULL,
  `range`                      VARCHAR(200)    NULL,
  l_c                          VARCHAR(200)    NULL,
  dept_id                      INT UNSIGNED    NULL,
  payment_conditions           ENUM('Advanced Payment (2 Months)','Advanced Payment (1 Month)','Post Calibration Payment') NULL,
  registration_date            DATETIME        NOT NULL,
  gauge_status                 ENUM('IN_USE','NOT_IN_USE','IN_STOCK','UNDER_CALIBRATION','UNDER_MAINTENANCE') NOT NULL,
  remark                       VARCHAR(200)    NULL,
  calibration_frequency_months SMALLINT UNSIGNED NOT NULL,
  last_calibration_date        DATETIME        NOT NULL,
  next_calibration_date        DATETIME        NOT NULL,
  maintenance_required         ENUM('YES','NO') NOT NULL,
  newly_purchased              ENUM('YES','NO') NOT NULL,
  purchase_remark              VARCHAR(500)    NULL,
  created_by                   INT UNSIGNED    NOT NULL,
  updated_by                   INT UNSIGNED    NOT NULL,
  created_at                   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at                   DATETIME        NULL,
  deleted_at                   DATETIME        NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_gauge_master_uuid (uuid),
  UNIQUE KEY uq_gauge_master_gauge_id (gauge_id),
  KEY idx_gauge_master_plant_id (plant_id),
  KEY idx_gauge_master_bu_id (bu_id),
  KEY idx_gauge_master_dept_id (dept_id),
  KEY idx_gauge_master_gauge_status (gauge_status),
  KEY idx_gauge_master_next_calibration_date (next_calibration_date),
  KEY idx_gauge_master_created_by (created_by),
  KEY idx_gauge_master_updated_by (updated_by),
  KEY idx_gauge_master_created_at (created_at),
  KEY idx_gauge_master_deleted_at (deleted_at),
  CONSTRAINT fk_gauge_master_plant FOREIGN KEY (plant_id) REFERENCES plants (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT fk_gauge_master_bu FOREIGN KEY (bu_id) REFERENCES business_units (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT fk_gauge_master_dept FOREIGN KEY (dept_id) REFERENCES departments (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT fk_gauge_master_created_by FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT fk_gauge_master_updated_by FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE gauge_id_sequences (
  stem        VARCHAR(55)  NOT NULL,   -- R/<plant>/<BU>/<prefix>
  last_serial INT UNSIGNED NOT NULL,
  PRIMARY KEY (stem)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```
Down: `DROP TABLE IF EXISTS gauge_master; DROP TABLE IF EXISTS gauge_id_sequences;` (gauge_master first).

Notes:
- `gauge_id` UNIQUE has no `active_` trick: deleted gauges keep their ID reserved (D4).
- `updated_at` has no `ON UPDATE` clause. The repo sets it explicitly, because the spec requires NULL on create and the clause would not fire for an unchanged row.
- `stem` is 55 characters because the longest ID (60) minus `/` and a 4-digit serial is 55.
- Collation follows `plants` (`utf8mb4_unicode_ci`). `business_units` uses `utf8mb4_0900_ai_ci`, but joins are on integer keys, so no conflict.
- `range` is always backtick-quoted in SQL.
- Not run by this spec. The migration needs explicit approval and a confirmation that the target is a development database (feature-implementation.md, section 3).

## Components

### Files
| Layer | File |
|---|---|
| apimodel | `apimodel/core/request.go`, `response.go` (add `GaugeMasterRequest`, `GaugeMasterResponse`, `GaugeMasterListItem`, `GaugeMasterListResponse`, `GaugeMasterDropdownItem`) |
| entity | `entity/GaugeMaster.go`, `entity/commonConstants` (add `GaugeStaticUserID`, enums, frequencies) |
| model | `model/GaugeMaster.go` (`GaugeMaster`, `GaugeMasterListRow`, `GaugeMasterDropdownRow`, `GaugeMasterModelMap`) |
| converter | add functions to `ApiToEntity.go`, `EntityToApi.go`, `ModelToEntity.go` |
| repo | `services/core/repo/GaugeMaster.go`, `GaugeMaster_integration_test.go` |
| service | `services/core/service/GaugeMaster.go`, `GaugeMasterId.go` (pure ID and date helpers), `GaugeMaster_test.go` |
| web | `services/core/web/GaugeMaster.go`, `GaugeMaster_test.go` |
| wiring | `registry.go`, `wire.go`, `wire_gen.go` (regenerated) |
| docs | `postman/Gauge_Master.*.json`, README |

### Interfaces
```go
// service/repo.go
type GaugeMasterRepo interface {
    // CreateGaugeMaster inserts the gauge and consumes the next serial for its stem in one transaction.
    // The repo builds gauge_id from gauge.IDStem and the serial.
    CreateGaugeMaster(ctx context.Context, gauge entity.GaugeMaster) (string, errors.Response) // returns uuid
    GetGaugeMasterByUUID(ctx context.Context, uuid string) (entity.GaugeMaster, errors.Response)
    ListGaugeMasters(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response)
    ListGaugeMasterDropdown(ctx context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response)
    UpdateGaugeMaster(ctx context.Context, uuid string, gauge entity.GaugeMaster) errors.Response
    DeleteGaugeMaster(ctx context.Context, uuid string, userID int64) errors.Response
    // Reference data for validation and ID stem.
    GetPlantNameByID(ctx context.Context, plantID int64) (string, errors.Response)
    GetBusinessUnitForGaugeMaster(ctx context.Context, buID int64) (code string, plantID int64, errResp errors.Response)
    DepartmentExists(ctx context.Context, deptID int64) (bool, errors.Response)
}

// service/service.go
type GaugeMasterService interface {
    CreateGaugeMaster(ctx, gauge entity.GaugeMaster) (entity.GaugeMaster, errors.Response)
    GetGaugeMasterByUUID(ctx, uuid string) (entity.GaugeMaster, errors.Response)
    ListGaugeMasters(ctx, filter *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response)
    ListGaugeMasterDropdown(ctx, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response)
    UpdateGaugeMaster(ctx, uuid string, gauge entity.GaugeMaster) (entity.GaugeMaster, errors.Response)
    DeleteGaugeMaster(ctx, uuid string) errors.Response
}

// GaugeMasterReferenceChecker is the plug-in point for the delete rule (Requirement 8).
// Calibration, Maintenance and Requisition each provide one and register it in wire.go.
type GaugeMasterReferenceChecker interface {
    // IsGaugeMasterReferenced reports whether an open record of the module uses the gauge.
    IsGaugeMasterReferenced(ctx context.Context, gaugeID int64) (bool, errors.Response)
}
```
`GaugeMasterServiceImpl` takes `[]GaugeMasterReferenceChecker`. Today Wire provides an empty slice, so delete is never blocked. A later module adds its checker to that provider and nothing else changes. Because the checker takes the internal `id`, `GetGaugeMasterByUUID` returns the entity with `ID` set (never serialized).

### Handler behavior (`web/GaugeMaster.go`)
- Body limit 64 KB, `DecodeAndValidate`, then trim and re-check required strings (as `bindPlantRequest`).
- `parseGaugeMasterUUID` validates the path with `uuid.Parse` (the `google/uuid` package is already a dependency).
- List parsing copies Plant's rules: `page` ≥ 1 and ≤ 100000, `search` ≤ 100 runes, `filtersJSON` ≤ 10 items and ≤ 4096 bytes, `sortOptionJSON` ≤ 4096 bytes.
- Dropdown parsing: `plantId` and `buId` are positive integers, `gaugeStatus` is in the enum set, `q` ≤ 100 runes.
- Static user id: the handler sets `entity.GaugeMaster.ActorID = commonConstants.GaugeStaticUserID`. When sessions arrive, only this line changes (to `GetSessionFromContext`). The service never reads the user from the request body.
- Success codes: create 201, others 200. Messages: `gauge created successfully`, `gauge fetched successfully`, `gauges fetched successfully`, `gauge updated successfully`, `gauge deleted successfully`.

### Service behavior (`service/GaugeMaster.go`)
**CreateGaugeMaster**
1. `GetPlantNameByID` (404-style miss becomes a 400 field error on `plantId`).
2. `GetBusinessUnitForGaugeMaster`; reject (400 on `buId`) if not found or `plantID` differs.
3. If `DeptID` is set, `DepartmentExists`; else 400 on `deptId`.
4. `prefix := BuildGaugePrefix(desc)`; `stem := BuildGaugeIDStem(plantName, buCode, prefix)`; reject if `len(stem)+5 > 60` (`/` plus 4 digits) or the stem is over 55.
5. `lastCal := req.LastCalibrationDate` or `RegistrationDate`; `next := AddMonthsClamped(lastCal, months)`.
6. `repo.CreateGaugeMaster` (generates the uuid in the service with `uuid.NewString()` and passes it in the entity).
7. Reload with `GetGaugeMasterByUUID` and return.

**UpdateGaugeMaster**: load the existing gauge (404), run the same plant/BU/department checks, recompute `next` only if `lastCalibrationDate` or months changed, else keep stored `next`. Never touch `gauge_id`. Then `repo.UpdateGaugeMaster`, reload.

**DeleteGaugeMaster**: load by uuid (404); for each checker, `IsGaugeMasterReferenced`; on error return 500; on `true` return `ResponseConflictError("gauge is referenced by an open record")`; else `repo.DeleteGaugeMaster`.

**Pure helpers (`GaugeMasterId.go`)**
```go
func BuildGaugePrefix(desc string) string              // A1: initials of words starting with a letter, max 4, upper case; one word -> first 2 letters
func SanitizeIDSegment(s string) string                // keep letters, digits, '-'; replace runs of space or '/' with nothing for the plant name
func BuildGaugeIDStem(plantName, buCode, prefix string) string // "R/Vasai/TRF/VC"
func FormatGaugeID(stem string, serial uint32) string  // stem + "/" + %04d
func AddMonthsClamped(t time.Time, months int) time.Time
```
`AddMonthsClamped` computes the target year and month, then uses `min(day, lastDayOfTargetMonth)`. `time.AddDate` is not used because it overflows into the next month. The BU code is sanitized with the same function (codes are `varchar(50)`).

If the description yields no letters (for example `"123"`), the prefix is `G` (assumption A1, flagged for confirmation).

### Repo behavior (`repo/GaugeMaster.go`)
**CreateGaugeMaster** (single transaction):
```go
tx, _ := r.db.BeginTxx(ctx, nil)
defer tx.Rollback()
res, _ := tx.ExecContext(ctx,
  "INSERT INTO gauge_id_sequences (stem, last_serial) VALUES (?, LAST_INSERT_ID(1)) "+
  "ON DUPLICATE KEY UPDATE last_serial = LAST_INSERT_ID(last_serial + 1)", stem)
serial, _ := res.LastInsertId()
gaugeID := FormatGaugeID(stem, uint32(serial))
// INSERT INTO gauge_master (...) VALUES (?, ...)
tx.Commit()
```
- The upsert takes a row lock on the stem and holds it until commit, so concurrent creates for the same stem serialize and receive consecutive numbers. Creates for different stems do not block each other.
- The counter and the gauge insert commit together. A failed insert rolls back the counter, so no serial is wasted.
- Soft delete never touches the counter, so numbers are not reused.
- Serial overflow past 9999: the ID simply gets 5 digits (`%04d` does not truncate). Length is rechecked against 60.
- Insert error 1062 maps to 409, 1452 to 400.

**Reads**
```sql
-- detail
SELECT g.id, g.uuid, g.gauge_id, ..., p.plant_name, b.name AS bu_name, b.code AS bu_code,
       d.department_name, TRIM(CONCAT(cu.first_name,' ',COALESCE(cu.last_name,''))) AS created_by_name,
       TRIM(CONCAT(uu.first_name,' ',COALESCE(uu.last_name,''))) AS updated_by_name
FROM gauge_master g
JOIN plants p ON p.id = g.plant_id
JOIN business_units b ON b.id = g.bu_id
LEFT JOIN departments d ON d.id = g.dept_id
JOIN users cu ON cu.id = g.created_by
JOIN users uu ON uu.id = g.updated_by
WHERE g.uuid = ? AND g.deleted_at IS NULL
```
Joins do not filter on the lookup tables' `deleted_at`, so a gauge keeps showing names after its plant or BU is retired.

List query selects `uuid, gauge_id, gauge_desc, gauge_type, plant_name, bu_name, created_at, created_by_name, gauge_status`, with `g.deleted_at IS NULL`, search `(g.gauge_id LIKE ? OR g.gauge_desc LIKE ?)` with escaped wildcards, filters through `filterPkg.CreateFilterStr` and sort through `CreateSortStr`, default `ORDER BY g.created_at DESC, g.id DESC`, and `LIMIT ?,?`. A separate `COUNT(*)` runs on `gauge_master g` with the same WHERE and no joins (the whitelisted filter fields are all on `g`).

Dropdown query:
```sql
SELECT id, uuid, gauge_desc, gauge_id FROM gauge_master
WHERE deleted_at IS NULL [AND plant_id = ?] [AND bu_id = ?] [AND gauge_status = ?]
  [AND (gauge_id LIKE ? OR gauge_desc LIKE ?)]
ORDER BY gauge_id ASC
```
No joins and no limit (by requirement). The cost is bounded by the roughly 4,700 gauges baseline in `product.md`; revisit if that grows.

**Update**: `UPDATE gauge_master SET ..., updated_by = ?, updated_at = CURRENT_TIMESTAMP WHERE uuid = ? AND deleted_at IS NULL`. `gauge_id`, `uuid`, `created_*` are never in the SET list. If `RowsAffected` is 0, a follow-up existence check decides 404 or 200 (same approach as `UpdatePlant`).

**Delete**: `UPDATE gauge_master SET deleted_at = CURRENT_TIMESTAMP, updated_by = ?, updated_at = CURRENT_TIMESTAMP WHERE uuid = ? AND deleted_at IS NULL`; 0 rows is 404.

### Model map
```go
var GaugeMasterModelMap = map[string]FieldStruct{
  "GaugeID":             {"varchar", "g.gauge_id"},
  "GaugeDesc":           {"varchar", "g.gauge_desc"},
  "PlantID":             {"int", "g.plant_id"},
  "BuID":                {"int", "g.bu_id"},
  "GaugeType":           {"enum", "g.gauge_type"},
  "GaugeStatus":         {"enum", "g.gauge_status"},
  "GaugeLocation":       {"enum", "g.gauge_location"},
  "NextCalibrationDate": {"datetime", "g.next_calibration_date"},
  "CreatedAt":           {"datetime", "g.created_at"},
}
```
Per Requirement 5.4 and 5.5, the handler restricts filter keys to the first seven minus none and sort keys to `GaugeID`, `GaugeDesc`, `NextCalibrationDate`, `CreatedAt`. `NextCalibrationDate` is deliberately excluded from filters (A7); the shared map lets the due filter be added later without a model change.

## API contracts
Envelope for all: `{"code":200,"status":"SUCCESS","message":"...","data":{...}}`.

### POST `/qms-core/api/v1/gauge-registration/gauges/`
```json
{
  "gaugeDesc": "Vernier Caliper 0-150mm",
  "plantId": 1, "buId": 3,
  "gaugeType": "VARIABLE", "goNogo": "NO", "gaugeLocation": "In-process",
  "make": "Mitutoyo", "model": "530-312", "srNo": "SN-1001",
  "standards": "IS 3651", "range": "0-150 mm", "lc": "0.02 mm",
  "deptId": 2,
  "paymentConditions": "Post Calibration Payment",
  "registrationDate": "2026-04-01",
  "gaugeStatus": "IN_USE", "remark": "",
  "calibrationFrequencyMonths": 12,
  "lastCalibrationDate": "2026-04-01",
  "maintenanceRequired": "NO", "newlyPurchased": "YES", "purchaseRemark": "PO 4500123"
}
```
Required: `gaugeDesc, plantId, buId, gaugeType, goNogo, gaugeLocation, registrationDate, gaugeStatus, calibrationFrequencyMonths, maintenanceRequired, newlyPurchased`. Optional: the rest (`lastCalibrationDate` defaults on create). Max lengths follow the columns. `lc` maps to `l_c`.

Response 201 `data`:
```json
{
  "uuid": "6f1c…", "gaugeId": "R/Vasai/TRF/VC/0001",
  "gaugeDesc": "Vernier Caliper 0-150mm",
  "plantId": 1, "plantName": "Vasai", "buId": 3, "buCode": "TRF", "buName": "Transformers",
  "gaugeType": "VARIABLE", "goNogo": "NO", "gaugeLocation": "In-process",
  "make": "Mitutoyo", "model": "530-312", "srNo": "SN-1001", "standards": "IS 3651",
  "range": "0-150 mm", "lc": "0.02 mm",
  "deptId": 2, "departmentName": "Quality",
  "paymentConditions": "Post Calibration Payment",
  "registrationDate": "2026-04-01", "gaugeStatus": "IN_USE", "remark": "",
  "calibrationFrequencyMonths": 12,
  "lastCalibrationDate": "2026-04-01", "nextCalibrationDate": "2027-04-01",
  "maintenanceRequired": "NO", "newlyPurchased": "YES", "purchaseRemark": "PO 4500123",
  "createdByName": "…", "updatedByName": "…",
  "createdAt": "2026-04-01T10:00:00Z", "updatedAt": null
}
```
Plant and BU numeric ids appear in the response, because plants and BUs are addressed by numeric id in the existing API and the form needs them to pre-fill the dependent dropdowns. Gauge and user numeric ids do not.

### GET `/gauges/?page=1&search=vernier&filtersJSON=[…]&sortOptionJSON={…}`
`data`:
```json
{ "totalRecords": 1, "noOfRecordsPerPage": 10,
  "gauges": [ { "uuid":"…", "gaugeId":"R/Vasai/TRF/VC/0001", "gaugeDesc":"Vernier Caliper 0-150mm",
                "gaugeType":"VARIABLE", "plantName":"Vasai", "buName":"Transformers",
                "createdAt":"2026-04-01T10:00:00Z", "createdByName":"…", "gaugeStatus":"IN_USE" } ] }
```
The filter and sort JSON shapes are the same as the Plant list (`apimodel.Filter`, `apimodel.SortOption`).

### GET `/gauges/dropdown?plantId=1&buId=3&gaugeStatus=IN_USE&q=vern`
`data`: `[ { "id": 12, "uuid": "…", "gaugeDesc": "Vernier Caliper 0-150mm", "gaugeId": "R/Vasai/TRF/VC/0001" } ]`. Empty result is `[]`, not null. This endpoint is the one place a gauge's numeric `id` is exposed, as requested.

### GET `/gauges/{uuid}`, PUT `/gauges/{uuid}`, DELETE `/gauges/{uuid}`
- GET returns the object above.
- PUT takes the POST body with `lastCalibrationDate` required, and returns the updated object.
- DELETE returns `data: null`.

## Error handling
| Case | Status | Message |
|---|---|---|
| Missing field, bad enum, bad frequency, bad date, bad JSON | 400 | array of `{Field, Msg}` or `invalid …` |
| Unknown plant, BU not in plant, unknown department | 400 | field error naming `plantId`, `buId`, `deptId` |
| Gauge ID longer than 60 | 400 | field error on `plantId` |
| Invalid uuid, page, filter, sort | 400 | `invalid gauge uuid`, etc. |
| Not found or soft-deleted | 404 | `not found` |
| Delete blocked by a Reference_Checker | 409 | `gauge is referenced by an open record` |
| Duplicate `gauge_id` or `uuid` (1062) | 409 | `gauge already exists` |
| FK violation (1452) | 400 | `plant, business unit, department or user does not exist` |
| FK on `created_by` when the static user is missing | 500 | generic (logged). See open items. |
| Anything else | 500 | generic message, real error logged |

## Correctness properties
1. **Unique ID:** N concurrent creates with the same stem yield N distinct `gauge_id` values, serials 1..N with no gaps.
2. **Immutable ID:** after any update, `gauge_id`, `uuid` and `created_*` are unchanged.
3. **Next date:** for every stored gauge, `next_calibration_date = AddMonthsClamped(last_calibration_date, calibration_frequency_months)`.
4. **Plant/BU consistency:** a created or updated gauge always has `business_units.plant_id = gauge.plant_id`.
5. **Soft delete:** a deleted gauge is absent from get, list, count and dropdown, and its ID is never regenerated.
6. **No leakage:** responses contain no SQL text and no numeric user ids.

## Testing strategy
- **Service unit tests** (fake `GaugeMasterRepo`, fake checkers): create success; unknown plant; BU of another plant; unknown department; ID too long; `lastCalibrationDate` default; next date, including 31 Jan + 1 month and 29 Feb + 12 months; update recomputes `next` only when inputs change; update keeps `gauge_id`; delete blocked by a checker (409), checker error (500), no checker (success), not found. Table tests for `BuildGaugePrefix`, `SanitizeIDSegment`, `FormatGaugeID`.
- **API tests** (`httptest`, fake service): each endpoint's success and error paths; client-sent `gaugeId`/`uuid`/`nextCalibrationDate` ignored; dropdown route is not captured by `/:uuid`; dropdown JSON has exactly four keys; dropdown soft-delete exclusion and the `plantId`, `buId`, `gaugeStatus`, `q` filters (service-level fake verifying the query passed through, plus the repo integration test for real exclusion); error bodies contain no SQL.
- **Integration** (`//go:build integration`, dedicated test DB): concurrent creates; soft delete exclusion; unique violation to 409; update leaves `gauge_id`. If no test DB exists, report the gap.
- Commands: `gofmt -l`, `go build ./...`, `go vet ./...`, `go test ./...`.

## Open items
1. Assumptions A3, A4, A5, A6 and A8 in `requirements.md` are still unconfirmed. A1, A2, A7 and A9 are confirmed.
2. Casbin rows and role names for create, read, update and delete when `Access()` is enabled.
3. The 60-character limit on `gauge_id` against long plant names (A4).
4. Real Reference_Checker implementations when Requisition, Calibration and Maintenance exist.
5. Whether the migration may run against the development database (approval needed at task time).
