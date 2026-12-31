package service

import (
	"context"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// capaFakeRepo records SaveCapaImplementation and DecideEffectiveness calls.
type capaFakeRepo struct {
	DeviationWorkflowRepo
	err errors.Response

	saveCalls, decideCalls int
	gotUserID              int
	gotIn                  entity.CapaImplementation
	gotAtts                []entity.DeviationAttachment
	gotDeleteUUIDs         []string
	gotDecision            entity.EffectivenessDecision
}

func (f *capaFakeRepo) SaveCapaImplementation(_ context.Context, _ string, userID int, in entity.CapaImplementation, atts []entity.DeviationAttachment, del []string) errors.Response {
	f.saveCalls++
	f.gotUserID, f.gotIn, f.gotAtts, f.gotDeleteUUIDs = userID, in, atts, del
	return f.err
}

func (f *capaFakeRepo) DecideEffectiveness(_ context.Context, _ string, userID int, d entity.EffectivenessDecision, atts []entity.DeviationAttachment) errors.Response {
	f.decideCalls++
	f.gotUserID, f.gotDecision, f.gotAtts = userID, d, atts
	return f.err
}

func capaFakeStr(s string) *string { return &s }

func capaFakeValidInput() entity.CapaImplementation {
	return entity.CapaImplementation{
		PlanUpdates: []entity.PlanImplementationUpdate{{PlanUUID: "plan-1", Status: capaFakeStr("COMPLETED"), Remark: capaFakeStr("done")}},
		ImplementationPlans: []entity.ActionPlanInput{{
			PlanType:                  commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN,
			RootCause:                 "worn tool",
			ActionPlan:                "replace tool",
			ResponsibleUserUUID:       "user-uuid",
			ResponsibleDepartmentUUID: "dept-uuid",
			TargetDate:                time.Now().AddDate(0, 0, 5),
		}},
	}
}

func TestDeviationWorkflowServiceImpl_SaveCapaImplementation(t *testing.T) {
	tests := []struct {
		name        string
		noSession   bool
		mutate      func(*entity.CapaImplementation)
		files       []entity.AttachmentInput
		deleteUUIDs []string
		repoErr     errors.Response
		wantStatus  int // 0 = success
		wantRepo    int
		wantUploads int
		wantDeletes int
	}{
		{name: "save success", wantRepo: 1},
		{name: "no session is 401", noSession: true, wantStatus: 401},
		{name: "invalid plan status is 400", wantStatus: 400,
			mutate: func(in *entity.CapaImplementation) { in.PlanUpdates[0].Status = capaFakeStr("DONE") }},
		{name: "blank plan uuid is 400", wantStatus: 400,
			mutate: func(in *entity.CapaImplementation) { in.PlanUpdates[0].PlanUUID = " " }},
		{name: "new plan with past date is 400", wantStatus: 400,
			mutate: func(in *entity.CapaImplementation) {
				in.ImplementationPlans[0].TargetDate = time.Now().AddDate(0, 0, -3)
			}},
		{name: "new plan of another type is 400", wantStatus: 400,
			mutate: func(in *entity.CapaImplementation) {
				in.ImplementationPlans[0].PlanType = commonConstants.PLAN_TYPE_MITIGATION_PLAN
			}},
		{name: "attachment type not CAPA is 400", wantStatus: 400,
			files: []entity.AttachmentInput{assessmentFile("RISK")}},
		{name: "CAPA attachment is uploaded and kept", wantRepo: 1, wantUploads: 1,
			files: []entity.AttachmentInput{assessmentFile("CAPA")}},
		{name: "repo 403 passes through", wantStatus: 403, wantRepo: 1,
			repoErr: errors.ResponseForbiddenRequestError("not assigned")},
		{name: "repo 409 passes through", wantStatus: 409, wantRepo: 1,
			repoErr: errors.ResponseConflictError("step is not open")},
		{name: "foreign delete uuid passes repo 400 through, nothing kept", wantStatus: 400, wantRepo: 1,
			deleteUUIDs: []string{"foreign-att"}, files: []entity.AttachmentInput{assessmentFile("CAPA")},
			wantUploads: 1, wantDeletes: 1,
			repoErr: errors.ResponseBadRequestError("attachment does not belong to this request")},
		{name: "uploads are cleaned up on repo error", wantStatus: 500, wantRepo: 1, wantUploads: 1, wantDeletes: 1,
			files:   []entity.AttachmentInput{assessmentFile("CAPA")},
			repoErr: errors.ResponseInternalServerError("x")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &capaFakeRepo{err: tt.repoErr}
			storage := &fakeBaselineStorage{}
			svc := newAssessmentSvc(repo, storage)
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			in := capaFakeValidInput()
			if tt.mutate != nil {
				tt.mutate(&in)
			}
			errResp := svc.SaveCapaImplementation(ctx, "req-uuid", in, tt.files, tt.deleteUUIDs)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if repo.saveCalls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", repo.saveCalls, tt.wantRepo)
			}
			if tt.wantRepo > 0 {
				if repo.gotUserID != 7 {
					t.Errorf("repo user = %d, want 7 (session user)", repo.gotUserID)
				}
				if len(repo.gotDeleteUUIDs) != len(tt.deleteUUIDs) {
					t.Errorf("repo delete uuids = %v, want %v", repo.gotDeleteUUIDs, tt.deleteUUIDs)
				}
				if len(repo.gotAtts) != len(tt.files) {
					t.Errorf("repo attachments = %d, want %d", len(repo.gotAtts), len(tt.files))
				}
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

func TestDeviationWorkflowServiceImpl_DecideEffectiveness(t *testing.T) {
	yes := entity.EffectivenessDecision{IsCapaEffective: "YES", Remark: "effective"}
	tests := []struct {
		name        string
		noSession   bool
		decision    entity.EffectivenessDecision
		files       []entity.AttachmentInput
		repoErr     errors.Response
		wantStatus  int // 0 = success
		wantRepo    int
		wantUploads int
		wantDeletes int
	}{
		{name: "YES", decision: yes, wantRepo: 1},
		{name: "NO", decision: entity.EffectivenessDecision{IsCapaEffective: "NO", Remark: "not effective"}, wantRepo: 1},
		{name: "empty remark is 400", decision: entity.EffectivenessDecision{IsCapaEffective: "YES", Remark: "  "}, wantStatus: 400},
		{name: "empty remark on NO is 400", decision: entity.EffectivenessDecision{IsCapaEffective: "NO"}, wantStatus: 400},
		{name: "invalid enum is 400", decision: entity.EffectivenessDecision{IsCapaEffective: "MAYBE", Remark: "x"}, wantStatus: 400},
		{name: "no session is 401", noSession: true, decision: yes, wantStatus: 401},
		{name: "not assigned passes repo 403 through", decision: yes, wantStatus: 403, wantRepo: 1,
			repoErr: errors.ResponseForbiddenRequestError("not assigned")},
		{name: "step closed passes repo 409 through", decision: yes, wantStatus: 409, wantRepo: 1,
			repoErr: errors.ResponseConflictError("step is closed")},
		{name: "no implementation plan passes repo 409 through", decision: yes, wantStatus: 409, wantRepo: 1,
			repoErr: errors.ResponseConflictError("no implementation plan")},
		{name: "attachment type not EFFECTIVENESS is 400", decision: yes, wantStatus: 400,
			files: []entity.AttachmentInput{assessmentFile("CAPA")}},
		{name: "attachment is uploaded and kept on success", decision: yes, wantRepo: 1, wantUploads: 1,
			files: []entity.AttachmentInput{assessmentFile("EFFECTIVENESS")}},
		{name: "uploads are cleaned up on repo error", decision: yes, wantStatus: 500, wantRepo: 1, wantUploads: 1, wantDeletes: 1,
			files:   []entity.AttachmentInput{assessmentFile("EFFECTIVENESS")},
			repoErr: errors.ResponseInternalServerError("x")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &capaFakeRepo{err: tt.repoErr}
			storage := &fakeBaselineStorage{}
			svc := newAssessmentSvc(repo, storage)
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			errResp := svc.DecideEffectiveness(ctx, "req-uuid", tt.decision, tt.files)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if repo.decideCalls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", repo.decideCalls, tt.wantRepo)
			}
			if tt.wantRepo > 0 {
				if repo.gotUserID != 7 {
					t.Errorf("repo user = %d, want 7 (session user)", repo.gotUserID)
				}
				if repo.gotDecision != tt.decision {
					t.Errorf("repo decision = %+v, want %+v", repo.gotDecision, tt.decision)
				}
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
