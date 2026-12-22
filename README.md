# QMS Backend

A production-oriented Go REST API backend built with Gin. It follows a layered architecture with API models, entity models, handlers, services, repositories, database access, Redis cache, Casbin authorization, and Google Wire dependency injection.

## Features

- Gin-based HTTP server
- Home, role, and user REST endpoints
- Create, update, fetch, and list user operations
- MySQL database access through `sqlx`
- Redis connectivity
- Casbin authorization support
- Request ID context utilities
- Structured JSON error and success responses
- Request validation
- Google Wire-generated dependency injection
- Viper-based YAML configuration

## Technology Stack

- **Language:** Go 1.23+
- **Web framework:** Gin
- **Database:** MySQL
- **Database library:** `jmoiron/sqlx`
- **Cache:** Redis
- **Authorization:** Casbin
- **Dependency injection:** Google Wire
- **Configuration:** Viper
- **Logging:** Zerolog
- **Validation:** Go Playground Validator

## Project Structure

```text
.
├── apimodel/                 # Public HTTP request and response models
│   ├── core/                 # Core service API models
│   ├── filterRequest.go
│   └── response.go
├── entity/                   # Domain entities and constants
├── internal/
│   ├── auth/                 # Authentication implementation
│   ├── converter/            # API/entity/model conversions
│   └── middleware/           # CORS and access middleware
├── model/                    # Database model definitions
├── pkg/
│   ├── casbin/               # Casbin initialization
│   ├── context/              # Request context helpers
│   ├── db/cache/             # Redis configuration and client
│   ├── db/sqlx/              # MySQL connection setup
│   ├── errors/               # Application error types
│   ├── filter/               # SQL filter and sorting helpers
│   ├── log/                  # Application logging
│   ├── server/               # HTTP server configuration
│   ├── utils/                # HTTP response helpers
│   └── validation/           # JSON decoding and validation
├── services/core/
│   ├── app/                  # Application entry point and configuration
│   ├── repo/                 # Database repository implementations
│   ├── service/              # Business service implementations
│   └── web/                 # Gin handlers and route registration
├── Makefile                  # Common development commands
├── go.mod                    # Go dependencies
└── go.sum                    # Dependency checksums
```

## Prerequisites

Install the following tools:

- Go 1.23 or newer
- MySQL 8 or compatible MySQL server
- Redis
- Google Wire CLI

Install the Wire CLI if it is not already available:

```bash
go install github.com/google/wire/cmd/wire@latest
```

Verify the installation:

```bash
go version
wire help
mysql --version
redis-cli --version
```

## Database Setup

Create a MySQL database for the application. The default configuration uses:

- Port: `3307` (the MySQL Docker container `mysql84` maps host port 3307 to 3306; the port is fixed in `pkg/db/sqlx/db.go`)
- Host: `localhost`
- Port: `3306`
- User: `root`
- Password: `password`

Create the database:

```sql
CREATE DATABASE qmsdb CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

The application expects a MySQL `users` table with at least the following columns:

```sql
CREATE TABLE users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    uuid VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    is_password_set VARCHAR(20) NOT NULL,
    first_name VARCHAR(255) NULL,
    last_name VARCHAR(255) NULL,
    status VARCHAR(50) NOT NULL,
    last_login_at DATETIME NULL,
    session_token VARCHAR(255) NULL,
    registered_from_url VARCHAR(1024) NULL,
    created_at DATETIME NULL,
    updated_at DATETIME NULL,
    deleted_at DATETIME NULL,
    PRIMARY KEY (id),
    UNIQUE KEY users_email_unique (email)
);
```

> Use migrations for production environments instead of manually creating the schema.

## Redis Setup

Start Redis locally:

```bash
redis-server
```

The default local Redis address is `localhost:6379`.

## Configuration

Copy the configuration template to create the local configuration:

```bash
cp services/core/app/config.yaml.template services/core/app/config.yaml
```

Update `services/core/app/config.yaml` as needed:

```yaml
server:
  port: :9025
  readTimeout: 2s
  writeTimeout: 2s
  idleTimeout: 2s

db:
  driver: "mysql"
  host: "localhost"
  user: "root"
  pass: "password"
  name: "qmsdb"

cache:
  host: "localhost"
  port: 6379
  user: "default"
  pass: ""
  DB: 0
```

`config.yaml` is intentionally excluded by `.gitignore`. Commit only `config.yaml.template` or an equivalent example containing safe placeholder values.

Viper loads the `config` YAML file from the current working directory. Run the application from `services/core/app`, or use the provided Make target.

## Installation

Clone the repository and download dependencies:

```bash
cd qms-backend
go mod download
go mod tidy
```

## Running the Application

### Recommended: Make target

```bash
make run-core
```

This command:

1. Runs Wire generation in `services/core/app`.
2. Starts the Go application from `services/core/app`.

### Manual start

```bash
cd services/core/app
wire
go run .
```

The server starts on `http://localhost:9025` by default.

## API Endpoints

All core routes use the `/qms-core` prefix.

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/qms-core/home` | Health-style home response |
| `GET` | `/qms-core/roles` | Fetch all roles |
| `POST` | `/qms-core/user/` | Create a user |
| `PATCH` | `/qms-core/user/:id` | Partially update a user |
| `GET` | `/qms-core/user/:id` | Fetch a user by ID |
| `GET` | `/qms-core/user/` | List users with optional pagination, filters, and sorting |

| `POST` | `/qms-core/api/v1/plants/` | Create a plant |
| `GET` | `/qms-core/api/v1/plants/` | List plants with search, filters, sorting and pagination |
| `GET` | `/qms-core/api/v1/plants/:id` | Fetch a plant by id |
| `PUT` | `/qms-core/api/v1/plants/:id` | Replace a plant's editable fields |
| `DELETE` | `/qms-core/api/v1/plants/:id` | Soft-delete a plant |

| `POST` | `/qms-core/api/v1/business-units/` | Create a business unit |
| `GET` | `/qms-core/api/v1/business-units/` | List business units with search, filters, sorting and pagination |
| `GET` | `/qms-core/api/v1/business-units/:uuid` | Fetch a business unit by UUID |
| `PUT` | `/qms-core/api/v1/business-units/:uuid` | Replace a business unit's editable fields |
| `DELETE` | `/qms-core/api/v1/business-units/:uuid` | Soft-delete a business unit |

| `POST` | `/qms-core/api/v1/gauge-registration/gauges/` | Register a gauge |
| `GET` | `/qms-core/api/v1/gauge-registration/gauges/` | List gauges with search, filters, sorting and pagination |
| `GET` | `/qms-core/api/v1/gauge-registration/gauges/dropdown` | Light gauge list for other GMS screens |
| `GET` | `/qms-core/api/v1/gauge-registration/gauges/:uuid` | Fetch a gauge by UUID |
| `PUT` | `/qms-core/api/v1/gauge-registration/gauges/:uuid` | Replace a gauge's editable fields |
| `DELETE` | `/qms-core/api/v1/gauge-registration/gauges/:uuid` | Soft-delete a gauge |

A trailing slash is required for user and plant collection routes.

## Create User

**Request:**

```http
POST /qms-core/user/
Content-Type: application/json
```

**Body:**

```json
{
  "uUID": "550e8400-e29b-41d4-a716-446655440000",
  "email": "jane.doe@example.com",
  "password": "StrongPassword123!",
  "isPasswordSet": "true",
  "firstName": "Jane",
  "lastName": "Doe",
  "status": "active",
  "lastLoginAt": "2026-12-02T10:30:00Z",
  "sessionToken": "dummy-session-token",
  "registeredFromUrl": "https://example.com/register"
}
```

Required fields:

- `uUID`
- `email`
- `password`
- `isPasswordSet`
- `status`

Optional fields:

- `firstName`
- `lastName`
- `lastLoginAt`
- `sessionToken`
- `registeredFromUrl`

**Example:**

```bash
curl --request POST 'http://localhost:9025/qms-core/user/' \
  --header 'Content-Type: application/json' \
  --data '{
    "uUID": "550e8400-e29b-41d4-a716-446655440000",
    "email": "jane.doe@example.com",
    "password": "StrongPassword123!",
    "isPasswordSet": "true",
    "firstName": "Jane",
    "lastName": "Doe",
    "status": "active",
    "lastLoginAt": "2026-12-02T10:30:00Z",
    "sessionToken": "dummy-session-token",
    "registeredFromUrl": "https://example.com/register"
  }'
```

## Partial Update User

```http
PATCH /qms-core/user/:id
Content-Type: application/json
```

```json
{
  "email": "updated@example.com",
  "firstName": "Janet",
  "status": "inactive"
}
```

All fields are optional. The repository builds the SQL update from only the fields supplied.

## Get User

```bash
curl 'http://localhost:9025/qms-core/user/1'
```

## List Users

```http
GET /qms-core/user/?page=1&filtersJSON=<json>&sortOptionJSON=<json>
```

The implementation reads these query parameters:

- `page`
- `filtersJSON`
- `sortOptionJSON`

Use URL-encoded JSON values for `filtersJSON` and `sortOptionJSON`.

## Plant Master

Plants are identified publicly by their numeric `id` (the `plants.id` column).

**Access level:** currently public. `Access()` is disabled in `registry.go`, so no session or Casbin check runs on these routes. No Casbin policy rows were added for the plant routes (deliberately skipped). If `Access()` is enabled later, add rows to `casbin_policy` for `/qms-core/api/v1/plants/` and `/qms-core/api/v1/plants/{id}`, otherwise every plant request returns 401.

All responses use the standard envelope `{"code", "status", "message", "data"}`. Error responses carry no SQL or driver text.

### Request body (POST and PUT)

Bodies larger than 64 KB are rejected. String values are trimmed (after validation).

| Field | Required | Rules |
|---|---|---|
| `plantName` | yes | non-blank, max 150 characters |
| `addressLine1` | no | max 255 |
| `addressLine2` | no | max 255 |
| `countryId` | yes | integer greater than 0, an existing country |
| `stateId` | yes | integer greater than 0, an existing (not deleted) state of that country |
| `cityId` | yes | integer greater than 0, an existing city of that state |
| `pincode` | no | max 6 characters |
| `status` | no | `ACTIVE` or `INACTIVE`; defaults to `ACTIVE` when omitted |

The country, state and city must exist and belong together; otherwise the response is 400 `country, state and city are invalid or do not belong together`.
`PUT` replaces all editable fields: omitted optional fields are not preserved, and an omitted `status` resets to `ACTIVE`.

### Create

```bash
curl --request POST 'http://localhost:9025/qms-core/api/v1/plants/' \
  --header 'Content-Type: application/json' \
  --data '{
    "plantName": "Raychem Plant 1",
    "addressLine1": "Plot 12, Industrial Area",
    "countryId": 1,
    "stateId": 1,
    "cityId": 1,
    "pincode": "411001",
    "status": "ACTIVE"
  }'
```

Response `201`:

```json
{
  "code": 201,
  "status": "SUCCESS",
  "message": "plant created successfully",
  "data": {
    "id": 5,
    "plantName": "Raychem Plant 1",
    "addressLine1": "Plot 12, Industrial Area",
    "addressLine2": "",
    "countryId": 1,
    "countryName": "India",
    "stateId": 1,
    "stateName": "Maharashtra",
    "cityId": 1,
    "cityName": "Pune",
    "pincode": "411001",
    "status": "ACTIVE",
    "createdAt": "2026-01-01T10:00:00Z",
    "updatedAt": null
  }
}
```

`updatedAt` is `null` until the plant is updated. The country, state and city names are read from their tables.

### Get, update, delete

`:id` must be an integer from 1 to 4294967295, otherwise the response is 400.

- `GET /qms-core/api/v1/plants/:id` returns 200 with the same `data` object, message `plant fetched successfully`.
- `PUT /qms-core/api/v1/plants/:id` returns 200 with the updated plant, message `plant updated successfully`.
- `DELETE /qms-core/api/v1/plants/:id` sets `deleted_at` (soft delete) and returns 200 with message `plant deleted successfully` and no `data`.

### List

```http
GET /qms-core/api/v1/plants/?page=1&search=pune&filtersJSON=<json>&sortOptionJSON=<json>
```

| Parameter | Rules |
|---|---|
| `page` | integer 1 to 100000; defaults to 1. Page size is fixed at 10. |
| `search` | max 100 characters; matched with `LIKE` against `plantName`, with `%` and `_` escaped |
| `filtersJSON` | URL-encoded JSON array, max 4096 characters and max 10 filters |
| `sortOptionJSON` | URL-encoded JSON object, max 4096 characters |

Filter and sort fields are whitelisted: `PlantName`, `Status`, `CountryID`, `StateID`, `CityID`, `CreatedAt`. Filters or sort options that name other fields, or use a condition not allowed for the field type, are ignored. Allowed conditions: `eq`, `like`, `in`, `notin` for `PlantName`; `eq`, `in`, `notin` for `Status`; `btw`, `gt`, `lt`, `eq`, `in`, `like`, `notin` for the three id fields; `btw`, `gt`, `lt`, `eq`, `gteq`, `lteq` for `CreatedAt`. `sortType` is `ASC` or `DESC`. Without a sort option the order is `id ASC`.

```json
filtersJSON:    [{"field":"Status","condition":"eq","filterValues":["ACTIVE"]}]
sortOptionJSON: {"sortBy":"PlantName","sortType":"ASC"}
```

Response `200`:

```json
{
  "code": 200,
  "status": "SUCCESS",
  "message": "plants fetched successfully",
  "data": {
    "totalRecords": 1,
    "noOfRecordsPerPage": 10,
    "plants": [ { "id": 5, "plantName": "Raychem Plant 1", "...": "..." } ]
  }
}
```

### Error codes

| Code | When |
|---|---|
| 400 | invalid JSON, missing or blank `plantName`, missing or non-positive `countryId`/`stateId`/`cityId`, country/state/city not matching, over-length value, `status` not `ACTIVE`/`INACTIVE`, body over 64 KB, invalid `:id`, invalid `page`, `search` over 100 characters, malformed or oversized `filtersJSON`/`sortOptionJSON`, more than 10 filters. Field-level failures return `message` as an array of `{Field, Msg}`. |
| 404 | no non-deleted plant with that id (get, update, delete) |
| 500 | unexpected failure; the message is generic |

## Gauge Master

Gauge Registration (Gauge Management System, module 1). Gauges are identified publicly by `uuid`. Base path: `/qms-core/api/v1/gauge-registration/gauges`. The `dropdown` route is registered before `/:uuid`.

**Access level:** currently public. `Access()` is disabled in `registry.go`, and no Casbin policy rows were added. If `Access()` is enabled later, add rows for `/qms-core/api/v1/gauge-registration/gauges/`, `.../gauges/dropdown` and `.../gauges/{uuid}`, otherwise every gauge request returns 401. `created_by` and `updated_by` use the static user id `1` (`GaugeStaticUserID`), which must exist in `users`.

Files: migration `deployments/migrations/up/20261221114343_create_gauge_master.up.sql` (and `down/`), which creates `gauge_master` and `gauge_id_sequences`. Postman: `postman/Gauge_Master.postman_collection.json` and `postman/Gauge_Master.postman_environment.json`.

### Request body (POST and PUT)

Bodies larger than 64 KB are rejected. Dates are `YYYY-MM-DD`. `id`, `uuid`, `gaugeId`, `nextCalibrationDate` and audit fields sent by the client are ignored.

| Field | Required | Rules |
|---|---|---|
| `gaugeDesc` | yes | non-blank, max 200 |
| `plantId` | yes | integer > 0, an existing plant |
| `buId` | yes | integer > 0, an existing business unit of that plant |
| `gaugeType` | yes | `VARIABLE` or `ATTRIBUTE` |
| `goNogo` | yes | `YES` or `NO` |
| `gaugeLocation` | yes | `Incoming`, `In-process`, `Supplier` or `Production` |
| `registrationDate` | yes | valid date |
| `gaugeStatus` | yes | `IN_USE`, `NOT_IN_USE`, `IN_STOCK`, `UNDER_CALIBRATION` or `UNDER_MAINTENANCE` |
| `calibrationFrequencyMonths` | yes | one of 3, 6, 12, 18, 24 |
| `maintenanceRequired` | yes | `YES` or `NO` |
| `newlyPurchased` | yes | `YES` or `NO` |
| `lastCalibrationDate` | POST: no, PUT: yes | valid date; on POST defaults to `registrationDate` |
| `make`, `model`, `srNo`, `standards`, `range`, `lc`, `remark` | no | max 200 each |
| `deptId` | no | integer > 0, an existing department |
| `paymentConditions` | no | `Advanced Payment (2 Months)`, `Advanced Payment (1 Month)` or `Post Calibration Payment` |
| `purchaseRemark` | no | max 500 |

The server generates `gaugeId` as `R/<plant name>/<BU code>/<prefix>/<serial>` (for example `R/Vasai/TRF/VC/0001`). The prefix is the initials of `gaugeDesc`, and the serial is a 4-digit counter per plant, BU and prefix that is never reused. `gaugeId` does not change on update. A generated ID longer than 60 characters returns 400. `nextCalibrationDate` is `lastCalibrationDate` plus `calibrationFrequencyMonths` months, clamped to the month end, and is recomputed on update only when either input changed. A BU that does not belong to `plantId` returns 400.

### Create

```bash
curl --request POST 'http://localhost:9025/qms-core/api/v1/gauge-registration/gauges/' \
  --header 'Content-Type: application/json' \
  --data '{
    "gaugeDesc": "Vernier Caliper 0-150mm",
    "plantId": 1,
    "buId": 3,
    "gaugeType": "VARIABLE",
    "goNogo": "NO",
    "gaugeLocation": "In-process",
    "registrationDate": "2026-04-01",
    "gaugeStatus": "IN_USE",
    "calibrationFrequencyMonths": 12,
    "maintenanceRequired": "NO",
    "newlyPurchased": "YES"
  }'
```

Response `201` (`data` abbreviated; it also carries every request field, `plantName`, `buCode`, `buName`, `departmentName`, `createdByName` and `updatedByName`):

```json
{
  "code": 201,
  "status": "SUCCESS",
  "message": "gauge created successfully",
  "data": {
    "uuid": "6f1c2a9e-0000-0000-0000-000000000000",
    "gaugeId": "R/Vasai/TRF/VC/0001",
    "gaugeDesc": "Vernier Caliper 0-150mm",
    "lastCalibrationDate": "2026-04-01",
    "nextCalibrationDate": "2027-04-01",
    "createdAt": "2026-04-01T10:00:00Z",
    "updatedAt": null
  }
}
```

### Get, update, delete

`:uuid` must be a valid UUID, otherwise the response is 400.

- `GET .../gauges/:uuid` returns 200 with the same `data` object, message `gauge fetched successfully`.
- `PUT .../gauges/:uuid` returns 200 with the updated gauge, message `gauge updated successfully`.
- `DELETE .../gauges/:uuid` sets `deleted_at` and returns 200 with message `gauge deleted successfully` and no `data`. It returns 409 if another module reports the gauge as referenced by an open record (no such module is registered yet, so delete is not blocked today).

### List

```http
GET /qms-core/api/v1/gauge-registration/gauges/?page=1&search=vernier&filtersJSON=<json>&sortOptionJSON=<json>
```

| Parameter | Rules |
|---|---|
| `page` | integer 1 to 100000; defaults to 1. Page size is fixed at 10. |
| `search` | max 100 characters; matched with `LIKE` against `gaugeId` and `gaugeDesc`, with `%` and `_` escaped |
| `filtersJSON` | URL-encoded JSON array, max 4096 characters and max 10 filters |
| `sortOptionJSON` | URL-encoded JSON object, max 4096 characters |

Filter fields: `PlantID`, `BuID`, `GaugeType`, `GaugeStatus`, `GaugeLocation`. Sort fields: `GaugeID`, `GaugeDesc`, `NextCalibrationDate`, `CreatedAt`. Without a sort option the order is `created_at DESC`. A due-for-calibration filter is not implemented.

Response `200`: `data` is `{"totalRecords", "noOfRecordsPerPage", "gauges": [...]}`, each row holding `uuid`, `gaugeId`, `gaugeDesc`, `gaugeType`, `plantName`, `buName`, `createdAt`, `createdByName`, `gaugeStatus`.

### Dropdown

```http
GET /qms-core/api/v1/gauge-registration/gauges/dropdown?plantId=1&buId=3&gaugeStatus=IN_USE&q=vern
```

All parameters are optional (`plantId` and `buId` positive integers, `gaugeStatus` from the status list, `q` max 100 characters). Not paginated, sorted by `gaugeId`. Response `200`: `data` is an array of `{"id", "uuid", "gaugeDesc", "gaugeId"}`, or `[]` when nothing matches. This is the only response that exposes a gauge's numeric `id`.

### Error codes

| Code | When |
|---|---|
| 400 | invalid JSON, body over 64 KB, missing or blank required field, over-length value, value outside an enum, bad frequency or date, unknown plant or department, BU not in the plant, generated `gaugeId` over 60 characters, invalid `:uuid`, invalid `page`, `search`, `filtersJSON`, `sortOptionJSON` or dropdown parameter. Field-level failures return `message` as an array of `{Field, Msg}`. |
| 404 | no non-deleted gauge with that uuid (get, update, delete) |
| 409 | duplicate gauge, or delete blocked because the gauge is referenced |
| 500 | unexpected failure; the message is generic |

## Database Migrations

Versioned `golang-migrate` scripts live in `deployments/migrations/up` and `deployments/migrations/down`, one pair per change, named `<name>.up.sql` and `.down.sql` with a UTC timestamp prefix `YYYYMMDDHHMMSS_` (for example `20260427103000_create_gauge_master.up.sql`). The first two migrations keep their `000001` and `000002` prefixes.

| Version | Purpose |
|---|---|
| `000001_create_plants_table` | Creates the first `plants` table (uuid, plant_code, text location) |
| `000002_plants_use_location_ids` | Replaces it with the location-id table: `country_id`, `state_id`, `city_id` with foreign keys to `countries`, `states`, `cities`, two address lines, no `uuid`, `plant_code`, description or contact columns. Destructive: it drops the old table and its rows |

The `countries`, `states` and `cities` tables are not created by a migration in this repository; `000002` needs them to exist. The local development database (the `mysql84` Docker container, port 3307, database `qmsdb`) already has the `000002` table, so `000002` must not be run against it. golang-migrate does not track these scripts there (its `schema_migrations` table does not hold them). `20261221114343_create_gauge_master` creates `gauge_master` and `gauge_id_sequences` (needs `plants`, `business_units`, `departments` and `users`). Run migrations only against a database you have confirmed is local or development, and never run `migratedown` on a shared database.

## Development

Format source files:

```bash
gofmt -w ./
```

Run tests:

```bash
go test ./...
```

Generate dependency injection code:

```bash
cd services/core/app
wire
```

Build the core service:

```bash
go build ./services/core/app
```

## Make Commands

| Command | Description |
|---|---|
| `make run-core` | Generate Wire code and start the core service |
| `make migrate` | Run the migration script, if available |
| `make migrateup` | Apply SQL migrations |
| `make migratedown` | Roll back SQL migrations |

## Architecture

Request processing follows this flow:

```text
HTTP Request
    ↓
Gin Handler / Web Layer
    ↓
API Model Validation
    ↓
API-to-Entity Converter
    ↓
Service Layer
    ↓
Repository Layer
    ↓
MySQL / Redis / Casbin
    ↓
HTTP Success or Error Response
```

This separation keeps transport models, domain entities, database models, and business logic separate.

## Error Handling

The application provides centralized success and error response helpers in `pkg/utils`. Validation failures are returned through the validation response helper, while repository and service errors are returned through application error responses.

Log entries include request context where available.

## Git Ignore Rules

The repository ignores:

- Local `config.yaml` and environment files
- Build outputs and test artifacts
- Logs and databases
- Secrets and certificates
- VS Code and other editor settings
- Temporary and OS-generated files

Keep secrets out of source control.

## Security Recommendations

- Do not commit `config.yaml` or database credentials.
- Store production secrets in environment variables or a secret manager.
- Hash passwords before inserting them into the database.
- Add HTTPS termination using a reverse proxy or load balancer.
- Enable authentication and Casbin access middleware for protected routes.
- Configure CORS for trusted frontend origins rather than broad defaults.
- Add database migrations and automated tests before production deployment.

## Troubleshooting

### Configuration file not found

Run the service from `services/core/app`, or ensure `config.yaml` exists in that directory:

```bash
cp services/core/app/config.yaml.template services/core/app/config.yaml
```

### Cannot connect to MySQL

Check:

- MySQL is running.
- Host and port are correct.
- Database name exists.
- Credentials allow remote or local connections.
- The `users` table is available.

### Cannot connect to Redis

Check:

- Redis is running.
- `cache.host` and `cache.port` match the Redis instance.
- Redis credentials are configured if authentication is enabled.

### Wire generation fails

Install the CLI and regenerate dependency code:

```bash
go install github.com/google/wire/cmd/wire@latest
cd services/core/app
wire
```

### Port already in use

Change `server.port` in `services/core/app/config.yaml`, for example:

```yaml
server:
  port: :9026
```

## License

See [LICENSE](LICENSE).
