# Requirements Document

## Introduction

Business Unit (BU) Master is an Organizational Master feature of the QMS backend. It maintains business units, each belonging to one Plant, and exposes APIs to create, retrieve, update, list, search, filter and delete them. It follows the Plant Master implementation exactly (layering, envelope, errors, soft delete, uuid public identifier, Postman files). Read `.kiro/specs/plant-master` and the existing Plant code first and mirror them.

Feature information:

- Feature Name: BU Master
- Module: Organizational Master
- Database Table: business_units
- Resource Name: business-units
- API Resource: /api/v1/business-units (same prefix style as the existing `/api/v1/plants` route group in `registry.go`)
- Depends on: Plant Master (`plants` table, `PlantRepo`)

## Glossary

- **BU_Master**: The module that maintains Business Unit records.
- **Business_Unit**: A record in the `business_units` table. It belongs to exactly one Plant.
- **BU_Code**: Mandatory identification code of a Business Unit (`code`).
- **BU_Name**: Mandatory name of a Business Unit (`name`).
- **Plant_UUID**: The public uuid of the Plant the Business Unit belongs to. Clients send and receive this; the internal `plant_id` is never exposed.
- **UUID**: Public unique identifier of a Business Unit, generated automatically and used in paths.
- **Status**: ACTIVE or INACTIVE. Default is ACTIVE (uppercase, same as Plant Master).
- **Soft_Deletion**: Deletion by setting `deleted_at`.
- **BU_API**: The HTTP endpoints exposed for BU_Master.

## Requirements

### Requirement 1: Business Unit Data Storage

**User Story:** As a QMS administrator, I want business units stored in a defined table linked to plants, so that they can be maintained centrally.

#### Acceptance Criteria

1. THE BU_Master SHALL store Business Units in the `business_units` table with these columns:

| Column | Data Type | Constraints | Description |
|---|---|---|---|
| id | BIGINT UNSIGNED | Primary Key, Auto Increment | Internal record ID |
| uuid | CHAR(36) | NOT NULL, UNIQUE | Public unique identifier (assumed default, same as plants) |
| plant_id | BIGINT UNSIGNED | NOT NULL, Foreign Key to plants(id) | Owning Plant |
| name | VARCHAR(150) | NOT NULL | Business Unit name |
| code | VARCHAR(50) | NOT NULL | Business Unit code |
| description | TEXT | NULL | Description |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'ACTIVE' | ACTIVE / INACTIVE |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft deletion timestamp |

2. THE BU_Master SHALL create the table through a versioned migration `000002_create_business_units_table` (up and down), after `000001_create_plants_table`.
3. THE `code` SHALL be unique among non-deleted Business Units. A soft-deleted Business Unit's code can be created again. Use the same generated-column technique as `active_plant_code` in the plants migration (`active_code`, UNIQUE).
4. THE table SHALL have a foreign key `fk_business_units_plant` on `plant_id` referencing `plants(id)` with ON DELETE RESTRICT and ON UPDATE RESTRICT, and indexes on `plant_id`, `name`, `status`, `code`, `deleted_at`.
5. THE BU_Master SHALL perform all database operations following existing project conventions.

### Requirement 2: Create Business Unit

**User Story:** As a QMS administrator, I want to create a Business Unit under a Plant, so that it is available in the system.

#### Acceptance Criteria

1. WHEN a valid create request is received, THE BU_API SHALL create the Business Unit and return 201 with the stored record.
2. THE BU_Master SHALL generate the UUID automatically.
3. IF `plantUuid`, `code` or `name` is missing or blank, THEN THE BU_API SHALL reject the request with a 400 validation error.
4. IF `plantUuid` is not a valid uuid, THEN THE BU_API SHALL return 400.
5. IF `plantUuid` does not match an existing, non-deleted Plant, THEN THE BU_API SHALL return 400 with message `plant not found` and SHALL NOT create the record. (The Plant is looked up through `PlantRepo.GetPlantByUUID` in the service layer.)
6. IF `code` already exists on a non-deleted Business Unit, THEN THE BU_API SHALL return 409 and SHALL NOT create a duplicate.
7. WHEN `status` is not provided, THE BU_Master SHALL set it to ACTIVE.
8. IF `status` is provided and is neither ACTIVE nor INACTIVE, THEN THE BU_API SHALL return 400.
9. THE BU_API SHALL enforce max lengths: code 50, name 150. `description` is TEXT, bounded by the handler body-size limit as in Plant Master.

### Requirement 3: Get Business Unit by UUID

#### Acceptance Criteria

1. WHEN a valid existing uuid is requested, THE BU_API SHALL return the Business Unit including `plantUuid`, `plantCode` and `plantName`.
2. IF the uuid does not match an existing, non-deleted Business Unit, THEN THE BU_API SHALL return 404.
3. IF the uuid is not valid, THEN THE BU_API SHALL return 400.

### Requirement 4: List, Search and Filter Business Units

#### Acceptance Criteria

1. THE BU_API SHALL return Business Unit lists with pagination.
2. WHEN a search term is supplied, THE BU_API SHALL search by BU code and BU name.
3. WHEN a Status filter is supplied through `filtersJSON`, THE BU_API SHALL return only Business Units with that Status.
4. WHEN the optional query parameter `plantUuid` is supplied, THE BU_API SHALL return only Business Units of that Plant. An invalid uuid returns 400.
5. THE BU_API SHALL sort and filter using only whitelisted fields (`Code`, `Name`, `Status`, `CreatedAt`).
6. THE BU_API SHALL exclude deleted Business Units from list results and from `totalRecords`.
7. Each list item SHALL include `plantUuid`, `plantCode` and `plantName`.

### Requirement 5: Update Business Unit

#### Acceptance Criteria

1. WHEN a valid update request is received for an existing Business Unit, THE BU_API SHALL replace the editable fields (PUT semantics as in Plant Master), set `updated_at`, and return the stored record.
2. IF the Business Unit does not exist or is deleted, THEN THE BU_API SHALL return 404.
3. IF the update makes `code` duplicate another non-deleted Business Unit, THEN THE BU_API SHALL return 409.
4. THE BU_API SHALL apply the same validation as Create, including the `plantUuid` existence check. A Business Unit may be moved to another Plant by sending a different `plantUuid`.
5. Updating with unchanged values SHALL succeed.

### Requirement 6: Delete Business Unit

#### Acceptance Criteria

1. WHEN a delete request is received for an existing Business Unit, THE BU_Master SHALL soft delete it by setting `deleted_at`.
2. IF the Business Unit does not exist or is already deleted, THEN THE BU_API SHALL return 404.

### Requirement 7: API Endpoints

#### Acceptance Criteria

1. THE BU_API SHALL expose these endpoints, registered as a `/api/v1/business-units` group on `coreRouter` in `registry.go`, next to the plants group:

| Method | Endpoint | Description |
|---|---|---|
| POST | /api/v1/business-units/ | Create Business Unit |
| GET | /api/v1/business-units/ | List Business Units |
| GET | /api/v1/business-units/:uuid | Get Business Unit |
| PUT | /api/v1/business-units/:uuid | Update Business Unit |
| DELETE | /api/v1/business-units/:uuid | Delete Business Unit |

### Requirement 8: Implementation Deliverables

#### Acceptance Criteria

1. THE BU_Master SHALL include migration files and the created `business_units` table.
2. THE BU_Master SHALL include model, entity, converter, repo, service and handler, with route registration and Wire providers.
3. THE BU_Master SHALL include request and response models and validation.
4. THE BU_Master SHALL include unit, API and integration tests, following Plant Master test files.
5. THE BU_Master SHALL include a Postman collection and environment.
6. THE BU_Master SHALL NOT modify Plant Master behavior, its migration, or its Postman files.

### Requirement 9: Postman Collection and Environment

#### Acceptance Criteria

1. THE collection `postman/BU_Master.postman_collection.json` SHALL contain Create, List (search, status filter, plantUuid filter, pagination, sort), Get by UUID, Update, Delete, and Get-after-delete (expects 404).
2. THE collection SHALL create a Plant first (or use a `plant_uuid` variable) so it runs without manual copying, store `bu_uuid` from Create, and include test scripts for status codes, envelope fields, and 400/404/409 cases.
3. THE environment `postman/BU_Master.postman_environment.json` SHALL define `base_url`, `auth_token` (empty), `plant_uuid`, `bu_uuid`.