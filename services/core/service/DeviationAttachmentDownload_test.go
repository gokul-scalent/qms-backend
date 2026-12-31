package service

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

type fakeDownloadRepo struct {
	DeviationRequestRepo
	row       entity.DeviationAttachment
	err       errors.Response
	calls     int
	gotUser   int
	gotReq    string
	gotAttach string
}

func (f *fakeDownloadRepo) GetActiveAttachmentForDownload(_ context.Context, userID int, reqUUID, attUUID string) (entity.DeviationAttachment, errors.Response) {
	f.calls++
	f.gotUser, f.gotReq, f.gotAttach = userID, reqUUID, attUUID
	return f.row, f.err
}

type fakeDownloadStorage struct {
	FileStorage
	data   []byte
	name   string
	err    errors.Response
	gotKey string
}

func (f *fakeDownloadStorage) DownloadFile(_ context.Context, _, key string) (entity.FileDownload, errors.Response) {
	f.gotKey = key
	if f.err != nil {
		return entity.FileDownload{}, f.err
	}
	return entity.FileDownload{Body: io.NopCloser(bytes.NewReader(f.data)), FileName: f.name}, nil
}

func TestDeviationRequestServiceImpl_DownloadDeviationAttachment(t *testing.T) {
	pdf := []byte("%PDF-1.4 test content")
	row := entity.DeviationAttachment{UUID: "att-1", FilePath: "deviation/secret/key.pdf"}
	limits := DeviationAttachmentLimits{MaxFileSizeBytes: 1024}

	tests := []struct {
		name       string
		ctx        context.Context
		repo       *fakeDownloadRepo
		storage    *fakeDownloadStorage
		wantStatus int // 0 means success
		wantRepo   int
	}{
		{"no session", context.Background(), &fakeDownloadRepo{}, &fakeDownloadStorage{}, 401, 0},
		{"not visible or missing", createSessionCtx(7), &fakeDownloadRepo{err: errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)}, &fakeDownloadStorage{}, 404, 1},
		{"storage error is generic 500", createSessionCtx(7), &fakeDownloadRepo{row: row}, &fakeDownloadStorage{err: errors.ResponseInternalServerError("bucket test-bucket key deviation/secret/key.pdf")}, 500, 1},
		{"success", createSessionCtx(7), &fakeDownloadRepo{row: row}, &fakeDownloadStorage{data: pdf, name: "a.pdf"}, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := NewDeviationRequestServiceImpl(tt.repo, nil, tt.storage, fakeBaselineBuckets{}, limits, &Config{}, nil, nil)
			got, errResp := svc.DownloadDeviationAttachment(tt.ctx, "req-1", "att-1")
			if tt.repo.calls != tt.wantRepo {
				t.Errorf("repo calls = %d, want %d", tt.repo.calls, tt.wantRepo)
			}
			if tt.wantStatus != 0 {
				if errResp == nil || errResp.StatusCode() != tt.wantStatus {
					t.Fatalf("got %v, want status %d", errResp, tt.wantStatus)
				}
				if strings.Contains(errResp.Error(), "secret") || strings.Contains(errResp.Error(), "test-bucket") {
					t.Errorf("error leaks storage details: %q", errResp.Error())
				}
				return
			}
			if errResp != nil {
				t.Fatalf("unexpected error %v", errResp)
			}
			defer got.Body.Close()
			body, _ := io.ReadAll(got.Body)
			if !bytes.Equal(body, pdf) || got.ContentLength != int64(len(pdf)) {
				t.Errorf("body/length mismatch: %q, %d", body, got.ContentLength)
			}
			if got.ContentType != "application/pdf" || got.FileName != "a.pdf" {
				t.Errorf("content type %q, file name %q", got.ContentType, got.FileName)
			}
			if tt.repo.gotUser != 7 || tt.repo.gotReq != "req-1" || tt.repo.gotAttach != "att-1" {
				t.Errorf("repo got user=%d req=%q att=%q", tt.repo.gotUser, tt.repo.gotReq, tt.repo.gotAttach)
			}
			if tt.storage.gotKey != row.FilePath {
				t.Errorf("storage key %q, want %q", tt.storage.gotKey, row.FilePath)
			}
		})
	}
}
