package service

import (
	"context"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// plansFakeRepo records action plan calls and returns the configured results.
type plansFakeRepo struct {
	DeviationWorkflowRepo
	planUUID string
	err      errors.Response

	addCalls, updateCalls, deleteCalls int
	gotUserID                          int
	gotAtts                            []entity.DeviationAttachment
	gotPlanUUID                        string
}

func (f *plansFakeRepo) AddActionPlan(_ context.Context, _ string, userID int, _ entity.ActionPlanInput, atts []entity.DeviationAttachment) (string, errors.Response) {
	f.addCalls++
	f.gotUserID, f.gotAtts = userID, atts
	if f.err != nil {
		return "", f.err
	}
	return f.planUUID, nil
}

func (f *plansFakeRepo) UpdateActionPlan(_ context.Context, _, planUUID string, userID int, _ entity.ActionPlanPatch) errors.Response {
	f.updateCalls++
	f.gotUserID, f.gotPlanUUID = userID, planUUID
	return f.err
}

func (f *plansFakeRepo) DeleteActionPlan(_ context.Context, _, planUUID string, userID int) errors.Response {
	f.deleteCalls++
	f.gotUserID, f.gotPlanUUID = userID, planUUID
	return f.err
}

func plansStr(s string) *string { return &s }

func plansValidInput() entity.ActionPlanInput {
	return entity.ActionPlanInput{
		PlanType:                  commonConstants.PLAN_TYPE_MITIGATION_PLAN,
		RootCause:                 "worn tool",
		ActionPlan:                "replace tool",
		ResponsibleUserUUID:       "user-uuid",
		ResponsibleDepartmentUUID: "dept-uuid",
		TargetDate:                time.Now().AddDate(0, 0, 5),
	}
}

func TestDeviationWorkflowServiceImpl_AddActionPlan(t *testing.T) {
	tests := []struct {
		name        string
		noSession   bool
		mutate      func(*entity.ActionPlanInput)
		files       []entity.AttachmentInput
		repoErr     errors.Response
		wantStatus  int // 0 = success
		wantRepo    int
		wantUploads int
		wantDeletes int
	}{
		{name: "success returns plan uuid", wantRepo: 1},
		{name: "no session", noSession: true, wantStatus: 401},
		{name: "past target date", wantStatus: 400,
			mutate: func(p *entity.ActionPlanInput) { p.TargetDate = time.Now().AddDate(0, 0, -3) }},
		{name: "blank root cause", wantStatus: 400,
			mutate: func(p *entity.ActionPlanInput) { p.RootCause = "  " }},
		{name: "blank action plan", wantStatus: 400,
			mutate: func(p *entity.ActionPlanInput) { p.ActionPlan = "" }},
		{name: "blank responsible user", wantStatus: 400,
			mutate: func(p *entity.ActionPlanInput) { p.ResponsibleUserUUID = " " }},
		{name: "unknown responsible user passes repo 400 through", wantStatus: 400, wantRepo: 1,
			repoErr: errors.ResponseBadRequestError("responsible user not found")},
		{name: "completed member passes repo 409 through", wantStatus: 409, wantRepo: 1,
			repoErr: errors.ResponseConflictError("assessment already submitted")},
		{name: "closed step passes repo 409 through", wantStatus: 409, wantRepo: 1,
			repoErr: errors.ResponseConflictError("step is not open")},
		{name: "uploads are cleaned up on repo error", wantStatus: 500, wantRepo: 1, wantUploads: 1, wantDeletes: 1,
			files:   []entity.AttachmentInput{assessmentFile("FEASIBILITY")},
			repoErr: errors.ResponseInternalServerError("x")},
		{name: "attachments are kept on success", wantRepo: 1, wantUploads: 1,
			files: []entity.AttachmentInput{assessmentFile("RISK")}},
		{name: "disallowed attachment type uploads nothing", wantStatus: 400,
			files: []entity.AttachmentInput{assessmentFile("DRAWING")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &plansFakeRepo{planUUID: "plan-uuid-1", err: tt.repoErr}
			storage := &fakeBaselineStorage{}
			svc := newAssessmentSvc(repo, storage)
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			in := plansValidInput()
			if tt.mutate != nil {
				tt.mutate(&in)
			}
			got, errResp := svc.AddActionPlan(ctx, "req-uuid", in, tt.files)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
				if got != "plan-uuid-1" {
					t.Errorf("plan uuid = %q, want plan-uuid-1", got)
				}
			} else {
				if errResp == nil || errResp.StatusCode() != tt.wantStatus {
					t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
				}
				if got != "" {
					t.Errorf("plan uuid = %q, want empty on error", got)
				}
			}
			if repo.addCalls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", repo.addCalls, tt.wantRepo)
			}
			if tt.wantRepo > 0 && repo.gotUserID != 7 {
				t.Errorf("repo user = %d, want 7 (session user)", repo.gotUserID)
			}
			if len(storage.uploaded) != tt.wantUploads {
				t.Errorf("uploads = %d, want %d", len(storage.uploaded), tt.wantUploads)
			}
			if len(storage.deleted) != tt.wantDeletes {
				t.Errorf("deletes = %d, want %d", len(storage.deleted), tt.wantDeletes)
			}
		})
	}
}

func TestDeviationWorkflowServiceImpl_UpdateActionPlan(t *testing.T) {
	past := time.Now().AddDate(0, 0, -3)
	tests := []struct {
		name       string
		noSession  bool
		patch      entity.ActionPlanPatch
		repoErr    errors.Response
		wantStatus int
		wantRepo   int
	}{
		{name: "success", patch: entity.ActionPlanPatch{ActionPlan: plansStr("new text")}, wantRepo: 1},
		{name: "no session", noSession: true, patch: entity.ActionPlanPatch{ActionPlan: plansStr("x")}, wantStatus: 401},
		{name: "past target date", patch: entity.ActionPlanPatch{TargetDate: &past}, wantStatus: 400},
		{name: "blank sent field", patch: entity.ActionPlanPatch{RootCause: plansStr(" ")}, wantStatus: 400},
		{name: "invalid status", patch: entity.ActionPlanPatch{Status: plansStr("DONE")}, wantStatus: 400},
		{name: "edit by non-creator passes repo 403 through", patch: entity.ActionPlanPatch{ActionPlan: plansStr("x")},
			repoErr: errors.ResponseForbiddenRequestError("you can only change action plans you created"), wantStatus: 403, wantRepo: 1},
		{name: "unknown responsible user passes repo 400 through", patch: entity.ActionPlanPatch{ResponsibleUserUUID: plansStr("nope")},
			repoErr: errors.ResponseBadRequestError("responsible user not found"), wantStatus: 400, wantRepo: 1},
		{name: "completed member passes repo 409 through", patch: entity.ActionPlanPatch{ActionPlan: plansStr("x")},
			repoErr: errors.ResponseConflictError("assessment already submitted"), wantStatus: 409, wantRepo: 1},
		{name: "closed step passes repo 409 through", patch: entity.ActionPlanPatch{ActionPlan: plansStr("x")},
			repoErr: errors.ResponseConflictError("step is not open"), wantStatus: 409, wantRepo: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &plansFakeRepo{err: tt.repoErr}
			svc := newAssessmentSvc(repo, &fakeBaselineStorage{})
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			errResp := svc.UpdateActionPlan(ctx, "req-uuid", "plan-uuid", tt.patch)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if repo.updateCalls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", repo.updateCalls, tt.wantRepo)
			}
			if tt.wantRepo > 0 && (repo.gotUserID != 7 || repo.gotPlanUUID != "plan-uuid") {
				t.Errorf("repo got user %d plan %q, want 7 and plan-uuid", repo.gotUserID, repo.gotPlanUUID)
			}
		})
	}
}

func TestDeviationWorkflowServiceImpl_DeleteActionPlan(t *testing.T) {
	tests := []struct {
		name       string
		noSession  bool
		repoErr    errors.Response
		wantStatus int
		wantRepo   int
	}{
		{name: "success", wantRepo: 1},
		{name: "no session", noSession: true, wantStatus: 401},
		{name: "non-creator passes repo 403 through", repoErr: errors.ResponseForbiddenRequestError("not creator"), wantStatus: 403, wantRepo: 1},
		{name: "not found passes repo 404 through", repoErr: errors.ResponseNotFoundError("action plan not found"), wantStatus: 404, wantRepo: 1},
		{name: "closed step passes repo 409 through", repoErr: errors.ResponseConflictError("step is not open"), wantStatus: 409, wantRepo: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &plansFakeRepo{err: tt.repoErr}
			svc := newAssessmentSvc(repo, &fakeBaselineStorage{})
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			errResp := svc.DeleteActionPlan(ctx, "req-uuid", "plan-uuid")
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if repo.deleteCalls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", repo.deleteCalls, tt.wantRepo)
			}
			if tt.wantRepo > 0 && (repo.gotUserID != 7 || repo.gotPlanUUID != "plan-uuid") {
				t.Errorf("repo got user %d plan %q, want 7 and plan-uuid", repo.gotUserID, repo.gotPlanUUID)
			}
		})
	}
}
