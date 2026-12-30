package service

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

const testDeviationBucket = "test-deviation-bucket"

// pdfBytes returns a small buffer that http.DetectContentType reports as application/pdf.
func pdfBytes(extra int) []byte {
	return append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("a"), extra)...)
}

// pngBytes returns a buffer detected as image/png.
func pngBytes(extra int) []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("b"), extra)...)
}

// textBytes returns a buffer detected as text/plain; charset=utf-8.
func textBytes(n int) []byte {
	return bytes.Repeat([]byte("t"), n)
}

// exeBytes returns a buffer that is not in the allow-list (application/octet-stream).
func exeBytes(n int) []byte {
	return append([]byte{0x00, 0x01, 0x02, 0x03}, bytes.Repeat([]byte{0x00}, n)...)
}

// newTestAttachment builds an AttachmentInput over the given bytes.
func newTestAttachment(name, attType string, data []byte) entity.AttachmentInput {
	return entity.AttachmentInput{
		Body:           bytes.NewReader(data),
		Size:           int64(len(data)),
		FileName:       name,
		AttachmentType: attType,
	}
}

func testDeviationLimits() DeviationAttachmentLimits {
	return DeviationAttachmentLimits{
		MaxAttachments:      DEFAULT_DEVIATION_MAX_ATTACHMENTS,
		MaxFileSizeBytes:    1024,
		AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
	}
}

func sessionContext(userID int) context.Context {
	return context.WithValue(context.Background(), falconContext.ContextKey(falconContext.SESSION_DATA), &entity.Session{UserID: userID})
}

// fakeDeviationRequestRepo implements DeviationRequestRepo and records calls.
type fakeDeviationRequestRepo struct {
	mu sync.Mutex

	createCalls          int
	withAttachmentsCalls int
	gotRequest           entity.DeviationRequest
	gotAttachments       []entity.DeviationAttachment
	createErr            errors.Response
	withAttachmentsErr   errors.Response
	newID                int

	getFn func(ctx context.Context, id int) (entity.DeviationRequest, errors.Response)
}

func (f *fakeDeviationRequestRepo) CreateDeviationRequest(ctx context.Context, r entity.DeviationRequest) (int, errors.Response) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.createCalls++
	f.gotRequest = r
	if f.createErr != nil {
		return 0, f.createErr
	}
	return f.newID, nil
}

func (f *fakeDeviationRequestRepo) CreateDeviationRequestWithAttachments(ctx context.Context, r entity.DeviationRequest, atts []entity.DeviationAttachment) (int, errors.Response) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.withAttachmentsCalls++
	f.gotRequest = r
	f.gotAttachments = append([]entity.DeviationAttachment(nil), atts...)
	if f.withAttachmentsErr != nil {
		return 0, f.withAttachmentsErr
	}
	return f.newID, nil
}

func (f *fakeDeviationRequestRepo) PartialUpdateDeviationRequest(ctx context.Context, r entity.DeviationRequest) errors.Response {
	return nil
}

func (f *fakeDeviationRequestRepo) DeleteDeviationRequest(ctx context.Context, id int) errors.Response {
	return nil
}

func (f *fakeDeviationRequestRepo) GetDeviationRequestbyID(ctx context.Context, id int) (entity.DeviationRequest, errors.Response) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return entity.DeviationRequest{ID: id}, nil
}

func (f *fakeDeviationRequestRepo) ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationRequest, errors.Response) {
	return 0, nil, nil
}

func (f *fakeDeviationRequestRepo) GetDeviationRequestDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationRequest, errors.Response) {
	return nil, nil
}

// fakeDeviationAttachmentRepo implements DeviationAttachmentRepo.
type fakeDeviationAttachmentRepo struct {
	rows         []entity.DeviationAttachment
	listErr      errors.Response
	listCalls    int
	gotRequestID int
}

func (f *fakeDeviationAttachmentRepo) CreateDeviationAttachment(ctx context.Context, a entity.DeviationAttachment) (int, errors.Response) {
	return 0, nil
}

func (f *fakeDeviationAttachmentRepo) GetDeviationAttachmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationAttachment, errors.Response) {
	return nil, nil
}

func (f *fakeDeviationAttachmentRepo) ListActiveByDeviationRequestID(ctx context.Context, id int) ([]entity.DeviationAttachment, errors.Response) {
	f.listCalls++
	f.gotRequestID = id
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.rows, nil
}

// uploadRecord is one recorded UploadFile call. Content is the full body read by the fake.
type uploadRecord struct {
	Bucket  string
	Key     string
	Upload  entity.FileUpload
	Content []byte
}

// deleteRecord is one recorded DeleteFile call.
type deleteRecord struct {
	Bucket string
	Key    string
}

// fakeFileStorage implements FileStorage. It records calls and supports error
// injection: uploadErrAt fails the n-th upload (1-based), deleteErr fails every
// delete, and downloads are served from objects.
type fakeFileStorage struct {
	mu sync.Mutex

	uploads []uploadRecord
	deletes []deleteRecord
	objects map[string]fakeObject

	uploadErrAt int // 1-based index of the upload that fails; 0 means none
	uploadErr   errors.Response
	deleteErr   errors.Response
	downloadErr errors.Response

	downloads []deleteRecord
}

func newFakeFileStorage() *fakeFileStorage {
	return &fakeFileStorage{objects: map[string]fakeObject{}}
}

func (f *fakeFileStorage) UploadFile(ctx context.Context, bucket, key string, file entity.FileUpload) errors.Response {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := len(f.uploads) + 1
	if f.uploadErrAt != 0 && n == f.uploadErrAt {
		f.uploads = append(f.uploads, uploadRecord{Bucket: bucket, Key: key, Upload: file})
		if f.uploadErr != nil {
			return f.uploadErr
		}
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	var content []byte
	if file.Body != nil {
		content, _ = io.ReadAll(file.Body)
	}
	f.uploads = append(f.uploads, uploadRecord{Bucket: bucket, Key: key, Upload: file, Content: content})
	return nil
}

func (f *fakeFileStorage) DownloadFile(ctx context.Context, bucket, key string) (entity.FileDownload, errors.Response) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.downloads = append(f.downloads, deleteRecord{Bucket: bucket, Key: key})
	if f.downloadErr != nil {
		return entity.FileDownload{}, f.downloadErr
	}
	o, ok := f.objects[key]
	if !ok {
		return entity.FileDownload{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}
	return entity.FileDownload{
		Body:        io.NopCloser(bytes.NewReader(o.Data)),
		ContentType: o.ContentType,
		FileName:    o.FileName,
	}, nil
}

func (f *fakeFileStorage) DeleteFile(ctx context.Context, bucket, key string) errors.Response {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletes = append(f.deletes, deleteRecord{Bucket: bucket, Key: key})
	return f.deleteErr
}

// fakeBucketResolver implements BucketResolver.
type fakeBucketResolver struct {
	bucket string
	ok     bool
}

func (f fakeBucketResolver) DeviationBucket() (string, bool) { return f.bucket, f.ok }

// deviationTestEnv bundles the service under test and its fakes.
type deviationTestEnv struct {
	svc     *DeviationRequestServiceImpl
	repo    *fakeDeviationRequestRepo
	attRepo *fakeDeviationAttachmentRepo
	storage *fakeFileStorage
}

// newDeviationTestEnv builds the service through NewDeviationRequestServiceImpl.
func newDeviationTestEnv(t testing.TB, buckets BucketResolver, limits DeviationAttachmentLimits) *deviationTestEnv {
	t.Helper()
	repo := &fakeDeviationRequestRepo{newID: 42}
	attRepo := &fakeDeviationAttachmentRepo{}
	storage := newFakeFileStorage()
	svc, err := NewDeviationRequestServiceImpl(repo, attRepo, storage, buckets, limits)
	if err != nil {
		t.Fatalf("NewDeviationRequestServiceImpl: %v", err)
	}
	return &deviationTestEnv{svc: svc, repo: repo, attRepo: attRepo, storage: storage}
}

func devWantStatus(t testing.TB, got errors.Response, want int) {
	t.Helper()
	if want == 0 {
		if got != nil {
			t.Fatalf("expected nil error, got status %d: %v", got.StatusCode(), got.Error())
		}
		return
	}
	if got == nil {
		t.Fatalf("expected status %d, got nil error", want)
	}
	if got.StatusCode() != want {
		t.Fatalf("expected status %d, got %d (%s)", want, got.StatusCode(), got.Error())
	}
}

// fakeObject is a stored object served by fakeFileStorage.DownloadFile.
type fakeObject struct {
	Data        []byte
	ContentType string
	FileName    string
}
