package service

import (
	"context"
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// fakeCreateRepo records the create calls and returns the configured results.
type fakeCreateRepo struct {
	DeviationRequestRepo
	draftCalls  int
	submitCalls int
	draftID     string
	submitRes   entity.DeviationSubmission
	err         errors.Response
	gotUserID   int
	gotAtts     []entity.DeviationAttachment
}

func (f *fakeCreateRepo) CreateDraftDeviationRequest(_ context.Context, _ entity.DeviationRequest, createdBy int, atts []entity.DeviationAttachment) (string, errors.Response) {
	f.draftCalls++
	f.gotUserID, f.gotAtts = createdBy, atts
	if f.err != nil {
		return "", f.err
	}
	return f.draftID, nil
}

func (f *fakeCreateRepo) SubmitDeviationRequest(_ context.Context, _ entity.DeviationRequest, createdBy int, atts []entity.DeviationAttachment) (entity.DeviationSubmission, errors.Response) {
	f.submitCalls++
	f.gotUserID, f.gotAtts = createdBy, atts
	if f.err != nil {
		return entity.DeviationSubmission{}, f.err
	}
	return f.submitRes, nil
}

func createSessionCtx(userID int) context.Context {
	return context.WithValue(context.Background(), qmsContext.ContextKey(qmsContext.SESSION_DATA), &entity.Session{UserID: userID})
}

func validSubmitRequest() entity.DeviationRequest {
	return entity.DeviationRequest{
		Status:            commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED,
		Type:              commonConstants.DEVIATION_TYPE_DESIGN,
		Description:       "d",
		Criticality:       commonConstants.DEVIATION_CRITICALITY_CRITICAL,
		Plant:             entity.Plant{UUID: "plant-uuid"},
		BuUUID:            "bu-uuid",
		Product:           entity.Product{UUID: "product-uuid"},
		AffectedQuantity:  "10",
		RequiredCondition: "rc",
		ActualDeviation:   "ad",
		ReasonForRequest:  "reason",
		PotentialImpact:   "impact",
		ReferenceComment:  "ref",
	}
}

func TestDeviationRequestServiceImpl_CreateDeviationRequest(t *testing.T) {
	draft := func() entity.DeviationRequest {
		return entity.DeviationRequest{Status: commonConstants.DEVIATION_REQUEST_STATUS_DRAFT}
	}
	noDrawing := func() entity.DeviationRequest { return validSubmitRequest() }
	tests := []struct {
		name         string
		ctx          context.Context
		req          entity.DeviationRequest
		files        int
		repoErr      errors.Response
		wantErr      bool
		wantStatus   int
		wantMsg      string
		wantDraft    int
		wantSubmit   int
		wantUploads  int
		wantCleanups int
		wantUUID     string
		wantNo       string
	}{
		{
			name: "draft succeeds with no files and returns only the uuid", ctx: createSessionCtx(7),
			req: draft(), wantDraft: 1, wantUUID: "draft-uuid",
		},
		{
			name: "draft with a file uploads it", ctx: createSessionCtx(7),
			req: draft(), files: 1, wantDraft: 1, wantUploads: 1, wantUUID: "draft-uuid",
		},
		{
			name: "submit succeeds and returns uuid and number", ctx: createSessionCtx(7),
			req: validSubmitRequest(), files: 1, wantSubmit: 1, wantUploads: 1, wantUUID: "sub-uuid", wantNo: "DEV-1",
		},
		{
			name: "submit without a drawing is rejected before upload", ctx: createSessionCtx(7),
			req: noDrawing(), wantErr: true, wantStatus: 400, wantMsg: commonConstants.DEVIATION_FIELD_DRAWING,
		},
		{
			name: "submit with missing part and serial is left to the repo, which returns 400", ctx: createSessionCtx(7),
			req: validSubmitRequest(), files: 1, repoErr: errors.ResponseBadRequestError("partNo: required"),
			wantErr: true, wantStatus: 400, wantSubmit: 1, wantUploads: 1, wantCleanups: 1,
		},
		{
			name: "submit with no CFT returns the repo 400 and cleans up", ctx: createSessionCtx(7),
			req: validSubmitRequest(), files: 1, repoErr: errors.ResponseBadRequestError("no CFT members"),
			wantErr: true, wantStatus: 400, wantSubmit: 1, wantUploads: 1, wantCleanups: 1,
		},
		{
			name: "repo error cleans up every uploaded object", ctx: createSessionCtx(7),
			req: draft(), files: 2, repoErr: errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR),
			wantErr: true, wantStatus: 500, wantDraft: 1, wantUploads: 2, wantCleanups: 2,
		},
		{
			name: "unresolved uuid returns the repo 400", ctx: createSessionCtx(7),
			req: draft(), repoErr: errors.ResponseBadRequestError("plant not found"),
			wantErr: true, wantStatus: 400, wantDraft: 1,
		},
		{
			name: "no session returns 401 and touches nothing", ctx: context.Background(),
			req: draft(), files: 1, wantErr: true, wantStatus: 401,
		},
		{
			name: "session with zero user id returns 401", ctx: createSessionCtx(0),
			req: draft(), wantErr: true, wantStatus: 401,
		},
		{
			name: "invalid status returns 400", ctx: createSessionCtx(7),
			req: entity.DeviationRequest{Status: "BOGUS"}, wantErr: true, wantStatus: 400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeCreateRepo{draftID: "draft-uuid", submitRes: entity.DeviationSubmission{UUID: "sub-uuid", DeviationRequestNo: "DEV-1"}, err: tt.repoErr}
			storage := &fakeBaselineStorage{}
			// A nil communication service proves that create sends no email.
			svc, _ := NewDeviationRequestServiceImpl(repo, nil, storage, fakeBaselineBuckets{}, DeviationAttachmentLimits{
				MaxAttachments:      5,
				MaxFileSizeBytes:    1 << 20,
				AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
			}, &Config{}, nil, nil)
			files := make([]entity.AttachmentInput, 0, tt.files)
			for i := 0; i < tt.files; i++ {
				files = append(files, baselinePDF())
			}
			got, errResp := svc.CreateDeviationRequest(tt.ctx, tt.req, files)
			if (errResp != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", errResp, tt.wantErr)
			}
			if errResp != nil {
				if errResp.StatusCode() != tt.wantStatus {
					t.Errorf("status = %d, want %d", errResp.StatusCode(), tt.wantStatus)
				}
				if tt.wantMsg != "" && !strings.Contains(errResp.Error(), tt.wantMsg) {
					t.Errorf("message %q does not mention %q", errResp.Error(), tt.wantMsg)
				}
				if got.UUID != "" {
					t.Errorf("result should be empty on error, got %+v", got)
				}
			} else {
				if got.UUID != tt.wantUUID || got.DeviationRequestNo != tt.wantNo {
					t.Errorf("result = %+v, want uuid %q no %q", got, tt.wantUUID, tt.wantNo)
				}
				if repo.gotUserID != 7 {
					t.Errorf("repo user id = %d, want the session user 7", repo.gotUserID)
				}
				if len(repo.gotAtts) != tt.files {
					t.Errorf("attachment rows = %d, want %d", len(repo.gotAtts), tt.files)
				}
			}
			if repo.draftCalls != tt.wantDraft || repo.submitCalls != tt.wantSubmit {
				t.Errorf("repo calls draft=%d submit=%d, want %d and %d", repo.draftCalls, repo.submitCalls, tt.wantDraft, tt.wantSubmit)
			}
			if len(storage.uploaded) != tt.wantUploads {
				t.Errorf("uploads = %d, want %d", len(storage.uploaded), tt.wantUploads)
			}
			if len(storage.deleted) != tt.wantCleanups {
				t.Errorf("cleanups = %d, want %d", len(storage.deleted), tt.wantCleanups)
			}
			if tt.wantCleanups > 0 && strings.Join(storage.deleted, ",") != strings.Join(storage.uploaded, ",") {
				t.Errorf("cleaned keys %v differ from uploaded keys %v", storage.deleted, storage.uploaded)
			}
		})
	}
}
