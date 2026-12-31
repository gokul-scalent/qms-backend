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

## AWS S3 File Storage

`internal/aws/s3` provides `UploadFile`, `DownloadFile` and `DeleteFile`. The bucket is passed on every call, so one client serves every module. The only module that uses it today is Deviation (see [Deviation Request Attachments](#deviation-request-attachments)).

### Configuration

Add an `awsS3` section to `services/core/app/config.yaml` (the template already has it):

```yaml
awsS3:
  region: "ap-south-1"
  modules:              # example bucket names; replace per environment
    deviation: "example-qms-deviation-bucket"
    documentManagement: "example-qms-dms-bucket"
    changeManagement: "example-qms-cms-bucket"
    csr: "example-qms-csr-bucket"
  endpoint: ""          # optional; set only for LocalStack or MinIO
  usePathStyle: false   # set true together with a custom endpoint
  maxUploadSizeBytes: 26214400
```

| Key | Required | Description |
|---|---|---|
| `region` | yes | AWS region of the buckets |
| `modules.deviation` | yes | Bucket for Deviation attachments |
| `modules.documentManagement`, `modules.changeManagement`, `modules.csr` | no | Buckets for the other modules. Startup accepts them empty. A module that needs its bucket reports a generic 500 when it is empty |
| `endpoint` | no | Custom endpoint URL. Leave empty for AWS |
| `usePathStyle` | no | Path-style addressing. Needed by most LocalStack and MinIO setups |
| `maxUploadSizeBytes` | yes | Largest single file accepted; must be greater than 0 |

The single `awsS3.bucket` key no longer exists. Replace it with `awsS3.modules.<module>` in every existing `config.yaml`.

`26214400` (25 MB) is an assumed default and has not been confirmed by the business. Startup config validation fails when `region` or `modules.deviation` is empty or `maxUploadSizeBytes` is 0 or less.

There are no credential keys. Do not put access keys in `config.yaml`.

### Credentials

The client uses the AWS SDK default credential chain:

- Deployed: attach an IAM role (for example an ECS task role) to the workload.
- Local: use an AWS profile (`AWS_PROFILE`, after `aws configure` or `aws sso login`) or the standard `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` environment variables.

### IAM permissions

Grant these actions on the objects of each module bucket that is configured:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
      "Resource": "arn:aws:s3:::your-module-bucket/*"
    }
  ]
}
```

`s3:DeleteObject` is required. It is used only to remove objects uploaded by the same request when a later step fails (compensating cleanup). This supersedes the earlier guidance that the utility needs no delete permission. The utility does not list objects, so `s3:ListBucket` is not needed.

### Bucket expectations

- Each bucket is private. Turn on S3 Block Public Access.
- Objects are written without an ACL.
- The utility and the API return no bucket names, object keys or presigned URLs. Files are read through the backend only.

### Local setup

With AWS: set `region` and `modules.deviation` to a development bucket you own and sign in with a profile.

With LocalStack or MinIO: create a bucket on the local server, then set `endpoint` to its URL (for example `http://localhost:4566` for LocalStack, `http://localhost:9000` for MinIO) and `usePathStyle: true`. Provide any credentials the local server accepts through the environment variables above.

### Integration tests

Integration tests are behind the `integration` build tag and are not part of `go test ./...`. Never point them at a shared or production bucket or database.

S3 client test (`internal/aws/s3`), needs a dedicated test bucket or a LocalStack/MinIO endpoint:

```bash
S3_TEST_BUCKET=my-test-bucket \
S3_TEST_REGION=ap-south-1 \
S3_TEST_ENDPOINT=http://localhost:4566 \
go test -tags=integration ./internal/aws/s3/
```

Leave `S3_TEST_ENDPOINT` unset to use AWS. Set `S3_TEST_USE_PATH_STYLE=true` for MinIO or LocalStack setups that need path-style addressing.

Deviation attachment repository test (`services/core/repo/DeviationAttachment_integration_test.go`), needs a dedicated MySQL test database whose name contains `test`:

| Variable | Purpose |
|---|---|
| `QMS_TEST_DB_HOST`, `QMS_TEST_DB_USER`, `QMS_TEST_DB_PASS`, `QMS_TEST_DB_NAME` | Test database connection. `QMS_TEST_DB_PASS` may be empty; `QMS_TEST_DB_PORT` is optional |
| `QMS_TEST_DEVIATION_PLANT_ID`, `QMS_TEST_DEVIATION_BU_ID`, `QMS_TEST_DEVIATION_PRODUCT_ID` | IDs of existing rows that satisfy the `deviation_requests` foreign keys |
| `QMS_TEST_ATTACHMENT_TYPE` | A value accepted by the `deviation_attachments.attachment_type` enum in the test database |

```bash
go test -tags=integration ./services/core/repo/ -run Deviation
```

When the variables are not set, the tests skip and print `NOT RUN`.

**Known problem with `-tags=integration` in `services/core/repo`:** `BusinessUnit_integration_test.go` and `Plant_integration_test.go` are stale and do not compile against the current entities and repo signatures (for example `plantsTableExists` and `newPlant` are undefined, `entity.BusinessUnit` has no `Description`, and `ListBUs` returns four values). Because they share the package, `go test -tags=integration ./services/core/repo/` currently fails with a build error before any Deviation test runs. This predates the Deviation attachment work and has not been fixed. Without the tag, these files are excluded and the package builds.

## Deviation Request Attachments

Module: Deviation / Non-Conformance (NC), capability "reasons and evidence". A deviation request is created together with its evidence files in one multipart request. Each file is stored in the Deviation bucket and recorded in the existing table `deviation_attachments`; `file_path` holds the generated object key.

**No schema change and no migration is required.** The original file name is stored as S3 object metadata (`original-filename`), not in the database.

Routes (from `services/core/web/registry.go`), prefix `/qms-core/deviation-request`:

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/qms-core/deviation-request/` | Create. Accepts `application/json` (no attachments) or `multipart/form-data` |
| `GET` | `/qms-core/deviation-request/:id` | Fetch one request, including `attachments` |
| `GET` | `/qms-core/deviation-request/` | List. Returns no attachment data |
| `PATCH` | `/qms-core/deviation-request/:id` | Partial update (unchanged) |
| `DELETE` | `/qms-core/deviation-request/:id` | Delete (unchanged) |

The trailing slash is required on the collection routes.

### Multipart create

```http
POST /qms-core/deviation-request/
Content-Type: multipart/form-data; boundary=...
```

| Part | Kind | Required | Meaning |
|---|---|---|---|
| `data` | text | yes | JSON of the deviation request, with the same fields and rules as the JSON create. Unknown fields and trailing content are rejected |
| `attachments` | file, repeatable | no | The files. The n-th file is paired with the n-th `attachmentTypes` and `actionPlanIds` value |
| `attachmentTypes` | text, repeatable | yes when files are sent | One value per file. 1 to 50 characters: letters, digits, underscore, space, hyphen |
| `actionPlanIds` | text, repeatable | no | Either absent or one value per file. An empty value means "none". See the action plan note below |

`data` fields (`apimodel/core/request.go`): required `type` (`DESIGN`, `SUPPLIER`, `RAW_MATERIAL`, `PROCESS`, `OTHER`), `description`, `criticality` (`CRITICAL`, `NON_CRITICAL`), `plantID`, `buID`, `productID`, `affectedQuantity`, `requiredCondition`, `actualDeviation`, `reasonForRequest`, `potentialImpact`, `referenceComment`, `status` (`DRAFT`, `SUBMITTED`); optional `supplierName`, `validityTill`, `affectedProcess`.

Sending no `attachments` file creates the request without attachments. `createdBy`, file paths, buckets and object keys sent by the client are ignored.

Example. `EVIDENCE` is a placeholder: the allowed `attachment_type` enum values are not in the repository (see open questions).

```bash
curl --request POST 'http://localhost:9025/qms-core/deviation-request/' \
  --header "token: $TOKEN" \
  --form 'data={
    "type": "PROCESS",
    "description": "Torque outside specification on line 2",
    "criticality": "NON_CRITICAL",
    "plantID": 1,
    "buID": 1,
    "productID": 1,
    "affectedQuantity": "200 pcs",
    "requiredCondition": "Torque 10 Nm",
    "actualDeviation": "Torque 9 Nm",
    "reasonForRequest": "Tool wear",
    "potentialImpact": "Low",
    "referenceComment": "Lot 4711",
    "status": "SUBMITTED"
  };type=application/json' \
  --form 'attachments=@evidence1.pdf' --form 'attachmentTypes=EVIDENCE' \
  --form 'attachments=@photo.png'     --form 'attachmentTypes=EVIDENCE'
```

`--header "token: ..."` is the project's session header. Today it is not checked (see Authorization gap); it is shown for when `Access()` is enabled.

Response `200` (no `data`):

```json
{
  "code": 200,
  "status": "SUCCESS",
  "message": "DeviationRequest created successfully"
}
```

#### Validation and limits

| Rule | Value | Status |
|---|---|---|
| Max files per request | 10 | assumed default |
| Max size per file | `awsS3.maxUploadSizeBytes` (25 MB by default); empty files are rejected | assumed default |
| Max request body | files max x file max size + 1 MiB (263,192,576 bytes with the defaults) | assumed default |
| Allowed detected types | `application/pdf`, `image/png`, `image/jpeg`, `text/plain; charset=utf-8`, and `application/zip` only when the file name ends in `.docx` or `.xlsx` | assumed default |

The type check uses `http.DetectContentType` on the first 512 bytes, not the type the client declares. The detected type is stored as the object content type. Object keys are generated by the backend as `deviation/<uuid v4>`, with no part of the original name.

Error responses use the standard envelope and never contain SQL, driver or SDK text, bucket names or object keys.

| Status | When |
|---|---|
| 400 | `data` missing, invalid, with unknown fields or failing validation; `attachmentTypes` or `actionPlanIds` count differs from the number of files; invalid attachment type or action plan ID; too many, empty or oversized files; file type not allowed; any non-empty `actionPlanIds` value |
| 413 | Body larger than the request limit |
| 415 | Content type is neither `application/json` nor `multipart/form-data` |
| 500 | Storage or database failure, or the Deviation bucket is not configured. The message is generic |

Order of work: the request fields are validated first, then every file, then all files are uploaded, then the request and attachment rows are written in one database transaction. If an upload or the transaction fails, the objects uploaded by that request are deleted (best effort, failures are logged) and no deviation request is created.

**Action plan:** an action plan belongs to a deviation request that does not exist yet during create, so any non-empty `actionPlanIds` value returns 400. The column `deviation_action_plan_id` is written as NULL.

`created_by` is taken from the session. While `Access()` is disabled there is no session, so `created_by` is NULL.

### Get with attachments

```bash
curl 'http://localhost:9025/qms-core/deviation-request/12'
```

Response `200`. All existing deviation fields are unchanged; only some are shown. `attachments` is always present on this endpoint and is `[]` when there are none. Soft-deleted attachment rows are excluded.

```json
{
  "code": 200,
  "status": "SUCCESS",
  "message": "deviation request fetched successfully",
  "data": {
    "uUID": "…",
    "deviationRequestNo": "…",
    "type": "PROCESS",
    "status": "SUBMITTED",
    "attachments": [
      {
        "uUID": "3f1c0c52-0000-0000-0000-000000000000",
        "attachmentType": "EVIDENCE",
        "fileName": "evidence1.pdf",
        "contentType": "application/pdf",
        "fileData": "data:application/pdf;base64,JVBERi0xLjQK..."
      }
    ]
  }
}
```

| Field | Notes |
|---|---|
| `uUID` | Attachment UUID |
| `attachmentType` | Value stored in `deviation_attachments.attachment_type` |
| `deviationActionPlanId` | Omitted when the attachment has no action plan |
| `fileName` | Omitted when the object has no `original-filename` metadata |
| `contentType` | Content type of the stored object |
| `fileData` | `data:<contentType>;base64,<content>` |

The response never contains the bucket, the object key, `file_path` or a URL.

**Size note:** file content is returned inline as base64, which is about 1.33 times the raw size, and the whole response is held in memory. A request with 10 files of the maximum size can therefore reach roughly 330 MB. If any one object cannot be read, the whole request fails: 404 for a missing object, otherwise a generic 500. A streaming download endpoint per attachment is recommended future work and is not part of this feature.

`GET /qms-core/deviation-request/` (list) returns no attachment data and makes no S3 call.

### Assumed defaults and open questions

These are technical proposals, not confirmed business requirements.

| Item | Current behavior | Status |
|---|---|---|
| Allowed file types | List above | Unconfirmed; the business must confirm |
| Max files per request | 10 | Assumed |
| Max file size | 25 MB | Assumed |
| `attachment_type` values | Only the format is checked; the database enum rejects other values with a 400 | Open: confirm the enum from the live schema (`SHOW CREATE TABLE deviation_attachments`) |
| Missing S3 object on GET | The whole request fails | Assumed; a partial response could hide missing evidence |
| Action plan on create | Rejected (see above) | Assumed; confirm whether attachments can be added to an existing request through another endpoint |
| Original file name | Kept only as S3 metadata, which is not queryable. A `file_name` column would be more durable but needs a migration | Accepted |
| Optional module buckets | `documentManagement`, `changeManagement`, `csr` may be empty at startup | Assumed |

### Authorization gap

`Access()` is disabled in `registry.go`, so these routes are public: any caller can create deviation requests and read attachment content. No Casbin policy rows were added for the deviation routes. Roles, plant and business-unit visibility and the approval hierarchy are open business decisions, so no authorization rules were invented. Enabling `Access()` requires matching `casbin_policy` rows for `/qms-core/deviation-request/` and `/qms-core/deviation-request/{id}`, otherwise those requests return 401.

## Database Migrations

Versioned `golang-migrate` scripts live in `deployments/migrations/up` and `deployments/migrations/down`, one pair per change, named `NNNNNN_<name>.up.sql` and `.down.sql`.

| Version | Purpose |
|---|---|
| `000001_create_plants_table` | Creates the first `plants` table (uuid, plant_code, text location) |
| `000002_plants_use_location_ids` | Replaces it with the location-id table: `country_id`, `state_id`, `city_id` with foreign keys to `countries`, `states`, `cities`, two address lines, no `uuid`, `plant_code`, description or contact columns. Destructive: it drops the old table and its rows |

The `countries`, `states` and `cities` tables are not created by a migration in this repository; `000002` needs them to exist. The local development database (the `mysql84` Docker container, port 3307, database `qmsdb`) already has the `000002` table, so `000002` must not be run against it. golang-migrate does not track these scripts there (its `schema_migrations` table does not hold them). Run migrations only against a database you have confirmed is local or development, and never run `migratedown` on a shared database.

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
