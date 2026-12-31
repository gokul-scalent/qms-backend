package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// approvalFakeRepo records DecideApproval calls and returns the configured result.
type approvalFakeRepo struct {
	DeviationWorkflowRepo
	err         errors.Response
	calls       int
	gotUserID   int
	gotDecision entity.ApprovalDecision
	gotAttachs  []entity.DeviationAttachment
}

func (f *approvalFakeRepo) DecideApproval(_ context.Context, _ string, userID int, d entity.ApprovalDecision, atts []entity.DeviationAttachment) (entity.StepAssignment, errors.Response) {
	f.calls++
	f.gotUserID, f.gotDecision, f.gotAttachs = userID, d, atts
	return entity.StepAssignment{}, f.err
}

func approvalFakeFile(attType string) entity.AttachmentInput {
	f := baselinePDF()
	f.AttachmentType = attType
	return f
}

func TestDeviationWorkflowServiceImpl_DecideApproval(t *testing.T) {
	tests := []struct {
		name        string
		noSession   bool
		decision    entity.ApprovalDecision
		files       []entity.AttachmentInput
		repoErr     errors.Response
		wantStatus  int // 0 = success
		wantRepo    int
		wantUploads int
		wantDeletes int
	}{
		{name: "YES approves", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"}, wantRepo: 1},
		{name: "NO rejects", decision: entity.ApprovalDecision{IsRequestApproved: "NO", Remark: "not acceptable"}, wantRepo: 1},
		{name: "empty remark is 400", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "  "}, wantStatus: 400},
		{name: "empty remark on NO is 400", decision: entity.ApprovalDecision{IsRequestApproved: "NO"}, wantStatus: 400},
		{name: "invalid decision is 400", decision: entity.ApprovalDecision{IsRequestApproved: "MAYBE", Remark: "x"}, wantStatus: 400},
		{name: "no session is 401", noSession: true, decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"}, wantStatus: 401},
		{name: "not assigned passes repo 403 through", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"},
			repoErr: errors.ResponseForbiddenRequestError("not assigned"), wantStatus: 403, wantRepo: 1},
		{name: "step closed passes repo 409 through", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"},
			repoErr: errors.ResponseConflictError("step is closed"), wantStatus: 409, wantRepo: 1},
		{name: "unresolved QA Manager passes repo 409 through", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"},
			repoErr: errors.ResponseConflictError("QA Manager is not resolved"), wantStatus: 409, wantRepo: 1},
		{name: "uploads are cleaned up on repo error", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"},
			files:   []entity.AttachmentInput{approvalFakeFile("APPROVAL")},
			repoErr: errors.ResponseInternalServerError("x"), wantStatus: 500, wantRepo: 1, wantUploads: 1, wantDeletes: 1},
		{name: "attachment is uploaded and kept on success", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"},
			files: []entity.AttachmentInput{approvalFakeFile("APPROVAL")}, wantRepo: 1, wantUploads: 1},
		{name: "disallowed attachment type uploads nothing", decision: entity.ApprovalDecision{IsRequestApproved: "YES", Remark: "ok"},
			files: []entity.AttachmentInput{approvalFakeFile("RISK")}, wantStatus: 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &approvalFakeRepo{err: tt.repoErr}
			storage := &fakeBaselineStorage{}
			svc := newAssessmentSvc(repo, storage)
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			errResp := svc.DecideApproval(ctx, "req-uuid", tt.decision, tt.files)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if repo.calls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", repo.calls, tt.wantRepo)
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
