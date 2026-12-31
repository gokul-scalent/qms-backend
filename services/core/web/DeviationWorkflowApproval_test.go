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
	"github.com/scalent.io/qms-backend/pkg/errors"
	coreService "github.com/scalent.io/qms-backend/services/core/service"
)

const (
	wfApprovalReqUUID = "11111111-1111-4111-8111-111111111111"
	wfApprovalBase    = "/qms-core/deviation-request/"
)

// wfApprovalFakeService overrides DecideApproval only. The embedded interface keeps the fake
// complete; calling any other method panics, which these tests never do.
type wfApprovalFakeService struct {
	coreService.DeviationWorkflowService
	err   errors.Response
	calls int

	gotReqUUID  string
	gotDecision entity.ApprovalDecision
	gotFiles    []entity.AttachmentInput
	gotFileData []string
}

func (f *wfApprovalFakeService) DecideApproval(_ context.Context, reqUUID string, d entity.ApprovalDecision, files []entity.AttachmentInput) errors.Response {
	f.calls++
	f.gotReqUUID, f.gotDecision, f.gotFiles = reqUUID, d, files
	f.gotFileData = nil
	for _, in := range files {
		b, _ := io.ReadAll(in.Body)
		f.gotFileData = append(f.gotFileData, string(b))
	}
	return f.err
}

func wfApprovalRouter(svc *wfApprovalFakeService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationWorkflowService: svc}}
	r := gin.New()
	r.Group(wfApprovalBase).PATCH(":id/approval", h.DecideApprovalHandler)
	return r
}

func wfApprovalDo(r *gin.Engine, id, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, wfApprovalBase+id+"/approval", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func wfApprovalMultipart(t *testing.T, data, fileName, fileBody, attType string) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("data", data); err != nil {
		t.Fatal(err)
	}
	fw, err := mw.CreateFormFile("attachments", fileName)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(fileBody))
	if err := mw.WriteField("attachmentTypes", attType); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return mw.FormDataContentType(), buf.String()
}

func wfApprovalEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantCode int) map[string]interface{} {
	t.Helper()
	if w.Code != wantCode {
		t.Fatalf("status = %d, want %d; body %s", w.Code, wantCode, w.Body.String())
	}
	var env map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	for _, k := range []string{"code", "status", "message"} {
		if _, ok := env[k]; !ok {
			t.Fatalf("envelope missing %q: %s", k, w.Body.String())
		}
	}
	wantStatus := "SUCCESS"
	if wantCode >= 400 {
		wantStatus = "FAILED"
	}
	if env["status"] != wantStatus {
		t.Fatalf("status field = %v, want %s", env["status"], wantStatus)
	}
	return env
}

func wfApprovalNoSQL(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	body := strings.ToLower(w.Body.String())
	for _, bad := range []string{"select ", "insert ", "update deviation", "sql", "mysql", "driver", "goroutine"} {
		if strings.Contains(body, bad) {
			t.Fatalf("response leaks %q: %s", bad, w.Body.String())
		}
	}
}

func TestWfApproval_Decide_Valid(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantAnswer string
		wantRemark string
	}{
		{"yes", `{"isRequestApproved":"YES","remark":" approved "}`, "YES", "approved"},
		{"no", `{"isRequestApproved":"NO","remark":"rejected","createdBy":99,"userId":5}`, "NO", "rejected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfApprovalFakeService{}
			w := wfApprovalDo(wfApprovalRouter(svc), wfApprovalReqUUID, "application/json", tt.body)
			env := wfApprovalEnvelope(t, w, http.StatusOK)
			if env["message"] != "approval decision recorded successfully" {
				t.Fatalf("message = %v", env["message"])
			}
			if svc.calls != 1 || svc.gotReqUUID != wfApprovalReqUUID ||
				svc.gotDecision.IsRequestApproved != tt.wantAnswer || svc.gotDecision.Remark != tt.wantRemark {
				t.Fatalf("service got %+v uuid=%s calls=%d", svc.gotDecision, svc.gotReqUUID, svc.calls)
			}
		})
	}
}

func TestWfApproval_Decide_Multipart(t *testing.T) {
	svc := &wfApprovalFakeService{}
	ct, body := wfApprovalMultipart(t, `{"isRequestApproved":"YES","remark":"ok"}`, "a.pdf", "approval-bytes", "APPROVAL")
	w := wfApprovalDo(wfApprovalRouter(svc), wfApprovalReqUUID, ct, body)
	wfApprovalEnvelope(t, w, http.StatusOK)
	if len(svc.gotFiles) != 1 || svc.gotFileData[0] != "approval-bytes" ||
		svc.gotFiles[0].FileName != "a.pdf" || svc.gotFiles[0].AttachmentType != "APPROVAL" ||
		svc.gotDecision.IsRequestApproved != "YES" {
		t.Fatalf("unexpected files %+v data %v decision %+v", svc.gotFiles, svc.gotFileData, svc.gotDecision)
	}
}

func TestWfApproval_Decide_BadInput(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		ct       string
		body     string
		wantCode int
	}{
		{"invalid json", wfApprovalReqUUID, "application/json", `{"isRequestApproved":`, http.StatusBadRequest},
		{"invalid enum", wfApprovalReqUUID, "application/json", `{"isRequestApproved":"MAYBE","remark":"r"}`, http.StatusBadRequest},
		{"lowercase enum", wfApprovalReqUUID, "application/json", `{"isRequestApproved":"yes","remark":"r"}`, http.StatusBadRequest},
		{"missing decision", wfApprovalReqUUID, "application/json", `{"remark":"r"}`, http.StatusBadRequest},
		{"missing remark yes", wfApprovalReqUUID, "application/json", `{"isRequestApproved":"YES"}`, http.StatusBadRequest},
		{"missing remark no", wfApprovalReqUUID, "application/json", `{"isRequestApproved":"NO"}`, http.StatusBadRequest},
		{"remark too long", wfApprovalReqUUID, "application/json", `{"isRequestApproved":"YES","remark":"` + strings.Repeat("a", 2001) + `"}`, http.StatusBadRequest},
		{"bad uuid", "not-a-uuid", "application/json", `{"isRequestApproved":"YES","remark":"r"}`, http.StatusBadRequest},
		{"unsupported content type", wfApprovalReqUUID, "text/plain", `x`, http.StatusUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfApprovalFakeService{}
			w := wfApprovalDo(wfApprovalRouter(svc), tt.id, tt.ct, tt.body)
			wfApprovalEnvelope(t, w, tt.wantCode)
			wfApprovalNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfApproval_Decide_ServiceErrorPassthrough(t *testing.T) {
	tests := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"forbidden", errors.ResponseForbiddenRequestError("you are not assigned to approve this deviation request"), http.StatusForbidden},
		{"not found", errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR), http.StatusNotFound},
		{"conflict", errors.ResponseConflictError("request is not awaiting approval"), http.StatusConflict},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfApprovalFakeService{err: tt.err}
			w := wfApprovalDo(wfApprovalRouter(svc), wfApprovalReqUUID, "application/json", `{"isRequestApproved":"YES","remark":"ok"}`)
			env := wfApprovalEnvelope(t, w, tt.wantCode)
			if env["message"] != tt.err.Error() {
				t.Fatalf("message = %v, want %q", env["message"], tt.err.Error())
			}
			wfApprovalNoSQL(t, w)
		})
	}
}
