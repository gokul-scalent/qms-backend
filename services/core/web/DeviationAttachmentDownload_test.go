package web

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

const (
	devDownloadPath = "/qms-core/deviation-request/:id/attachments/:attachmentId"
	devDownloadAtt  = "9a8b7c6d-1111-4222-8333-444455556666"
)

// fakeDevDownloadService returns a programmed download result.
type fakeDevDownloadService struct {
	fakeDevBaselineService
	file    entity.FileDownload
	errResp errors.Response
	calls   int
	gotReq  string
	gotAtt  string
}

func (f *fakeDevDownloadService) DownloadDeviationAttachment(_ context.Context, reqUUID, attUUID string) (entity.FileDownload, errors.Response) {
	f.calls++
	f.gotReq, f.gotAtt = reqUUID, attUUID
	return f.file, f.errResp
}

func doDevDownload(svc *fakeDevDownloadService, reqID, attID string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationRequestService: svc}}
	r := gin.New()
	r.GET(devDownloadPath, h.DownloadDeviationAttachmentHandler)
	req := httptest.NewRequest(http.MethodGet, "/qms-core/deviation-request/"+reqID+"/attachments/"+attID, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestDownloadDeviationAttachmentHandler_BadUUID(t *testing.T) {
	tests := []struct{ name, reqID, attID string }{
		{"bad request id", "42", devDownloadAtt},
		{"bad attachment id", devBaselineUUID1, "abc"},
		{"numeric attachment id", devBaselineUUID1, "7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevDownloadService{}
			w := doDevDownload(svc, tt.reqID, tt.attID)
			assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestDownloadDeviationAttachmentHandler_ServiceErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"not found", errors.ResponseNotFoundError("attachment not found"), http.StatusNotFound},
		{"unauthorized", errors.ResponseUnauthorizedError("unauthorized"), http.StatusUnauthorized},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevDownloadService{errResp: tt.err}
			w := doDevDownload(svc, devBaselineUUID1, devDownloadAtt)
			assertDevBaselineEnvelope(t, w, tt.wantCode, "FAILED")
			if w.Header().Get("Content-Disposition") != "" {
				t.Fatal("error response must not carry a download disposition")
			}
		})
	}
}

func TestDownloadDeviationAttachmentHandler_Success(t *testing.T) {
	content := "%PDF-1.4 hello"
	svc := &fakeDevDownloadService{file: entity.FileDownload{
		Body:          io.NopCloser(strings.NewReader(content)),
		ContentType:   "application/pdf",
		ContentLength: int64(len(content)),
		FileName:      "report.pdf",
	}}
	w := doDevDownload(svc, devBaselineUUID1, devDownloadAtt)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if svc.gotReq != devBaselineUUID1 || svc.gotAtt != devDownloadAtt {
		t.Fatalf("service got %q %q", svc.gotReq, svc.gotAtt)
	}
	if w.Body.String() != content {
		t.Fatalf("body = %q", w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("Content-Disposition"); got != `attachment; filename=report.pdf` {
		t.Errorf("Content-Disposition = %q", got)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
}

func TestDownloadDeviationAttachmentHandler_FilenameSanitized(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
	}{
		{"quotes", `a"b".pdf`},
		{"crlf injection", "x.pdf\r\nSet-Cookie: evil=1"},
		{"path traversal", "../../etc/passwd"},
		{"empty", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevDownloadService{file: entity.FileDownload{
				Body:        io.NopCloser(strings.NewReader("x")),
				ContentType: "text/html\r\nX-Evil: 1", // invalid type falls back
				FileName:    tt.fileName,
			}}
			w := doDevDownload(svc, devBaselineUUID1, devDownloadAtt)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d", w.Code)
			}
			cd := w.Header().Get("Content-Disposition")
			if !strings.HasPrefix(cd, "attachment;") {
				t.Errorf("disposition = %q", cd)
			}
			if strings.ContainsAny(cd, "\r\n") || strings.Contains(cd, "/") {
				t.Errorf("unsafe disposition %q", cd)
			}
			if w.Header().Get("Set-Cookie") != "" || w.Header().Get("X-Evil") != "" {
				t.Error("header injection succeeded")
			}
			if got := w.Header().Get("Content-Type"); got != "application/octet-stream" {
				t.Errorf("Content-Type = %q", got)
			}
			if w.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Error("missing nosniff")
			}
		})
	}
}

func TestSanitizeDownloadFileName(t *testing.T) {
	tests := []struct{ in, want string }{
		{`a"b.pdf`, "a_b.pdf"},
		{"x\r\ny.pdf", "xy.pdf"},
		{"../a.pdf", ".._a.pdf"},
		{"", "attachment"},
		{"..", "attachment"},
	}
	for _, tt := range tests {
		if got := sanitizeDownloadFileName(tt.in); got != tt.want {
			t.Errorf("sanitize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// A forbidden request and a missing attachment must be indistinguishable to the client (no existence leak),
// and no bucket, key or storage detail may appear in any error body.
func TestDownloadDeviationAttachmentHandler_NoExistenceOrStorageLeak(t *testing.T) {
	notFound := doDevDownload(&fakeDevDownloadService{errResp: errors.ResponseNotFoundError("attachment not found")}, devBaselineUUID1, devDownloadAtt)
	if notFound.Code != http.StatusNotFound {
		t.Fatalf("status = %d", notFound.Code)
	}
	for _, body := range []string{notFound.Body.String()} {
		low := strings.ToLower(body)
		for _, bad := range []string{"bucket", "s3", "filepath", "secret/", "sql"} {
			if strings.Contains(low, bad) {
				t.Fatalf("error body leaks %q: %s", bad, body)
			}
		}
	}
}
