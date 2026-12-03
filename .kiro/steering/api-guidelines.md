---
inclusion: always
---

# API Guidelines

Concrete patterns for HTTP endpoints, validation, middleware, authentication and authorization. Master rules and workflow are in `backend-development.md`; layering is in `structure.md`; tests are in `testing-guidelines.md`. Derived from current code. Where existing code violates a rule here, follow the rule in new code and leave old code alone unless asked.

## Before adding or changing an endpoint
- Identify the QMS module and workflow it serves (`product.md`). Do not invent routes, roles, approval hierarchies or business rules that the business has not confirmed; ask instead.
- Read the closest existing domain (`web/User.go`, `service/User.go`, `repo/User.go`) and mirror it.
- State the access level (public, authenticated, role-restricted) and the Casbin policy rows needed, in the plan and in the final report.

## Routing (`services/core/web/registry.go`)
- Gin router, global `Cors()` middleware, base group `/qms-core`, one sub-group per resource.
- Current routes: `GET /home`, `GET /roles`, `POST /user/`, `PATCH /user/:id`, `GET /user/:id`, `GET /user/`.
- Add routes above the `DO NOT ADD CODE BELOW THIS LINE` marker and keep the marker last.
- Order of work: add the service to `CoreHandlerRegistryOptions`, register providers in `wire.go`, run `cd services/core/app && wire`. Never hand-edit `wire_gen.go`.
- Keep the existing trailing-slash style within a resource (collection routes are `"/"` on the group) and document the exact path.
- Verbs: `POST` create, `GET` read/list, `PATCH` partial update, `PUT` full replace, `DELETE` remove.

## Handler template (mirror `web/User.go`)
```go
func (h CoreHandlerRegistry) CreateXxxHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>xxx: create xxx started", reqID)

	req := &coreAPIModel.Xxx{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}
	ent := converter.XxxAPIToXxxEntity(req)
	if _, errResp := h.Options.XxxService.CreateXxx(c.Request.Context(), ent); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}
	log.Info("core>web>xxx: create xxx completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "xxx created successfully", nil)
}
```
- Handlers do HTTP only: parse, validate, convert, call one service method via `h.Options.<X>Service`, convert back, respond.
- Never write JSON by hand, import `model`, or put business rules or SQL in a handler.
- Log start and completion with `pkg/log` and the request ID. Do not use `fmt.Print*`.

## Request and response format
- Envelope (do not change): `{"code": int, "status": "SUCCESS"|"FAILED", "message": string, "data": any (omitted when nil)}`. Respond only through `httpUtils.DataResponse`, `ErrorResponse`, `ValidationErrorResponse`.
- Validation failure: same envelope, status 400, `message` is an array of `{Field, Msg}`.
- JSON names are lowerCamelCase. Request and response types live in `apimodel/core/` with `json` and `binding` tags.
- Success messages are lowercase sentences (`"user fetched successfully"`).
- Never serialize `entity.User` or `model.User` (they hold `Password` and `SessionToken`). Map to an explicit response type in `internal/converter/EntityToApi.go`.
- Never bind request bodies onto `entity` or `model` types (mass assignment). Bind to `apimodel` types.
- New services return `entity` types, not `apimodel` (do not copy `RolesService`).

## List endpoints
- Query params: `page`, `filtersJSON`, `sortOptionJSON`. Response: `{totalRecords, noOfRecordsPerPage, <items>}`. Page size is `commonConstants.NO_OF_RECORDS_PER_PAGE` (10).
- Filter and sort through `pkg/filter` with a `<Name>ModelMap` whitelist. Never accept raw column names or raw `ORDER BY`.
- Always paginate new lists. Do not copy `ListUser` returning all rows when no page, filter or sort is sent.
- Check errors when parsing `filtersJSON` and `sortOptionJSON` and return 400 on bad JSON (the existing handler ignores them).

## Validation and sanitization
- Validate in the handler before the service call: `DecodeAndValidate` (JSON body), `DecodeAndValidateForQueryParams` (query), `DecodeAndValidateForm` (form).
- Add custom validators in `pkg/validation` beside the email and phone validators; add messages in `validation-translations.go`.
- Check every parse (`Atoi`, `json.Unmarshal`, time) and return `errors.ResponseBadRequestError`. Never continue with a zero value.
- Trim identifying strings (emails, codes, IDs). Bound string lengths, page numbers, filter counts and body size.
- Check enum-like fields (`status`, `is_password_set`, role codes) against a fixed set.
- Identity and role come from the session, never from the request.

## Status codes and errors
- 200/201 success; 400 invalid input; 401 access denied; 403 forbidden; 404 missing; 409 conflict; 440 session missing or expired (project convention); 500 unexpected.
- Return `errors.Response` values from `pkg/errors`. Never put SQL, driver errors, stack traces, tokens or paths in a response message.
- Known deviation: `DecodeAndValidate` returns a 500-class `errors.Response` for a bad body. The handler must still respond 400.

## Middleware (`internal/middleware`)
- `Cors()`: global; currently allows any origin (hardcoded `allowed = true`) with credentials. Do not widen it.
- `Access()`: reads or creates the request ID, reads the token from header `token` or cookie `token`, calls `AuthImpl.GetSession` (Redis + Casbin), stores token and session in the request context. Currently commented out in `registry.go`, so routes are open.
- `AccessCookie()`: cookie-session variant.
- The request ID is set only inside `Access()`/`AccessCookie()`; otherwise `reqID` is empty. Do not rely on it.
- Do not enable or disable `Access()`, change CORS, or alter session behavior as a side effect of another task. Ask first.

## Authentication and authorization
- Session: JSON in Redis at `FALCONS:<token>` (token = two UUIDs), TTL `commonConstants.SESSION_TTL` minutes, refreshed on use. Read with `projectContext.GetSessionFromContext(ctx)` (returns `entity.Session`).
- Casbin (model in `pkg/casbin/enforcer.go`): `sub=role`, `obj=URL path` matched with `keyMatch4` (e.g. `/qms-core/user/{id}`), `act=HTTP method` or `*`. Policies are rows in `casbin_policy`. With `Access()` on, a route without a matching policy returns 401.
- Deliver Casbin policy rows for new protected routes as a migration or documented seed script (confirm before creating the `deployments/` tree).
- Do object-level checks (user touches only own data) in the service layer using the session.
- Login and logout exist only as interfaces (`LoginService`, `LoginRepo`); passwords are not hashed anywhere yet. Credential code must store a salted hash (bcrypt or argon2id), never log or return it, and delete the Redis key on logout. A hashing library is a dependency decision: propose it first.
- Never log tokens or session contents.
- QMS access is module-, plant-, business-unit- and role-scoped (`product.md`). The role matrix is an open decision: do not invent roles or permissions.

## Compatibility
- Do not rename or remove routes, fields or status codes without evaluating existing clients. Prefer adding optional fields. A breaking change needs a versioned path and approval.

## Per-endpoint checklist
- [ ] apimodel request/response types with `json` and `binding` tags
- [ ] converter functions in `internal/converter`
- [ ] handler, service and repo methods; interfaces in `service/service.go` and `service/repo.go` updated
- [ ] route registered above the marker; Wire providers added; `wire` run
- [ ] auth level and Casbin policy rows stated
- [ ] validation and parse errors return 400
- [ ] no internals or sensitive fields in responses or logs
- [ ] handler tests (see `testing-guidelines.md`)
- [ ] README route list updated
