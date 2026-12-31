package service

import (
	"context"
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// fakeUpdateRepo mirrors the repo contract for PATCH (Requirement 6): 404 for a missing request,
// 403 for a non-creator, 400 for a sent-empty required field, 400 for a plant/BU change on a
// submitted request (AC 10), 409 for a non-draft request or a second submit, and a plant/BU change
// applied on a draft, also when the same call submits (AC 13). The service is expected to pass
// these results through unchanged.
type fakeUpdateRepo struct {
	DeviationRequestRepo
	exists  bool
	creator int
	status  string
	plantID int
	buID    int
	// forced overrides the contract result, used for a plain repo failure.
	forced errors.Response

	calls     int
	gotSubmit bool
	gotPlant  int
	gotBU     int
}

func (f *fakeUpdateRepo) GetDeviationRequestByUUID(_ context.Context, u string) (entity.DeviationRequest, errors.Response) {
	if !f.exists {
		return entity.DeviationRequest{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}
	return entity.DeviationRequest{ID: 1, UUID: u}, nil
}

func (f *fakeUpdateRepo) PartialUpdateDeviationRequestWithAttachments(_ context.Context, _ string, updatedBy int, patch entity.DeviationRequestPatch, _ []entity.DeviationAttachment, _ []string, submit bool) (entity.DeviationSubmission, errors.Response) {
	f.calls++
	f.gotSubmit = submit
	if f.forced != nil {
		return entity.DeviationSubmission{}, f.forced
	}
	if !f.exists {
		return entity.DeviationSubmission{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}
	if f.creator != updatedBy {
		return entity.DeviationSubmission{}, errors.ResponseForbiddenRequestError(errors.FORBIDDEN_ERROR)
	}
	if patch.Description != nil && strings.TrimSpace(*patch.Description) == "" {
		return entity.DeviationSubmission{}, errors.ResponseBadRequestError("description is required")
	}
	changesPlantOrBU := (patch.PlantID != nil && *patch.PlantID != f.plantID) || (patch.BuID != nil && *patch.BuID != f.buID)
	if f.status != "DRAFT" && changesPlantOrBU {
		return entity.DeviationSubmission{}, errors.ResponseBadRequestError("plant or business unit cannot be changed")
	}
	if f.status != "DRAFT" {
		return entity.DeviationSubmission{}, errors.ResponseConflictError("request is not a draft")
	}
	if patch.PlantID != nil {
		f.gotPlant = *patch.PlantID
	}
	if patch.BuID != nil {
		f.gotBU = *patch.BuID
	}
	if submit {
		f.status = "SUBMITTED"
	}
	return entity.DeviationSubmission{UUID: "u-1"}, nil
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

func TestDeviationRequestServiceImpl_PartialUpdate_PassThrough(t *testing.T) {
	tests := []struct {
		name       string
		ctx        context.Context
		repo       *fakeUpdateRepo
		patch      entity.DeviationRequestPatch
		submit     bool
		wantStatus int // 0 means success
		wantPlant  int
		wantBU     int
	}{
		{"creator patches a draft", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT"}, entity.DeviationRequestPatch{Description: strPtr("new")}, false, 0, 0, 0},
		{"not found", createSessionCtx(7), &fakeUpdateRepo{}, entity.DeviationRequestPatch{}, false, 404, 0, 0},
		{"not the creator", createSessionCtx(8), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT"}, entity.DeviationRequestPatch{}, false, 403, 0, 0},
		{"not a draft", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "SUBMITTED", plantID: 1, buID: 2}, entity.DeviationRequestPatch{Description: strPtr("x")}, false, 409, 0, 0},
		{"second submit", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "SUBMITTED", plantID: 1, buID: 2}, entity.DeviationRequestPatch{}, true, 409, 0, 0},
		{"plant change on a draft is applied", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT", plantID: 1, buID: 2}, entity.DeviationRequestPatch{PlantID: intPtr(5)}, false, 0, 5, 0},
		{"BU change on a draft that also submits is applied", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT", plantID: 1, buID: 2}, entity.DeviationRequestPatch{BuID: intPtr(6)}, true, 0, 0, 6},
		{"plant change on a submitted request", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "SUBMITTED", plantID: 1, buID: 2}, entity.DeviationRequestPatch{PlantID: intPtr(5)}, false, 400, 0, 0},
		{"BU change on a submitted request", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "SUBMITTED", plantID: 1, buID: 2}, entity.DeviationRequestPatch{BuID: intPtr(6)}, false, 400, 0, 0},
		{"sent-empty required field", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT"}, entity.DeviationRequestPatch{Description: strPtr("  ")}, false, 400, 0, 0},
		{"repo failure", createSessionCtx(7), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT", forced: errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)}, entity.DeviationRequestPatch{}, false, 500, 0, 0},
		{"no session never reaches the repo", context.Background(), &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT"}, entity.DeviationRequestPatch{}, false, 401, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := NewDeviationRequestServiceImpl(tt.repo, &fakeBaselineAttachmentRepo{}, &fakeBaselineStorage{}, fakeBaselineBuckets{}, DeviationAttachmentLimits{}, &Config{}, nil, nil)
			_, errResp := svc.PartialUpdateDeviationRequestWithAttachments(tt.ctx, "u-1", tt.patch, nil, nil, tt.submit)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error %v", errResp)
				}
			} else if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			wantCalls := 1
			if tt.wantStatus == 401 {
				wantCalls = 0
			}
			if tt.repo.calls != wantCalls {
				t.Errorf("repo calls = %d, want %d", tt.repo.calls, wantCalls)
			}
			if tt.wantStatus == 0 {
				if tt.repo.gotSubmit != tt.submit {
					t.Errorf("submit flag = %v, want %v", tt.repo.gotSubmit, tt.submit)
				}
				if tt.repo.gotPlant != tt.wantPlant || tt.repo.gotBU != tt.wantBU {
					t.Errorf("applied plant=%d bu=%d, want %d and %d", tt.repo.gotPlant, tt.repo.gotBU, tt.wantPlant, tt.wantBU)
				}
			}
		})
	}
}

// A repo error after files were uploaded passes its code through and deletes exactly the uploaded keys.
func TestDeviationRequestServiceImpl_PartialUpdate_RepoErrorCleansUpUploads(t *testing.T) {
	tests := []struct {
		name       string
		repo       *fakeUpdateRepo
		wantStatus int
	}{
		{"not a draft", &fakeUpdateRepo{exists: true, creator: 7, status: "SUBMITTED"}, 409},
		{"not the creator", &fakeUpdateRepo{exists: true, creator: 8, status: "DRAFT"}, 403},
		{"repo failure", &fakeUpdateRepo{exists: true, creator: 7, status: "DRAFT", forced: errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)}, 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := &fakeBaselineStorage{}
			svc, _ := NewDeviationRequestServiceImpl(tt.repo, &fakeBaselineAttachmentRepo{}, storage, fakeBaselineBuckets{}, DeviationAttachmentLimits{
				MaxAttachments:      3,
				MaxFileSizeBytes:    1 << 20,
				AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
			}, &Config{}, nil, nil)
			_, errResp := svc.PartialUpdateDeviationRequestWithAttachments(createSessionCtx(7), "u-1", entity.DeviationRequestPatch{}, []entity.AttachmentInput{baselinePDF(), baselinePDF()}, nil, false)
			if errResp == nil || errResp.StatusCode() != tt.wantStatus {
				t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
			}
			if len(storage.uploaded) != 2 {
				t.Fatalf("uploads = %d, want 2", len(storage.uploaded))
			}
			if strings.Join(storage.deleted, ",") != strings.Join(storage.uploaded, ",") {
				t.Errorf("cleaned keys %v differ from uploaded keys %v", storage.deleted, storage.uploaded)
			}
		})
	}
}

// With files, a missing request is a 404 before anything is uploaded.
func TestDeviationRequestServiceImpl_PartialUpdate_NotFoundWithFilesUploadsNothing(t *testing.T) {
	storage := &fakeBaselineStorage{}
	repo := &fakeUpdateRepo{}
	svc, _ := NewDeviationRequestServiceImpl(repo, &fakeBaselineAttachmentRepo{}, storage, fakeBaselineBuckets{}, DeviationAttachmentLimits{
		MaxAttachments:      3,
		MaxFileSizeBytes:    1 << 20,
		AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
	}, &Config{}, nil, nil)
	_, errResp := svc.PartialUpdateDeviationRequestWithAttachments(createSessionCtx(7), "u-1", entity.DeviationRequestPatch{}, []entity.AttachmentInput{baselinePDF()}, nil, false)
	if errResp == nil || errResp.StatusCode() != 404 {
		t.Fatalf("got %v, want 404", errResp)
	}
	if len(storage.uploaded) != 0 || repo.calls != 0 {
		t.Errorf("uploads=%d repo calls=%d, want 0 and 0", len(storage.uploaded), repo.calls)
	}
}
