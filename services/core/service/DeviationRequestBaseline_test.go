package service

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

type fakeBaselineRequestRepo struct {
	DeviationRequestRepo
	// activeUUIDs is the set of attachment UUIDs the fake treats as belonging to the request.
	activeUUIDs map[string]struct{}
	err         errors.Response
	calls       int
	attachments []entity.DeviationAttachment
	deleted     []string
}

func (f *fakeBaselineRequestRepo) PartialUpdateDeviationRequestWithAttachments(_ context.Context, _ string, _ int, _ entity.DeviationRequestPatch, newAttachments []entity.DeviationAttachment, deleteUUIDs []string, _ bool) (entity.DeviationSubmission, errors.Response) {
	f.calls++
	if f.err != nil {
		return entity.DeviationSubmission{}, f.err
	}
	for _, u := range deleteUUIDs {
		if _, ok := f.activeUUIDs[u]; !ok {
			return entity.DeviationSubmission{}, errors.ResponseBadRequestError("attachment does not belong to the deviation request")
		}
	}
	f.attachments = newAttachments
	f.deleted = deleteUUIDs
	return entity.DeviationSubmission{}, nil
}

func (f *fakeBaselineRequestRepo) GetDeviationRequestByUUID(_ context.Context, u string) (entity.DeviationRequest, errors.Response) {
	return entity.DeviationRequest{ID: 1, UUID: u}, nil
}

type fakeBaselineAttachmentRepo struct {
	DeviationAttachmentRepo
	active []entity.DeviationAttachment
}

func (f *fakeBaselineAttachmentRepo) ListActiveByDeviationRequestID(context.Context, int) ([]entity.DeviationAttachment, errors.Response) {
	return f.active, nil
}

type fakeBaselineStorage struct {
	uploaded []string
	deleted  []string
}

func (f *fakeBaselineStorage) UploadFile(_ context.Context, _, key string, _ entity.FileUpload) errors.Response {
	f.uploaded = append(f.uploaded, key)
	return nil
}

func (f *fakeBaselineStorage) DownloadFile(context.Context, string, string) (entity.FileDownload, errors.Response) {
	return entity.FileDownload{}, nil
}

func (f *fakeBaselineStorage) DeleteFile(_ context.Context, _, key string) errors.Response {
	f.deleted = append(f.deleted, key)
	return nil
}

type fakeBaselineBuckets struct{}

func (fakeBaselineBuckets) DeviationBucket() (string, bool) { return "test-bucket", true }

func baselinePDF() entity.AttachmentInput {
	body := []byte("%PDF-1.4 test content")
	return entity.AttachmentInput{
		Body:           bytes.NewReader(body),
		Size:           int64(len(body)),
		FileName:       "a.pdf",
		AttachmentType: "DRAWING",
	}
}

func baselineActive(uuids ...string) []entity.DeviationAttachment {
	rows := make([]entity.DeviationAttachment, 0, len(uuids))
	for _, u := range uuids {
		rows = append(rows, entity.DeviationAttachment{UUID: u})
	}
	return rows
}

func TestDeviationRequestServiceImpl_PartialUpdateWithAttachments(t *testing.T) {
	tests := []struct {
		name         string
		active       []string
		repoActive   []string
		repoErr      errors.Response
		files        int
		deleteUUIDs  []string
		wantErr      bool
		wantStatus   int
		wantUploads  int
		wantCleanups int
		wantRepoCall int
		wantDeleted  int
		wantNewRows  int
	}{
		{
			name:         "no files and no uuids uploads nothing and still calls the repo",
			active:       []string{"u1"},
			repoActive:   []string{"u1"},
			wantRepoCall: 1,
		},
		{
			name:         "delete only with no files uploads nothing",
			active:       []string{"u1", "u2"},
			repoActive:   []string{"u1", "u2"},
			deleteUUIDs:  []string{"u1"},
			wantRepoCall: 1,
			wantDeleted:  1,
		},
		{
			name:         "foreign uuid is rejected, nothing deleted and nothing uploaded",
			active:       []string{"u1"},
			repoActive:   []string{"u1"},
			deleteUUIDs:  []string{"foreign"},
			wantErr:      true,
			wantStatus:   400,
			wantRepoCall: 1,
		},
		{
			name:         "files are uploaded and passed to the repo",
			active:       []string{"u1"},
			repoActive:   []string{"u1"},
			files:        2,
			wantUploads:  2,
			wantRepoCall: 1,
			wantNewRows:  2,
		},
		{
			name:         "repo error cleans up every uploaded key",
			active:       []string{"u1"},
			repoActive:   []string{"u1"},
			repoErr:      errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR),
			files:        2,
			wantErr:      true,
			wantStatus:   500,
			wantUploads:  2,
			wantCleanups: 2,
			wantRepoCall: 1,
		},
		{
			name:       "limit is exceeded when active plus new files is above the maximum",
			active:     []string{"u1", "u2", "u3"},
			repoActive: []string{"u1", "u2", "u3"},
			files:      1,
			wantErr:    true,
			wantStatus: 400,
		},
		{
			name:         "limit counts after deletions so a replacement fits",
			active:       []string{"u1", "u2", "u3"},
			repoActive:   []string{"u1", "u2", "u3"},
			files:        1,
			deleteUUIDs:  []string{"u1"},
			wantUploads:  1,
			wantRepoCall: 1,
			wantDeleted:  1,
			wantNewRows:  1,
		},
		{
			name:       "foreign uuid does not free a slot for the limit",
			active:     []string{"u1", "u2", "u3"},
			repoActive: []string{"u1", "u2", "u3"},
			files:      1,
			// "foreign" is not an active row, so remaining stays 3 and 3+1 exceeds the maximum of 3.
			deleteUUIDs: []string{"foreign"},
			wantErr:     true,
			wantStatus:  400,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqRepo := &fakeBaselineRequestRepo{activeUUIDs: map[string]struct{}{}, err: tt.repoErr}
			for _, u := range tt.repoActive {
				reqRepo.activeUUIDs[u] = struct{}{}
			}
			attRepo := &fakeBaselineAttachmentRepo{active: baselineActive(tt.active...)}
			storage := &fakeBaselineStorage{}
			svc, _ := NewDeviationRequestServiceImpl(reqRepo, attRepo, storage, fakeBaselineBuckets{}, DeviationAttachmentLimits{
				MaxAttachments:      3,
				MaxFileSizeBytes:    1 << 20,
				AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
			}, &Config{}, nil, nil)

			files := make([]entity.AttachmentInput, 0, tt.files)
			for i := 0; i < tt.files; i++ {
				files = append(files, baselinePDF())
			}

			_, errResp := svc.PartialUpdateDeviationRequestWithAttachments(createSessionCtx(7), "request-uuid", entity.DeviationRequestPatch{}, files, tt.deleteUUIDs, false)

			if (errResp != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", errResp, tt.wantErr)
			}
			if errResp != nil && errResp.StatusCode() != tt.wantStatus {
				t.Errorf("status = %d, want %d", errResp.StatusCode(), tt.wantStatus)
			}
			if reqRepo.calls != tt.wantRepoCall {
				t.Errorf("repo calls = %d, want %d", reqRepo.calls, tt.wantRepoCall)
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
			if len(reqRepo.deleted) != tt.wantDeleted {
				t.Errorf("deleted uuids = %d, want %d", len(reqRepo.deleted), tt.wantDeleted)
			}
			if len(reqRepo.attachments) != tt.wantNewRows {
				t.Errorf("new attachment rows = %d, want %d", len(reqRepo.attachments), tt.wantNewRows)
			}
			for _, a := range reqRepo.attachments {
				if !isValidDeviationObjectKey(a.FilePath) {
					t.Errorf("attachment file path %q is not a valid object key", a.FilePath)
				}
			}
		})
	}
}

func TestDeviationRequestServiceImpl_PartialUpdateWithAttachments_NoSession(t *testing.T) {
	reqRepo := &fakeBaselineRequestRepo{}
	svc, _ := NewDeviationRequestServiceImpl(reqRepo, &fakeBaselineAttachmentRepo{}, &fakeBaselineStorage{}, fakeBaselineBuckets{}, DeviationAttachmentLimits{}, &Config{}, nil, nil)

	_, errResp := svc.PartialUpdateDeviationRequestWithAttachments(context.Background(), "request-uuid", entity.DeviationRequestPatch{}, nil, nil, false)

	if errResp == nil || errResp.StatusCode() != 401 {
		t.Fatalf("error = %v, want 401", errResp)
	}
	if reqRepo.calls != 0 {
		t.Fatalf("repo calls = %d, want 0", reqRepo.calls)
	}
}
