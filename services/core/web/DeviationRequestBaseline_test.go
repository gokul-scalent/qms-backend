package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
	coreService "github.com/scalent.io/qms-backend/services/core/service"
)

const (
	devBaselinePath  = "/qms-core/deviation-request/:id"
	devBaselineURL   = "/qms-core/deviation-request/3f2b8c1e-5d4a-4e7b-9a10-1c2d3e4f5a6b"
	devBaselineUUID1 = "3f2b8c1e-5d4a-4e7b-9a10-1c2d3e4f5a6b"
)

// fakeDevBaselineService is a hand-written fake of service.DeviationRequestService.
// Only the PATCH method is programmable; the others return zero values.
type fakeDevBaselineService struct {
	patchFn func(ctx context.Context, id string, patch entity.DeviationRequestPatch, files []entity.AttachmentInput, deletes []string) errors.Response
	calls   int
	gotID   string
	gotP    entity.DeviationRequestPatch
	gotFile []string // file names with their attachment type, as "name|type"
	gotDel  []string
	gotBody []string // file contents
}

func (f *fakeDevBaselineService) PartialUpdateDeviationRequestWithAttachments(ctx context.Context, id string, patch entity.DeviationRequestPatch, files []entity.AttachmentInput, deletes []string, submit bool) (entity.DeviationSubmission, errors.Response) {
	f.calls++
	f.gotID, f.gotP, f.gotDel = id, patch, deletes
	for _, in := range files {
		f.gotFile = append(f.gotFile, in.FileName+"|"+in.AttachmentType)
		b, _ := io.ReadAll(in.Body)
		f.gotBody = append(f.gotBody, string(b))
	}
	if f.patchFn != nil {
		return entity.DeviationSubmission{}, f.patchFn(ctx, id, patch, files, deletes)
	}
	return entity.DeviationSubmission{}, nil
}

func (f *fakeDevBaselineService) CreateDeviationRequest(context.Context, entity.DeviationRequest, []entity.AttachmentInput) (entity.DeviationSubmission, errors.Response) {
	return entity.DeviationSubmission{}, nil
}

func (f *fakeDevBaselineService) PartialUpdateDeviationRequest(context.Context, entity.DeviationRequest) errors.Response {
	return nil
}

func (f *fakeDevBaselineService) DeleteDeviationRequest(context.Context, string) errors.Response {
	return nil
}

func (f *fakeDevBaselineService) GetDeviationRequestbyUUID(context.Context, string) (entity.DeviationDetail, errors.Response) {
	return entity.DeviationDetail{}, nil
}

func (f *fakeDevBaselineService) DownloadDeviationAttachment(context.Context, string, string) (entity.FileDownload, errors.Response) {
	return entity.FileDownload{}, nil
}

func (f *fakeDevBaselineService) ListDeviationRequest(context.Context, *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	return 0, nil, nil
}

func newDevBaselineRouter(svc *fakeDevBaselineService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{
		DeviationRequestService: svc,
		DeviationAttachmentLimits: coreService.DeviationAttachmentLimits{
			MaxAttachments:   3,
			MaxFileSizeBytes: 1 << 20,
		},
	}}
	r := gin.New()
	r.PATCH(devBaselinePath, h.PartialUpdateDeviationRequestHandler)
	return r
}

func doDevBaseline(r *gin.Engine, url, contentType string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, url, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type devBaselinePart struct {
	field, filename, value string
}

// buildDevBaselineMultipart creates a form; parts with a filename become file parts.
func buildDevBaselineMultipart(t *testing.T, parts []devBaselinePart) (*bytes.Buffer, string) {
	t.Helper()
	buf := &bytes.Buffer{}
	mw := multipart.NewWriter(buf)
	for _, p := range parts {
		if p.filename != "" {
			fw, err := mw.CreateFormFile(p.field, p.filename)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = fw.Write([]byte(p.value))
			continue
		}
		if err := mw.WriteField(p.field, p.value); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf, mw.FormDataContentType()
}

type devBaselineEnvelope struct {
	Code    int             `json:"code"`
	Status  string          `json:"status"`
	Message json.RawMessage `json:"message"`
}

func assertDevBaselineEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantCode int, wantStatus string) {
	t.Helper()
	if w.Code != wantCode {
		t.Fatalf("http status = %d, want %d; body=%s", w.Code, wantCode, w.Body.String())
	}
	var env devBaselineEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("body is not the JSON envelope: %v; body=%s", err, w.Body.String())
	}
	if env.Code != wantCode || env.Status != wantStatus {
		t.Fatalf("envelope code/status = %d/%s, want %d/%s", env.Code, env.Status, wantCode, wantStatus)
	}
	if len(env.Message) == 0 {
		t.Fatal("envelope message is missing")
	}
}

func TestDeviationRequestHandler_PartialUpdate_JSON_Success(t *testing.T) {
	svc := &fakeDevBaselineService{}
	r := newDevBaselineRouter(svc)

	w := doDevBaseline(r, devBaselineURL, "application/json", strings.NewReader(`{"description":"updated text"}`))

	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
	if svc.calls != 1 || svc.gotID != devBaselineUUID1 {
		t.Fatalf("service calls=%d id=%s, want 1 call with id %s", svc.calls, svc.gotID, devBaselineUUID1)
	}
	if svc.gotP.Description == nil || *svc.gotP.Description != "updated text" {
		t.Fatalf("description not passed through: %+v", svc.gotP.Description)
	}
	if len(svc.gotFile) != 0 || len(svc.gotDel) != 0 {
		t.Fatalf("JSON PATCH must carry no files or deletes, got %v %v", svc.gotFile, svc.gotDel)
	}
}

func TestDeviationRequestHandler_PartialUpdate_Multipart_Success(t *testing.T) {
	svc := &fakeDevBaselineService{}
	r := newDevBaselineRouter(svc)
	body, ct := buildDevBaselineMultipart(t, []devBaselinePart{
		{field: "data", value: `{"description":"with files"}`},
		{field: "attachments", filename: "a.txt", value: "hello"},
		{field: "attachmentTypes", value: "EVIDENCE"},
		{field: "deleteAttachmentUuids", value: strings.ToUpper(devBaselineUUID1)},
		{field: "deleteAttachmentUuids", value: devBaselineUUID1},
	})

	w := doDevBaseline(r, devBaselineURL, ct, body)

	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
	if svc.calls != 1 {
		t.Fatalf("service calls = %d, want 1", svc.calls)
	}
	if svc.gotP.Description == nil || *svc.gotP.Description != "with files" {
		t.Fatalf("description not passed through: %+v", svc.gotP.Description)
	}
	if len(svc.gotFile) != 1 || svc.gotFile[0] != "a.txt|EVIDENCE" || svc.gotBody[0] != "hello" {
		t.Fatalf("files = %v bodies = %v", svc.gotFile, svc.gotBody)
	}
	// Duplicate UUIDs (any case) collapse to one canonical lowercase value.
	if len(svc.gotDel) != 1 || svc.gotDel[0] != devBaselineUUID1 {
		t.Fatalf("deletes = %v, want [%s]", svc.gotDel, devBaselineUUID1)
	}
}

func TestDeviationRequestHandler_PartialUpdate_BadRequests(t *testing.T) {
	multipartCase := func(parts ...devBaselinePart) func(t *testing.T) (io.Reader, string) {
		return func(t *testing.T) (io.Reader, string) {
			b, ct := buildDevBaselineMultipart(t, parts)
			return b, ct
		}
	}
	jsonCase := func(s string) func(t *testing.T) (io.Reader, string) {
		return func(t *testing.T) (io.Reader, string) { return strings.NewReader(s), "application/json" }
	}
	tests := []struct {
		name string
		url  string
		body func(t *testing.T) (io.Reader, string)
	}{
		{"invalid JSON", devBaselineURL, jsonCase(`{"description":`)},
		{"non-uuid id", "/qms-core/deviation-request/42", jsonCase(`{"description":"x"}`)},
		{"status not allowed", devBaselineURL, jsonCase(`{"status":"CLOSED"}`)},
		{"non-uuid plant", devBaselineURL, jsonCase(`{"plantUuid":"42"}`)},
		{"multipart invalid data JSON", devBaselineURL, multipartCase(devBaselinePart{field: "data", value: `{bad`})},
		{"multipart unknown field in data", devBaselineURL, multipartCase(devBaselinePart{field: "data", value: `{"nope":1}`})},
		{"multipart bad delete uuid", devBaselineURL, multipartCase(devBaselinePart{field: "deleteAttachmentUuids", value: "not-a-uuid"})},
		{"multipart type count mismatch", devBaselineURL, multipartCase(
			devBaselinePart{field: "attachments", filename: "a.txt", value: "x"})},
		{"multipart invalid attachment type", devBaselineURL, multipartCase(
			devBaselinePart{field: "attachments", filename: "a.txt", value: "x"},
			devBaselinePart{field: "attachmentTypes", value: "bad;type"})},
		{"multipart malformed body", devBaselineURL, func(t *testing.T) (io.Reader, string) {
			return strings.NewReader("garbage"), "multipart/form-data; boundary=xyz"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevBaselineService{}
			r := newDevBaselineRouter(svc)
			body, ct := tt.body(t)

			w := doDevBaseline(r, tt.url, ct, body)

			assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
			if svc.calls != 0 {
				t.Fatalf("service must not be called on a bad request, calls=%d", svc.calls)
			}
		})
	}
}

func TestDeviationRequestHandler_PartialUpdate_UnsupportedContentType(t *testing.T) {
	svc := &fakeDevBaselineService{}
	r := newDevBaselineRouter(svc)

	w := doDevBaseline(r, devBaselineURL, "text/plain", strings.NewReader("x"))

	assertDevBaselineEnvelope(t, w, http.StatusUnsupportedMediaType, "FAILED")
	if svc.calls != 0 {
		t.Fatalf("service calls = %d, want 0", svc.calls)
	}
}

func TestDeviationRequestHandler_PartialUpdate_ServiceErrors_NoInternalsLeaked(t *testing.T) {
	tests := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"not found", errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR), http.StatusNotFound},
		{"conflict", errors.ResponseConflictError("already exists"), http.StatusConflict},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevBaselineService{patchFn: func(context.Context, string, entity.DeviationRequestPatch, []entity.AttachmentInput, []string) errors.Response {
				return tt.err
			}}
			r := newDevBaselineRouter(svc)

			w := doDevBaseline(r, devBaselineURL, "application/json", strings.NewReader(`{"description":"x"}`))

			assertDevBaselineEnvelope(t, w, tt.wantCode, "FAILED")
			assertNoDevBaselineInternals(t, w.Body.String())
		})
	}
}

func TestDeviationRequestHandler_PartialUpdate_ErrorBodiesHaveNoSQL(t *testing.T) {
	svc := &fakeDevBaselineService{}
	r := newDevBaselineRouter(svc)
	bodies := []struct {
		name, url, ct, body string
	}{
		{"invalid JSON", devBaselineURL, "application/json", `{"description":`},
		{"bad id", "/qms-core/deviation-request/abc", "application/json", `{}`},
		{"bad uuid", devBaselineURL, "", ""},
	}
	for _, b := range bodies {
		t.Run(b.name, func(t *testing.T) {
			ct, body := b.ct, io.Reader(strings.NewReader(b.body))
			if b.name == "bad uuid" {
				buf, mct := buildDevBaselineMultipart(t, []devBaselinePart{{field: "deleteAttachmentUuids", value: "' OR 1=1 --"}})
				ct, body = mct, buf
			}
			w := doDevBaseline(r, b.url, ct, body)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", w.Code, w.Body.String())
			}
			assertNoDevBaselineInternals(t, w.Body.String())
		})
	}
}

func assertNoDevBaselineInternals(t *testing.T, body string) {
	t.Helper()
	lower := strings.ToLower(body)
	for _, bad := range []string{"select ", "insert ", "update deviation", "sql", "mysql", "driver", "goroutine", ".go:", "or 1=1"} {
		if strings.Contains(lower, bad) {
			t.Fatalf("response leaks %q: %s", bad, body)
		}
	}
}
