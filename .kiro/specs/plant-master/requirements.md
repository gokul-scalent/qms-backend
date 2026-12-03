# Requirements Document

## Introduction

Plant Master is an Organizational Master feature of the QMS backend. It maintains plant information and exposes APIs to create, retrieve, update, list, search, filter and delete Plant records. All database operations follow existing project conventions.

Feature information:

- Feature Name: Plant Master
- Module: Organizational Master
- Database Table: plants
- Resource Name: plants
- API Resource: /api/v1/plants (adapt the prefix to the existing application's route conventions if required)

## Glossary

- **Plant_Master**: The module that maintains Plant records.
- **Plant**: A record in the `plants` table representing a manufacturing site.
- **Plant_Code**: Unique, mandatory identification code of a Plant (`plant_code`).
- **Plant_Name**: Mandatory name of a Plant (`plant_name`).
- **UUID**: Public unique identifier of a Plant, generated automatically.
- **Status**: Plant state, either ACTIVE or INACTIVE. Default is ACTIVE.
- **Soft_Deletion**: Deletion by setting `deleted_at`, applied if it is the existing project convention.
- **Plant_API**: The HTTP endpoints exposed for Plant_Master.
- **Postman_Collection**: An importable Postman collection covering the Plant CRUD endpoints.
- **Postman_Environment**: A Postman environment file containing `base_url`, `auth_token` and `plant_id`.

## Requirements

### Requirement 1: Plant Data Storage

**User Story:** As a QMS administrator, I want plant information stored in a defined table, so that plants can be maintained centrally.

#### Acceptance Criteria

1. THE Plant_Master SHALL store Plants in the `plants` table with these columns:

| Column | Data Type | Constraints | Description |
|---|---|---|---|
| id | BIGINT UNSIGNED | Primary Key, Auto Increment | Internal record ID |
| uuid | CHAR(36) | NOT NULL, UNIQUE | Public unique identifier |
| plant_code | VARCHAR(50) | NOT NULL, UNIQUE | Plant identification code |
| plant_name | VARCHAR(150) | NOT NULL | Plant name |
| description | TEXT | NULL | Plant description |
| address | VARCHAR(255) | NULL | Plant address |
| country | VARCHAR(100) | NULL | Country |
| state | VARCHAR(100) | NULL | State |
| city | VARCHAR(100) | NULL | City |
| pincode | VARCHAR(20) | NULL | Postal code |
| contact_person | VARCHAR(150) | NULL | Contact person |
| contact_email | VARCHAR(150) | NULL | Contact email |
| contact_number | VARCHAR(30) | NULL | Contact number |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'ACTIVE' | ACTIVE / INACTIVE |
| created_at | TIMESTAMP | NOT NULL | Creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | NULL | Soft deletion timestamp, if supported by project conventions |

2. THE Plant_Master SHALL create the `plants` table through a versioned database migration.
3. THE Plant_Master SHALL perform all database operations following existing project conventions.

### Requirement 2: Create Plant

**User Story:** As a QMS administrator, I want to create a Plant, so that it is available in the system.

#### Acceptance Criteria

1. WHEN a valid create request is received, THE Plant_API SHALL create the Plant and return a success response.
2. THE Plant_Master SHALL generate the UUID automatically.
3. IF Plant_Code is missing, THEN THE Plant_API SHALL reject the request with a validation error.
4. IF Plant_Name is missing, THEN THE Plant_API SHALL reject the request with a validation error.
5. IF Plant_Code already exists, THEN THE Plant_API SHALL reject the request with a conflict error and SHALL NOT create a duplicate Plant.
6. WHEN Status is not provided, THE Plant_Master SHALL set Status to ACTIVE.
7. IF Status is provided and is neither ACTIVE nor INACTIVE, THEN THE Plant_API SHALL reject the request with a validation error.
8. WHEN contact_email is provided, THE Plant_API SHALL validate it as an email address.

### Requirement 3: Get Plant by ID

**User Story:** As a QMS user, I want to retrieve a single Plant, so that I can view its details.

#### Acceptance Criteria

1. WHEN a valid existing ID is requested, THE Plant_API SHALL return the Plant.
2. IF the ID does not match an existing, non-deleted Plant, THEN THE Plant_API SHALL return a not found error.
3. IF the ID is not valid, THEN THE Plant_API SHALL return a bad request error.

### Requirement 4: List, Search and Filter Plants

**User Story:** As a QMS user, I want to list and search Plants, so that I can find the plant I need.

#### Acceptance Criteria

1. THE Plant_API SHALL return Plant lists with pagination.
2. WHEN a search term is supplied, THE Plant_API SHALL search by Plant_Code and by Plant_Name.
3. WHEN a Status filter is supplied, THE Plant_API SHALL return only Plants with that Status.
4. WHERE sorting is supported by the existing backend architecture, THE Plant_API SHALL sort results using only whitelisted fields.
5. THE Plant_API SHALL exclude deleted Plants from list results.

### Requirement 5: Update Plant

**User Story:** As a QMS administrator, I want to update a Plant, so that its information stays accurate.

#### Acceptance Criteria

1. WHEN a valid update request is received for an existing Plant, THE Plant_API SHALL update the Plant and set `updated_at`.
2. IF the Plant does not exist, THEN THE Plant_API SHALL return a not found error.
3. IF the update would make Plant_Code duplicate another Plant, THEN THE Plant_API SHALL return a conflict error.
4. THE Plant_API SHALL apply the same validation rules as Create Plant to updated fields.

### Requirement 6: Delete Plant

**User Story:** As a QMS administrator, I want to delete a Plant, so that obsolete plants are no longer used.

#### Acceptance Criteria

1. WHEN a delete request is received for an existing Plant, THE Plant_Master SHALL delete the Plant following the existing project deletion convention.
2. IF the Plant does not exist or is already deleted, THEN THE Plant_API SHALL return a not found error.

### Requirement 7: API Endpoints

**User Story:** As an API consumer, I want predictable endpoints, so that I can integrate with Plant Master.

#### Acceptance Criteria

1. THE Plant_API SHALL expose these endpoints, adapting the prefix to the existing application's route conventions if required:

| Method | Endpoint | Description |
|---|---|---|
| POST | /api/v1/plants | Create Plant |
| GET | /api/v1/plants | List Plants |
| GET | /api/v1/plants/{id} | Get Plant |
| PUT | /api/v1/plants/{id} | Update Plant |
| DELETE | /api/v1/plants/{id} | Delete Plant |

### Requirement 8: Implementation Deliverables

**User Story:** As a developer, I want a complete implementation, so that the feature can be reviewed and deployed.

#### Acceptance Criteria

1. THE Plant_Master SHALL include a database migration and the created `plants` table.
2. THE Plant_Master SHALL include a Go model, repository, service and handler.
3. THE Plant_Master SHALL include route registration.
4. THE Plant_Master SHALL include request and response DTOs and validation.
5. THE Plant_Master SHALL include automated tests.
6. THE Plant_Master SHALL include a Postman_Collection and a Postman_Environment.

### Requirement 9: Postman Collection and Environment

**User Story:** As a tester, I want an importable Postman collection, so that I can exercise the Plant API.

#### Acceptance Criteria

1. THE Postman_Collection SHALL contain requests for Create Plant, List Plants, Get Plant by ID, Update Plant and Delete Plant.
2. THE Postman_Collection SHALL include test scripts for status codes, response validation and dynamic ID capture.
3. THE Postman_Environment SHALL define the variables `base_url`, `auth_token` and `plant_id`.
