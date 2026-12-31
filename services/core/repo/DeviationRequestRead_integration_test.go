//go:build integration

package repo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
)

// Integration tests for the deviation read side (task 14.5): GetDeviationDetail and ListDeviationRequest.
//
// They use the harness of deviationIntegrationHelpers_test.go and are skipped when the QMS_TEST_DB_*
// and QMS_TEST_DEVIATION_* variables are not set. Besides those, the CFT cases need one existing,
// non-deleted row in the departments table of the test database (otherwise they skip).
// Users, requests, workflow steps and CFT members are created under unique values and removed on cleanup.
// ASSUMED: the users table fills `uuid` by a column default, as the user insert in repo/User.go sets no uuid.
//
// Requirements: 10.4 (bounded number of queries), 14.11 (pagination bound), 15.9 (no internal IDs, 404 for
// requests the caller may not see).

// readITQueryCounter counts the queries a connection sends through QueryContext.
type readITQueryCounter struct{ n atomic.Int64 }

// readITConnector wraps a driver.Connector so that every connection is a readITConn.
type readITConnector struct {
	inner   driver.Connector
	counter *readITQueryCounter
}

func (c *readITConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.inner.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &readITConn{Conn: conn, counter: c.counter}, nil
}

func (c *readITConnector) Driver() driver.Driver { return c.inner.Driver() }

// readITConn forwards everything to the real connection and counts QueryContext calls.
type readITConn struct {
	driver.Conn
	counter *readITQueryCounter
}

func (c *readITConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	c.counter.n.Add(1)
	return q.QueryContext(ctx, query, args)
}

func (c *readITConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	e, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	return e.ExecContext(ctx, query, args)
}

func (c *readITConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if p, ok := c.Conn.(driver.ConnPrepareContext); ok {
		return p.PrepareContext(ctx, query)
	}
	return c.Conn.Prepare(query)
}

func (c *readITConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if b, ok := c.Conn.(driver.ConnBeginTx); ok {
		return b.BeginTx(ctx, opts)
	}
	return c.Conn.Begin() //nolint:staticcheck // fallback for drivers without BeginTx
}

func (c *readITConn) Ping(ctx context.Context) error {
	if p, ok := c.Conn.(driver.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}

func (c *readITConn) ResetSession(ctx context.Context) error {
	if r, ok := c.Conn.(driver.SessionResetter); ok {
		return r.ResetSession(ctx)
	}
	return nil
}

func (c *readITConn) IsValid() bool {
	if v, ok := c.Conn.(driver.Validator); ok {
		return v.IsValid()
	}
	return true
}

func (c *readITConn) CheckNamedValue(nv *driver.NamedValue) error {
	if ck, ok := c.Conn.(driver.NamedValueChecker); ok {
		return ck.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

// readITOpenCountingDB opens a second connection pool to the same test database whose queries are counted.
// The environment was already validated by openDeviationHarness.
func readITOpenCountingDB(t *testing.T) (*sqlx.DB, *readITQueryCounter) {
	t.Helper()
	port := os.Getenv("QMS_TEST_DB_PORT")
	if port == "" {
		port = "3306"
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("QMS_TEST_DB_USER"), os.Getenv("QMS_TEST_DB_PASS"), os.Getenv("QMS_TEST_DB_HOST"), port, os.Getenv("QMS_TEST_DB_NAME"))
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse test dsn: %v", err)
	}
	inner, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatalf("new connector: %v", err)
	}
	counter := &readITQueryCounter{}
	raw := sql.OpenDB(&readITConnector{inner: inner, counter: counter})
	t.Cleanup(func() { _ = raw.Close() })
	return sqlx.NewDb(raw, "mysql"), counter
}

// readITCreateUser inserts an ACTIVE user with unique email and mobile and removes it on cleanup.
func readITCreateUser(t *testing.T, h deviationHarness) int {
	t.Helper()
	email := h.Unique("read-it") + "@example.test"
	mobile := fmt.Sprintf("9%09d", rand.IntN(1_000_000_000))
	res, err := h.DB().Exec("INSERT INTO users (first_name, last_name, mobile, email, password, is_password_set, status, created_at, updated_at) VALUES (?, ?, ?, ?, '', 'NO', 'ACTIVE', NOW(), NOW())",
		"Read", "Tester", mobile, email)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("user id: %v", err)
	}
	t.Cleanup(func() {
		if _, err := h.DB().Exec("DELETE FROM users WHERE id = ?", id); err != nil {
			t.Logf("cleanup user %d: %v", id, err)
		}
	})
	return int(id)
}

// readITDepartmentID returns an existing department ID, or skips the test.
func readITDepartmentID(t *testing.T, h deviationHarness) int {
	t.Helper()
	var id int
	if err := h.DB().Get(&id, "SELECT id FROM departments WHERE deleted_at IS NULL ORDER BY id LIMIT 1"); err != nil {
		t.Skipf("NOT RUN: no existing department row in the test database (%v)", err)
	}
	return id
}

// readITCreateRequest creates a SUBMITTED request created by creatorID and registers its cleanup.
// Cleanups run last-in-first-out, so the request is registered before its children.
func readITCreateRequest(t *testing.T, h deviationHarness, repo *DeviationRequestRepoImpl, creatorID int) (int, string) {
	t.Helper()
	req := h.newDeviationRequestEntity()
	req.Status = "SUBMITTED"
	req.CreatedBy = creatorID
	h.registerCleanup(t, req.UUID)
	id, errResp := repo.CreateDeviationRequestWithAttachments(context.Background(), req, nil)
	if errResp != nil {
		t.Fatalf("create request: %v", errResp)
	}
	h.CleanupRequestChildren(t, id)
	return id, req.UUID
}

// readITAddStepUser adds a first workflow step (if absent) and a step-user row for userID.
func readITAddStepUser(t *testing.T, h deviationHarness, requestID, userID int) {
	t.Helper()
	var stepID int
	err := h.DB().Get(&stepID, "SELECT id FROM deviation_workflow_steps WHERE deviation_request_id = ? AND sequence_no = 1", requestID)
	if err != nil {
		res, insErr := h.DB().Exec("INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status) VALUES (?, ?, ?, ?)",
			requestID, commonConstants.STEP_NAME_DEVIATION_REQUEST, 1, commonConstants.STEP_STATUS_IN_PROGRESS)
		if insErr != nil {
			t.Fatalf("insert step: %v", insErr)
		}
		id, _ := res.LastInsertId()
		stepID = int(id)
	}
	if _, err := h.DB().Exec("INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES (?, ?, ?, NOW())",
		stepID, userID, commonConstants.STEP_USER_STATUS_PENDING); err != nil {
		t.Fatalf("insert step user: %v", err)
	}
}

// readITAddCftMember adds a CFT member row.
func readITAddCftMember(t *testing.T, h deviationHarness, requestID, departmentID, userID int) {
	t.Helper()
	if _, err := h.DB().Exec("INSERT INTO deviation_cft_members (deviation_request_id, department_id, user_id) VALUES (?, ?, ?)",
		requestID, departmentID, userID); err != nil {
		t.Fatalf("insert cft member: %v", err)
	}
}

func TestDeviationRequestRepoImpl_GetDeviationDetail_QueryCountIndependentOfCftMembers(t *testing.T) {
	h := openDeviationHarness(t)
	deptID := readITDepartmentID(t, h)
	countDB, counter := readITOpenCountingDB(t)
	repo, err := NewDeviationRequestRepoImpl(countDB)
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	setup, _ := newDeviationRepos(t, h.deviationTestEnv)
	creator := readITCreateUser(t, h)

	measure := func(memberCount int) int64 {
		_, reqUUID := readITCreateRequest(t, h, setup, creator)
		var id int
		if err := h.DB().Get(&id, "SELECT id FROM deviation_requests WHERE uuid = ?", reqUUID); err != nil {
			t.Fatalf("read request id: %v", err)
		}
		for i := 0; i < memberCount; i++ {
			readITAddCftMember(t, h, id, deptID, readITCreateUser(t, h))
		}
		before := counter.n.Load()
		detail, errResp := repo.GetDeviationDetail(context.Background(), creator, reqUUID)
		if errResp != nil {
			t.Fatalf("detail with %d members: %v", memberCount, errResp)
		}
		if len(detail.CftMembers) != memberCount {
			t.Fatalf("cft members = %d, want %d", len(detail.CftMembers), memberCount)
		}
		return counter.n.Load() - before
	}

	few := measure(1)
	many := measure(12)
	if few == 0 {
		t.Fatalf("counting wrapper saw no queries; the counter is not wired")
	}
	if few != many {
		t.Fatalf("query count depends on CFT members: 1 member = %d queries, 12 members = %d queries", few, many)
	}
}

func TestDeviationRequestRepoImpl_Visibility(t *testing.T) {
	h := openDeviationHarness(t)
	deptID := readITDepartmentID(t, h)
	repo, _ := newDeviationRepos(t, h.deviationTestEnv)
	creator, stepUser, cftUser, stranger := readITCreateUser(t, h), readITCreateUser(t, h), readITCreateUser(t, h), readITCreateUser(t, h)
	reqID, reqUUID := readITCreateRequest(t, h, repo, creator)
	readITAddStepUser(t, h, reqID, stepUser)
	readITAddCftMember(t, h, reqID, deptID, cftUser)
	ctx := context.Background()

	tests := []struct {
		name    string
		userID  int
		visible bool
	}{
		{"creator sees it", creator, true},
		{"step user sees it", stepUser, true},
		{"cft member sees it", cftUser, true},
		{"stranger gets 404 and no list row", stranger, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errResp := repo.GetDeviationDetail(ctx, tt.userID, reqUUID)
			if tt.visible {
				if errResp != nil {
					t.Fatalf("detail: expected success, got %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != http.StatusNotFound {
				t.Fatalf("detail: expected 404, got %v", errResp)
			}

			total, items, listErr := repo.ListDeviationRequest(ctx, tt.userID, &filters.ListFilter{Page: 1})
			if listErr != nil {
				t.Fatalf("list: %v", listErr)
			}
			found := false
			for _, it := range items {
				if it.UUID == reqUUID {
					found = true
				}
			}
			wantTotal := 0
			if tt.visible {
				wantTotal = 1
			}
			if found != tt.visible || total != wantTotal {
				t.Fatalf("list: found=%v total=%d, want found=%v total=%d", found, total, tt.visible, wantTotal)
			}
		})
	}

	t.Run("unknown uuid gives 404", func(t *testing.T) {
		_, errResp := repo.GetDeviationDetail(ctx, creator, h.Unique("missing"))
		if errResp == nil || errResp.StatusCode() != http.StatusNotFound {
			t.Fatalf("expected 404, got %v", errResp)
		}
	})
}

// readITAssertNoNumericIDs fails for every non-zero integer field except SequenceNo (a step order, not an ID).
func readITAssertNoNumericIDs(t *testing.T, v reflect.Value, path string) {
	t.Helper()
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if !v.IsNil() {
			readITAssertNoNumericIDs(t, v.Elem(), path)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			readITAssertNoNumericIDs(t, v.Index(i), fmt.Sprintf("%s[%d]", path, i))
		}
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			return
		}
		for i := 0; i < v.NumField(); i++ {
			readITAssertNoNumericIDs(t, v.Field(i), path+"."+v.Type().Field(i).Name)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() != 0 && v.Type() != reflect.TypeOf(time.Duration(0)) && !hasSuffix(path, ".SequenceNo") {
			t.Errorf("numeric field %s = %d in the detail result", path, v.Int())
		}
	}
}

func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func TestDeviationRequestRepoImpl_GetDeviationDetail_NoNumericIDs(t *testing.T) {
	h := openDeviationHarness(t)
	deptID := readITDepartmentID(t, h)
	repo, _ := newDeviationRepos(t, h.deviationTestEnv)
	creator, stepUser, cftUser := readITCreateUser(t, h), readITCreateUser(t, h), readITCreateUser(t, h)
	reqID, reqUUID := readITCreateRequest(t, h, repo, creator)
	readITAddStepUser(t, h, reqID, stepUser)
	readITAddCftMember(t, h, reqID, deptID, cftUser)

	detail, errResp := repo.GetDeviationDetail(context.Background(), creator, reqUUID)
	if errResp != nil {
		t.Fatalf("detail: %v", errResp)
	}
	if len(detail.Steps) == 0 || len(detail.CftMembers) != 1 {
		t.Fatalf("expected seeded steps and one cft member, got %d steps, %d members", len(detail.Steps), len(detail.CftMembers))
	}
	readITAssertNoNumericIDs(t, reflect.ValueOf(detail), "DeviationDetail")
}

func TestDeviationRequestRepoImpl_ListDeviationRequest_PageIsBounded(t *testing.T) {
	h := openDeviationHarness(t)
	repo, _ := newDeviationRepos(t, h.deviationTestEnv)
	creator := readITCreateUser(t, h)
	created := commonConstants.NO_OF_RECORDS_PER_PAGE + 3
	for i := 0; i < created; i++ {
		readITCreateRequest(t, h, repo, creator)
	}
	ctx := context.Background()

	total, page1, errResp := repo.ListDeviationRequest(ctx, creator, &filters.ListFilter{Page: 1})
	if errResp != nil {
		t.Fatalf("page 1: %v", errResp)
	}
	if total != created {
		t.Fatalf("total = %d, want %d", total, created)
	}
	if len(page1) != commonConstants.NO_OF_RECORDS_PER_PAGE {
		t.Fatalf("page 1 has %d rows, want %d", len(page1), commonConstants.NO_OF_RECORDS_PER_PAGE)
	}
	_, page2, errResp := repo.ListDeviationRequest(ctx, creator, &filters.ListFilter{Page: 2})
	if errResp != nil {
		t.Fatalf("page 2: %v", errResp)
	}
	if len(page2) != created-commonConstants.NO_OF_RECORDS_PER_PAGE {
		t.Fatalf("page 2 has %d rows, want %d", len(page2), created-commonConstants.NO_OF_RECORDS_PER_PAGE)
	}
	seen := map[string]bool{}
	for _, it := range append(append([]entity.DeviationListItem{}, page1...), page2...) {
		if seen[it.UUID] {
			t.Fatalf("request %s appears on both pages", it.UUID)
		}
		seen[it.UUID] = true
	}
	// A page below 1 is page 1 and a page past the end is empty, never an unbounded read.
	_, page0, errResp := repo.ListDeviationRequest(ctx, creator, &filters.ListFilter{Page: 0})
	if errResp != nil || len(page0) != commonConstants.NO_OF_RECORDS_PER_PAGE {
		t.Fatalf("page 0: err=%v rows=%d, want %d rows", errResp, len(page0), commonConstants.NO_OF_RECORDS_PER_PAGE)
	}
	_, beyond, errResp := repo.ListDeviationRequest(ctx, creator, &filters.ListFilter{Page: 100})
	if errResp != nil || len(beyond) != 0 {
		t.Fatalf("page 100: err=%v rows=%d, want 0 rows", errResp, len(beyond))
	}
}
