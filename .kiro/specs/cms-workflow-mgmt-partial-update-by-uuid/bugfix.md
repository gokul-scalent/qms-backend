# Bugfix Requirements Document

## Introduction

The CMS Workflow Management partial update (`PATCH /qms-core/cms-workflow-mgmt/:id`) identifies the record by its internal numeric ID. The caller is expected to identify the record by its `uuid`, which is the identifier already used for every other reference in this feature (business unit, role and user are all referenced by UUID on create). Exposing the internal numeric ID forces clients to know a database key, and it is inconsistent with the create flow.

The update flow also has related defects in the same code path. The request model accepts `roleID` and `userID` as integers, and the repo ignores them. The `bu_id` update is commented out. The update statement has no `deleted_at IS NULL` condition. The repo returns success when no row matches or no field is sent. The query does not use the request context.

The fix changes the flow so that the record is identified and updated by uuid, across the handler, service, repo, entity, converter and interfaces.

## Bug Analysis

### Current Behavior (Defect)

1.1 WHEN a client sends `PATCH /qms-core/cms-workflow-mgmt/:id` with a uuid in the path THEN the system rejects it with 400 "invalid cmsWorkflowMgmt id", because the handler parses the path parameter as an integer.

1.2 WHEN a client sends `PATCH /qms-core/cms-workflow-mgmt/:id` with a numeric ID THEN the system updates the record by its internal numeric ID, so the update is not identified by uuid.

1.3 WHEN the update body contains `uUID` THEN the system writes that value to the record's `uuid` column, so a PATCH can overwrite the identifier of the record.

1.4 WHEN the update body contains `roleID` or `userID` THEN the system accepts them as integers (internal IDs) and silently ignores them, while create uses `roleUUID` and `userUUID`. When the body contains `buUUID`, the system also ignores it, because the `bu_id` update is commented out.

1.5 WHEN no record matches the identifier, or the record is soft-deleted, THEN the system returns a success response, because the update has no `deleted_at IS NULL` condition and does not check the number of affected rows.

1.6 WHEN the update body contains no updatable fields THEN the system returns a success response without telling the caller that nothing was changed.

### Expected Behavior (Correct)

2.1 WHEN a client sends `PATCH /qms-core/cms-workflow-mgmt/:uuid` with a valid uuid in the path THEN the system SHALL identify the record by that uuid and apply the update.

2.2 WHEN the path parameter is empty or is not a valid uuid THEN the system SHALL return 400 with a validation message and SHALL NOT call the service.

2.3 WHEN the update body contains `uUID` THEN the system SHALL NOT change the record's uuid. The uuid from the path is the only identifier, and the request model SHALL NOT accept a body `uUID` field.

2.4 WHEN the update body contains `buUUID`, `roleUUID` or `userUUID` THEN the system SHALL resolve each uuid to the active referenced record and update the corresponding reference. If a referenced record does not exist or is soft-deleted, the system SHALL return 400 with a message that names the missing reference (as create does). The numeric `roleID` and `userID` body fields SHALL be removed from the update request.

2.5 WHEN no active record (`deleted_at IS NULL`) matches the uuid THEN the system SHALL return 404.

2.6 WHEN the update body contains no updatable fields THEN the system SHALL return 400 and SHALL NOT run an update query.

2.7 WHEN the update fails for an unexpected reason THEN the system SHALL log the real error with the request ID and return a generic 500 message that contains no SQL or driver text.

### Unchanged Behavior (Regression Prevention)

3.1 WHEN a client creates a record with `POST /qms-core/cms-workflow-mgmt/` THEN the system SHALL CONTINUE TO accept `buUUID`, `roleUUID` and `userUUID` and create the record as before.

3.2 WHEN a client gets a record with `GET /qms-core/cms-workflow-mgmt/:id` THEN the system SHALL CONTINUE TO look it up by numeric ID, with the same response.

3.3 WHEN a client lists records with `GET /qms-core/cms-workflow-mgmt/` THEN the system SHALL CONTINUE TO return the same paginated, filtered and sorted result.

3.4 WHEN a valid update names an existing uuid and a valid `status`, `createdBy` or `updatedBy` THEN the system SHALL CONTINUE TO update only the fields that were sent and leave the others unchanged.

3.5 WHEN any CMS Workflow Management endpoint responds THEN the system SHALL CONTINUE TO use the standard envelope (`code`, `status`, `message`, `data`) through `pkg/utils`.

3.6 WHEN the service and repo layers return errors THEN the system SHALL CONTINUE TO return `errors.Response` values, with `context.Context` as the first parameter.

## Bug Condition

```pascal
FUNCTION isBugCondition(X)
  INPUT: X of type PartialUpdateRequest   // path param, body
  OUTPUT: boolean

  RETURN X.pathParamIsUUID
      OR X.body.uUID IS PRESENT
      OR X.body HAS ANY OF (roleID, userID, buUUID)
      OR NOT recordExistsActive(X.pathParam)
      OR X.body HAS NO updatable fields
END FUNCTION
```

```pascal
// Property: Fix Checking
FOR ALL X WHERE isBugCondition(X) DO
  result ← PartialUpdate'(X)
  ASSERT (X.pathParam invalid uuid        ⇒ result.code = 400)
     AND (no active record for uuid       ⇒ result.code = 404)
     AND (no updatable fields             ⇒ result.code = 400)
     AND (unknown bu/role/user uuid       ⇒ result.code = 400)
     AND (valid uuid and fields           ⇒ result.code = 200 AND only sent fields changed AND record.uuid unchanged)
END FOR
```

```pascal
// Property: Preservation Checking
FOR ALL X WHERE NOT isBugCondition(X) DO
  ASSERT F(X) = F'(X)
END FOR
```

## Open Questions and Assumptions

- Assumed: the uuid-based route replaces `PATCH /:id`. The `id` form is not kept, because the existing path never worked with a uuid and a second route would be a separate decision. Confirm if existing clients call the numeric form.
- Assumed: `status`, `createdBy` and `updatedBy` stay updatable as they are today. Allowed `status` values are not defined in the repo, so no enum check is specified (open decision per `product.md`, section 16).
- Assumed: `GET /:id` is out of scope, per the request.
- Not covered: tests, Postman files and any Casbin policy row for the new path are implementation tasks, not requirements here.
