package service

import (
	"context"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

type fakeReadRepo struct {
	DeviationRequestRepo
	detail    entity.DeviationDetail
	items     []entity.DeviationListItem
	total     int
	err       errors.Response
	calls     int
	gotUser   int
	gotUUID   string
	gotFilter *filters.ListFilter
}

func (f *fakeReadRepo) GetDeviationDetail(_ context.Context, userID int, requestUUID string) (entity.DeviationDetail, errors.Response) {
	f.calls++
	f.gotUser, f.gotUUID = userID, requestUUID
	return f.detail, f.err
}

func (f *fakeReadRepo) ListDeviationRequest(_ context.Context, userID int, filter *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	f.calls++
	f.gotUser, f.gotFilter = userID, filter
	return f.total, f.items, f.err
}

func TestDeviationRequestServiceImpl_GetDeviationRequestbyUUID(t *testing.T) {
	detail := entity.DeviationDetail{InitiatorUUID: "init-1"}
	tests := []struct {
		name       string
		ctx        context.Context
		repo       *fakeReadRepo
		wantStatus int // 0 means success
		wantCalls  int
	}{
		{"no session", context.Background(), &fakeReadRepo{}, 401, 0},
		{"not found passthrough", createSessionCtx(7), &fakeReadRepo{err: errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)}, 404, 1},
		{"repo error passthrough", createSessionCtx(7), &fakeReadRepo{err: errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)}, 500, 1},
		{"success", createSessionCtx(7), &fakeReadRepo{detail: detail}, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := NewDeviationRequestServiceImpl(tt.repo, nil, nil, nil, DeviationAttachmentLimits{}, &Config{}, nil, nil)
			got, errResp := svc.GetDeviationRequestbyUUID(tt.ctx, "req-1")
			if tt.repo.calls != tt.wantCalls {
				t.Errorf("repo calls = %d, want %d", tt.repo.calls, tt.wantCalls)
			}
			if tt.wantStatus != 0 {
				if errResp == nil || errResp.StatusCode() != tt.wantStatus {
					t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
				}
				return
			}
			if errResp != nil {
				t.Fatalf("unexpected error %v", errResp)
			}
			if got.InitiatorUUID != "init-1" {
				t.Errorf("detail not passed through: %+v", got)
			}
			if tt.repo.gotUser != 7 || tt.repo.gotUUID != "req-1" {
				t.Errorf("repo got user=%d uuid=%q", tt.repo.gotUser, tt.repo.gotUUID)
			}
		})
	}
}

func TestDeviationRequestServiceImpl_ListDeviationRequest(t *testing.T) {
	items := []entity.DeviationListItem{{UUID: "a"}, {UUID: "b"}}
	tests := []struct {
		name       string
		ctx        context.Context
		repo       *fakeReadRepo
		wantStatus int // 0 means success
		wantCalls  int
	}{
		{"no session", context.Background(), &fakeReadRepo{}, 401, 0},
		{"not found passthrough", createSessionCtx(7), &fakeReadRepo{err: errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)}, 404, 1},
		{"repo error passthrough", createSessionCtx(7), &fakeReadRepo{err: errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)}, 500, 1},
		{"success", createSessionCtx(7), &fakeReadRepo{items: items, total: 25}, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := NewDeviationRequestServiceImpl(tt.repo, nil, nil, nil, DeviationAttachmentLimits{}, &Config{}, nil, nil)
			filter := &filters.ListFilter{Page: 2}
			total, got, errResp := svc.ListDeviationRequest(tt.ctx, filter)
			if tt.repo.calls != tt.wantCalls {
				t.Errorf("repo calls = %d, want %d", tt.repo.calls, tt.wantCalls)
			}
			if tt.wantStatus != 0 {
				if errResp == nil || errResp.StatusCode() != tt.wantStatus {
					t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
				}
				if total != 0 || got != nil {
					t.Errorf("expected empty result on error, got %d, %v", total, got)
				}
				return
			}
			if errResp != nil {
				t.Fatalf("unexpected error %v", errResp)
			}
			if total != 25 || len(got) != 2 || got[0].UUID != "a" || got[1].UUID != "b" {
				t.Errorf("got total=%d items=%v", total, got)
			}
			if tt.repo.gotUser != 7 || tt.repo.gotFilter != filter {
				t.Errorf("repo got user=%d filter=%v", tt.repo.gotUser, tt.repo.gotFilter)
			}
		})
	}
}
