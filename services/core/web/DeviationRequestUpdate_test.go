package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// fakeDevUpdateService returns a programmable error and submission from patch, delete and list.
// Bad-UUID, query-parameter and status cases are covered in DeviationRequestUUID_test.go.
type fakeDevUpdateService struct {
	fakeDevBaselineService
	err        errors.Response
	submission entity.DeviationSubmission
	gotSubmit  bool
	patchCalls int
}

func (f *fakeDevUpdateService) PartialUpdateDeviationRequestWithAttachments(_ context.Context, id string, patch entity.DeviationRequestPatch, _ []entity.AttachmentInput, _ []string, submit bool) (entity.DeviationSubmission, errors.Response) {
	f.patchCalls++
	f.gotID, f.gotP, f.gotSubmit = id, patch, submit
	return f.submission, f.err
}
func (f *fakeDevUpdateService) DeleteDeviationRequest(context.Context, string) errors.Response {
	return f.err
}
func (f *fakeDevUpdateService) ListDeviationRequest(context.Context, *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	return 0, nil, f.err
}

func newDevUpdateRouter(svc *fakeDevUpdateService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationRequestService: svc}}
	r := gin.New()
	r.PATCH(devBaselinePath, h.PartialUpdateDeviationRequestHandler)
	r.DELETE(devBaselinePath, h.DeleteDeviationRequestHandler)
	r.GET("/qms-core/deviation-request/", h.ListDeviationRequestHandler)
	return r
}

func TestDeviationRequestHandler_PatchDeleteList_ServiceErrorPassthrough(t *testing.T) {
	errs := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"forbidden", errors.ResponseForbiddenRequestError("access denied"), http.StatusForbidden},
		{"not found", errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR), http.StatusNotFound},
		{"conflict", errors.ResponseConflictError("request is not in draft"), http.StatusConflict},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	calls := []struct {
		name, method, target, body string
	}{
		{"patch", http.MethodPatch, devBaselineURL, `{"description":"x"}`},
		{"patch submit", http.MethodPatch, devBaselineURL, `{"status":"SUBMITTED"}`},
		{"delete", http.MethodDelete, devBaselineURL, ""},
		{"list", http.MethodGet, "/qms-core/deviation-request/", ""},
	}
	for _, c := range calls {
		for _, e := range errs {
			t.Run(c.name+" "+e.name, func(t *testing.T) {
				svc := &fakeDevUpdateService{err: e.err}
				w := doDevUUID(newDevUpdateRouter(svc), c.method, c.target, c.body)
				assertDevBaselineEnvelope(t, w, e.wantCode, "FAILED")
				assertNoDevBaselineInternals(t, w.Body.String())
			})
		}
	}
}

func TestDeviationRequestHandler_Patch_SubmitReturnsUUIDAndNumber(t *testing.T) {
	svc := &fakeDevUpdateService{submission: entity.DeviationSubmission{UUID: devBaselineUUID1, DeviationRequestNo: "DEV-2025-0001"}}
	w := doDevUUID(newDevUpdateRouter(svc), http.MethodPatch, devBaselineURL, `{"status":"SUBMITTED"}`)
	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")

	var env struct {
		Data map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Data["uuid"] != devBaselineUUID1 || env.Data["deviationRequestNo"] != "DEV-2025-0001" {
		t.Fatalf("data = %v", env.Data)
	}
	if len(env.Data) != 2 {
		t.Fatalf("data must hold only uuid and deviationRequestNo: %v", env.Data)
	}
	if !svc.gotSubmit {
		t.Fatal("submit flag was not set")
	}
}

func TestDeviationRequestHandler_Patch_PartNoSerialNoReachService(t *testing.T) {
	str := func(s string) *string { return &s }
	jsonBody := `{"status":"SUBMITTED","partNo":"P-100","serialNo":"S-200"}`
	multipartData := func(t *testing.T) (string, string) {
		buf, ct := buildDevBaselineMultipart(t, []devBaselinePart{{field: formFieldData, value: jsonBody}})
		return buf.String(), ct
	}
	tests := []struct {
		name        string
		body        func(t *testing.T) (body, contentType string)
		wantPart    *string
		wantSerial  *string
		wantSubmit  bool
		wantPatched bool
	}{
		{"json both", func(*testing.T) (string, string) { return jsonBody, "application/json" }, str("P-100"), str("S-200"), true, true},
		{"json only partNo", func(*testing.T) (string, string) { return `{"partNo":"P-1"}`, "application/json" }, str("P-1"), nil, false, true},
		{"json not sent", func(*testing.T) (string, string) { return `{"description":"x"}`, "application/json" }, nil, nil, false, true},
		{"multipart data", multipartData, str("P-100"), str("S-200"), true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevUpdateService{}
			body, ct := tt.body(t)
			w := doDevBaseline(newDevUpdateRouter(svc), devBaselineURL, ct, strings.NewReader(body))
			assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
			if svc.patchCalls != 1 {
				t.Fatalf("service calls = %d", svc.patchCalls)
			}
			for _, c := range []struct {
				field     string
				got, want *string
			}{{"PartNo", svc.gotP.PartNo, tt.wantPart}, {"SerialNo", svc.gotP.SerialNo, tt.wantSerial}} {
				if (c.got == nil) != (c.want == nil) || (c.got != nil && *c.got != *c.want) {
					t.Fatalf("%s = %v, want %v", c.field, c.got, c.want)
				}
			}
			if svc.gotSubmit != tt.wantSubmit {
				t.Fatalf("submit = %v, want %v", svc.gotSubmit, tt.wantSubmit)
			}
		})
	}
}

func TestDeviationRequestHandler_List_BadParamsNoInternals(t *testing.T) {
	for _, target := range []string{
		"/qms-core/deviation-request/?filtersJSON=" + url.QueryEscape("{'; DROP TABLE x;--"),
		"/qms-core/deviation-request/?sortOptionJSON=" + url.QueryEscape("[1"),
		"/qms-core/deviation-request/?page=abc",
	} {
		svc := &fakeDevUpdateService{}
		w := doDevUUID(newDevUpdateRouter(svc), http.MethodGet, target, "")
		assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
		if strings.Contains(strings.ToLower(w.Body.String()), "drop table") {
			t.Fatalf("response echoes input: %s", w.Body.String())
		}
		assertNoDevBaselineInternals(t, w.Body.String())
	}
}
