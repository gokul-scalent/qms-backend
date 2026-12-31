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
	wfCapaReqUUID  = "11111111-1111-4111-8111-111111111111"
	wfCapaPlanUUID = "22222222-2222-4222-8222-222222222222"
	wfCapaUserUUID = "33333333-3333-4333-8333-333333333333"
	wfCapaDeptUUID = "44444444-4444-4444-8444-444444444444"
	wfCapaDelUUID  = "55555555-5555-4555-8555-555555555555"
	wfCapaBase     = "/qms-core/deviation-request/"
)

// wfCapaFakeService overrides the CAPA implementation and effectiveness methods. Calling any
// other method panics through the nil embedded interface, which these tests never do.
type wfCapaFakeService struct {
	coreService.DeviationWorkflowService
	err   errors.Response
	calls int

	gotReqUUID  string
	gotImpl     entity.CapaImplementation
	gotDelete   []string
	gotDecision entity.EffectivenessDecision
	gotFiles    []entity.AttachmentInput
	gotFileData []string
}

func (f *wfCapaFakeService) readFiles(files []entity.AttachmentInput) {
	f.gotFiles = files
	f.gotFileData = nil
	for _, in := range files {
		b, _ := io.ReadAll(in.Body)
		f.gotFileData = append(f.gotFileData, string(b))
	}
}

func (f *wfCapaFakeService) SaveCapaImplementation(_ context.Context, reqUUID string, in entity.CapaImplementation, files []entity.AttachmentInput, del []string) errors.Response {
	f.calls++
	f.gotReqUUID, f.gotImpl, f.gotDelete = reqUUID, in, del
	f.readFiles(files)
	return f.err
}

func (f *wfCapaFakeService) DecideEffectiveness(_ context.Context, reqUUID string, d entity.EffectivenessDecision, files []entity.AttachmentInput) errors.Response {
	f.calls++
	f.gotReqUUID, f.gotDecision = reqUUID, d
	f.readFiles(files)
	return f.err
}

func wfCapaRouter(svc *wfCapaFakeService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationWorkflowService: svc}}
	r := gin.New()
	g := r.Group(wfCapaBase)
	g.PATCH(":id/capa-implementation", h.SaveCapaImplementationHandler)
	g.PATCH(":id/effectiveness", h.DecideEffectivenessHandler)
	return r
}

func wfCapaDo(r *gin.Engine, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func wfCapaMultipart(t *testing.T, data, fileName, fileBody, attType string) (string, string) {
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

func wfCapaEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantCode int) map[string]interface{} {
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

func wfCapaNoSQL(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	body := strings.ToLower(w.Body.String())
	for _, bad := range []string{"select ", "insert ", "update deviation", "sql", "mysql", "driver", "goroutine"} {
		if strings.Contains(body, bad) {
			t.Fatalf("response leaks %q: %s", bad, w.Body.String())
		}
	}
}

func wfCapaUpdateJSON(planUUID, date, status string) string {
	return `{"planUuid":"` + planUUID + `","implementationDate":"` + date + `","remark":"done","status":"` + status + `"}`
}

func wfCapaNewPlanJSON() string {
	return `{"planType":"IMPLEMENT_CAPA_PLAN","rootCause":"rc","actionPlan":"ap","responsibleUserUuid":"` + wfCapaUserUUID +
		`","responsibleDepartmentUuid":"` + wfCapaDeptUUID + `","targetDate":"2030-01-31"}`
}

func wfCapaImplBody(updates, plans, deletes string) string {
	return `{"planUpdates":[` + updates + `],"implementationPlans":[` + plans + `],"deleteAttachmentUuids":[` + deletes + `]}`
}

func TestWfCapa_SaveImplementation_Valid(t *testing.T) {
	svc := &wfCapaFakeService{}
	body := wfCapaImplBody(wfCapaUpdateJSON(wfCapaPlanUUID, "2030-02-01", "COMPLETED"), wfCapaNewPlanJSON(), `"`+wfCapaDelUUID+`"`)
	w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/capa-implementation", "application/json", body)
	env := wfCapaEnvelope(t, w, http.StatusOK)
	if env["message"] != "capa implementation saved successfully" {
		t.Fatalf("message = %v", env["message"])
	}
	if svc.gotReqUUID != wfCapaReqUUID || len(svc.gotImpl.PlanUpdates) != 1 || len(svc.gotImpl.ImplementationPlans) != 1 ||
		len(svc.gotDelete) != 1 || svc.gotDelete[0] != wfCapaDelUUID {
		t.Fatalf("unexpected service input %+v delete=%v", svc.gotImpl, svc.gotDelete)
	}
	u := svc.gotImpl.PlanUpdates[0]
	if u.PlanUUID != wfCapaPlanUUID || u.Status == nil || *u.Status != "COMPLETED" ||
		u.ImplementationDate == nil || u.ImplementationDate.Format("2006-01-02") != "2030-02-01" {
		t.Fatalf("unexpected plan update %+v", u)
	}
}

func TestWfCapa_SaveImplementation_EmptyBodyIsAccepted(t *testing.T) {
	svc := &wfCapaFakeService{}
	w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/capa-implementation", "application/json", `{}`)
	wfCapaEnvelope(t, w, http.StatusOK)
	if svc.calls != 1 || len(svc.gotDelete) != 0 {
		t.Fatalf("calls=%d delete=%v", svc.calls, svc.gotDelete)
	}
}

func TestWfCapa_SaveImplementation_Multipart(t *testing.T) {
	svc := &wfCapaFakeService{}
	data := wfCapaImplBody(wfCapaUpdateJSON(wfCapaPlanUUID, "2030-02-01", "IN_PROGRESS"), "", "")
	ct, body := wfCapaMultipart(t, data, "capa.pdf", "capa-bytes", "CAPA")
	w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/capa-implementation", ct, body)
	wfCapaEnvelope(t, w, http.StatusOK)
	if len(svc.gotFiles) != 1 || svc.gotFileData[0] != "capa-bytes" || svc.gotFiles[0].FileName != "capa.pdf" || svc.gotFiles[0].AttachmentType != "CAPA" {
		t.Fatalf("unexpected files %+v data %v", svc.gotFiles, svc.gotFileData)
	}
	if len(svc.gotImpl.PlanUpdates) != 1 {
		t.Fatalf("plan updates not decoded: %+v", svc.gotImpl)
	}
}

func TestWfCapa_SaveImplementation_BadInput(t *testing.T) {
	tests := []struct {
		name     string
		reqID    string
		ct       string
		body     string
		wantCode int
	}{
		{"invalid json", wfCapaReqUUID, "application/json", `{"planUpdates":`, http.StatusBadRequest},
		{"bad request uuid", "nope", "application/json", `{}`, http.StatusBadRequest},
		{"bad plan uuid", wfCapaReqUUID, "application/json", wfCapaImplBody(wfCapaUpdateJSON("nope", "2030-02-01", "COMPLETED"), "", ""), http.StatusBadRequest},
		{"bad status enum", wfCapaReqUUID, "application/json", wfCapaImplBody(wfCapaUpdateJSON(wfCapaPlanUUID, "2030-02-01", "DONE"), "", ""), http.StatusBadRequest},
		{"bad date", wfCapaReqUUID, "application/json", wfCapaImplBody(wfCapaUpdateJSON(wfCapaPlanUUID, "01/02/2030", "COMPLETED"), "", ""), http.StatusBadRequest},
		{"bad delete uuid", wfCapaReqUUID, "application/json", wfCapaImplBody("", "", `"nope"`), http.StatusBadRequest},
		{"bad new plan date", wfCapaReqUUID, "application/json", wfCapaImplBody("", strings.Replace(wfCapaNewPlanJSON(), "2030-01-31", "31/01/2030", 1), ""), http.StatusBadRequest},
		{"unsupported content type", wfCapaReqUUID, "text/plain", `x`, http.StatusUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfCapaFakeService{}
			w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+tt.reqID+"/capa-implementation", tt.ct, tt.body)
			wfCapaEnvelope(t, w, tt.wantCode)
			wfCapaNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfCapa_SaveImplementation_MultipartBadData(t *testing.T) {
	tests := []struct{ name, data string }{
		{"invalid json", `{"planUpdates":`},
		{"bad plan uuid", wfCapaImplBody(wfCapaUpdateJSON("nope", "2030-02-01", "COMPLETED"), "", "")},
		{"bad delete uuid", wfCapaImplBody("", "", `"nope"`)},
		{"unknown field", `{"createdBy":9}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfCapaFakeService{}
			ct, body := wfCapaMultipart(t, tt.data, "capa.pdf", "x", "CAPA")
			w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/capa-implementation", ct, body)
			wfCapaEnvelope(t, w, http.StatusBadRequest)
			wfCapaNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfCapa_DecideEffectiveness_Valid(t *testing.T) {
	for _, v := range []string{"YES", "NO"} {
		t.Run(v, func(t *testing.T) {
			svc := &wfCapaFakeService{}
			body := `{"isCapaEffective":"` + v + `","remark":"  verified  ","createdBy":99}`
			w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/effectiveness", "application/json", body)
			env := wfCapaEnvelope(t, w, http.StatusOK)
			if env["message"] != "effectiveness decision recorded successfully" {
				t.Fatalf("message = %v", env["message"])
			}
			if svc.gotReqUUID != wfCapaReqUUID || svc.gotDecision.IsCapaEffective != v || svc.gotDecision.Remark != "verified" {
				t.Fatalf("unexpected decision %+v", svc.gotDecision)
			}
		})
	}
}

func TestWfCapa_DecideEffectiveness_Multipart(t *testing.T) {
	svc := &wfCapaFakeService{}
	ct, body := wfCapaMultipart(t, `{"isCapaEffective":"YES","remark":"ok"}`, "eff.pdf", "eff-bytes", "EFFECTIVENESS")
	w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/effectiveness", ct, body)
	wfCapaEnvelope(t, w, http.StatusOK)
	if len(svc.gotFiles) != 1 || svc.gotFileData[0] != "eff-bytes" || svc.gotFiles[0].AttachmentType != "EFFECTIVENESS" {
		t.Fatalf("unexpected files %+v %v", svc.gotFiles, svc.gotFileData)
	}
	if svc.gotDecision.IsCapaEffective != "YES" || svc.gotDecision.Remark != "ok" {
		t.Fatalf("unexpected decision %+v", svc.gotDecision)
	}
}

func TestWfCapa_DecideEffectiveness_BadInput(t *testing.T) {
	tests := []struct {
		name     string
		reqID    string
		ct       string
		body     string
		wantCode int
	}{
		{"invalid json", wfCapaReqUUID, "application/json", `{"isCapaEffective":`, http.StatusBadRequest},
		{"invalid enum", wfCapaReqUUID, "application/json", `{"isCapaEffective":"MAYBE","remark":"r"}`, http.StatusBadRequest},
		{"missing decision", wfCapaReqUUID, "application/json", `{"remark":"r"}`, http.StatusBadRequest},
		{"missing remark", wfCapaReqUUID, "application/json", `{"isCapaEffective":"YES"}`, http.StatusBadRequest},
		{"empty remark", wfCapaReqUUID, "application/json", `{"isCapaEffective":"NO","remark":""}`, http.StatusBadRequest},
		{"remark too long", wfCapaReqUUID, "application/json", `{"isCapaEffective":"NO","remark":"` + strings.Repeat("a", 2001) + `"}`, http.StatusBadRequest},
		{"bad request uuid", "nope", "application/json", `{"isCapaEffective":"YES","remark":"r"}`, http.StatusBadRequest},
		{"unsupported content type", wfCapaReqUUID, "text/plain", `x`, http.StatusUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfCapaFakeService{}
			w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+tt.reqID+"/effectiveness", tt.ct, tt.body)
			wfCapaEnvelope(t, w, tt.wantCode)
			wfCapaNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfCapa_DecideEffectiveness_MultipartMissingRemark(t *testing.T) {
	svc := &wfCapaFakeService{}
	ct, body := wfCapaMultipart(t, `{"isCapaEffective":"YES"}`, "eff.pdf", "x", "EFFECTIVENESS")
	w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+"/effectiveness", ct, body)
	wfCapaEnvelope(t, w, http.StatusBadRequest)
	wfCapaNoSQL(t, w)
	if svc.calls != 0 {
		t.Fatal("service must not be called")
	}
}

func TestWfCapa_ServiceErrorPassthrough(t *testing.T) {
	errs := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"forbidden", errors.ResponseForbiddenRequestError("access denied"), http.StatusForbidden},
		{"not found", errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR), http.StatusNotFound},
		{"conflict", errors.ResponseConflictError("step is not active"), http.StatusConflict},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	calls := []struct{ name, path, body string }{
		{"save implementation", "/capa-implementation", `{}`},
		{"decide effectiveness", "/effectiveness", `{"isCapaEffective":"YES","remark":"r"}`},
	}
	for _, c := range calls {
		for _, e := range errs {
			t.Run(c.name+"/"+e.name, func(t *testing.T) {
				svc := &wfCapaFakeService{err: e.err}
				w := wfCapaDo(wfCapaRouter(svc), wfCapaBase+wfCapaReqUUID+c.path, "application/json", c.body)
				env := wfCapaEnvelope(t, w, e.wantCode)
				if env["message"] != e.err.Error() {
					t.Fatalf("message = %v, want %q", env["message"], e.err.Error())
				}
				wfCapaNoSQL(t, w)
			})
		}
	}
}
