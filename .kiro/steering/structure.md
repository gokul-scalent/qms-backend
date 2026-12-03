---
inclusion: always
---

# Structure

## Layout

```
apimodel/            Public HTTP request/response models (core/ for core service, filterRequest.go, response.go)
entity/              Domain entities (User, Role, Session); subpackages authconstants, commonConstants, filters
model/               DB row models (sqlx structs), FilterModel, <Name>ModelMap whitelists
internal/
  auth/              Authentication implementation (Redis session + Casbin)
  converter/         ApiToEntity, EntityToApi, ModelToEntity conversions
  middleware/        CORS and access middleware
pkg/                 Shared, domain-free libs: casbin, context (request ID), db/{sqlx,cache}, errors, filter (SQL filter/sort), log, server, utils, validation
services/core/       The only service today
  app/               main.go, config.go, config.yaml(.template), wire.go, wire_gen.go (generated)
  web/               Gin handlers (Home, Roles, User) and registry.go (route registration)
  service/           Business logic; service.go holds service interfaces, repo.go holds repo interfaces
  repo/              sqlx repository implementations
```

## Architecture
- Request flow: `web` handler -> `service` -> `repo` -> MySQL. No layer skips another.
- Each layer depends on interfaces declared in `service/` (`repo.go`, `service.go`); implementations are wired by Wire in `services/core/app`.
- Handlers reach services only through `h.Options.<X>Service` on `CoreHandlerRegistry`.
- Data types by layer: `apimodel` (HTTP) <-> `entity` (domain) <-> `model` (DB). Convert only in `internal/converter`.
- Import direction: `repo` must not import `web` or `apimodel`; `web` must not import `model`. Do not leak `model` types into handlers or `apimodel` types into repos.
- Service and repo methods take `ctx context.Context` first and return `errors.Response` (nil on success).
- Placement: domain-free shared code goes in `pkg/`; app-specific code goes in `internal/`.
- A second service (beyond `core`) needs agreement first; if approved, mirror `services/core/{app,web,service,repo}`.

## Adding a feature
1. Add `apimodel`, `entity`, and `model` types as needed, plus converters in `internal/converter`.
2. Add the repo interface (`service/repo.go`) and implementation (`repo/<Name>.go`, constructor `New<Name>RepoImpl`).
3. Add the service interface (`service/service.go`) and implementation (`service/<Name>.go`, constructor `New<Name>ServiceImpl`).
4. Add the handler (`web/<Name>.go`), add its service field to `CoreHandlerRegistryOptions`, and register routes in `registry.go`.
5. Register providers in `wire.go`: constructor plus `wire.Bind(new(service.<Name>Repo), new(*repo.<Name>RepoImpl))`, and the same for the service. Then run `cd services/core/app && wire`.

## Conventions
- File names are PascalCase per domain (`User.go`, `Roles.go`); mirror them across layers.
- Keep the `//-----==DO NOT ADD CODE BELOW THIS LINE------` marker last in `service.go`, `repo.go`, `registry.go` and `wire.go`; add new code above it.
- Never edit `wire_gen.go` by hand; regenerate it.
- Keep changes within the layer that owns them and mirror the closest existing domain (`User`) before inventing a new pattern.
- `RolesService` returns `apimodel` types; do not copy that. New services return `entity` types.
