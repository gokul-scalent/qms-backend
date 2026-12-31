package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// leakyID is set on every internal numeric ID of the fake data; it must never appear in a response.
const leakyID = 987654

// fakeDevReadService returns programmable detail and list data.
type fakeDevReadService struct {
	fakeDevBaselineService
	detail    entity.DeviationDetail
	detailErr errors.Response
	total     int
	items     []entity.DeviationListItem
	listErr   errors.Response

	detailCalls int
	listCalls   int
	gotFilter   filters.ListFilter
}

func (f *fakeDevReadService) GetDeviationRequestbyUUID(context.Context, string) (entity.DeviationDetail, errors.Response) {
	f.detailCalls++
	return f.detail, f.detailErr
}

func (f *fakeDevReadService) ListDeviationRequest(_ context.Context, lf *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	f.listCalls++
	if lf != nil {
		f.gotFilter = *lf
	}
	return f.total, f.items, f.listErr
}

func newDevReadRouter(svc *fakeDevReadService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{DeviationRequestService: svc}}
	r := gin.New()
	r.GET(devBaselinePath, h.GetDeviationRequestbyIDHandler)
	r.GET("/qms-core/deviation-request/", h.ListDeviationRequestHandler)
	return r
}

func devReadDetail(started bool) entity.DeviationDetail {
	t0 := time.Date(2026, 3, 4, 11, 0, 0, 0, time.UTC)
	d := entity.DeviationDetail{
		Request: entity.DeviationRequest{
			ID: leakyID, UUID: devBaselineUUID1, DeviationRequestNo: "DEV-2026-0001",
			Type: "DESIGN", Description: "Wrong bore size", Criticality: "CRITICAL",
			Plant:     entity.Plant{ID: leakyID, UUID: "plant-uuid", PlantName: "Pune"},
			BuID:      leakyID,
			BuUUID:    "bu-uuid",
			BuName:    "Heat Shrink",
			Product:   entity.Product{ID: leakyID, UUID: "prod-uuid", ProductName: "Sleeve", PartNo: devReadStrPtr("P-1"), ProductSerialNo: "S-1"},
			CreatedBy: leakyID, UpdatedBy: leakyID,
			AffectedQuantity: "10", RequiredCondition: "rc", ActualDeviation: "ad", ReasonForRequest: "rr",
			PotentialImpact: "pi", ReferenceComment: "ref", Status: "SUBMITTED",
		},
		InitiatorName: "Ini Tiator",
		CurrentStep:   commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT,
		Steps: []entity.DeviationWorkflowStepView{
			{StepName: commonConstants.STEP_NAME_DEVIATION_REQUEST, SequenceNo: 1, Status: "COMPLETED", StartedAt: &t0, CompletedAt: &t0,
				Users: []entity.DeviationStepUserView{{UserUUID: "u1", Name: "Ini Tiator", Status: "COMPLETED"}}},
			{StepName: commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, SequenceNo: 2, Status: "IN_PROGRESS", StartedAt: &t0},
		},
		CftMembers: []entity.DeviationCftMemberView{{
			UserUUID: "u2", Name: "Amy QA", DepartmentUUID: "d1", DepartmentName: "QA", Status: "PENDING",
			Attachments: []entity.DeviationAttachmentView{{UUID: "att-f", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, FilePath: "secret/bucket/key.pdf", CreatedAt: t0, CreatedBy: leakyID, UploaderName: "Amy QA"}},
			Plans:       []entity.DeviationActionPlan{{ID: leakyID, UUID: "plan-1", PlanType: commonConstants.PLAN_TYPE_MITIGATION_PLAN, ActionPlan: "fix", ResponsibleUser: leakyID, ResponsibleUserName: "Bob", TargetDate: t0}},
		}},
		Attachments: []entity.DeviationAttachmentView{{UUID: "att-d", AttachmentType: commonConstants.ATTACHMENT_TYPE_DRAWING, FilePath: "secret/bucket/draw.pdf", CreatedAt: t0, CreatedBy: leakyID, UploaderName: "Ini Tiator"}},
	}
	if started {
		d.Steps = append(d.Steps,
			entity.DeviationWorkflowStepView{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, SequenceNo: 3, Status: "PENDING"},
			entity.DeviationWorkflowStepView{StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, SequenceNo: 4, Status: "PENDING"})
	}
	return d
}

// walkJSONKeys fails the test when any object key looks like a numeric-id key.
func walkJSONKeys(t *testing.T, v any, path string) {
	t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			lk := strings.ToLower(k)
			if lk == "id" || (strings.HasSuffix(lk, "id") && lk != "uuid" && !strings.HasSuffix(lk, "uuid")) {
				t.Errorf("id-like key %q at %s", k, path)
			}
			walkJSONKeys(t, child, path+"."+k)
		}
	case []any:
		for _, child := range x {
			walkJSONKeys(t, child, path+"[]")
		}
	}
}

func decodeDevReadData(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	return env.Data
}

func TestDeviationRequestHandler_Get_ShapeAndNoLeaks(t *testing.T) {
	tests := []struct {
		name       string
		started    bool
		wantStep34 bool
	}{
		{"steps 3 and 4 not started are empty objects", false, false},
		{"steps 3 and 4 started are populated", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevReadService{detail: devReadDetail(tt.started)}
			w := doDevUUID(newDevReadRouter(svc), http.MethodGet, devBaselineURL, "")
			assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")

			body := w.Body.String()
			for _, leak := range []string{"987654", "secret/bucket", "filePath", "password", "token"} {
				if strings.Contains(body, leak) {
					t.Fatalf("response leaks %q: %s", leak, body)
				}
			}
			data := decodeDevReadData(t, w.Body.Bytes())
			walkJSONKeys(t, data, "data")

			if data["uuid"] != devBaselineUUID1 {
				t.Fatalf("uuid = %v", data["uuid"])
			}
			for _, k := range []string{"workflow", "step1", "step2", "step3", "step4"} {
				if data[k] == nil {
					t.Fatalf("%s must be present and not null", k)
				}
			}
			step1 := data["step1"].(map[string]any)
			if step1["plant"].(map[string]any)["uuid"] != "plant-uuid" || step1["businessUnit"].(map[string]any)["uuid"] != "bu-uuid" {
				t.Fatalf("plant/bu refs wrong: %v", step1)
			}
			atts := step1["attachments"].([]any)
			if len(atts) != 1 || !strings.Contains(atts[0].(map[string]any)["downloadPath"].(string), devBaselineUUID1) {
				t.Fatalf("attachments = %v", atts)
			}
			for _, k := range []string{"step3", "step4"} {
				obj := data[k].(map[string]any)
				if tt.wantStep34 != (len(obj) > 0) {
					t.Fatalf("%s = %v, populated want %v", k, obj, tt.wantStep34)
				}
			}
			if tt.wantStep34 {
				if _, ok := data["step4"].(map[string]any)["plans"].([]any); !ok {
					t.Fatal("step4.plans must be an array, not null")
				}
			}
		})
	}
}

func TestDeviationRequestHandler_Get_EmptyCollectionsNotNull(t *testing.T) {
	svc := &fakeDevReadService{detail: entity.DeviationDetail{Request: entity.DeviationRequest{UUID: devBaselineUUID1}}}
	w := doDevUUID(newDevReadRouter(svc), http.MethodGet, devBaselineURL, "")
	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
	if strings.Contains(w.Body.String(), "null") {
		t.Fatalf("response contains null: %s", w.Body.String())
	}
}

func TestDeviationRequestHandler_Get_ServiceErrors(t *testing.T) {
	tests := []struct {
		name string
		err  errors.Response
		code int
	}{
		{"not found", errors.ResponseNotFoundError("deviation request not found"), http.StatusNotFound},
		{"unauthorized", errors.ResponseUnauthorizedError("access denied"), http.StatusUnauthorized},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevReadService{detailErr: tt.err}
			w := doDevUUID(newDevReadRouter(svc), http.MethodGet, devBaselineURL, "")
			assertDevBaselineEnvelope(t, w, tt.code, "FAILED")
			low := strings.ToLower(w.Body.String())
			for _, bad := range []string{"select ", "sql", "mysql"} {
				if strings.Contains(low, bad) {
					t.Fatalf("error body leaks %q: %s", bad, w.Body.String())
				}
			}
		})
	}
}

func TestDeviationRequestHandler_List_Envelope(t *testing.T) {
	t0 := time.Date(2026, 3, 4, 11, 0, 0, 0, time.UTC)
	svc := &fakeDevReadService{total: 12, items: []entity.DeviationListItem{{
		UUID: devBaselineUUID1, DeviationRequestNo: "DEV-2026-0001", Type: "DESIGN", Criticality: "CRITICAL",
		Status: "SUBMITTED", CurrentStep: commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT,
		PlantUUID: "p", PlantName: "Pune", BuUUID: "b", BuName: "HS", ProductUUID: "pr", ProductName: "Sleeve",
		InitiatorUUID: "u", InitiatorName: "Ini", CreatedAt: t0, UpdatedAt: t0,
	}}}
	w := doDevUUID(newDevReadRouter(svc), http.MethodGet, "/qms-core/deviation-request/?page=2", "")
	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")

	data := decodeDevReadData(t, w.Body.Bytes())
	walkJSONKeys(t, data, "data")
	if data["totalRecords"] != float64(12) || data["noOfRecordsPerPage"] != float64(commonConstants.NO_OF_RECORDS_PER_PAGE) {
		t.Fatalf("pagination fields wrong: %v", data)
	}
	list, ok := data["deviationRequest"].([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("deviationRequest = %v", data["deviationRequest"])
	}
	if list[0].(map[string]any)["uuid"] != devBaselineUUID1 {
		t.Fatalf("item = %v", list[0])
	}
}

func TestDeviationRequestHandler_List_EmptyIsArrayNotNull(t *testing.T) {
	w := doDevUUID(newDevReadRouter(&fakeDevReadService{}), http.MethodGet, "/qms-core/deviation-request/", "")
	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
	data := decodeDevReadData(t, w.Body.Bytes())
	list, ok := data["deviationRequest"].([]any)
	if !ok || len(list) != 0 {
		t.Fatalf("deviationRequest = %v, want []", data["deviationRequest"])
	}
}

func TestDeviationRequestHandler_List_ServiceErrorPassthrough(t *testing.T) {
	svc := &fakeDevReadService{listErr: errors.ResponseUnauthorizedError("access denied")}
	w := doDevUUID(newDevReadRouter(svc), http.MethodGet, "/qms-core/deviation-request/", "")
	assertDevBaselineEnvelope(t, w, http.StatusUnauthorized, "FAILED")

	svc = &fakeDevReadService{listErr: errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)}
	w = doDevUUID(newDevReadRouter(svc), http.MethodGet, "/qms-core/deviation-request/", "")
	assertDevBaselineEnvelope(t, w, http.StatusInternalServerError, "FAILED")
	if strings.Contains(strings.ToLower(w.Body.String()), "sql") {
		t.Fatalf("error body leaks SQL text: %s", w.Body.String())
	}
}

func TestDeviationRequestHandler_Get_BadUUID(t *testing.T) {
	for _, id := range []string{"42", "abc", "3f2b8c1e-5d4a-4e7b-9a10-zzzzzzzzzzzz"} {
		t.Run(id, func(t *testing.T) {
			svc := &fakeDevReadService{}
			w := doDevUUID(newDevReadRouter(svc), http.MethodGet, "/qms-core/deviation-request/"+id, "")
			assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
			if svc.detailCalls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestDeviationRequestHandler_List_BadQuery(t *testing.T) {
	tests := []struct{ name, query string }{
		{"bad filters json", "filtersJSON=%7Bnot-json"},
		{"filters wrong shape", "filtersJSON=%7B%22field%22%3A1%7D"},
		{"too many filters", "filtersJSON=" + url.QueryEscape("["+strings.TrimSuffix(strings.Repeat("{},", maxListFilters+1), ",")+"]")},
		{"bad sort json", "sortOptionJSON=%7Bnope"},
		{"page not a number", "page=abc"},
		{"page zero", "page=0"},
		{"page negative", "page=-1"},
		{"page too large", "page=100001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevReadService{}
			w := doDevUUID(newDevReadRouter(svc), http.MethodGet, "/qms-core/deviation-request/?"+tt.query, "")
			assertDevBaselineEnvelope(t, w, http.StatusBadRequest, "FAILED")
			if svc.listCalls != 0 {
				t.Fatal("service must not be called")
			}
		})
	}
}

func TestDeviationRequestHandler_List_ForwardsPageFiltersSort(t *testing.T) {
	filtersJSON := `[{"field":"status","condition":"EQUALS","filterValues":["SUBMITTED"]}]`
	sortJSON := `{"sortBy":"createdAt","sortType":"DESC"}`
	svc := &fakeDevReadService{}
	target := "/qms-core/deviation-request/?page=3&filtersJSON=" + url.QueryEscape(filtersJSON) + "&sortOptionJSON=" + url.QueryEscape(sortJSON)
	w := doDevUUID(newDevReadRouter(svc), http.MethodGet, target, "")
	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
	if svc.listCalls != 1 {
		t.Fatalf("list calls = %d", svc.listCalls)
	}
	got := svc.gotFilter
	if got.Page != 3 {
		t.Errorf("page = %d", got.Page)
	}
	if len(got.Filters) != 1 || got.Filters[0].Field != "status" || got.Filters[0].Condition != "EQUALS" ||
		len(got.Filters[0].FilterValues) != 1 || got.Filters[0].FilterValues[0] != "SUBMITTED" {
		t.Errorf("filters = %+v", got.Filters)
	}
	if got.SortOption.SortBy != "createdAt" || got.SortOption.SortType != "DESC" {
		t.Errorf("sort = %+v", got.SortOption)
	}
}

func TestDeviationRequestHandler_List_DefaultsToPageOne(t *testing.T) {
	svc := &fakeDevReadService{}
	w := doDevUUID(newDevReadRouter(svc), http.MethodGet, "/qms-core/deviation-request/", "")
	assertDevBaselineEnvelope(t, w, http.StatusOK, "SUCCESS")
	if svc.gotFilter.Page != 1 {
		t.Fatalf("page = %d, want 1", svc.gotFilter.Page)
	}
}

func devReadStrPtr(s string) *string { return &s }
