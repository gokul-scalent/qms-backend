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
	wfAssessReqUUID  = "11111111-1111-4111-8111-111111111111"
	wfAssessPlanUUID = "22222222-2222-4222-8222-222222222222"
	wfAssessUserUUID = "33333333-3333-4333-8333-333333333333"
	wfAssessDeptUUID = "44444444-4444-4444-8444-444444444444"
	wfAssessBase     = "/qms-core/deviation-request/"
)

// wfAssessFakeService overrides the assessment and action plan methods. The embedded
// interface keeps the fake complete for the rest of DeviationWorkflowService; calling
// an un-overridden method panics, which these tests never do.
type wfAssessFakeService struct {
	coreService.DeviationWorkflowService
	err   errors.Response
	calls int

	gotReqUUID  string
	gotPlanUUID string
	gotAssess   entity.CftAssessment
	gotSubmit   bool
	gotPlan     entity.ActionPlanInput
	gotPatch    entity.ActionPlanPatch
	gotFiles    []entity.AttachmentInput
	gotFileData []string
}

func (f *wfAssessFakeService) readFiles(files []entity.AttachmentInput) {
	f.gotFiles = files
	f.gotFileData = nil
	for _, in := range files {
		b, _ := io.ReadAll(in.Body)
		f.gotFileData = append(f.gotFileData, string(b))
	}
}

func (f *wfAssessFakeService) SaveAssessment(_ context.Context, reqUUID string, a entity.CftAssessment, files []entity.AttachmentInput, submit bool) errors.Response {
	f.calls++
	f.gotReqUUID, f.gotAssess, f.gotSubmit = reqUUID, a, submit
	f.readFiles(files)
	return f.err
}

func (f *wfAssessFakeService) AddActionPlan(_ context.Context, reqUUID string, p entity.ActionPlanInput, files []entity.AttachmentInput) (string, errors.Response) {
	f.calls++
	f.gotReqUUID, f.gotPlan = reqUUID, p
	f.readFiles(files)
	if f.err != nil {
		return "", f.err
	}
	return wfAssessPlanUUID, nil
}

func (f *wfAssessFakeService) UpdateActionPlan(_ context.Context, reqUUID, planUUID string, p entity.ActionPlanPatch) errors.Response {
	f.calls++
	f.gotReqUUID, f.gotPlanUUID, f.gotPatch = reqUUID, planUUID, p
	return f.err
}

func (f *wfAssessFakeService) DeleteActionPlan(_ context.Context, reqUUID, planUUID string) errors.Response {
	f.calls++
	f.gotReqUUID, f.gotPlanUUID = reqUUID, planUUID
	return f.err
}

func wfAssessRouter(svc *wfAssessFakeService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationWorkflowService: svc}}
	r := gin.New()
	g := r.Group(wfAssessBase)
	g.PATCH(":id/feasibility-risk-assessment", h.SaveFeasibilityRiskAssessmentHandler)
	g.POST(":id/action-plans", h.AddActionPlanHandler)
	g.PATCH(":id/action-plans/:planId", h.UpdateActionPlanHandler)
	g.DELETE(":id/action-plans/:planId", h.DeleteActionPlanHandler)
	return r
}

func wfAssessDo(r *gin.Engine, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func wfAssessMultipart(t *testing.T, data string, fileName, fileBody, attType string) (string, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("data", data); err != nil {
		t.Fatal(err)
	}
	if fileName != "" {
		fw, err := mw.CreateFormFile("attachments", fileName)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte(fileBody))
		if err := mw.WriteField("attachmentTypes", attType); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return mw.FormDataContentType(), buf.String()
}

// wfAssessEnvelope checks the standard envelope and returns the decoded body.
func wfAssessEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantCode int) map[string]interface{} {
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

func wfAssessNoSQL(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	body := strings.ToLower(w.Body.String())
	for _, bad := range []string{"select ", "insert ", "update deviation", "sql", "mysql", "driver", "goroutine"} {
		if strings.Contains(body, bad) {
			t.Fatalf("response leaks %q: %s", bad, w.Body.String())
		}
	}
}

func wfAssessPlanJSON(extra string) string {
	return `{"planType":"MITIGATION_PLAN","rootCause":"rc","actionPlan":"ap","responsibleUserUuid":"` + wfAssessUserUUID +
		`","responsibleDepartmentUuid":"` + wfAssessDeptUUID + `","targetDate":"2030-01-31"` + extra + `}`
}

func TestWfAssess_SaveAssessment_Valid(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantSubmit bool
		wantMsg    string
	}{
		{"save", `{"isRequestFeasible":"YES","riskStatus":"LOW","feasibilityRemark":" ok "}`, false, "assessment saved successfully"},
		{"submit", `{"isRequestFeasible":"NO","submit":true}`, true, "assessment submitted successfully"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfAssessFakeService{}
			w := wfAssessDo(wfAssessRouter(svc), http.MethodPatch, wfAssessBase+wfAssessReqUUID+"/feasibility-risk-assessment", "application/json", tt.body)
			env := wfAssessEnvelope(t, w, http.StatusOK)
			if env["message"] != tt.wantMsg {
				t.Fatalf("message = %v", env["message"])
			}
			if svc.gotReqUUID != wfAssessReqUUID || svc.gotSubmit != tt.wantSubmit || svc.gotAssess.IsRequestFeasible == nil {
				t.Fatalf("service got %+v submit=%v uuid=%s", svc.gotAssess, svc.gotSubmit, svc.gotReqUUID)
			}
		})
	}
}

func TestWfAssess_SaveAssessment_Multipart(t *testing.T) {
	svc := &wfAssessFakeService{}
	ct, body := wfAssessMultipart(t, `{"isRequestFeasible":"YES","submit":true}`, "e.txt", "hello", "FEASIBILITY_EVIDENCE")
	w := wfAssessDo(wfAssessRouter(svc), http.MethodPatch, wfAssessBase+wfAssessReqUUID+"/feasibility-risk-assessment", ct, body)
	wfAssessEnvelope(t, w, http.StatusOK)
	if len(svc.gotFiles) != 1 || svc.gotFileData[0] != "hello" || svc.gotFiles[0].FileName != "e.txt" || svc.gotFiles[0].AttachmentType != "FEASIBILITY_EVIDENCE" || !svc.gotSubmit {
		t.Fatalf("unexpected files %+v data %v submit %v", svc.gotFiles, svc.gotFileData, svc.gotSubmit)
	}
}

func TestWfAssess_SaveAssessment_BadInput(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		ct       string
		body     string
		wantCode int
	}{
		{"invalid json", wfAssessReqUUID, "application/json", `{"isRequestFeasible":`, http.StatusBadRequest},
		{"bad enum", wfAssessReqUUID, "application/json", `{"isRequestFeasible":"MAYBE"}`, http.StatusBadRequest},
		{"bad uuid", "not-a-uuid", "application/json", `{}`, http.StatusBadRequest},
		{"unsupported content type", wfAssessReqUUID, "text/plain", `x`, http.StatusUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfAssessFakeService{}
			w := wfAssessDo(wfAssessRouter(svc), http.MethodPatch, wfAssessBase+tt.path+"/feasibility-risk-assessment", tt.ct, tt.body)
			wfAssessEnvelope(t, w, tt.wantCode)
			wfAssessNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfAssess_SaveAssessment_IgnoresActingUserInBody(t *testing.T) {
	svc := &wfAssessFakeService{}
	body := `{"isRequestFeasible":"YES","createdBy":99,"userId":5,"userUuid":"` + wfAssessUserUUID + `"}`
	w := wfAssessDo(wfAssessRouter(svc), http.MethodPatch, wfAssessBase+wfAssessReqUUID+"/feasibility-risk-assessment", "application/json", body)
	wfAssessEnvelope(t, w, http.StatusOK)
	if svc.calls != 1 {
		t.Fatalf("calls = %d", svc.calls)
	}
}

func TestWfAssess_AddActionPlan_Valid(t *testing.T) {
	svc := &wfAssessFakeService{}
	w := wfAssessDo(wfAssessRouter(svc), http.MethodPost, wfAssessBase+wfAssessReqUUID+"/action-plans", "application/json", wfAssessPlanJSON(`,"createdBy":99`))
	env := wfAssessEnvelope(t, w, http.StatusOK)
	data, _ := env["data"].(map[string]interface{})
	if data["uuid"] != wfAssessPlanUUID {
		t.Fatalf("data = %v", env["data"])
	}
	p := svc.gotPlan
	if svc.gotReqUUID != wfAssessReqUUID || p.PlanType != "MITIGATION_PLAN" || p.ResponsibleUserUUID != wfAssessUserUUID ||
		p.ResponsibleDepartmentUUID != wfAssessDeptUUID || p.TargetDate.Format("2006-01-02") != "2030-01-31" {
		t.Fatalf("unexpected plan %+v", p)
	}
}

func TestWfAssess_AddActionPlan_Multipart(t *testing.T) {
	svc := &wfAssessFakeService{}
	ct, body := wfAssessMultipart(t, wfAssessPlanJSON(""), "p.pdf", "pdf-bytes", "ACTION_PLAN_EVIDENCE")
	w := wfAssessDo(wfAssessRouter(svc), http.MethodPost, wfAssessBase+wfAssessReqUUID+"/action-plans", ct, body)
	wfAssessEnvelope(t, w, http.StatusOK)
	if len(svc.gotFiles) != 1 || svc.gotFileData[0] != "pdf-bytes" || svc.gotFiles[0].AttachmentType != "ACTION_PLAN_EVIDENCE" {
		t.Fatalf("unexpected files %+v %v", svc.gotFiles, svc.gotFileData)
	}
}

func TestWfAssess_AddActionPlan_BadInput(t *testing.T) {
	tests := []struct {
		name string
		path string
		body string
	}{
		{"invalid json", wfAssessReqUUID, `{"planType":`},
		{"missing planType", wfAssessReqUUID, `{"rootCause":"rc","actionPlan":"ap","responsibleUserUuid":"` + wfAssessUserUUID + `","responsibleDepartmentUuid":"` + wfAssessDeptUUID + `","targetDate":"2030-01-31"}`},
		{"missing targetDate", wfAssessReqUUID, `{"planType":"MITIGATION_PLAN","rootCause":"rc","actionPlan":"ap","responsibleUserUuid":"` + wfAssessUserUUID + `","responsibleDepartmentUuid":"` + wfAssessDeptUUID + `"}`},
		{"bad plan type", wfAssessReqUUID, strings.Replace(wfAssessPlanJSON(""), "MITIGATION_PLAN", "OTHER", 1)},
		{"bad responsible uuid", wfAssessReqUUID, strings.Replace(wfAssessPlanJSON(""), wfAssessUserUUID, "nope", 1)},
		{"bad date", wfAssessReqUUID, strings.Replace(wfAssessPlanJSON(""), "2030-01-31", "31/01/2030", 1)},
		{"bad request uuid", "nope", wfAssessPlanJSON("")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfAssessFakeService{}
			w := wfAssessDo(wfAssessRouter(svc), http.MethodPost, wfAssessBase+tt.path+"/action-plans", "application/json", tt.body)
			wfAssessEnvelope(t, w, http.StatusBadRequest)
			wfAssessNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfAssess_UpdateActionPlan(t *testing.T) {
	t.Run("valid partial", func(t *testing.T) {
		svc := &wfAssessFakeService{}
		w := wfAssessDo(wfAssessRouter(svc), http.MethodPatch, wfAssessBase+wfAssessReqUUID+"/action-plans/"+wfAssessPlanUUID, "application/json",
			`{"status":"COMPLETED","remark":"done","createdBy":7}`)
		wfAssessEnvelope(t, w, http.StatusOK)
		if svc.gotReqUUID != wfAssessReqUUID || svc.gotPlanUUID != wfAssessPlanUUID ||
			svc.gotPatch.Status == nil || *svc.gotPatch.Status != "COMPLETED" || svc.gotPatch.RootCause != nil {
			t.Fatalf("unexpected patch %+v", svc.gotPatch)
		}
	})
	bad := []struct {
		name, req, plan, body string
		wantCode              int
	}{
		{"invalid json", wfAssessReqUUID, wfAssessPlanUUID, `{`, http.StatusBadRequest},
		{"bad status", wfAssessReqUUID, wfAssessPlanUUID, `{"status":"DONE"}`, http.StatusBadRequest},
		{"bad date", wfAssessReqUUID, wfAssessPlanUUID, `{"targetDate":"2030/01/01"}`, http.StatusBadRequest},
		{"bad request uuid", "x", wfAssessPlanUUID, `{}`, http.StatusBadRequest},
		{"bad plan uuid", wfAssessReqUUID, "x", `{}`, http.StatusBadRequest},
		{"multipart not accepted", wfAssessReqUUID, wfAssessPlanUUID, `x`, http.StatusUnsupportedMediaType},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			svc := &wfAssessFakeService{}
			ct := "application/json"
			if tt.wantCode == http.StatusUnsupportedMediaType {
				ct = "multipart/form-data; boundary=x"
			}
			w := wfAssessDo(wfAssessRouter(svc), http.MethodPatch, wfAssessBase+tt.req+"/action-plans/"+tt.plan, ct, tt.body)
			wfAssessEnvelope(t, w, tt.wantCode)
			wfAssessNoSQL(t, w)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfAssess_DeleteActionPlan(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		svc := &wfAssessFakeService{}
		w := wfAssessDo(wfAssessRouter(svc), http.MethodDelete, wfAssessBase+wfAssessReqUUID+"/action-plans/"+wfAssessPlanUUID, "", "")
		wfAssessEnvelope(t, w, http.StatusOK)
		if svc.gotReqUUID != wfAssessReqUUID || svc.gotPlanUUID != wfAssessPlanUUID {
			t.Fatalf("got %s %s", svc.gotReqUUID, svc.gotPlanUUID)
		}
	})
	for name, path := range map[string]string{
		"bad request uuid": wfAssessBase + "x/action-plans/" + wfAssessPlanUUID,
		"bad plan uuid":    wfAssessBase + wfAssessReqUUID + "/action-plans/x",
	} {
		t.Run(name, func(t *testing.T) {
			svc := &wfAssessFakeService{}
			w := wfAssessDo(wfAssessRouter(svc), http.MethodDelete, path, "", "")
			wfAssessEnvelope(t, w, http.StatusBadRequest)
			if svc.calls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestWfAssess_ServiceErrorPassthrough(t *testing.T) {
	errs := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"forbidden", errors.ResponseForbiddenRequestError("access denied"), http.StatusForbidden},
		{"not found", errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR), http.StatusNotFound},
		{"conflict", errors.ResponseConflictError("assessment already submitted"), http.StatusConflict},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	calls := []struct {
		name, method, path, ct, body string
	}{
		{"save assessment", http.MethodPatch, wfAssessReqUUID + "/feasibility-risk-assessment", "application/json", `{"isRequestFeasible":"YES"}`},
		{"add plan", http.MethodPost, wfAssessReqUUID + "/action-plans", "application/json", wfAssessPlanJSON("")},
		{"update plan", http.MethodPatch, wfAssessReqUUID + "/action-plans/" + wfAssessPlanUUID, "application/json", `{"remark":"r"}`},
		{"delete plan", http.MethodDelete, wfAssessReqUUID + "/action-plans/" + wfAssessPlanUUID, "", ""},
	}
	for _, c := range calls {
		for _, e := range errs {
			t.Run(c.name+"/"+e.name, func(t *testing.T) {
				svc := &wfAssessFakeService{err: e.err}
				w := wfAssessDo(wfAssessRouter(svc), c.method, wfAssessBase+c.path, c.ct, c.body)
				env := wfAssessEnvelope(t, w, e.wantCode)
				if env["message"] != e.err.Error() {
					t.Fatalf("message = %v, want %q", env["message"], e.err.Error())
				}
				wfAssessNoSQL(t, w)
			})
		}
	}
}
