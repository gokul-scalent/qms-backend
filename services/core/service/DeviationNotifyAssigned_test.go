package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// notifyFakeRepo returns a fixed assignment and a fixed notification user.
type notifyFakeRepo struct {
	DeviationWorkflowRepo
	assigned  entity.StepAssignment
	repoErr   errors.Response
	user      entity.User
	userErr   errors.Response
	userCalls int
	gotUserID int
}

func (f *notifyFakeRepo) SaveAssessment(context.Context, string, int, entity.CftAssessment, []entity.DeviationAttachment, bool) (entity.StepAssignment, errors.Response) {
	return f.assigned, f.repoErr
}

func (f *notifyFakeRepo) DecideApproval(context.Context, string, int, entity.ApprovalDecision, []entity.DeviationAttachment) (entity.StepAssignment, errors.Response) {
	return f.assigned, f.repoErr
}

func (f *notifyFakeRepo) GetNotifyUser(_ context.Context, id int) (entity.User, errors.Response) {
	f.userCalls++
	f.gotUserID = id
	return f.user, f.userErr
}

// notifyFakeComm records SendNotification calls; no email is ever sent.
type notifyFakeComm struct {
	CommunicationService
	calls   int
	purpose string
	user    entity.User
	err     errors.Response
}

func (f *notifyFakeComm) SendNotification(_ context.Context, purpose string, u entity.User) errors.Response {
	f.calls++
	f.purpose, f.user = purpose, u
	return f.err
}

func TestDeviationWorkflowServiceImpl_notifyAssigned(t *testing.T) {
	tests := []struct {
		name        string
		enabled     string
		assignment  entity.StepAssignment
		userErr     errors.Response
		sendErr     errors.Response
		wantSends   int
		wantPurpose string
	}{
		{"PQ Head notified", commonConstants.YES, entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 7}, nil, nil, 1, commonConstants.DEVIATION_PQ_HEAD_APPROVAL_NOTIFICATION},
		{"QA Manager notified", commonConstants.YES, entity.StepAssignment{StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, UserID: 8}, nil, nil, 1, commonConstants.DEVIATION_QA_MANAGER_CAPA_NOTIFICATION},
		{"no assignment", commonConstants.YES, entity.StepAssignment{}, nil, nil, 0, ""},
		{"email disabled", commonConstants.NO, entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 7}, nil, nil, 0, ""},
		{"unknown step", commonConstants.YES, entity.StepAssignment{StepName: "OTHER", UserID: 7}, nil, nil, 0, ""},
		{"user lookup error", commonConstants.YES, entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 7}, errors.ResponseInternalServerError("x"), nil, 0, ""},
		{"send error is ignored", commonConstants.YES, entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 7}, nil, errors.ResponseInternalServerError("x"), 1, commonConstants.DEVIATION_PQ_HEAD_APPROVAL_NOTIFICATION},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notifyFakeRepo{user: entity.User{ID: tt.assignment.UserID, Email: "pq@example.com"}, userErr: tt.userErr}
			comm := &notifyFakeComm{err: tt.sendErr}
			svc, _ := NewDeviationWorkflowServiceImpl(repo, nil, nil, DeviationAttachmentLimits{}, &Config{IsEmailSendingEnabled: tt.enabled}, comm)
			svc.notifyAssigned(context.Background(), tt.assignment)
			if comm.calls != tt.wantSends {
				t.Fatalf("sends = %d, want %d", comm.calls, tt.wantSends)
			}
			if tt.wantSends == 1 {
				if comm.purpose != tt.wantPurpose {
					t.Fatalf("purpose = %q, want %q", comm.purpose, tt.wantPurpose)
				}
				if repo.gotUserID != tt.assignment.UserID || comm.user.Email != "pq@example.com" {
					t.Fatalf("wrong user notified: lookup id %d, user %+v", repo.gotUserID, comm.user)
				}
			}
		})
	}
}

func TestDeviationWorkflowServiceImpl_notifyAssigned_NilCommunication(t *testing.T) {
	repo := &notifyFakeRepo{}
	svc, _ := NewDeviationWorkflowServiceImpl(repo, nil, nil, DeviationAttachmentLimits{}, &Config{IsEmailSendingEnabled: commonConstants.YES}, nil)
	svc.notifyAssigned(context.Background(), entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 1})
	if repo.userCalls != 0 {
		t.Fatalf("user lookup happened without a communication service")
	}
}

// The transition methods notify only after the repo succeeds, and a failed send never fails them.
func TestDeviationWorkflowServiceImpl_Transitions_Notify(t *testing.T) {
	approved := entity.ApprovalDecision{IsRequestApproved: commonConstants.YES, Remark: "ok"}
	tests := []struct {
		name      string
		run       func(svc *DeviationWorkflowServiceImpl, ctx context.Context) errors.Response
		repoErr   errors.Response
		sendErr   errors.Response
		wantSends int
		wantFail  bool
	}{
		{"closing submit notifies PQ Head", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.SaveAssessment(c, "r", validFinalAssessment(), nil, true)
		}, nil, nil, 1, false},
		{"submit with failed send still succeeds", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.SaveAssessment(c, "r", validFinalAssessment(), nil, true)
		}, nil, errors.ResponseInternalServerError("x"), 1, false},
		{"repo error sends nothing", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.SaveAssessment(c, "r", validFinalAssessment(), nil, true)
		}, errors.ResponseConflictError("x"), nil, 0, true},
		{"approval YES notifies QA Manager", func(s *DeviationWorkflowServiceImpl, c context.Context) errors.Response {
			return s.DecideApproval(c, "r", approved, nil)
		}, nil, nil, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notifyFakeRepo{
				assigned: entity.StepAssignment{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, UserID: 3},
				repoErr:  tt.repoErr,
				user:     entity.User{ID: 3, Email: "a@example.com"},
			}
			comm := &notifyFakeComm{err: tt.sendErr}
			svc, _ := NewDeviationWorkflowServiceImpl(repo, nil, nil, DeviationAttachmentLimits{}, &Config{IsEmailSendingEnabled: commonConstants.YES}, comm)
			errResp := tt.run(svc, createSessionCtx(1))
			if (errResp != nil) != tt.wantFail {
				t.Fatalf("error = %v, wantFail %v", errResp, tt.wantFail)
			}
			if comm.calls != tt.wantSends {
				t.Fatalf("sends = %d, want %d", comm.calls, tt.wantSends)
			}
		})
	}
}
