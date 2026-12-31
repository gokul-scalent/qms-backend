//go:build integration

package repo

// Concurrency integration test for step 2 closure (task 14.6; requirements 9.6, 9.7, 20.8).
//
// Run command (needs a dedicated test database, see deviationIntegrationHelpers_test.go):
//
//	go test -race -tags=integration ./services/core/repo/...
//
// Extra environment variables, in addition to the harness variables:
//
//	QMS_TEST_DEVIATION_CFT_USER_IDS    comma separated IDs of at least 8 existing, distinct users
//	QMS_TEST_DEVIATION_DEPARTMENT_ID   ID of an existing department
//
// The test database must also hold an active user with the PQ Head role (resolved through
// ResolveRoleUser). The test skips ("NOT RUN") when any of these is absent. It creates its own
// request, steps, step-users and CFT rows under unique UUIDs and removes them on cleanup. No user
// is created or changed, and no migration is applied.

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

const (
	closeITMembers    = 8
	closeITMaxRetries = 3
)

// closeITFixture is the seeded request: its UUID and ID, and the CFT member user IDs.
type closeITFixture struct {
	requestUUID string
	requestID   int
	step2ID     int
	userIDs     []int
}

// closeITResult is the outcome of one member's final submission.
type closeITResult struct {
	assigned entity.StepAssignment
	resp     errors.Response
	retries  int
}

// closeITUserIDs reads QMS_TEST_DEVIATION_CFT_USER_IDS and returns the first n IDs, or skips.
func closeITUserIDs(t *testing.T, n int) []int {
	t.Helper()
	raw := os.Getenv("QMS_TEST_DEVIATION_CFT_USER_IDS")
	if strings.TrimSpace(raw) == "" {
		t.Skip("NOT RUN: QMS_TEST_DEVIATION_CFT_USER_IDS is not set")
	}
	seen := map[int]bool{}
	var ids []int
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || id <= 0 {
			t.Skipf("NOT RUN: QMS_TEST_DEVIATION_CFT_USER_IDS has an invalid entry %q", part)
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) < n {
		t.Skipf("NOT RUN: QMS_TEST_DEVIATION_CFT_USER_IDS needs %d distinct IDs, got %d", n, len(ids))
	}
	return ids[:n]
}

// closeITSeed creates a SUBMITTED request with a pending step 2, one step-user and one CFT row
// per member, and registers cleanup. Only the test's own rows are created.
func closeITSeed(t *testing.T, h deviationHarness, userIDs []int, departmentID int) closeITFixture {
	t.Helper()
	ctx := context.Background()
	reqRepo, _ := newDeviationRepos(t, h.deviationTestEnv)

	req := h.newDeviationRequestEntity()
	req.Status = commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED
	h.registerCleanup(t, req.UUID)
	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, nil)
	if errResp != nil {
		t.Fatalf("seed request: %v", errResp)
	}
	// Registered after registerCleanup, so it runs first (children before the request).
	h.CleanupRequestChildren(t, id)

	res, err := h.db.Exec(
		"INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status) VALUES (?, ?, ?, ?)",
		id, commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, 2, commonConstants.STEP_STATUS_PENDING)
	if err != nil {
		t.Fatalf("seed step 2: %v", err)
	}
	stepID64, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("seed step 2 id: %v", err)
	}
	for _, uid := range userIDs {
		if _, err := h.db.Exec(
			"INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES (?, ?, ?, NOW())",
			stepID64, uid, commonConstants.STEP_USER_STATUS_PENDING); err != nil {
			t.Fatalf("seed step-user %d: %v", uid, err)
		}
		if _, err := h.db.Exec(
			"INSERT INTO deviation_cft_members (deviation_request_id, department_id, user_id) VALUES (?, ?, ?)",
			id, departmentID, uid); err != nil {
			t.Fatalf("seed cft member %d: %v", uid, err)
		}
	}
	return closeITFixture{requestUUID: req.UUID, requestID: id, step2ID: int(stepID64), userIDs: userIDs}
}

// closeITRemark is the unique feasibility remark of one member, used to prove the data is kept.
func closeITRemark(token string, userID int) string {
	return "assessment " + token + " user " + strconv.Itoa(userID)
}

// closeITAssessment is a complete, valid final assessment (LOW risk, so no mitigation plan is needed).
func closeITAssessment(token string, userID int) entity.CftAssessment {
	str := func(s string) *string { return &s }
	return entity.CftAssessment{
		IsRequestFeasible:    str(commonConstants.YES),
		FeasibilityRemark:    str(closeITRemark(token, userID)),
		RiskStatus:           str("LOW"),
		IsValidationRequired: str(commonConstants.NO),
		ValidationRemark:     str("validation " + token + " user " + strconv.Itoa(userID)),
	}
}

// closeITRetryable reports whether resp is the generic 409 returned after the repo's internal
// deadlock or lock wait retry was exhausted. Business conflicts carry their own message and are
// not retryable.
func closeITRetryable(resp errors.Response) bool {
	return resp != nil && resp.StatusCode() == 409 && resp.Error() == errors.CONFLICT_ERROR
}

func closeITCount(t *testing.T, h deviationHarness, query string, args ...any) int {
	t.Helper()
	var n int
	if err := h.db.Get(&n, query, args...); err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	return n
}

// TestDeviationWorkflowRepoImpl_SaveAssessment_ConcurrentFinalSubmit_ClosesStepOnce submits the final
// assessment of 8 CFT members at the same moment and checks that step 2 closes exactly once.
func TestDeviationWorkflowRepoImpl_SaveAssessment_ConcurrentFinalSubmit_ClosesStepOnce(t *testing.T) {
	h := openDeviationHarness(t)
	userIDs := closeITUserIDs(t, closeITMembers)
	departmentID, err := strconv.Atoi(os.Getenv("QMS_TEST_DEVIATION_DEPARTMENT_ID"))
	if err != nil || departmentID <= 0 {
		t.Skip("NOT RUN: QMS_TEST_DEVIATION_DEPARTMENT_ID is not set to a positive integer")
	}

	repo, rerr := NewDeviationWorkflowRepoImpl(h.db)
	if rerr != nil {
		t.Fatalf("new workflow repo: %v", rerr)
	}
	ctx := context.Background()
	pqHeadID, errResp := repo.ResolveRoleUser(ctx, commonConstants.ROLE_CODE_PQ_HEAD, 0, 0)
	if errResp != nil {
		t.Skipf("NOT RUN: the test database has no active PQ Head user (%v)", errResp)
	}

	fx := closeITSeed(t, h, userIDs, departmentID)

	results := make([]closeITResult, closeITMembers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < closeITMembers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start // all goroutines are released together
			uid := fx.userIDs[i]
			a := closeITAssessment(h.Token, uid)
			var r closeITResult
			for attempt := 0; attempt <= closeITMaxRetries; attempt++ {
				r.assigned, r.resp = repo.SaveAssessment(ctx, fx.requestUUID, uid, a, nil, true)
				if r.resp == nil || !closeITRetryable(r.resp) {
					break
				}
				r.retries++
			}
			results[i] = r // each goroutine writes its own slot
		}(i)
	}
	close(start)
	wg.Wait()

	closings := 0
	for i, r := range results {
		if r.resp != nil {
			t.Errorf("member %d (user %d) failed after %d retries: status %d, %v", i, fx.userIDs[i], r.retries, r.resp.StatusCode(), r.resp)
			continue
		}
		if r.assigned != (entity.StepAssignment{}) {
			closings++
			if r.assigned.StepName != commonConstants.STEP_NAME_DEVIATION_APPROVAL || r.assigned.UserID != pqHeadID {
				t.Errorf("closing result = %+v, want step %s for PQ Head %d", r.assigned, commonConstants.STEP_NAME_DEVIATION_APPROVAL, pqHeadID)
			}
		}
	}
	if closings != 1 {
		t.Errorf("closing transactions = %d, want exactly 1", closings)
	}

	// Exactly one step 3 row, and exactly one PQ Head step-user on it.
	if n := closeITCount(t, h, "SELECT COUNT(*) FROM deviation_workflow_steps WHERE deviation_request_id = ? AND step_name = ?",
		fx.requestID, commonConstants.STEP_NAME_DEVIATION_APPROVAL); n != 1 {
		t.Errorf("step 3 rows = %d, want 1", n)
	}
	if n := closeITCount(t, h, `SELECT COUNT(*) FROM deviation_workflow_steps_users su
		JOIN deviation_workflow_steps s ON s.id = su.deviation_workflow_steps_id
		WHERE s.deviation_request_id = ? AND s.step_name = ?`,
		fx.requestID, commonConstants.STEP_NAME_DEVIATION_APPROVAL); n != 1 {
		t.Errorf("step 3 step-users = %d, want 1", n)
	}
	if n := closeITCount(t, h, `SELECT COUNT(*) FROM deviation_workflow_steps_users su
		JOIN deviation_workflow_steps s ON s.id = su.deviation_workflow_steps_id
		WHERE s.deviation_request_id = ? AND s.step_name = ? AND su.assigned_user_id = ?`,
		fx.requestID, commonConstants.STEP_NAME_DEVIATION_APPROVAL, pqHeadID); n != 1 {
		t.Errorf("step 3 step-users for PQ Head %d = %d, want 1", pqHeadID, n)
	}

	// Step 2 is completed with every member completed.
	var stepStatus string
	if err := h.db.Get(&stepStatus, "SELECT status FROM deviation_workflow_steps WHERE id = ?", fx.step2ID); err != nil {
		t.Fatalf("read step 2: %v", err)
	}
	if stepStatus != commonConstants.STEP_STATUS_COMPLETED {
		t.Errorf("step 2 status = %q, want %q", stepStatus, commonConstants.STEP_STATUS_COMPLETED)
	}
	if n := closeITCount(t, h, "SELECT COUNT(*) FROM deviation_workflow_steps_users WHERE deviation_workflow_steps_id = ? AND status = ?",
		fx.step2ID, commonConstants.STEP_USER_STATUS_COMPLETED); n != closeITMembers {
		t.Errorf("completed step 2 step-users = %d, want %d", n, closeITMembers)
	}

	// Every member's assessment data is kept.
	for _, uid := range fx.userIDs {
		var row struct {
			Feasible   string `db:"is_request_feasible"`
			Remark     string `db:"feasibility_remark"`
			Risk       string `db:"risk_status"`
			Validation string `db:"is_validation_required"`
			ValRemark  string `db:"validation_remark"`
		}
		if err := h.db.Get(&row, `SELECT is_request_feasible, feasibility_remark, risk_status, is_validation_required, validation_remark
			FROM deviation_cft_members WHERE deviation_request_id = ? AND user_id = ? AND deleted_at IS NULL`, fx.requestID, uid); err != nil {
			t.Errorf("read CFT row of user %d: %v", uid, err)
			continue
		}
		want := closeITAssessment(h.Token, uid)
		if row.Feasible != *want.IsRequestFeasible || row.Remark != *want.FeasibilityRemark || row.Risk != *want.RiskStatus ||
			row.Validation != *want.IsValidationRequired || row.ValRemark != *want.ValidationRemark {
			t.Errorf("assessment of user %d was not kept: got %+v", uid, row)
		}
	}
}
