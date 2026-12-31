package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// fakeAssessmentRepo records SaveAssessment calls and returns the configured result.
type fakeAssessmentRepo struct {
	DeviationWorkflowRepo
	err        errors.Response
	calls      int
	gotUserID  int
	gotSubmit  bool
	gotAttachs []entity.DeviationAttachment
}

func (f *fakeAssessmentRepo) SaveAssessment(_ context.Context, _ string, userID int, _ entity.CftAssessment, atts []entity.DeviationAttachment, submit bool) (entity.StepAssignment, errors.Response) {
	f.calls++
	f.gotUserID, f.gotSubmit, f.gotAttachs = userID, submit, atts
	return entity.StepAssignment{}, f.err
}

func assessmentStr(s string) *string { return &s }

func validFinalAssessment() entity.CftAssessment {
	return entity.CftAssessment{
		IsRequestFeasible:    assessmentStr("YES"),
		FeasibilityRemark:    assessmentStr("feasible"),
		RiskStatus:           assessmentStr("LOW"),
		IsValidationRequired: assessmentStr("NO"),
		ValidationRemark:     assessmentStr("not needed"),
	}
}

func assessmentFile(attType string) entity.AttachmentInput {
	f := baselinePDF()
	f.AttachmentType = attType
	return f
}

func newAssessmentSvc(repo DeviationWorkflowRepo, storage FileStorage) *DeviationWorkflowServiceImpl {
	limits := DeviationAttachmentLimits{
		MaxAttachments:      15,
		MaxFileSizeBytes:    1 << 20,
		MaxPerCategory:      5,
		AllowedExtensions:   DefaultDeviationAllowedExtensions(),
		AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
	}
	svc, _ := NewDeviationWorkflowServiceImpl(repo, storage, fakeBaselineBuckets{}, limits, &Config{}, nil)
	return svc
}

func TestDeviationWorkflowServiceImpl_SaveAssessment(t *testing.T) {
	tests := []struct {
		name        string
		noSession   bool
		assessment  entity.CftAssessment
		files       []entity.AttachmentInput
		submit      bool
		repoErr     errors.Response
		wantStatus  int // 0 = success
		wantRepo    int
		wantSubmit  bool
		wantUploads int
		wantDeletes int
	}{
		{name: "no session", noSession: true, assessment: validFinalAssessment(), submit: true, wantStatus: 401},
		{name: "not a member passes repo 403 through", assessment: validFinalAssessment(), submit: true,
			repoErr: errors.ResponseForbiddenRequestError("not a CFT member"), wantStatus: 403, wantRepo: 1, wantSubmit: true},
		{name: "step not open passes repo 409 through", assessment: validFinalAssessment(), submit: true,
			repoErr: errors.ResponseConflictError("step is not open"), wantStatus: 409, wantRepo: 1, wantSubmit: true},
		{name: "second submit passes repo 409 through", assessment: validFinalAssessment(), submit: true,
			repoErr: errors.ResponseConflictError("assessment already submitted"), wantStatus: 409, wantRepo: 1, wantSubmit: true},
		{name: "submit without remark is 400", submit: true, wantStatus: 400,
			assessment: func() entity.CftAssessment {
				a := validFinalAssessment()
				a.FeasibilityRemark = assessmentStr("  ")
				return a
			}()},
		{name: "save with invalid enum is 400", wantStatus: 400,
			assessment: entity.CftAssessment{RiskStatus: assessmentStr("MEDIUM")}},
		{name: "high risk without mitigation passes repo 400 through", assessment: func() entity.CftAssessment {
			a := validFinalAssessment()
			a.RiskStatus = assessmentStr("HIGH")
			return a
		}(), submit: true, repoErr: errors.ResponseBadRequestError("mitigation plan is required"), wantStatus: 400, wantRepo: 1, wantSubmit: true},
		{name: "save passes submit=false to repo", assessment: entity.CftAssessment{FeasibilityRemark: assessmentStr("draft")}, wantRepo: 1},
		{name: "submit passes submit=true to repo", assessment: validFinalAssessment(), submit: true, wantRepo: 1, wantSubmit: true},
		{name: "uploads are cleaned up on repo error", assessment: validFinalAssessment(), submit: true,
			files:   []entity.AttachmentInput{assessmentFile("FEASIBILITY")},
			repoErr: errors.ResponseInternalServerError("x"), wantStatus: 500, wantRepo: 1, wantSubmit: true, wantUploads: 1, wantDeletes: 1},
		{name: "attachments are uploaded and kept on success", assessment: validFinalAssessment(), submit: true,
			files:    []entity.AttachmentInput{assessmentFile("RISK")},
			wantRepo: 1, wantSubmit: true, wantUploads: 1},
		{name: "disallowed attachment type uploads nothing", assessment: validFinalAssessment(), submit: true,
			files: []entity.AttachmentInput{assessmentFile("DRAWING")}, wantStatus: 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeAssessmentRepo{err: tt.repoErr}
			storage := &fakeBaselineStorage{}
			svc := newAssessmentSvc(repo, storage)
			ctx := createSessionCtx(7)
			if tt.noSession {
				ctx = context.Background()
			}
			errResp := svc.SaveAssessment(ctx, "req-uuid", tt.assessment, tt.files, tt.submit)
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
				if repo.gotSubmit != tt.wantSubmit {
					t.Errorf("repo submit = %v, want %v", repo.gotSubmit, tt.wantSubmit)
				}
				if repo.gotUserID != 7 {
					t.Errorf("repo user = %d, want 7 (session user)", repo.gotUserID)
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
