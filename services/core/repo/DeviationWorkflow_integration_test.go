//go:build integration

package repo

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// Integration tests for DeviationWorkflowRepoImpl (steps 2 to 4): assessment save and submit,
// HIGH risk needs a mitigation plan, approval YES/NO, CAPA implementation touching only three
// columns, effectiveness, the soft-delete marker fitting char(36), and ownership of rows.
//
// They use the harness in deviationIntegrationHelpers_test.go (QMS_TEST_DB_*,
// QMS_TEST_DEVIATION_PLANT_ID, QMS_TEST_DEVIATION_BU_ID, QMS_TEST_DEVIATION_PRODUCT_ID,
// QMS_TEST_ATTACHMENT_TYPE) and are skipped when it is not configured. Additionally:
//
//	QMS_TEST_DEVIATION_DEPARTMENT_ID  id of an existing department (deviation_cft_members.department_id)
//
// Tests that close step 2 or approve step 3 need an active user holding the PQ Head or QA Manager
// role (resolveRoleUserTx) and are skipped when the test database has none.
//
// Every test creates its own request, users and step rows and removes them on cleanup. Run only
// against a dedicated test database, after approval.

var wfITSeq atomic.Int64

type wfITUser struct {
	ID   int
	UUID string
}

type wfITEnv struct {
	h      deviationHarness
	repo   *DeviationWorkflowRepoImpl
	deptID int
}

func wfITOpen(t *testing.T) wfITEnv {
	t.Helper()
	h := openDeviationHarness(t)
	dept, err := strconv.Atoi(os.Getenv("QMS_TEST_DEVIATION_DEPARTMENT_ID"))
	if err != nil || dept <= 0 {
		t.Skip("NOT RUN: QMS_TEST_DEVIATION_DEPARTMENT_ID is not set to a positive integer (needs an existing department)")
	}
	repo, err := NewDeviationWorkflowRepoImpl(h.DB())
	if err != nil {
		t.Fatalf("new workflow repo: %v", err)
	}
	return wfITEnv{h: h, repo: repo, deptID: dept}
}

// wfITNewUser inserts an ACTIVE user with unique e-mail and mobile and removes it on cleanup.
func (e wfITEnv) wfITNewUser(t *testing.T) wfITUser {
	t.Helper()
	n := wfITSeq.Add(1)
	mobile := fmt.Sprintf("%010d", (time.Now().UnixNano()/1000+n)%10000000000)
	res, err := e.h.DB().Exec(
		"INSERT INTO users (first_name, last_name, mobile, email, password, is_password_set, status) VALUES (?, ?, ?, ?, '', 'NO', 'ACTIVE')",
		"wfit", "user", mobile, uuid.NewString()+"@example.test")
	if err != nil {
		t.Fatalf("insert test user: %v", err)
	}
	id64, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("test user id: %v", err)
	}
	u := wfITUser{ID: int(id64)}
	if err := e.h.DB().Get(&u.UUID, "SELECT uuid FROM users WHERE id = ?", u.ID); err != nil {
		t.Fatalf("read test user uuid: %v", err)
	}
	t.Cleanup(func() {
		if _, err := e.h.DB().Exec("DELETE FROM users WHERE id = ?", u.ID); err != nil {
			t.Logf("cleanup user %d: %v", u.ID, err)
		}
	})
	return u
}

// wfITNewRequest creates a SUBMITTED request and registers cleanup (children first).
func (e wfITEnv) wfITNewRequest(t *testing.T) (int, string) {
	t.Helper()
	reqRepo, err := NewDeviationRequestRepoImpl(e.h.DB())
	if err != nil {
		t.Fatalf("new request repo: %v", err)
	}
	req := e.h.newDeviationRequestEntity()
	req.Status = commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED
	e.h.registerCleanup(t, req.UUID)
	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(context.Background(), req, nil)
	if errResp != nil {
		t.Fatalf("create request: %v", errResp)
	}
	e.h.CleanupRequestChildren(t, id)
	return id, req.UUID
}

func (e wfITEnv) wfITAddStep(t *testing.T, requestID int, name string, seq int, status string) int {
	t.Helper()
	res, err := e.h.DB().Exec(
		"INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status) VALUES (?, ?, ?, ?)",
		requestID, name, seq, status)
	if err != nil {
		t.Fatalf("insert step %s: %v", name, err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func (e wfITEnv) wfITAddStepUser(t *testing.T, stepID, userID int) {
	t.Helper()
	if _, err := e.h.DB().Exec(
		"INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES (?, ?, ?, NOW())",
		stepID, userID, commonConstants.STEP_USER_STATUS_PENDING); err != nil {
		t.Fatalf("insert step user: %v", err)
	}
}

func (e wfITEnv) wfITAddCft(t *testing.T, requestID, userID int) {
	t.Helper()
	if _, err := e.h.DB().Exec(
		"INSERT INTO deviation_cft_members (deviation_request_id, department_id, user_id) VALUES (?, ?, ?)",
		requestID, e.deptID, userID); err != nil {
		t.Fatalf("insert cft member: %v", err)
	}
}

// wfITAssessmentRequest builds a request with step 2 (PENDING) and one CFT member and step-user per user.
func (e wfITEnv) wfITAssessmentRequest(t *testing.T, users ...wfITUser) (int, string, int) {
	t.Helper()
	id, uid := e.wfITNewRequest(t)
	stepID := e.wfITAddStep(t, id, commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, 2, commonConstants.STEP_STATUS_PENDING)
	for _, u := range users {
		e.wfITAddCft(t, id, u.ID)
		e.wfITAddStepUser(t, stepID, u.ID)
	}
	return id, uid, stepID
}

// wfITInsertPlan inserts an action plan row directly and returns its uuid.
func (e wfITEnv) wfITInsertPlan(t *testing.T, requestID int, planType string, owner wfITUser) string {
	t.Helper()
	planUUID := uuid.NewString()
	if _, err := e.h.DB().Exec(
		"INSERT INTO deviation_action_plan (uuid, deviation_request_id, plan_type, root_cause, action_plan, target_date, status, responsible_user, created_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		planUUID, requestID, planType, "root cause", "action", time.Now().Add(72*time.Hour).Format("2006-01-02"), "PENDING", owner.ID, owner.ID); err != nil {
		t.Fatalf("insert plan: %v", err)
	}
	return planUUID
}

// wfITRequireRoleHolder skips the test when no active user holds roleCode (same query as resolveRoleUserTx).
func (e wfITEnv) wfITRequireRoleHolder(t *testing.T, roleCode string) {
	t.Helper()
	if _, errResp := e.repo.ResolveRoleUser(context.Background(), roleCode, e.h.plantID, e.h.buID); errResp != nil {
		t.Skipf("NOT RUN: no active user holds role %s in the test database", roleCode)
	}
}

func wfITWantStatus(t *testing.T, got errors.Response, want int) {
	t.Helper()
	if want == http.StatusOK {
		if got != nil {
			t.Fatalf("expected success, got %v", got)
		}
		return
	}
	if got == nil {
		t.Fatalf("expected status %d, got success", want)
	}
	if got.StatusCode() != want {
		t.Fatalf("expected status %d, got %d (%v)", want, got.StatusCode(), got)
	}
}

func wfITStr(s string) *string { return &s }

func wfITFullAssessment(risk string) entity.CftAssessment {
	return entity.CftAssessment{
		IsRequestFeasible:    wfITStr(commonConstants.YES),
		FeasibilityRemark:    wfITStr("feasible"),
		RiskStatus:           wfITStr(risk),
		IsValidationRequired: wfITStr(commonConstants.NO),
		ValidationRemark:     wfITStr("not needed"),
	}
}

func (e wfITEnv) wfITStatus(t *testing.T, query string, args ...any) string {
	t.Helper()
	var s string
	if err := e.h.DB().Get(&s, query, args...); err != nil {
		t.Fatalf("read status: %v", err)
	}
	return s
}

func (e wfITEnv) wfITRequestStatus(t *testing.T, requestID int) string {
	return e.wfITStatus(t, "SELECT status FROM deviation_requests WHERE id = ?", requestID)
}

func (e wfITEnv) wfITStepStatus(t *testing.T, stepID int) string {
	return e.wfITStatus(t, "SELECT status FROM deviation_workflow_steps WHERE id = ?", stepID)
}

func (e wfITEnv) wfITStepUserStatus(t *testing.T, stepID, userID int) string {
	return e.wfITStatus(t, "SELECT status FROM deviation_workflow_steps_users WHERE deviation_workflow_steps_id = ? AND assigned_user_id = ?", stepID, userID)
}

func (e wfITEnv) wfITStepCount(t *testing.T, requestID int, name string) int {
	t.Helper()
	var n int
	if err := e.h.DB().Get(&n, "SELECT COUNT(*) FROM deviation_workflow_steps WHERE deviation_request_id = ? AND step_name = ?", requestID, name); err != nil {
		t.Fatalf("count steps: %v", err)
	}
	return n
}

type wfITCftRow struct {
	Feasible   sql.NullString `db:"is_request_feasible"`
	FeasRemark sql.NullString `db:"feasibility_remark"`
	Risk       sql.NullString `db:"risk_status"`
	Validation sql.NullString `db:"is_validation_required"`
	ValRemark  sql.NullString `db:"validation_remark"`
}

func (e wfITEnv) wfITCft(t *testing.T, requestID, userID int) wfITCftRow {
	t.Helper()
	var row wfITCftRow
	if err := e.h.DB().Get(&row,
		"SELECT is_request_feasible, feasibility_remark, risk_status, is_validation_required, validation_remark FROM deviation_cft_members WHERE deviation_request_id = ? AND user_id = ?",
		requestID, userID); err != nil {
		t.Fatalf("read cft row: %v", err)
	}
	return row
}

// Requirement 7: save keeps drafts, submit validates and closes the step only when everyone is done.
func TestDeviationWorkflowRepoImpl_Assessment_SaveAndSubmit(t *testing.T) {
	e := wfITOpen(t)
	ctx := context.Background()
	a, b := e.wfITNewUser(t), e.wfITNewUser(t)
	id, uid, stepID := e.wfITAssessmentRequest(t, a, b)

	// Partial save writes only the sent field and moves step and own step-user to IN_PROGRESS.
	_, errResp := e.repo.SaveAssessment(ctx, uid, a.ID, entity.CftAssessment{FeasibilityRemark: wfITStr("draft")}, nil, false)
	wfITWantStatus(t, errResp, http.StatusOK)
	row := e.wfITCft(t, id, a.ID)
	if row.FeasRemark.String != "draft" || row.Feasible.Valid || row.Risk.Valid {
		t.Fatalf("partial save wrote unexpected fields: %+v", row)
	}
	if got := e.wfITStepStatus(t, stepID); got != commonConstants.STEP_STATUS_IN_PROGRESS {
		t.Fatalf("step status = %s, want IN_PROGRESS", got)
	}
	if got := e.wfITStepUserStatus(t, stepID, a.ID); got != commonConstants.STEP_USER_STATUS_IN_PROGRESS {
		t.Fatalf("own step-user status = %s, want IN_PROGRESS", got)
	}

	// Submit with missing fields is a 400 and changes no status.
	_, errResp = e.repo.SaveAssessment(ctx, uid, a.ID, entity.CftAssessment{}, nil, true)
	wfITWantStatus(t, errResp, http.StatusBadRequest)
	if got := e.wfITStepUserStatus(t, stepID, a.ID); got != commonConstants.STEP_USER_STATUS_IN_PROGRESS {
		t.Fatalf("step-user status after rejected submit = %s", got)
	}

	// Complete submit by A: A is COMPLETED, B pending, step stays open, no step 3.
	assigned, errResp := e.repo.SaveAssessment(ctx, uid, a.ID, wfITFullAssessment("LOW"), nil, true)
	wfITWantStatus(t, errResp, http.StatusOK)
	if assigned.UserID != 0 {
		t.Fatalf("no assignment expected while a member is pending, got %+v", assigned)
	}
	if got := e.wfITStepUserStatus(t, stepID, a.ID); got != commonConstants.STEP_USER_STATUS_COMPLETED {
		t.Fatalf("step-user status = %s, want COMPLETED", got)
	}
	if got := e.wfITStepStatus(t, stepID); got != commonConstants.STEP_STATUS_IN_PROGRESS {
		t.Fatalf("step closed early: %s", got)
	}
	if n := e.wfITStepCount(t, id, commonConstants.STEP_NAME_DEVIATION_APPROVAL); n != 0 {
		t.Fatalf("step 3 count = %d, want 0", n)
	}

	// A second write by A is a 409 (already submitted).
	_, errResp = e.repo.SaveAssessment(ctx, uid, a.ID, entity.CftAssessment{FeasibilityRemark: wfITStr("again")}, nil, false)
	wfITWantStatus(t, errResp, http.StatusConflict)
}

func TestDeviationWorkflowRepoImpl_Assessment_LastSubmitClosesStep(t *testing.T) {
	e := wfITOpen(t)
	e.wfITRequireRoleHolder(t, commonConstants.ROLE_CODE_PQ_HEAD)
	ctx := context.Background()
	a := e.wfITNewUser(t)
	id, uid, stepID := e.wfITAssessmentRequest(t, a)

	assigned, errResp := e.repo.SaveAssessment(ctx, uid, a.ID, wfITFullAssessment("LOW"), nil, true)
	wfITWantStatus(t, errResp, http.StatusOK)
	if assigned.StepName != commonConstants.STEP_NAME_DEVIATION_APPROVAL || assigned.UserID == 0 {
		t.Fatalf("expected step 3 assignment, got %+v", assigned)
	}
	if got := e.wfITStepStatus(t, stepID); got != commonConstants.STEP_STATUS_COMPLETED {
		t.Fatalf("step 2 status = %s, want COMPLETED", got)
	}
	if n := e.wfITStepCount(t, id, commonConstants.STEP_NAME_DEVIATION_APPROVAL); n != 1 {
		t.Fatalf("step 3 count = %d, want 1", n)
	}
}

// Requirement 7: HIGH risk needs at least one mitigation plan created by the submitter.
func TestDeviationWorkflowRepoImpl_Assessment_HighRiskNeedsMitigation(t *testing.T) {
	e := wfITOpen(t)
	ctx := context.Background()
	a, b := e.wfITNewUser(t), e.wfITNewUser(t) // B stays pending, so the step never closes
	id, uid, stepID := e.wfITAssessmentRequest(t, a, b)

	_, errResp := e.repo.SaveAssessment(ctx, uid, a.ID, wfITFullAssessment("HIGH"), nil, true)
	wfITWantStatus(t, errResp, http.StatusBadRequest)
	if got := e.wfITStepUserStatus(t, stepID, a.ID); got == commonConstants.STEP_USER_STATUS_COMPLETED {
		t.Fatalf("step-user completed without a mitigation plan")
	}

	// A plan of another member does not count.
	e.wfITInsertPlan(t, id, commonConstants.PLAN_TYPE_MITIGATION_PLAN, b)
	_, errResp = e.repo.SaveAssessment(ctx, uid, a.ID, wfITFullAssessment("HIGH"), nil, true)
	wfITWantStatus(t, errResp, http.StatusBadRequest)

	// A plan of A's own does.
	e.wfITInsertPlan(t, id, commonConstants.PLAN_TYPE_MITIGATION_PLAN, a)
	_, errResp = e.repo.SaveAssessment(ctx, uid, a.ID, wfITFullAssessment("HIGH"), nil, true)
	wfITWantStatus(t, errResp, http.StatusOK)
	if got := e.wfITStepUserStatus(t, stepID, a.ID); got != commonConstants.STEP_USER_STATUS_COMPLETED {
		t.Fatalf("step-user status = %s, want COMPLETED", got)
	}
}

// Requirement 9: PQ Head approval, YES opens step 4 for a QA Manager, NO rejects the request.
func TestDeviationWorkflowRepoImpl_DecideApproval(t *testing.T) {
	tests := []struct {
		name         string
		decision     string
		needsQa      bool
		wantReqState string
		wantStepNew  string
		wantStep4    int
	}{
		{"approved opens step 4", commonConstants.YES, true, commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED, commonConstants.STEP_STATUS_COMPLETED, 1},
		{"rejected ends request", commonConstants.NO, false, commonConstants.DEVIATION_REQUEST_STATUS_REJECTED, commonConstants.STEP_STATUS_REJECTED, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := wfITOpen(t)
			if tt.needsQa {
				e.wfITRequireRoleHolder(t, commonConstants.ROLE_CODE_QA_MANAGER)
			}
			ctx := context.Background()
			pq, other := e.wfITNewUser(t), e.wfITNewUser(t)
			id, uid := e.wfITNewRequest(t)
			stepID := e.wfITAddStep(t, id, commonConstants.STEP_NAME_DEVIATION_APPROVAL, 3, commonConstants.STEP_STATUS_PENDING)
			e.wfITAddStepUser(t, stepID, pq.ID)

			// Not the approver: 403, nothing changes.
			_, errResp := e.repo.DecideApproval(ctx, uid, other.ID, entity.ApprovalDecision{IsRequestApproved: tt.decision, Remark: "x"}, nil)
			wfITWantStatus(t, errResp, http.StatusForbidden)
			if got := e.wfITStepStatus(t, stepID); got != commonConstants.STEP_STATUS_PENDING {
				t.Fatalf("step status changed by a non-approver: %s", got)
			}

			assigned, errResp := e.repo.DecideApproval(ctx, uid, pq.ID, entity.ApprovalDecision{IsRequestApproved: tt.decision, Remark: "decision remark"}, nil)
			wfITWantStatus(t, errResp, http.StatusOK)
			if got := e.wfITRequestStatus(t, id); got != tt.wantReqState {
				t.Fatalf("request status = %s, want %s", got, tt.wantReqState)
			}
			if got := e.wfITStepStatus(t, stepID); got != tt.wantStepNew {
				t.Fatalf("step 3 status = %s, want %s", got, tt.wantStepNew)
			}
			if n := e.wfITStepCount(t, id, commonConstants.STEP_NAME_CAPA_IMPLEMENTATION); n != tt.wantStep4 {
				t.Fatalf("step 4 count = %d, want %d", n, tt.wantStep4)
			}
			if (assigned.UserID != 0) != (tt.wantStep4 == 1) {
				t.Fatalf("unexpected assignment %+v", assigned)
			}
			var flag, details sql.NullString
			if err := e.h.DB().QueryRow("SELECT is_request_approved, approval_details FROM deviation_requests WHERE id = ?", id).Scan(&flag, &details); err != nil {
				t.Fatalf("read approval columns: %v", err)
			}
			if flag.String != tt.decision || details.String != "decision remark" {
				t.Fatalf("approval columns = %q / %q", flag.String, details.String)
			}

			// Repeating the decision is a 409 and changes nothing.
			_, errResp = e.repo.DecideApproval(ctx, uid, pq.ID, entity.ApprovalDecision{IsRequestApproved: tt.decision, Remark: "again"}, nil)
			wfITWantStatus(t, errResp, http.StatusConflict)
		})
	}
}

// wfITPlanSnapshot returns every column of a plan row as text, keyed by column name.
func (e wfITEnv) wfITPlanSnapshot(t *testing.T, planUUID string) map[string]string {
	t.Helper()
	row := map[string]interface{}{}
	if err := e.h.DB().QueryRowx("SELECT * FROM deviation_action_plan WHERE uuid = ?", planUUID).MapScan(row); err != nil {
		t.Fatalf("snapshot plan: %v", err)
	}
	out := make(map[string]string, len(row))
	for k, v := range row {
		if b, ok := v.([]byte); ok {
			out[k] = string(b)
		} else {
			out[k] = fmt.Sprint(v)
		}
	}
	return out
}

// Requirement 12.6: an update of an existing CFT plan changes only implementation_date, remark and status.
func TestDeviationWorkflowRepoImpl_SaveCapaImplementation_TouchesOnlyThreeColumns(t *testing.T) {
	e := wfITOpen(t)
	ctx := context.Background()
	qa, cft := e.wfITNewUser(t), e.wfITNewUser(t)
	id, uid := e.wfITNewRequest(t)
	stepID := e.wfITAddStep(t, id, commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, 4, commonConstants.STEP_STATUS_PENDING)
	e.wfITAddStepUser(t, stepID, qa.ID)
	planUUID := e.wfITInsertPlan(t, id, commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN, cft)

	before := e.wfITPlanSnapshot(t, planUUID)
	implDate := time.Now().Format("2006-01-02")
	parsed, _ := time.Parse("2006-01-02", implDate)
	in := entity.CapaImplementation{PlanUpdates: []entity.PlanImplementationUpdate{{
		PlanUUID: planUUID, ImplementationDate: &parsed, Remark: wfITStr("done on site"), Status: wfITStr("COMPLETED"),
	}}}
	wfITWantStatus(t, e.repo.SaveCapaImplementation(ctx, uid, qa.ID, in, nil, nil), http.StatusOK)
	after := e.wfITPlanSnapshot(t, planUUID)

	changeable := map[string]bool{"implementation_date": true, "remark": true, "status": true,
		"updated_at": true} // updated_at may carry ON UPDATE CURRENT_TIMESTAMP; it is not a business column
	for col, was := range before {
		if changeable[col] {
			continue
		}
		if after[col] != was {
			t.Errorf("column %s changed: %q -> %q", col, was, after[col])
		}
	}
	if after["status"] != "COMPLETED" || after["remark"] != "done on site" || after["implementation_date"] == before["implementation_date"] {
		t.Fatalf("the three columns were not written: %+v", after)
	}

	// A plan uuid from another request is a 400.
	otherID, _ := e.wfITNewRequest(t)
	foreign := e.wfITInsertPlan(t, otherID, commonConstants.PLAN_TYPE_MITIGATION_PLAN, cft)
	in = entity.CapaImplementation{PlanUpdates: []entity.PlanImplementationUpdate{{PlanUUID: foreign, Remark: wfITStr("x")}}}
	wfITWantStatus(t, e.repo.SaveCapaImplementation(ctx, uid, qa.ID, in, nil, nil), http.StatusBadRequest)

	// A user who is not the QA assignee is a 403.
	wfITWantStatus(t, e.repo.SaveCapaImplementation(ctx, uid, cft.ID, entity.CapaImplementation{}, nil, nil), http.StatusForbidden)
}

// Requirement 13: effectiveness decision, YES accepts, NO rejects, needs an implementation plan.
func TestDeviationWorkflowRepoImpl_DecideEffectiveness(t *testing.T) {
	tests := []struct {
		name        string
		decision    string
		withPlan    bool
		wantStatus  int
		wantRequest string
		wantStep    string
	}{
		{"effective accepts request", commonConstants.YES, true, http.StatusOK, commonConstants.DEVIATION_REQUEST_STATUS_ACCEPTED, commonConstants.STEP_STATUS_COMPLETED},
		{"not effective rejects request", commonConstants.NO, true, http.StatusOK, commonConstants.DEVIATION_REQUEST_STATUS_REJECTED, commonConstants.STEP_STATUS_REJECTED},
		{"no implementation plan is a conflict", commonConstants.YES, false, http.StatusConflict, commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED, commonConstants.STEP_STATUS_PENDING},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := wfITOpen(t)
			qa := e.wfITNewUser(t)
			id, uid := e.wfITNewRequest(t)
			stepID := e.wfITAddStep(t, id, commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, 4, commonConstants.STEP_STATUS_PENDING)
			e.wfITAddStepUser(t, stepID, qa.ID)
			if tt.withPlan {
				e.wfITInsertPlan(t, id, commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN, qa)
			}

			errResp := e.repo.DecideEffectiveness(context.Background(), uid, qa.ID, entity.EffectivenessDecision{IsCapaEffective: tt.decision, Remark: "verified"}, nil)
			wfITWantStatus(t, errResp, tt.wantStatus)
			if got := e.wfITRequestStatus(t, id); got != tt.wantRequest {
				t.Fatalf("request status = %s, want %s", got, tt.wantRequest)
			}
			if got := e.wfITStepStatus(t, stepID); got != tt.wantStep {
				t.Fatalf("step 4 status = %s, want %s", got, tt.wantStep)
			}
			if tt.wantStatus == http.StatusOK {
				var flag, remark sql.NullString
				if err := e.h.DB().QueryRow("SELECT is_capa_effective, effectiveness_remarks FROM deviation_requests WHERE id = ?", id).Scan(&flag, &remark); err != nil {
					t.Fatalf("read effectiveness columns: %v", err)
				}
				if flag.String != tt.decision || remark.String != "verified" {
					t.Fatalf("effectiveness columns = %q / %q", flag.String, remark.String)
				}
			}
		})
	}
}

// Requirement 8: the soft-delete marker is the plan uuid, which must fit deleted_at (char(36)).
func TestDeviationWorkflowRepoImpl_DeleteActionPlan_MarkerFitsChar36(t *testing.T) {
	e := wfITOpen(t)
	ctx := context.Background()
	a := e.wfITNewUser(t)
	id, uid, _ := e.wfITAssessmentRequest(t, a)

	var width sql.NullInt64
	if err := e.h.DB().Get(&width,
		"SELECT character_maximum_length FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'deviation_action_plan' AND column_name = 'deleted_at'"); err != nil {
		t.Fatalf("read deleted_at width: %v", err)
	}
	if !width.Valid || width.Int64 < 36 {
		t.Fatalf("deviation_action_plan.deleted_at width = %+v, want at least 36", width)
	}

	planUUID, errResp := e.repo.AddActionPlan(ctx, uid, a.ID, entity.ActionPlanInput{
		PlanType: commonConstants.PLAN_TYPE_MITIGATION_PLAN, RootCause: "rc", ActionPlan: "ap",
		ResponsibleUserUUID: a.UUID, TargetDate: time.Now().Add(48 * time.Hour),
	}, nil)
	wfITWantStatus(t, errResp, http.StatusOK)
	if len(planUUID) != 36 {
		t.Fatalf("plan uuid length = %d, want 36", len(planUUID))
	}

	wfITWantStatus(t, e.repo.DeleteActionPlan(ctx, uid, planUUID, a.ID), http.StatusOK)
	var marker sql.NullString
	if err := e.h.DB().Get(&marker, "SELECT deleted_at FROM deviation_action_plan WHERE uuid = ? AND deviation_request_id = ?", planUUID, id); err != nil {
		t.Fatalf("read marker: %v", err)
	}
	if !marker.Valid || marker.String != planUUID {
		t.Fatalf("deleted_at = %+v, want the plan uuid %s", marker, planUUID)
	}

	// A deleted plan is no longer addressable.
	wfITWantStatus(t, e.repo.DeleteActionPlan(ctx, uid, planUUID, a.ID), http.StatusNotFound)
}

// Requirement 9.9 and 7: one member cannot change another member's rows.
func TestDeviationWorkflowRepoImpl_MemberCannotChangeAnotherMembersRows(t *testing.T) {
	e := wfITOpen(t)
	ctx := context.Background()
	a, b, outsider := e.wfITNewUser(t), e.wfITNewUser(t), e.wfITNewUser(t)
	id, uid, stepID := e.wfITAssessmentRequest(t, a, b)
	bPlan := e.wfITInsertPlan(t, id, commonConstants.PLAN_TYPE_MITIGATION_PLAN, b)
	before := e.wfITPlanSnapshot(t, bPlan)

	// A's assessment save leaves B's CFT row and step-user untouched.
	_, errResp := e.repo.SaveAssessment(ctx, uid, a.ID, wfITFullAssessment("LOW"), nil, false)
	wfITWantStatus(t, errResp, http.StatusOK)
	if row := e.wfITCft(t, id, b.ID); row.Feasible.Valid || row.FeasRemark.Valid || row.Risk.Valid {
		t.Fatalf("B's CFT row was changed by A: %+v", row)
	}
	if got := e.wfITStepUserStatus(t, stepID, b.ID); got != commonConstants.STEP_USER_STATUS_PENDING {
		t.Fatalf("B's step-user status = %s, want PENDING", got)
	}

	// A cannot update or delete B's plan.
	patch := entity.ActionPlanPatch{ActionPlan: wfITStr("hijacked")}
	wfITWantStatus(t, e.repo.UpdateActionPlan(ctx, uid, bPlan, a.ID, patch), http.StatusForbidden)
	wfITWantStatus(t, e.repo.DeleteActionPlan(ctx, uid, bPlan, a.ID), http.StatusForbidden)
	after := e.wfITPlanSnapshot(t, bPlan)
	for col, was := range before {
		if after[col] != was {
			t.Errorf("B's plan column %s changed: %q -> %q", col, was, after[col])
		}
	}

	// A user who is not a member can write nothing.
	_, errResp = e.repo.SaveAssessment(ctx, uid, outsider.ID, wfITFullAssessment("LOW"), nil, false)
	wfITWantStatus(t, errResp, http.StatusForbidden)
	wfITWantStatus(t, e.repo.DeleteActionPlan(ctx, uid, bPlan, outsider.ID), http.StatusForbidden)
}
