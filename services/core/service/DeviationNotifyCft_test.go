package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// notifyRepo returns a fixed submission or error for create and patch.
type notifyRepo struct {
	DeviationRequestRepo
	submission entity.DeviationSubmission
	err        errors.Response
}

func (f *notifyRepo) CreateDraftDeviationRequest(context.Context, entity.DeviationRequest, int, []entity.DeviationAttachment) (string, errors.Response) {
	return "draft-uuid", f.err
}

func (f *notifyRepo) SubmitDeviationRequest(context.Context, entity.DeviationRequest, int, []entity.DeviationAttachment) (entity.DeviationSubmission, errors.Response) {
	return f.submission, f.err
}

func (f *notifyRepo) PartialUpdateDeviationRequestWithAttachments(context.Context, string, int, entity.DeviationRequestPatch, []entity.DeviationAttachment, []string, bool) (entity.DeviationSubmission, errors.Response) {
	return f.submission, f.err
}

// notifyUsers returns a CFT user per ID; failIDs return a lookup error.
type notifyUsers struct {
	UserRepo
	failIDs map[int]bool
}

func (f *notifyUsers) GetUserbyID(_ context.Context, id int) (entity.User, errors.Response) {
	if f.failIDs[id] {
		return entity.User{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}
	return entity.User{
		ID:           id,
		Email:        "cft" + string(rune('0'+id)) + "@example.test",
		Password:     "secret-hash",
		SessionToken: "secret-token",
		Role:         []entity.Role{{Code: commonConstants.ROLE_CODE_CFT}},
	}, nil
}

// notifyComm records every notification and fails for the IDs in failIDs.
type notifyComm struct {
	CommunicationService
	purposes []string
	users    []entity.User
	failIDs  map[int]bool
}

func (f *notifyComm) SendNotification(_ context.Context, purpose string, user entity.User) errors.Response {
	f.purposes = append(f.purposes, purpose)
	f.users = append(f.users, user)
	if f.failIDs[user.ID] {
		return errors.ResponseInternalServerError("smtp down")
	}
	return nil
}

func TestDeviationRequestServiceImpl_AfterSubmit_CftEmails(t *testing.T) {
	submitted := entity.DeviationSubmission{UUID: "u-1", DeviationRequestNo: "DEV-1", CftUserIDs: []int{3, 4, 5}}
	internalErr := errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)

	tests := []struct {
		name      string
		viaPost   bool
		draft     bool
		enabled   string
		repoErr   errors.Response
		sendFail  map[int]bool
		lookFail  map[int]bool
		wantUsers []int
		wantErr   bool
	}{
		{name: "patch submit sends one email per CFT user", enabled: "YES", wantUsers: []int{3, 4, 5}},
		{name: "post submit sends one email per CFT user", viaPost: true, enabled: "YES", wantUsers: []int{3, 4, 5}},
		{name: "patch without submit sends nothing", draft: true, enabled: "YES"},
		{name: "post draft sends nothing", viaPost: true, draft: true, enabled: "YES"},
		{name: "email sending disabled sends nothing", enabled: "NO"},
		{name: "repo error on patch sends nothing", enabled: "YES", repoErr: internalErr, wantErr: true},
		{name: "repo error on post sends nothing", viaPost: true, enabled: "YES", repoErr: internalErr, wantErr: true},
		{name: "send failure does not change the result", enabled: "YES", sendFail: map[int]bool{3: true, 4: true}, wantUsers: []int{3, 4, 5}},
		{name: "user lookup failure skips only that user", enabled: "YES", lookFail: map[int]bool{4: true}, wantUsers: []int{3, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notifyRepo{submission: submitted, err: tt.repoErr}
			comm := &notifyComm{failIDs: tt.sendFail}
			svc, _ := NewDeviationRequestServiceImpl(repo, &fakeBaselineAttachmentRepo{}, &fakeBaselineStorage{}, fakeBaselineBuckets{}, DeviationAttachmentLimits{
				MaxAttachments:      5,
				MaxFileSizeBytes:    1 << 20,
				AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
			}, &Config{IsEmailSendingEnabled: tt.enabled}, comm, &notifyUsers{failIDs: tt.lookFail})

			var got entity.DeviationSubmission
			var errResp errors.Response
			if tt.viaPost {
				req := validSubmitRequest()
				files := []entity.AttachmentInput{baselinePDF()}
				if tt.draft {
					req = entity.DeviationRequest{Status: commonConstants.DEVIATION_REQUEST_STATUS_DRAFT}
					files = nil
				}
				got, errResp = svc.CreateDeviationRequest(createSessionCtx(7), req, files)
			} else {
				got, errResp = svc.PartialUpdateDeviationRequestWithAttachments(createSessionCtx(7), "u-1", entity.DeviationRequestPatch{}, nil, nil, !tt.draft)
			}

			if (errResp != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", errResp, tt.wantErr)
			}
			if !tt.wantErr && !tt.draft && got.DeviationRequestNo != "DEV-1" {
				t.Errorf("result changed: %+v", got)
			}
			if len(comm.users) != len(tt.wantUsers) {
				t.Fatalf("emails sent = %d, want %d", len(comm.users), len(tt.wantUsers))
			}
			for i, id := range tt.wantUsers {
				if comm.users[i].ID != id {
					t.Errorf("email %d sent to user %d, want %d", i, comm.users[i].ID, id)
				}
				if comm.purposes[i] != commonConstants.DEVIATION_REQUEST_REVIEW_NOTIFICATION {
					t.Errorf("purpose = %q", comm.purposes[i])
				}
				if comm.users[i].Password != "" || comm.users[i].SessionToken != "" {
					t.Errorf("credentials leaked into the notification user: %+v", comm.users[i])
				}
				if comm.users[i].Email == "" {
					t.Errorf("notification user %d has no email", id)
				}
			}
		})
	}
}

func TestDeviationRequestServiceImpl_AfterSubmit_NilDependencies(t *testing.T) {
	repo := &notifyRepo{submission: entity.DeviationSubmission{UUID: "u-1", CftUserIDs: []int{3}}}
	svc, _ := NewDeviationRequestServiceImpl(repo, &fakeBaselineAttachmentRepo{}, &fakeBaselineStorage{}, fakeBaselineBuckets{}, DeviationAttachmentLimits{}, &Config{IsEmailSendingEnabled: "YES"}, nil, nil)
	if _, errResp := svc.PartialUpdateDeviationRequestWithAttachments(createSessionCtx(7), "u-1", entity.DeviationRequestPatch{}, nil, nil, true); errResp != nil {
		t.Fatalf("unexpected error %v", errResp)
	}
}
