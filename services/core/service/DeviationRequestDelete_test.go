package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

type fakeDeleteRepo struct {
	DeviationRequestRepo
	current     entity.DeviationRequest
	getErr      errors.Response
	deleteErr   errors.Response
	getCalls    int
	deleteCalls int
}

func (f *fakeDeleteRepo) GetDeviationRequestByUUID(context.Context, string) (entity.DeviationRequest, errors.Response) {
	f.getCalls++
	return f.current, f.getErr
}

func (f *fakeDeleteRepo) SoftDeleteDeviationRequestByUUID(context.Context, string) errors.Response {
	f.deleteCalls++
	return f.deleteErr
}

func TestDeviationRequestServiceImpl_DeleteDeviationRequest(t *testing.T) {
	tests := []struct {
		name        string
		ctx         context.Context
		repo        *fakeDeleteRepo
		wantStatus  int // 0 means success
		wantGet     int
		wantDeleted int
	}{
		{"creator deletes a draft", createSessionCtx(7), &fakeDeleteRepo{current: entity.DeviationRequest{CreatedBy: 7, Status: "DRAFT"}}, 0, 1, 1},
		{"no session", context.Background(), &fakeDeleteRepo{}, 401, 0, 0},
		{"missing request", createSessionCtx(7), &fakeDeleteRepo{getErr: errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)}, 404, 1, 0},
		{"not the creator", createSessionCtx(8), &fakeDeleteRepo{current: entity.DeviationRequest{CreatedBy: 7, Status: "DRAFT"}}, 403, 1, 0},
		{"not a draft", createSessionCtx(7), &fakeDeleteRepo{current: entity.DeviationRequest{CreatedBy: 7, Status: "SUBMITTED"}}, 409, 1, 0},
		{"soft delete race returns 404", createSessionCtx(7), &fakeDeleteRepo{current: entity.DeviationRequest{CreatedBy: 7, Status: "DRAFT"}, deleteErr: errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)}, 404, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := NewDeviationRequestServiceImpl(tt.repo, nil, nil, nil, DeviationAttachmentLimits{}, &Config{}, nil, nil)
			errResp := svc.DeleteDeviationRequest(tt.ctx, "u-1")
			if tt.wantStatus == 0 && errResp != nil {
				t.Fatalf("unexpected error %v", errResp)
			}
			if tt.wantStatus != 0 && (errResp == nil || errResp.StatusCode() != tt.wantStatus) {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if tt.repo.getCalls != tt.wantGet || tt.repo.deleteCalls != tt.wantDeleted {
				t.Errorf("calls get=%d delete=%d, want %d and %d", tt.repo.getCalls, tt.repo.deleteCalls, tt.wantGet, tt.wantDeleted)
			}
		})
	}
}
