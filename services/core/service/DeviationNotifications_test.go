package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// notifAllRepo implements every workflow repo method that can change state. It returns the
// configured assignment and error, so each test controls what the repo reports.
type notifAllRepo struct {
	DeviationWorkflowRepo
	assigned entity.StepAssignment
	err      errors.Response
}

func (f *notifAllRepo) SaveAssessment(context.Context, string, int, entity.CftAssessment, []entity.DeviationAttachment, bool) (entity.StepAssignment, errors.Response) {
	return f.assigned, f.err
}

func (f *notifAllRepo) AddActionPlan(context.Context, string, int, entity.ActionPlanInput, []entity.DeviationAttachment) (string, errors.Response) {
	return "plan-uuid", f.err
}

func (f *notifAllRepo) UpdateActionPlan(context.Context, string, string, int, entity.ActionPlanPatch) errors.Response {
	return f.err
}

func (f *notifAllRepo) DeleteActionPlan(context.Context, string, string, int) errors.Response {
	return f.err
}

func (f *notifAllRepo) DecideApproval(context.Context, string, int, entity.ApprovalDecision, []entity.DeviationAttachment) (entity.StepAssignment, errors.Response) {
	return f.assigned, f.err
}

func (f *notifAllRepo) SaveCapaImplementation(context.Context, string, int, entity.CapaImplementation, []entity.DeviationAttachment, []string) errors.Response {
	return f.err
}

func (f *notifAllRepo) DecideEffectiveness(context.Context, string, int, entity.EffectivenessDecision, []entity.DeviationAttachment) errors.Response {
	return f.err
}

func (f *notifAllRepo) GetNotifyUser(_ context.Context, id int) (entity.User, errors.Response) {
	return entity.User{ID: id, Email: "assigned@example.test"}, nil
}

// R19.2, R19.4, R19.6: workflow methods email only for the two assignment-creating transitions,
// only after the repo succeeded, and never for a save that does not close the step.
func TestDeviationWorkflowServiceImpl_Notifications_PerMethod(t *testing.T) {
	assigned := entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 3}
	noEffect := entity.EffectivenessDecision{IsCapaEffective: "YES", Remark: "effective"}
	runs := []struct {
		name      string
		run       func(s *DeviationWorkflowServiceImpl, ctx context.Context) errors.Response
		assigned  entity.StepAssignment // what a successful repo call reports
		wantSends int                   // expected emails when the repo succeeds
	}{
		{"closing assessment", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.SaveAssessment(c, "r", validFinalAssessment(), nil, true)
		}, assigned, 1},
		{"non-closing assessment save", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.SaveAssessment(c, "r", validFinalAssessment(), nil, false)
		}, entity.StepAssignment{}, 0},
		{"approval YES", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.DecideApproval(c, "r", entity.ApprovalDecision{IsRequestApproved: commonConstants.YES, Remark: "ok"}, nil)
		}, entity.StepAssignment{StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, UserID: 4}, 1},
		{"approval NO assigns no step", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.DecideApproval(c, "r", entity.ApprovalDecision{IsRequestApproved: commonConstants.NO, Remark: "no"}, nil)
		}, entity.StepAssignment{}, 0},
		{"add action plan", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			_, e := s.AddActionPlan(c, "r", plansValidInput(), nil)
			return e
		}, assigned, 0},
		{"update action plan", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.UpdateActionPlan(c, "r", "p", entity.ActionPlanPatch{ActionPlan: plansStr("x")})
		}, assigned, 0},
		{"delete action plan", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.DeleteActionPlan(c, "r", "p")
		}, assigned, 0},
		{"save CAPA implementation", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.SaveCapaImplementation(c, "r", capaFakeValidInput(), nil, nil)
		}, assigned, 0},
		{"effectiveness decision", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.DecideEffectiveness(c, "r", noEffect, nil)
		}, assigned, 0},
	}
	for _, r := range runs {
		for _, repoFails := range []bool{false, true} {
			name := r.name + " repo ok"
			if repoFails {
				name = r.name + " repo error"
			}
			t.Run(name, func(t *testing.T) {
				repo := &notifAllRepo{assigned: r.assigned}
				want := r.wantSends
				if repoFails {
					repo.err = errors.ResponseConflictError("step is not open")
					want = 0
				}
				comm := &notifyFakeComm{}
				svc, _ := NewDeviationWorkflowServiceImpl(repo, &fakeBaselineStorage{}, fakeBaselineBuckets{}, DeviationAttachmentLimits{
					MaxAttachments: 5, MaxFileSizeBytes: 1 << 20, AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
				}, &Config{IsEmailSendingEnabled: commonConstants.YES}, comm)
				errResp := r.run(svc, createSessionCtx(1))
				if (errResp != nil) != repoFails {
					t.Fatalf("error = %v, want failure %v", errResp, repoFails)
				}
				if comm.calls != want {
					t.Fatalf("emails = %d, want %d", comm.calls, want)
				}
			})
		}
	}
}

// R19.3: no workflow transition emails while sending is not enabled, whatever the repo reports.
func TestDeviationWorkflowServiceImpl_Notifications_Disabled(t *testing.T) {
	for _, enabled := range []string{commonConstants.NO, ""} {
		repo := &notifAllRepo{assigned: entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 3}}
		comm := &notifyFakeComm{}
		svc, _ := NewDeviationWorkflowServiceImpl(repo, nil, nil, DeviationAttachmentLimits{}, &Config{IsEmailSendingEnabled: enabled}, comm)
		if errResp := svc.SaveAssessment(createSessionCtx(1), "r", validFinalAssessment(), nil, true); errResp != nil {
			t.Fatalf("enabled=%q: unexpected error %v", enabled, errResp)
		}
		if comm.calls != 0 {
			t.Fatalf("enabled=%q: emails = %d, want 0", enabled, comm.calls)
		}
	}
}

// R19.7: the user handed to the email carries only what the repo loaded for notifications;
// the service adds no credentials or session data.
func TestDeviationWorkflowServiceImpl_Notifications_NoCredentials(t *testing.T) {
	repo := &notifAllRepo{assigned: entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 3}}
	comm := &notifyFakeComm{}
	svc, _ := NewDeviationWorkflowServiceImpl(repo, nil, nil, DeviationAttachmentLimits{}, &Config{IsEmailSendingEnabled: commonConstants.YES}, comm)
	// The acting user's session sits in the context; it must not leak into the email user.
	if errResp := svc.SaveAssessment(createSessionCtx(1), "r", validFinalAssessment(), nil, true); errResp != nil {
		t.Fatalf("unexpected error %v", errResp)
	}
	if comm.calls != 1 {
		t.Fatalf("emails = %d, want 1", comm.calls)
	}
	if comm.user.ID != 3 || comm.user.Password != "" || comm.user.SessionToken != "" {
		t.Fatalf("unexpected notification user %+v", comm.user)
	}
}
