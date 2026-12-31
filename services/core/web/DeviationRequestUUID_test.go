package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// fakeDevUUIDService records the calls made by the UUID-addressed handlers.
type fakeDevUUIDService struct {
	fakeDevBaselineService
	submit    bool
	patchUUID string
	gotGet    string
	gotDel    string
	gotFilter *filters.ListFilter
	calls2    int
}

func (f *fakeDevUUIDService) PartialUpdateDeviationRequestWithAttachments(_ context.Context, id string, patch entity.DeviationRequestPatch, _ []entity.AttachmentInput, _ []string, submit bool) (entity.DeviationSubmission, errors.Response) {
	f.calls2++
	f.submit, f.patchUUID, f.gotP = submit, id, patch
	return entity.DeviationSubmission{UUID: id, DeviationRequestNo: "DEV-1"}, nil
}
func (f *fakeDevUUIDService) GetDeviationRequestbyUUID(_ context.Context, id string) (entity.DeviationDetail, errors.Response) {
	f.calls2++
	f.gotGet = id
	return entity.DeviationDetail{Request: entity.DeviationRequest{UUID: id}}, nil
}
func (f *fakeDevUUIDService) DeleteDeviationRequest(_ context.Context, id string) errors.Response {
	f.calls2++
	f.gotDel = id
	return nil
}
func (f *fakeDevUUIDService) ListDeviationRequest(_ context.Context, fl *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	f.calls2++
	f.gotFilter = fl
	return 0, nil, nil
}

func newDevUUIDRouter(svc *fakeDevUUIDService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationRequestService: svc}}
	r := gin.New()
	r.PATCH(devBaselinePath, h.PartialUpdateDeviationRequestHandler)
	r.DELETE(devBaselinePath, h.DeleteDeviationRequestHandler)
	r.GET(devBaselinePath, h.GetDeviationRequestbyIDHandler)
	r.GET("/qms-core/deviation-request/", h.ListDeviationRequestHandler)
	return r
}

func doDevUUID(r *gin.Engine, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestDeviationRequestHandler_NonUUIDPathID_Is400(t *testing.T) {
	for _, method := range []string{http.MethodPatch, http.MethodDelete, http.MethodGet} {
		for _, id := range []string{"42", "abc", "3f2b8c1e"} {
			t.Run(method+" "+id, func(t *testing.T) {
				svc := &fakeDevUUIDService{}
				w := doDevUUID(newDevUUIDRouter(svc), method, "/qms-core/deviation-request/"+id, `{}`)
				assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
				if svc.calls2 != 0 {
					t.Fatalf("service must not be called, calls=%d", svc.calls2)
				}
			})
		}
	}
}

func TestDeviationRequestHandler_UUIDPathID_PassedAsString(t *testing.T) {
	svc := &fakeDevUUIDService{}
	r := newDevUUIDRouter(svc)
	assertDevBaselineEnvelope(t, doDevUUID(r, http.MethodGet, devBaselineURL, ""), http.StatusOK, "SUCCESS")
	assertDevBaselineEnvelope(t, doDevUUID(r, http.MethodDelete, devBaselineURL, ""), http.StatusOK, "SUCCESS")
	if svc.gotGet != devBaselineUUID1 || svc.gotDel != devBaselineUUID1 {
		t.Fatalf("got get=%q del=%q", svc.gotGet, svc.gotDel)
	}
}

func TestDeviationRequestHandler_PartialUpdate_StatusAndRefs(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantCode   int
		wantSubmit bool
	}{
		{"no status is a plain patch", `{"description":"x"}`, http.StatusOK, false},
		{"DRAFT is a plain patch", `{"status":"DRAFT"}`, http.StatusOK, false},
		{"SUBMITTED submits", `{"status":"SUBMITTED","plantUuid":"` + devBaselineUUID1 + `"}`, http.StatusOK, true},
		{"other status rejected", `{"status":"APPROVED"}`, http.StatusBadRequest, false},
		{"lowercase status rejected", `{"status":"submitted"}`, http.StatusBadRequest, false},
		{"non-uuid product rejected", `{"productUuid":"7"}`, http.StatusBadRequest, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevUUIDService{}
			w := doDevUUID(newDevUUIDRouter(svc), http.MethodPatch, devBaselineURL, tt.body)
			if w.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tt.wantCode, w.Body.String())
			}
			if tt.wantCode == http.StatusOK {
				if svc.submit != tt.wantSubmit || svc.patchUUID != devBaselineUUID1 {
					t.Fatalf("submit=%v uuid=%q", svc.submit, svc.patchUUID)
				}
			} else if svc.calls2 != 0 {
				t.Fatalf("service called on a bad request")
			}
		})
	}
	svc := &fakeDevUUIDService{}
	doDevUUID(newDevUUIDRouter(svc), http.MethodPatch, devBaselineURL, `{"plantUuid":"`+devBaselineUUID1+`"}`)
	if svc.gotP.PlantUUID == nil || *svc.gotP.PlantUUID != devBaselineUUID1 || svc.gotP.PlantID != nil {
		t.Fatalf("patch = %+v", svc.gotP)
	}
}

func TestDeviationRequestHandler_List_QueryParams(t *testing.T) {
	q := func(k, v string) string { return "/qms-core/deviation-request/?" + k + "=" + url.QueryEscape(v) }
	bad := []struct{ name, target string }{
		{"bad filtersJSON", q("filtersJSON", "{not json")},
		{"filtersJSON wrong shape", q("filtersJSON", `{"a":1}`)},
		{"bad sortOptionJSON", q("sortOptionJSON", "[1")},
		{"non-numeric page", q("page", "abc")},
		{"page zero", q("page", "0")},
		{"negative page", q("page", "-3")},
		{"page too large", q("page", "100001")},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevUUIDService{}
			w := doDevUUID(newDevUUIDRouter(svc), http.MethodGet, tt.target, "")
			assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
			if svc.calls2 != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
	good := []struct {
		name, target string
		wantPage     int
	}{
		{"no params defaults to page 1", "/qms-core/deviation-request/", 1},
		{"explicit page", q("page", "3"), 3},
	}
	for _, tt := range good {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevUUIDService{}
			w := doDevUUID(newDevUUIDRouter(svc), http.MethodGet, tt.target, "")
			assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
			if svc.gotFilter == nil || svc.gotFilter.Page != tt.wantPage {
				t.Fatalf("filter = %+v", svc.gotFilter)
			}
		})
	}
}
