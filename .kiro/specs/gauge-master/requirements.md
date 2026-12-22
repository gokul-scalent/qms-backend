# Requirements Document

## Introduction
Gauge Master is the data and API layer behind Gauge Registration, Module 1 of 5 in the Gauge Management System (GMS). It stores each Inspection, Measuring Tools and Equipment (IMTE) gauge once, with a stable Gauge ID that the Requisition, Calibration, Maintenance and MSA modules will reference later.

Feature information:
- Feature name: Gauge Master
- Module: Gauge Management System, Gauge Registration
- Table: `gauge_master` (plus helper table `gauge_id_sequences`)
- API base path: `/qms-core/api/v1/gauge-registration/gauges` (same style as `/qms-core/api/v1/plants`)

## Confirmed decisions (from the requester)
| # | Decision |
|---|---|
| D1 | FK columns match the referenced column type: `plant_id`, `bu_id`, `dept_id`, `created_by`, `updated_by` and `gauge_master.id` are all `INT UNSIGNED` (confirmed). Go code holds them as `int64`, as the Plant module does. |
| D2 | Gauge ID format: `R/<Plant name>/<BU code>/<Gauge prefix>/<serial>`, e.g. `R/Vasai/TRF/VC/0001`. Serial is 4 digits, zero-padded. |
| D3 | `gauge_type` is only a classification enum. It plays no part in the Gauge ID. There is no gauge-code column. |
| D4 | Soft-deleted gauges keep their serial number. Serials are never reused. |
| D5 | `bu_id` belongs to `plant_id` through `business_units.plant_id`. |
| D6 | Gauges are addressed by `uuid` in paths. |
| D7 | `created_by` / `updated_by` use a static user id for now (see Assumption A2). |
| D8 | No role or permission checks for now. Routes follow the existing Plant pattern (`Access()` is not touched). |
| D9 | JSON and DB names use the corrected spelling: `gauge_desc` (`gaugeDesc`) and `standards`. |
| D10 | `UNDER_CALIBRATION` and `UNDER_MAINTENANCE` are accepted on create and update. |
| D11 | Page size is the fixed `NO_OF_RECORDS_PER_PAGE` (10). The due-for-calibration filter is out of scope for now. |
| D12 | Delete-reference checks are a pluggable interface. Calibration, Maintenance and Requisition register implementations later. |
| D13 | Enum values are stored exactly as written in the MySQL ENUM. |
| D14 | Postman collection and environment files replace OpenAPI. The lookup endpoint is out of scope. |
| D15 | Gauge prefix is the initials of `gauge_desc` (confirmed, was A1). |
| D16 | Static user id is `1` (confirmed, was A2). |
| D17 | Skipping the due-for-calibration filter is confirmed; the other list filters stay (was A7). |
| D18 | Corrected JSON spelling is confirmed, including `gaugeDesc` and `gaugeId` in the dropdown (was A9). |

## Assumptions to verify (A1, A2, A7 and A9 are now confirmed as D15 to D18)
| # | Assumption | Impact if wrong |
|---|---|---|
| A1 | **Gauge prefix** (the `VC` in `R/Vasai/TRF/VC/0001`) is derived from `gauge_desc`: the uppercase first letters of the words that start with a letter, up to 4 letters ("Vernier Caliper 0-150mm" gives `VC`). A single-word description gives its first 2 letters. No source for this prefix was given and there is no gauge-code column. | Only the `BuildGaugePrefix` function changes. The sequence logic does not. |
| A2 | The static user id is the constant `GaugeStaticUserID = 1` in `entity/commonConstants`. That user must exist in `users`, or every write fails the FK check. It is replaced by the session user when `Access()` is enabled. | Need the real id, or a different mechanism. |
| A3 | Plant name in the Gauge ID is sanitized: whitespace and `/` replaced, letters, digits and `-` kept. The ID is fixed at creation and does not change if the plant is renamed. | Different readability rules. |
| A4 | `gauge_id` is `VARCHAR(60)` as specified. A plant name that makes the ID longer than 60 characters is rejected with 400. | Widen the column if long plant names are real. |
| A5 | Plant and BU must be non-deleted. `status` (ACTIVE/INACTIVE) is not checked. Department must be non-deleted. | Add status checks. |
| A6 | Dates are sent as `YYYY-MM-DD` and stored as `DATETIME` at 00:00:00. Server-side time is UTC. | Format change in the DTO only. |
| A7 | List keeps `search` and the whitelisted `filtersJSON` (plant, BU, type, status, location). Only the due-for-calibration range filter is deferred. `next_calibration_date` is sortable and indexed. | Remove the filters if "skip filters" meant all of them. |
| A8 | `lastCalibrationDate` is optional on create (defaults to `registrationDate`) and required on `PUT`. The UI or Calibration module sets it later. | |
| A9 | The dropdown endpoint keeps the optional `plantId`, `buId`, `gaugeStatus` and `q` parameters from the original request. Its JSON keys use the corrected spelling: `gaugeDesc`, `gaugeId`. | |

## Glossary
- **Gauge_Master**: the module that maintains gauge records.
- **Gauge**: a row of `gauge_master`.
- **Gauge_ID**: the generated business identifier (`gauge_id`).
- **Gauge_Prefix**: the short code derived from the description (A1).
- **Sequence_Table**: `gauge_id_sequences`, one counter row per Gauge_ID stem.
- **Reference_Checker**: Go interface that tells whether another module still references a gauge.
- **Envelope**: `{"code","status","message","data"}`.

## Requirements

### Requirement 1: Gauge data storage
**User Story:** As a QMS administrator, I want gauges stored in one table, so that every GMS module refers to the same Gauge ID.

#### Acceptance Criteria
1. THE Gauge_Master SHALL store gauges in `gauge_master` with the columns, types and constraints given in the design, including `uuid` and `gauge_id` UNIQUE keys.
2. THE Gauge_Master SHALL reference `plants`, `business_units`, `departments` and `users` with foreign keys (`ON DELETE RESTRICT`).
3. THE Gauge_Master SHALL provide indexes on `plant_id`, `bu_id`, `dept_id`, `gauge_status`, `next_calibration_date`, `created_by`, `updated_by`, `deleted_at` and `created_at`.
4. THE Gauge_Master SHALL ship an up and a down migration. The down migration SHALL drop `gauge_master` and `gauge_id_sequences`.

### Requirement 2: Create a gauge
**User Story:** As a quality user, I want to register a gauge, so that it gets a unique Gauge ID and a calibration due date.

#### Acceptance Criteria
1. WHEN a valid `POST /gauges` request arrives, THE system SHALL create the gauge, respond 201 with the Envelope and return the created gauge including `uuid` and `gaugeId`.
2. WHEN the request contains `id`, `uuid`, `gaugeId`, `nextCalibrationDate`, `createdBy`, `updatedBy`, `createdAt` or `updatedAt`, THE system SHALL ignore those values (the request type has no such fields).
3. THE system SHALL generate `uuid` server-side.
4. THE system SHALL set `created_by` and `updated_by` to the static user id, and `created_at` to the current time, with `updated_at` NULL.
5. WHEN `lastCalibrationDate` is absent, THE system SHALL set `last_calibration_date` to `registration_date`.
6. THE system SHALL compute `next_calibration_date` as `last_calibration_date` plus `calibrationFrequencyMonths` months. IF the target month is shorter, THEN THE system SHALL use its last day (31 Jan plus 1 month is the end of February).
7. WHEN `gaugeStatus` is `UNDER_CALIBRATION` or `UNDER_MAINTENANCE`, THE system SHALL accept it.

### Requirement 3: Gauge ID generation
**User Story:** As a quality user, I want a readable, unique Gauge ID, so that gauges are identified the same way in every module.

#### Acceptance Criteria
1. THE system SHALL build Gauge_ID as `R/<sanitized plant name>/<BU code>/<Gauge_Prefix>/<serial>`, with the serial zero-padded to 4 digits (`R/Vasai/TRF/VC/0001`).
2. THE system SHALL take the serial from the Sequence_Table row of the ID stem (`R/<plant>/<BU>/<prefix>`), incremented inside the same database transaction as the gauge insert.
3. WHEN several creates for the same stem run at the same time, THE system SHALL give each a different serial and SHALL NOT produce a duplicate `gauge_id`.
4. WHEN a gauge is soft-deleted, THE system SHALL keep its serial reserved and SHALL NOT reuse it.
5. WHEN an update changes plant, BU or description, THE system SHALL leave `gauge_id` unchanged.
6. IF the generated Gauge_ID is longer than 60 characters, THEN THE system SHALL respond 400 with a field-level error on `plantId` and create nothing.
7. IF the insert fails after the counter was incremented, THEN THE system SHALL roll back both, so no serial is consumed.

### Requirement 4: Validation
**User Story:** As a quality user, I want clear field errors, so that I can correct a bad form.

#### Acceptance Criteria
1. WHEN a required field is missing, empty after trimming, or too long, THE system SHALL respond 400 with the Envelope and a message array of `{Field, Msg}`.
2. WHEN `gaugeType`, `goNogo`, `gaugeLocation`, `paymentConditions`, `gaugeStatus`, `maintenanceRequired` or `newlyPurchased` holds a value outside its allowed set, THE system SHALL respond 400 naming the field.
3. WHEN `calibrationFrequencyMonths` is not one of 3, 6, 12, 18, 24, THE system SHALL respond 400.
4. WHEN a date is not `YYYY-MM-DD`, THE system SHALL respond 400.
5. WHEN `plantId` does not match an existing non-deleted plant, or `deptId` does not match an existing non-deleted department, THE system SHALL respond 400 naming the field.
6. WHEN `buId` does not exist, is deleted, or its `plant_id` differs from `plantId`, THE system SHALL respond 400 on `buId`.
7. THE system SHALL read the body with a size limit and SHALL reject malformed JSON with 400.

### Requirement 5: List gauges
**User Story:** As a quality user, I want to browse gauges, so that I can find and open one.

#### Acceptance Criteria
1. WHEN `GET /gauges` arrives, THE system SHALL return 200 with `totalRecords`, `noOfRecordsPerPage` (10) and `gauges`, using the `page` query parameter (default 1).
2. THE system SHALL return per row: `uuid`, `gaugeId`, `gaugeDesc`, `gaugeType`, `plantName`, `buName`, `createdAt`, `createdByName`, `gaugeStatus`.
3. WHEN `search` is sent, THE system SHALL match it against `gauge_id` and `gauge_desc` (LIKE, wildcards escaped).
4. WHEN `filtersJSON` is sent, THE system SHALL filter only on the whitelisted fields `PlantID`, `BuID`, `GaugeType`, `GaugeStatus`, `GaugeLocation`.
5. WHEN `sortOptionJSON` is sent, THE system SHALL sort only on `GaugeID`, `GaugeDesc`, `NextCalibrationDate`, `CreatedAt`. THE default sort SHALL be `created_at DESC`.
6. THE system SHALL exclude soft-deleted gauges from the rows and the total.
7. WHEN `page`, `search`, `filtersJSON` or `sortOptionJSON` is invalid or over its size limit, THE system SHALL respond 400.

### Requirement 6: Get one gauge
**User Story:** As a quality user, I want to see all details of a gauge.

#### Acceptance Criteria
1. WHEN `GET /gauges/{uuid}` matches a non-deleted gauge, THE system SHALL return 200 with all gauge fields and the resolved `plantName`, `buName`, `buCode`, `departmentName`, `createdByName`, `updatedByName`.
2. WHEN no non-deleted gauge matches, THE system SHALL respond 404.
3. WHEN `{uuid}` is not a valid UUID, THE system SHALL respond 400.
4. THE system SHALL NOT return numeric ids of users, and SHALL NOT return password or token fields.

### Requirement 7: Update a gauge
**User Story:** As a quality user, I want to correct a gauge record.

#### Acceptance Criteria
1. WHEN a valid `PUT /gauges/{uuid}` arrives, THE system SHALL replace all editable fields and respond 200 with the updated gauge.
2. THE system SHALL NOT change `id`, `uuid`, `gauge_id`, `created_by`, `created_at`.
3. THE system SHALL set `updated_by` to the static user id and `updated_at` to the current time on every update.
4. WHEN `lastCalibrationDate` or `calibrationFrequencyMonths` differs from the stored value, THE system SHALL recompute `next_calibration_date`. WHEN neither changed, THE system SHALL keep it.
5. THE system SHALL apply all Requirement 4 validations.
6. WHEN no non-deleted gauge matches the uuid, THE system SHALL respond 404.
7. WHEN the update changes nothing, THE system SHALL still respond 200.

### Requirement 8: Delete a gauge
**User Story:** As a quality user, I want to retire a gauge record without losing history.

#### Acceptance Criteria
1. WHEN `DELETE /gauges/{uuid}` matches a non-deleted gauge with no references, THE system SHALL set `deleted_at` and `updated_by`/`updated_at`, and respond 200.
2. WHEN any registered Reference_Checker reports the gauge as referenced by an open record, THE system SHALL respond 409 and leave the gauge unchanged.
3. WHEN no Reference_Checker is registered, THE system SHALL treat the gauge as not referenced.
4. WHEN a Reference_Checker returns an error, THE system SHALL respond 500 and SHALL NOT delete.
5. WHEN no non-deleted gauge matches, THE system SHALL respond 404.

### Requirement 9: Dropdown list
**User Story:** As a developer of the Requisition, Calibration, Maintenance and MSA screens, I want a light gauge list.

#### Acceptance Criteria
1. WHEN `GET /gauges/dropdown` arrives, THE system SHALL return 200 with an array of `{id, uuid, gaugeDesc, gaugeId}` and no pagination.
2. THE system SHALL select only those four columns from `gauge_master`, with no joins, and exclude rows with `deleted_at` set.
3. THE system SHALL sort by `gauge_id` ASC.
4. WHERE `plantId`, `buId` or `gaugeStatus` is sent, THE system SHALL narrow the result to it. WHERE `q` is sent, THE system SHALL match it against `gauge_id` and `gauge_desc`.
5. WHEN a query parameter is invalid (non-numeric id, unknown status), THE system SHALL respond 400.
6. THE route SHALL be registered before `/gauges/:uuid`, so `dropdown` is never parsed as a uuid.
7. THE endpoint SHALL need no permission beyond what other read endpoints need (none for now).

### Requirement 10: Response and error format
#### Acceptance Criteria
1. THE system SHALL respond only through `httpUtils.DataResponse`, `ErrorResponse` and `ValidationErrorResponse` with the standard Envelope.
2. THE system SHALL use 400 (validation), 404, 409 and 500. 401 and 403 are not produced while access control is off (D8).
3. THE system SHALL NOT return SQL, driver text or stack traces. IF a duplicate key (1062) occurs, THEN THE system SHALL respond 409.
4. IF a foreign key violation (1452) occurs, THEN THE system SHALL respond 400.

### Requirement 11: Tests and documentation
#### Acceptance Criteria
1. THE feature SHALL have service unit tests for Gauge ID generation, prefix building, next calibration date calculation (including month-end clamping) and plant/BU validation.
2. THE feature SHALL have `httptest` API tests for every endpoint, including the dropdown response shape, soft-delete exclusion and each filter.
3. THE feature SHALL have an integration test (`//go:build integration`) for concurrent creates and soft-delete behaviour, or a stated gap if no test database exists.
4. THE feature SHALL provide `postman/Gauge_Master.postman_collection.json` and `postman/Gauge_Master.postman_environment.json`, and update the README route list.

## UI Standards Compliance
Not applicable. This spec is backend only.

## Out of scope
Lookup endpoint, permissions and Casbin rows, due-for-calibration filter, session-based user id, Requisition/Calibration/Maintenance/MSA modules, Reference_Checker implementations.
