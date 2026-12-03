---
inclusion: always
---

# Testing Guidelines

Detail for unit, API and integration tests. The master rules and workflow are in `backend-development.md`.

## Current state
- There are no `_test.go` files, no mock library, no test database, no CI and no linter config.
- The layers depend on interfaces (`service/repo.go`, `service/service.go`), so services and handlers can be tested with hand-written fakes without changing production code.
- `go test ./...` currently reports "no test files" for every package.

## What to write
| Change | Required test |
|---|---|
| Business logic (service) | Unit tests with a fake repo |
| Handler / route | API tests with `httptest` and a fake service |
| Converter or helper | Table-driven unit tests |
| New or changed SQL | Integration test, or an explicit note in the report that it was not run and why |
| Bug fix | A test that fails before the fix and passes after |

## Conventions
- Standard `testing` package. Table-driven tests with named cases. File `<Name>_test.go` next to the code, same package (or `_test` suffix package for black-box API tests).
- Test names: `TestUserServiceImpl_CreateUser_RepoError`, or table case names in plain words.
- Cover success, not found, validation failure, repo/dependency error and boundary values.
- Keep tests independent and deterministic: no shared mutable state, no `time.Sleep` for synchronization, no dependence on test order or on the network.
- Do not add testify, sqlmock, testcontainers or similar without proposing it first (see the dependency rule in `backend-development.md`).

## Unit tests (service)
```go
type fakeUserRepo struct {
	createFn func(ctx context.Context, u entity.User) (int, errors.Response)
}
func (f *fakeUserRepo) CreateUser(ctx context.Context, u entity.User) (int, errors.Response) {
	return f.createFn(ctx, u)
}
// ... implement remaining service.UserRepo methods (return zero values)

func TestUserServiceImpl_CreateUser(t *testing.T) {
	tests := []struct {
		name    string
		repoErr errors.Response
		wantErr bool
	}{
		{"success", nil, false},
		{"repo error", errors.ResponseInternalServerError("x"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := service.NewUserServiceImpl(&fakeUserRepo{createFn: func(context.Context, entity.User) (int, errors.Response) { return 1, tt.repoErr }})
			_, err := svc.CreateUser(context.Background(), entity.User{})
			if (err != nil) != tt.wantErr { t.Fatalf("got %v", err) }
		})
	}
}
```
- Pass `context.Background()`; the request ID will be empty, which the code already tolerates.

## API tests (handler)
- Build a `CoreHandlerRegistry` with `CoreHandlerRegistryOptions` containing fake services, and a `gin.New()` engine in `gin.TestMode` with the route registered. Use `httptest.NewRecorder`.
- `registerRoutes` is unexported and includes `gin.Default()` and CORS. In a `web` package test, either call it directly (same package) or register the single handler on a fresh router.
- Assert: HTTP status, the envelope fields (`code`, `status`, `message`, `data`), field-level validation errors for bad input, and that error responses contain no SQL, driver text or stack traces.
- Cover: valid request, invalid JSON, missing required field, non-numeric ID, service returns 404/409/500.
- For protected routes, test with and without a session once `Access()` is enabled. Do not enable `Access()` in production code just to test it.

## Integration tests (repo and workflows)
- Put them behind a build tag: `//go:build integration`. Run with `go test -tags=integration ./...`.
- Use a dedicated test database and Redis, configured through environment variables set for the test run. Never point at a shared, staging or production database. Never reuse the dev database name from `config.yaml`.
- Each test creates its own data, uses unique values (UUIDs), and cleans up. Wrap writes in a transaction that is rolled back when possible.
- Verify at least: insert and read-back, soft-deleted rows are excluded, partial update changes only the sent fields, filters and sorting only accept whitelisted fields, duplicate key maps to 409, `ErrNoRows` maps to 404.
- Migration scripts: when migrations exist, test that `up` then `down` applies cleanly on an empty test database. Do not run migrations against any non-test database.

## Concurrency
- Anything that starts goroutines or uses shared state must pass `go test -race`.

## Running and reporting
Run in this order for the touched packages, then the whole module when practical:
1. `gofmt -l <touched files>` (output must be empty)
2. `go build ./...`
3. `go vet ./...`
4. `go test ./...` (add `-race` for concurrent code; add `-tags=integration` only when a test database is available)

Report rules:
- State exactly which commands were run and their outcome. Do not say tests passed unless you ran them and saw them pass.
- If a command could not run (missing tool, no database, no network), say so and name the gap.
- Report packages with no tests honestly.
- Never delete, skip or weaken a test to get a green run. If an existing test fails because of your change, fix the cause or ask.
- Do not leave test data, test binaries, or coverage files in the repo (`coverage.out`, `*.test` are gitignored).

## Checklist
- [ ] new logic has table-driven unit tests with fakes
- [ ] new or changed endpoint has an `httptest` API test, including error paths
- [ ] SQL changes have an integration test or a stated gap
- [ ] bug fix has a regression test
- [ ] tests are deterministic and independent
- [ ] `gofmt`, `go build`, `go vet`, `go test` results reported accurately
