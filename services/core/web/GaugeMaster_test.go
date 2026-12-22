package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

const (
	testGaugeMasterBase = "/qms-core/api/v1/gauge-registration/gauges"
	testGaugeMasterUUID = "6f1c2d3e-4a5b-4c6d-8e7f-0a1b2c3d4e5f"
)

// fakeGaugeMasterService is a hand-written fake of service.GaugeMasterService. It records the
// arguments of the last call to each method so tests can assert what the handler passed.
type fakeGaugeMasterService struct {
	createFn   func(ctx context.Context, g entity.GaugeMaster) (entity.GaugeMaster, errors.Response)
	getFn      func(ctx context.Context, uuid string) (entity.GaugeMaster, errors.Response)
	listFn     func(ctx context.Context, f *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response)
	dropdownFn func(ctx context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response)
	updateFn   func(ctx context.Context, uuid string, g entity.GaugeMaster) (entity.GaugeMaster, errors.Response)
	deleteFn   func(ctx context.Context, uuid string) errors.Response

	calls          int
	gotGaugeMaster entity.GaugeMaster
	gotUUID        string
	gotListFilter  *filters.ListFilter
	gotDropdownQ   entity.GaugeMasterDropdownQuery
}

func (f *fakeGaugeMasterService) CreateGaugeMaster(ctx context.Context, g entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
	f.calls++
	f.gotGaugeMaster = g
	return f.createFn(ctx, g)
}

func (f *fakeGaugeMasterService) GetGaugeMasterByUUID(ctx context.Context, uuid string) (entity.GaugeMaster, errors.Response) {
	f.calls++
	f.gotUUID = uuid
	return f.getFn(ctx, uuid)
}

func (f *fakeGaugeMasterService) ListGaugeMasters(ctx context.Context, fl *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
	f.calls++
	f.gotListFilter = fl
	return f.listFn(ctx, fl)
}

func (f *fakeGaugeMasterService) ListGaugeMasterDropdown(ctx context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
	f.calls++
	f.gotDropdownQ = q
	return f.dropdownFn(ctx, q)
}

func (f *fakeGaugeMasterService) UpdateGaugeMaster(ctx context.Context, uuid string, g entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
	f.calls++
	f.gotUUID = uuid
	f.gotGaugeMaster = g
	return f.updateFn(ctx, uuid, g)
}

func (f *fakeGaugeMasterService) DeleteGaugeMaster(ctx context.Context, uuid string) errors.Response {
	f.calls++
	f.gotUUID = uuid
	return f.deleteFn(ctx, uuid)
}

func sampleGaugeMaster() entity.GaugeMaster {
	last := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	return entity.GaugeMaster{
		ID:                         12,
		UUID:                       testGaugeMasterUUID,
		GaugeID:                    "R/Vasai/TRF/VC/0001",
		GaugeDesc:                  "Vernier Caliper 0-150mm",
		PlantID:                    1,
		PlantName:                  "Vasai",
		BuID:                       3,
		BuCode:                     "TRF",
		BuName:                     "Transformers",
		GaugeType:                  "VARIABLE",
		GoNogo:                     "NO",
		GaugeLocation:              "In-process",
		RegistrationDate:           last,
		GaugeStatus:                "IN_USE",
		CalibrationFrequencyMonths: 12,
		LastCalibrationDate:        &last,
		NextCalibrationDate:        time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC),
		MaintenanceRequired:        "NO",
		NewlyPurchased:             "YES",
		CreatedByName:              "Admin User",
		UpdatedByName:              "Admin User",
		CreatedAt:                  last,
	}
}

// okGaugeMasterService returns a fake whose every method succeeds.
func okGaugeMasterService() *fakeGaugeMasterService {
	return &fakeGaugeMasterService{
		createFn: func(context.Context, entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
			return sampleGaugeMaster(), nil
		},
		getFn: func(context.Context, string) (entity.GaugeMaster, errors.Response) { return sampleGaugeMaster(), nil },
		listFn: func(context.Context, *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
			return 0, []entity.GaugeMasterListItem{}, nil
		},
		dropdownFn: func(context.Context, entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
			return []entity.GaugeMasterDropdownItem{}, nil
		},
		updateFn: func(context.Context, string, entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
			return sampleGaugeMaster(), nil
		},
		deleteFn: func(context.Context, string) errors.Response { return nil },
	}
}

// gaugeServiceReturning builds a fake whose create, get, update and delete all return err.
func gaugeServiceReturning(err errors.Response) *fakeGaugeMasterService {
	svc := okGaugeMasterService()
	svc.createFn = func(context.Context, entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
		return entity.GaugeMaster{}, err
	}
	svc.getFn = func(context.Context, string) (entity.GaugeMaster, errors.Response) { return entity.GaugeMaster{}, err }
	svc.updateFn = func(context.Context, string, entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
		return entity.GaugeMaster{}, err
	}
	svc.deleteFn = func(context.Context, string) errors.Response { return err }
	return svc
}

// newGaugeMasterRouter registers the gauge routes in the same order as registry.go.
func newGaugeMasterRouter(svc *fakeGaugeMasterService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{GaugeMasterService: svc}}
	router := gin.New()
	g := router.Group("/qms-core").Group("/api/v1/gauge-registration/gauges")
	g.POST("/", h.CreateGaugeMasterHandler)
	g.GET("/", h.ListGaugeMasterHandler)
	g.GET("/dropdown", h.ListGaugeMasterDropdownHandler)
	g.GET("/:uuid", h.GetGaugeMasterHandler)
	g.PUT("/:uuid", h.UpdateGaugeMasterHandler)
	g.DELETE("/:uuid", h.DeleteGaugeMasterHandler)
	return router
}

func doGaugeMasterRequest(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// validGaugeMasterBody is a request body that passes all handler validation.
func validGaugeMasterBody() map[string]any {
	return map[string]any{
		"gaugeDesc":                  "Vernier Caliper 0-150mm",
		"plantId":                    1,
		"buId":                       3,
		"gaugeType":                  "VARIABLE",
		"goNogo":                     "NO",
		"gaugeLocation":              "In-process",
		"make":                       "Mitutoyo",
		"deptId":                     2,
		"paymentConditions":          "Post Calibration Payment",
		"registrationDate":           "2026-04-01",
		"gaugeStatus":                "IN_USE",
		"calibrationFrequencyMonths": 12,
		"lastCalibrationDate":        "2026-04-01",
		"maintenanceRequired":        "NO",
		"newlyPurchased":             "YES",
	}
}

// gaugeBodyWith returns validGaugeMasterBody with the given overrides. A nil value removes the key.
func gaugeBodyWith(over map[string]any) string {
	b := validGaugeMasterBody()
	for k, v := range over {
		if v == nil {
			delete(b, k)
		} else {
			b[k] = v
		}
	}
	out, _ := json.Marshal(b)
	return string(out)
}

// assertFieldError checks that the message is a field-error array that names field (case-insensitive).
func assertFieldError(t *testing.T, env map[string]any, field string) {
	t.Helper()
	items, ok := env["message"].([]any)
	if !ok || len(items) == 0 {
		t.Fatalf("message is not a non-empty field-error array: %v", env["message"])
	}
	for _, it := range items {
		m, _ := it.(map[string]any)
		if f, _ := m["Field"].(string); strings.EqualFold(f, field) {
			if msg, _ := m["Msg"].(string); msg == "" {
				t.Fatalf("field error for %q has empty Msg", field)
			}
			return
		}
	}
	t.Fatalf("no field error for %q in %v", field, items)
}

func TestGaugeMasterHandlers_Create_Success(t *testing.T) {
	svc := okGaugeMasterService()
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodPost, testGaugeMasterBase+"/", gaugeBodyWith(nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env["status"] != "SUCCESS" || env["message"] != "gauge created successfully" {
		t.Fatalf("unexpected envelope: %s", rec.Body.String())
	}
	data, ok := env["data"].(map[string]any)
	if !ok {
		t.Fatalf("data missing: %s", rec.Body.String())
	}
	if data["uuid"] != testGaugeMasterUUID || data["gaugeId"] != "R/Vasai/TRF/VC/0001" {
		t.Fatalf("unexpected data: %v", data)
	}
	if _, leaked := data["id"]; leaked {
		t.Fatalf("numeric id must not be in the response: %v", data)
	}
	if svc.calls != 1 {
		t.Fatalf("service calls = %d", svc.calls)
	}
}

func TestGaugeMasterHandlers_Create_ValidationErrors(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		field string // empty: only status and envelope are checked
	}{
		{"invalid json", `{"gaugeDesc":`, ""},
		{"empty body", ``, ""},
		{"not an object", `[]`, ""},
		{"missing gaugeDesc", gaugeBodyWith(map[string]any{"gaugeDesc": nil}), "gaugeDesc"},
		{"blank gaugeDesc", gaugeBodyWith(map[string]any{"gaugeDesc": "   "}), "gaugeDesc"},
		{"gaugeDesc too long", gaugeBodyWith(map[string]any{"gaugeDesc": strings.Repeat("a", 201)}), "gaugeDesc"},
		{"missing plantId", gaugeBodyWith(map[string]any{"plantId": nil}), "plantId"},
		{"zero plantId", gaugeBodyWith(map[string]any{"plantId": 0}), "plantId"},
		{"missing buId", gaugeBodyWith(map[string]any{"buId": nil}), "buId"},
		{"missing gaugeType", gaugeBodyWith(map[string]any{"gaugeType": nil}), "gaugeType"},
		{"missing goNogo", gaugeBodyWith(map[string]any{"goNogo": nil}), "goNogo"},
		{"missing gaugeLocation", gaugeBodyWith(map[string]any{"gaugeLocation": nil}), "gaugeLocation"},
		{"missing registrationDate", gaugeBodyWith(map[string]any{"registrationDate": nil}), "registrationDate"},
		{"missing gaugeStatus", gaugeBodyWith(map[string]any{"gaugeStatus": nil}), "gaugeStatus"},
		{"missing calibrationFrequencyMonths", gaugeBodyWith(map[string]any{"calibrationFrequencyMonths": nil}), "calibrationFrequencyMonths"},
		{"missing maintenanceRequired", gaugeBodyWith(map[string]any{"maintenanceRequired": nil}), "maintenanceRequired"},
		{"missing newlyPurchased", gaugeBodyWith(map[string]any{"newlyPurchased": nil}), "newlyPurchased"},
		{"invalid gaugeType", gaugeBodyWith(map[string]any{"gaugeType": "ANALOG"}), "gaugeType"},
		{"invalid goNogo", gaugeBodyWith(map[string]any{"goNogo": "MAYBE"}), "goNogo"},
		{"invalid gaugeLocation", gaugeBodyWith(map[string]any{"gaugeLocation": "Warehouse"}), "gaugeLocation"},
		{"invalid gaugeStatus", gaugeBodyWith(map[string]any{"gaugeStatus": "BROKEN"}), "gaugeStatus"},
		{"invalid maintenanceRequired", gaugeBodyWith(map[string]any{"maintenanceRequired": "yes"}), "maintenanceRequired"},
		{"invalid paymentConditions", gaugeBodyWith(map[string]any{"paymentConditions": "Cash"}), "paymentConditions"},
		{"invalid frequency", gaugeBodyWith(map[string]any{"calibrationFrequencyMonths": 5}), "calibrationFrequencyMonths"},
		{"frequency as string", gaugeBodyWith(map[string]any{"calibrationFrequencyMonths": "12"}), ""},
		{"bad registrationDate format", gaugeBodyWith(map[string]any{"registrationDate": "01-04-2026"}), "registrationDate"},
		{"impossible registrationDate", gaugeBodyWith(map[string]any{"registrationDate": "2026-02-30"}), "registrationDate"},
		{"bad lastCalibrationDate format", gaugeBodyWith(map[string]any{"lastCalibrationDate": "2026/04/01"}), "lastCalibrationDate"},
		{"remark too long", gaugeBodyWith(map[string]any{"remark": strings.Repeat("r", 201)}), "remark"},
		{"purchaseRemark too long", gaugeBodyWith(map[string]any{"purchaseRemark": strings.Repeat("p", 501)}), "purchaseRemark"},
		{"body over size limit", `{"gaugeDesc":"` + strings.Repeat("a", 70*1024) + `"}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := okGaugeMasterService()
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodPost, testGaugeMasterBase+"/", tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			if env["status"] != "FAILED" {
				t.Fatalf("status field = %v", env["status"])
			}
			if tt.field != "" {
				assertFieldError(t, env, tt.field)
			}
			assertNoInternals(t, rec.Body.String())
			if svc.calls != 0 {
				t.Fatalf("service must not be called, calls = %d", svc.calls)
			}
		})
	}
}

func TestGaugeMasterHandlers_Create_OptionalFieldsOmitted(t *testing.T) {
	svc := okGaugeMasterService()
	body := gaugeBodyWith(map[string]any{"paymentConditions": nil, "deptId": nil, "lastCalibrationDate": nil, "make": nil})
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodPost, testGaugeMasterBase+"/", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if svc.gotGaugeMaster.LastCalibrationDate != nil {
		t.Fatalf("LastCalibrationDate = %v, want nil so the service defaults it", svc.gotGaugeMaster.LastCalibrationDate)
	}
	if svc.gotGaugeMaster.DeptID != nil {
		t.Fatalf("DeptID = %v, want nil", svc.gotGaugeMaster.DeptID)
	}
}

func TestGaugeMasterHandlers_Create_PassesTrimmedEntity(t *testing.T) {
	svc := okGaugeMasterService()
	body := gaugeBodyWith(map[string]any{"gaugeDesc": "  Vernier Caliper  ", "make": "  Mitutoyo "})
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodPost, testGaugeMasterBase+"/", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	g := svc.gotGaugeMaster
	if g.GaugeDesc != "Vernier Caliper" || g.Make != "Mitutoyo" {
		t.Fatalf("strings not trimmed: %q %q", g.GaugeDesc, g.Make)
	}
	if g.PlantID != 1 || g.BuID != 3 || g.CalibrationFrequencyMonths != 12 {
		t.Fatalf("unexpected entity: %+v", g)
	}
	if g.DeptID == nil || *g.DeptID != 2 {
		t.Fatalf("DeptID = %v", g.DeptID)
	}
	wantReg := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	if !g.RegistrationDate.Equal(wantReg) {
		t.Fatalf("RegistrationDate = %v", g.RegistrationDate)
	}
}

func TestGaugeMasterHandlers_ServerOwnedFieldsIgnored(t *testing.T) {
	extras := map[string]any{
		"id":                  999,
		"uuid":                "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		"gaugeId":             "R/Hack/XX/ZZ/9999",
		"nextCalibrationDate": "2099-01-01",
		"createdBy":           55,
		"updatedBy":           56,
		"actorId":             77,
		"ActorID":             78,
		"createdAt":           "2000-01-01T00:00:00Z",
		"updatedAt":           "2000-01-01T00:00:00Z",
	}
	paths := []struct {
		name, method, path string
	}{
		{"create", http.MethodPost, testGaugeMasterBase + "/"},
		{"update", http.MethodPut, testGaugeMasterBase + "/" + testGaugeMasterUUID},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			svc := okGaugeMasterService()
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), p.method, p.path, gaugeBodyWith(extras))
			if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
			}
			g := svc.gotGaugeMaster
			if g.ActorID != commonConstants.GaugeStaticUserID {
				t.Fatalf("ActorID = %d, want %d", g.ActorID, commonConstants.GaugeStaticUserID)
			}
			if g.ID != 0 || g.UUID != "" || g.GaugeID != "" || g.IDStem != "" {
				t.Fatalf("client set server-owned identity: %+v", g)
			}
			if !g.NextCalibrationDate.IsZero() {
				t.Fatalf("NextCalibrationDate = %v, want zero", g.NextCalibrationDate)
			}
			if !g.CreatedAt.IsZero() || g.UpdatedAt != nil {
				t.Fatalf("client set timestamps: %v %v", g.CreatedAt, g.UpdatedAt)
			}
		})
	}
}

func TestGaugeMasterHandlers_ServiceErrors(t *testing.T) {
	errs := []struct {
		name string
		err  errors.Response
		code int
		msg  string
	}{
		{"bad request", errors.ResponseBadRequestError("plantId does not exist"), http.StatusBadRequest, "plantId does not exist"},
		{"not found", errors.ResponseNotFoundError("not found"), http.StatusNotFound, "not found"},
		{"conflict", errors.ResponseConflictError("gauge already exists"), http.StatusConflict, "gauge already exists"},
		{"internal", errors.ResponseInternalServerError("internal server error"), http.StatusInternalServerError, "internal server error"},
	}
	ops := []struct {
		name, method, path, body string
	}{
		{"create", http.MethodPost, testGaugeMasterBase + "/", gaugeBodyWith(nil)},
		{"get", http.MethodGet, testGaugeMasterBase + "/" + testGaugeMasterUUID, ""},
		{"update", http.MethodPut, testGaugeMasterBase + "/" + testGaugeMasterUUID, gaugeBodyWith(nil)},
		{"delete", http.MethodDelete, testGaugeMasterBase + "/" + testGaugeMasterUUID, ""},
	}
	for _, op := range ops {
		for _, e := range errs {
			t.Run(op.name+" "+e.name, func(t *testing.T) {
				svc := gaugeServiceReturning(e.err)
				rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), op.method, op.path, op.body)
				if rec.Code != e.code {
					t.Fatalf("status = %d, want %d; body=%s", rec.Code, e.code, rec.Body.String())
				}
				env := decodeEnvelope(t, rec)
				if env["status"] != "FAILED" || env["message"] != e.msg {
					t.Fatalf("unexpected envelope: %s", rec.Body.String())
				}
				if d, present := env["data"]; present && d != nil {
					t.Fatalf("error response must not carry data: %v", d)
				}
				assertNoInternals(t, rec.Body.String())
			})
		}
	}
}

func TestGaugeMasterHandlers_Get(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := okGaugeMasterService()
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, testGaugeMasterBase+"/"+testGaugeMasterUUID, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		env := decodeEnvelope(t, rec)
		if env["status"] != "SUCCESS" || env["message"] != "gauge fetched successfully" {
			t.Fatalf("unexpected envelope: %s", rec.Body.String())
		}
		data, _ := env["data"].(map[string]any)
		for _, k := range []string{"uuid", "gaugeId", "plantName", "buName", "buCode", "createdByName", "nextCalibrationDate"} {
			if _, ok := data[k]; !ok {
				t.Fatalf("data missing %q: %v", k, data)
			}
		}
		if _, leaked := data["id"]; leaked {
			t.Fatalf("numeric id must not be in the response")
		}
		if svc.gotUUID != testGaugeMasterUUID {
			t.Fatalf("service got uuid %q", svc.gotUUID)
		}
	})
	t.Run("uppercase uuid is normalized", func(t *testing.T) {
		svc := okGaugeMasterService()
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, testGaugeMasterBase+"/"+strings.ToUpper(testGaugeMasterUUID), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
		if svc.gotUUID != testGaugeMasterUUID {
			t.Fatalf("service got uuid %q, want lower case", svc.gotUUID)
		}
	})
}

func TestGaugeMasterHandlers_InvalidUUID(t *testing.T) {
	ops := []struct {
		name, method, body string
	}{
		{"get", http.MethodGet, ""},
		{"update", http.MethodPut, gaugeBodyWith(nil)},
		{"delete", http.MethodDelete, ""},
	}
	ids := []string{"abc", "123", "6f1c2d3e-4a5b-4c6d-8e7f", "not-a-uuid-at-all-not-a-uuid-at-all!!", "%20"}
	for _, op := range ops {
		for _, id := range ids {
			t.Run(op.name+" "+id, func(t *testing.T) {
				svc := okGaugeMasterService()
				rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), op.method, testGaugeMasterBase+"/"+id, op.body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
				}
				env := decodeEnvelope(t, rec)
				if env["status"] != "FAILED" || env["message"] != "invalid gauge uuid" {
					t.Fatalf("unexpected envelope: %s", rec.Body.String())
				}
				assertNoInternals(t, rec.Body.String())
				if svc.calls != 0 {
					t.Fatalf("service must not be called")
				}
			})
		}
	}
}

func TestGaugeMasterHandlers_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := okGaugeMasterService()
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodPut, testGaugeMasterBase+"/"+testGaugeMasterUUID, gaugeBodyWith(nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		env := decodeEnvelope(t, rec)
		if env["status"] != "SUCCESS" || env["message"] != "gauge updated successfully" {
			t.Fatalf("unexpected envelope: %s", rec.Body.String())
		}
		if data, _ := env["data"].(map[string]any); data["uuid"] != testGaugeMasterUUID {
			t.Fatalf("unexpected data: %v", env["data"])
		}
		if svc.gotUUID != testGaugeMasterUUID {
			t.Fatalf("service got uuid %q", svc.gotUUID)
		}
		if svc.gotGaugeMaster.LastCalibrationDate == nil {
			t.Fatalf("LastCalibrationDate not passed")
		}
	})

	validationCases := []struct {
		name  string
		body  string
		field string
	}{
		{"missing lastCalibrationDate", gaugeBodyWith(map[string]any{"lastCalibrationDate": nil}), "lastCalibrationDate"},
		{"blank lastCalibrationDate", gaugeBodyWith(map[string]any{"lastCalibrationDate": "  "}), "lastCalibrationDate"},
		{"bad lastCalibrationDate", gaugeBodyWith(map[string]any{"lastCalibrationDate": "April 1"}), "lastCalibrationDate"},
		{"invalid json", `{`, ""},
		{"empty body", ``, ""},
		{"invalid enum", gaugeBodyWith(map[string]any{"gaugeStatus": "BROKEN"}), "gaugeStatus"},
		{"invalid frequency", gaugeBodyWith(map[string]any{"calibrationFrequencyMonths": 7}), "calibrationFrequencyMonths"},
		{"missing gaugeDesc", gaugeBodyWith(map[string]any{"gaugeDesc": nil}), "gaugeDesc"},
	}
	for _, tt := range validationCases {
		t.Run(tt.name, func(t *testing.T) {
			svc := okGaugeMasterService()
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodPut, testGaugeMasterBase+"/"+testGaugeMasterUUID, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			if tt.field != "" {
				assertFieldError(t, env, tt.field)
			}
			assertNoInternals(t, rec.Body.String())
			if svc.calls != 0 {
				t.Fatalf("service must not be called")
			}
		})
	}
}

func TestGaugeMasterHandlers_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := okGaugeMasterService()
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodDelete, testGaugeMasterBase+"/"+testGaugeMasterUUID, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		env := decodeEnvelope(t, rec)
		if env["status"] != "SUCCESS" || env["message"] != "gauge deleted successfully" {
			t.Fatalf("unexpected envelope: %s", rec.Body.String())
		}
		if d, present := env["data"]; present && d != nil {
			t.Fatalf("data = %v, want none", d)
		}
		if svc.gotUUID != testGaugeMasterUUID {
			t.Fatalf("service got uuid %q", svc.gotUUID)
		}
	})
	t.Run("referenced gauge returns 409", func(t *testing.T) {
		svc := okGaugeMasterService()
		svc.deleteFn = func(context.Context, string) errors.Response {
			return errors.ResponseConflictError("gauge is referenced by an open record")
		}
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodDelete, testGaugeMasterBase+"/"+testGaugeMasterUUID, "")
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		env := decodeEnvelope(t, rec)
		if env["message"] != "gauge is referenced by an open record" {
			t.Fatalf("unexpected message: %v", env["message"])
		}
	})
}

// TestGaugeMasterHandlers_DropdownRouteNotCapturedByUUID guards the route order from registry.go.
func TestGaugeMasterHandlers_DropdownRouteNotCapturedByUUID(t *testing.T) {
	svc := okGaugeMasterService()
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, testGaugeMasterBase+"/dropdown", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if svc.gotUUID != "" {
		t.Fatalf("dropdown was routed to the get handler")
	}
}

// listGaugeMasterURL builds the list URL with properly escaped query parameters.
func listGaugeMasterURL(params map[string]string) string {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	if len(q) == 0 {
		return testGaugeMasterBase + "/"
	}
	return testGaugeMasterBase + "/?" + q.Encode()
}

// listGaugeMasterServiceReturning builds a fake whose list call returns the given rows.
func listGaugeMasterServiceReturning(total int, items []entity.GaugeMasterListItem) *fakeGaugeMasterService {
	svc := okGaugeMasterService()
	svc.listFn = func(context.Context, *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
		return total, items, nil
	}
	return svc
}

func TestGaugeMasterHandlers_List_PageAndSearch(t *testing.T) {
	tests := []struct {
		name       string
		params     map[string]string
		wantPage   int
		wantSearch string
	}{
		{"default page", nil, 1, ""},
		{"explicit page", map[string]string{"page": "3"}, 3, ""},
		{"page at max", map[string]string{"page": "100000"}, 100000, ""},
		{"search passed to service", map[string]string{"search": "Vernier"}, 1, "Vernier"},
		{"search is trimmed", map[string]string{"search": "  R/Vasai  "}, 1, "R/Vasai"},
		{"search with wildcard chars is passed unchanged", map[string]string{"search": "50%_a"}, 1, "50%_a"},
		{"search of exactly 100 chars", map[string]string{"search": strings.Repeat("a", 100)}, 1, strings.Repeat("a", 100)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := listGaugeMasterServiceReturning(0, []entity.GaugeMasterListItem{})
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(tt.params), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
			}
			if svc.gotListFilter == nil {
				t.Fatalf("service was not called")
			}
			if svc.gotListFilter.Page != tt.wantPage {
				t.Fatalf("Page = %d, want %d", svc.gotListFilter.Page, tt.wantPage)
			}
			if svc.gotListFilter.SearchString != tt.wantSearch {
				t.Fatalf("SearchString = %q, want %q", svc.gotListFilter.SearchString, tt.wantSearch)
			}
			if len(svc.gotListFilter.Filters) != 0 || svc.gotListFilter.SortOption.SortBy != "" {
				t.Fatalf("unexpected filters or sort: %+v", svc.gotListFilter)
			}
		})
	}
}

func TestGaugeMasterHandlers_List_InvalidInputs(t *testing.T) {
	manyFilters := make([]string, 11)
	for i := range manyFilters {
		manyFilters[i] = `{"Field":"GaugeType","Condition":"equals","FilterValues":["VARIABLE"]}`
	}
	manyValues := make([]string, 51)
	for i := range manyValues {
		manyValues[i] = `"v"`
	}
	tests := []struct {
		name   string
		params map[string]string
	}{
		{"page zero", map[string]string{"page": "0"}},
		{"page negative", map[string]string{"page": "-1"}},
		{"page non-numeric", map[string]string{"page": "abc"}},
		{"page decimal", map[string]string{"page": "1.5"}},
		{"page over max", map[string]string{"page": "100001"}},
		{"search too long", map[string]string{"search": strings.Repeat("a", 101)}},
		{"filter on non-whitelisted field", map[string]string{"filtersJSON": `[{"Field":"Password","Condition":"equals","FilterValues":["x"]}]`}},
		{"filter on column name instead of field", map[string]string{"filtersJSON": `[{"Field":"plant_id","Condition":"equals","FilterValues":["1"]}]`}},
		{"one valid and one non-whitelisted filter", map[string]string{"filtersJSON": `[{"Field":"PlantID","Condition":"equals","FilterValues":["1"]},{"Field":"DeletedAt","Condition":"equals","FilterValues":["x"]}]`}},
		{"malformed filtersJSON", map[string]string{"filtersJSON": `[{"Field":`}},
		{"filtersJSON not an array", map[string]string{"filtersJSON": `{"Field":"PlantID"}`}},
		{"too many filters", map[string]string{"filtersJSON": "[" + strings.Join(manyFilters, ",") + "]"}},
		{"too many filter values", map[string]string{"filtersJSON": `[{"Field":"GaugeType","Condition":"equals","FilterValues":[` + strings.Join(manyValues, ",") + `]}]`}},
		{"filtersJSON over size limit", map[string]string{"filtersJSON": `[{"Field":"GaugeType","FilterValues":["` + strings.Repeat("a", 5000) + `"]}]`}},
		{"sort on non-whitelisted field", map[string]string{"sortOptionJSON": `{"SortBy":"Password","SortType":"ASC"}`}},
		{"sort on raw SQL", map[string]string{"sortOptionJSON": `{"SortBy":"created_at; DROP TABLE gauge_master","SortType":"ASC"}`}},
		{"sort without sortBy", map[string]string{"sortOptionJSON": `{"SortType":"ASC"}`}},
		{"malformed sortOptionJSON", map[string]string{"sortOptionJSON": `{"SortBy":`}},
		{"sortOptionJSON over size limit", map[string]string{"sortOptionJSON": `{"SortBy":"` + strings.Repeat("a", 5000) + `"}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := listGaugeMasterServiceReturning(0, []entity.GaugeMasterListItem{})
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(tt.params), "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			if env["status"] != "FAILED" {
				t.Fatalf("status field = %v", env["status"])
			}
			if msg, _ := env["message"].(string); msg == "" {
				t.Fatalf("message must be a non-empty string: %v", env["message"])
			}
			if d, present := env["data"]; present && d != nil {
				t.Fatalf("error response must not carry data: %v", d)
			}
			assertNoInternals(t, rec.Body.String())
			if svc.calls != 0 {
				t.Fatalf("service must not be called, calls = %d", svc.calls)
			}
		})
	}
}

func TestGaugeMasterHandlers_List_WhitelistedFilters(t *testing.T) {
	for _, field := range gaugeFilterFields {
		t.Run("filter "+field, func(t *testing.T) {
			svc := listGaugeMasterServiceReturning(0, []entity.GaugeMasterListItem{})
			raw := `[{"Field":"` + field + `","Condition":"equals","FilterValues":[" A ","B"]}]`
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(map[string]string{"filtersJSON": raw}), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
			}
			got := svc.gotListFilter.Filters
			if len(got) != 1 || got[0].Field != field || got[0].Condition != "equals" {
				t.Fatalf("unexpected filters: %+v", got)
			}
			if len(got[0].FilterValues) != 2 || got[0].FilterValues[0] != "A" || got[0].FilterValues[1] != "B" {
				t.Fatalf("filter values not passed trimmed: %v", got[0].FilterValues)
			}
		})
	}

	t.Run("several filters combined with search and sort", func(t *testing.T) {
		svc := listGaugeMasterServiceReturning(0, []entity.GaugeMasterListItem{})
		params := map[string]string{
			"page":           "2",
			"search":         "caliper",
			"filtersJSON":    `[{"Field":"PlantID","Condition":"equals","FilterValues":["1"]},{"Field":"GaugeStatus","Condition":"equals","FilterValues":["IN_USE"]}]`,
			"sortOptionJSON": `{"SortBy":"GaugeID","SortType":"ASC"}`,
		}
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(params), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		f := svc.gotListFilter
		if f.Page != 2 || f.SearchString != "caliper" || len(f.Filters) != 2 || f.SortOption.SortBy != "GaugeID" {
			t.Fatalf("unexpected filter: %+v", f)
		}
	})

	t.Run("exactly 10 filters is accepted", func(t *testing.T) {
		svc := listGaugeMasterServiceReturning(0, []entity.GaugeMasterListItem{})
		one := `{"Field":"GaugeType","Condition":"equals","FilterValues":["VARIABLE"]}`
		raw := "[" + strings.Repeat(one+",", 9) + one + "]"
		rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(map[string]string{"filtersJSON": raw}), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		if len(svc.gotListFilter.Filters) != 10 {
			t.Fatalf("filters = %d", len(svc.gotListFilter.Filters))
		}
	})
}

func TestGaugeMasterHandlers_List_WhitelistedSort(t *testing.T) {
	for _, field := range gaugeSortFields {
		for _, dir := range []string{"ASC", "DESC"} {
			t.Run("sort "+field+" "+dir, func(t *testing.T) {
				svc := listGaugeMasterServiceReturning(0, []entity.GaugeMasterListItem{})
				raw := `{"SortBy":"` + field + `","SortType":"` + dir + `"}`
				rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(map[string]string{"sortOptionJSON": raw}), "")
				if rec.Code != http.StatusOK {
					t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
				}
				got := svc.gotListFilter.SortOption
				if got.SortBy != field || got.SortType != dir {
					t.Fatalf("SortOption = %+v", got)
				}
			})
		}
	}
}

func TestGaugeMasterHandlers_List_ResponseShape(t *testing.T) {
	created := time.Date(2026, 4, 1, 10, 30, 0, 0, time.UTC)
	items := []entity.GaugeMasterListItem{
		{
			UUID: testGaugeMasterUUID, GaugeID: "R/Vasai/TRF/VC/0001", GaugeDesc: "Vernier Caliper 0-150mm",
			GaugeType: "VARIABLE", PlantName: "Vasai", BuName: "Transformers",
			CreatedAt: created, CreatedByName: "Admin User", GaugeStatus: "IN_USE",
		},
		{
			UUID: "7a2d3e4f-5b6c-4d7e-8f90-1b2c3d4e5f60", GaugeID: "R/Vasai/TRF/VC/0002", GaugeDesc: "Vernier Caliper 0-300mm",
			GaugeType: "VARIABLE", PlantName: "Vasai", BuName: "Transformers",
			CreatedAt: created, CreatedByName: "Admin User", GaugeStatus: "UNDER_CALIBRATION",
		},
	}
	svc := listGaugeMasterServiceReturning(25, items)
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(nil), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env["status"] != "SUCCESS" || env["message"] != "gauges fetched successfully" {
		t.Fatalf("unexpected envelope: %s", rec.Body.String())
	}
	data, ok := env["data"].(map[string]any)
	if !ok {
		t.Fatalf("data missing: %s", rec.Body.String())
	}
	if len(data) != 3 {
		t.Fatalf("data keys = %v, want totalRecords, noOfRecordsPerPage, gauges", data)
	}
	if data["totalRecords"] != float64(25) {
		t.Fatalf("totalRecords = %v", data["totalRecords"])
	}
	if commonConstants.NO_OF_RECORDS_PER_PAGE != 10 || data["noOfRecordsPerPage"] != float64(10) {
		t.Fatalf("noOfRecordsPerPage = %v", data["noOfRecordsPerPage"])
	}
	rows, ok := data["gauges"].([]any)
	if !ok || len(rows) != 2 {
		t.Fatalf("gauges = %v", data["gauges"])
	}
	wantKeys := []string{"uuid", "gaugeId", "gaugeDesc", "gaugeType", "plantName", "buName", "createdAt", "createdByName", "gaugeStatus"}
	for i, r := range rows {
		row, _ := r.(map[string]any)
		if len(row) != len(wantKeys) {
			t.Fatalf("row %d keys = %v, want exactly %v", i, row, wantKeys)
		}
		for _, k := range wantKeys {
			if _, present := row[k]; !present {
				t.Fatalf("row %d missing %q: %v", i, k, row)
			}
		}
	}
	first, _ := rows[0].(map[string]any)
	if first["uuid"] != testGaugeMasterUUID || first["gaugeId"] != "R/Vasai/TRF/VC/0001" ||
		first["gaugeStatus"] != "IN_USE" || first["createdByName"] != "Admin User" ||
		first["plantName"] != "Vasai" || first["buName"] != "Transformers" {
		t.Fatalf("unexpected first row: %v", first)
	}
	if first["createdAt"] != "2026-04-01T10:30:00Z" {
		t.Fatalf("createdAt = %v", first["createdAt"])
	}
}

func TestGaugeMasterHandlers_List_EmptyResult(t *testing.T) {
	tests := []struct {
		name  string
		items []entity.GaugeMasterListItem
	}{
		{"empty slice", []entity.GaugeMasterListItem{}},
		{"nil slice", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := listGaugeMasterServiceReturning(0, tt.items)
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(nil), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			data, _ := env["data"].(map[string]any)
			rows, ok := data["gauges"].([]any)
			if !ok || len(rows) != 0 {
				t.Fatalf("gauges must be an empty array, got %v (body=%s)", data["gauges"], rec.Body.String())
			}
			if data["totalRecords"] != float64(0) {
				t.Fatalf("totalRecords = %v", data["totalRecords"])
			}
			if !strings.Contains(rec.Body.String(), `"gauges":[]`) {
				t.Fatalf("gauges serialized as null: %s", rec.Body.String())
			}
		})
	}
}

func TestGaugeMasterHandlers_List_ServiceErrors(t *testing.T) {
	tests := []struct {
		name string
		err  errors.Response
		code int
		msg  string
	}{
		{"internal", errors.ResponseInternalServerError("internal server error"), http.StatusInternalServerError, "internal server error"},
		{"bad request", errors.ResponseBadRequestError("invalid filters"), http.StatusBadRequest, "invalid filters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := okGaugeMasterService()
			svc.listFn = func(context.Context, *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
				return 0, nil, tt.err
			}
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, listGaugeMasterURL(nil), "")
			if rec.Code != tt.code {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			if env["status"] != "FAILED" || env["message"] != tt.msg {
				t.Fatalf("unexpected envelope: %s", rec.Body.String())
			}
			if d, present := env["data"]; present && d != nil {
				t.Fatalf("error response must not carry data: %v", d)
			}
			assertNoInternals(t, rec.Body.String())
		})
	}
}

// dropdownGaugeMasterURL builds the dropdown URL with escaped query parameters.
func dropdownGaugeMasterURL(params map[string]string) string {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	if len(q) == 0 {
		return testGaugeMasterBase + "/dropdown"
	}
	return testGaugeMasterBase + "/dropdown?" + q.Encode()
}

// dropdownGaugeMasterServiceReturning builds a fake whose dropdown call returns the given items.
func dropdownGaugeMasterServiceReturning(items []entity.GaugeMasterDropdownItem) *fakeGaugeMasterService {
	svc := okGaugeMasterService()
	svc.dropdownFn = func(context.Context, entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
		return items, nil
	}
	return svc
}

func TestGaugeMasterHandlers_Dropdown_ResponseShape(t *testing.T) {
	items := []entity.GaugeMasterDropdownItem{
		{ID: 12, UUID: testGaugeMasterUUID, GaugeDesc: "Vernier Caliper 0-150mm", GaugeID: "R/Vasai/TRF/VC/0001"},
		{ID: 13, UUID: "7a2d3e4f-5b6c-4d7e-8f90-1b2c3d4e5f60", GaugeDesc: "Micrometer", GaugeID: "R/Vasai/TRF/M/0001"},
	}
	svc := dropdownGaugeMasterServiceReturning(items)
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, dropdownGaugeMasterURL(nil), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	env := decodeEnvelope(t, rec)
	if env["status"] != "SUCCESS" || env["message"] != "gauges fetched successfully" {
		t.Fatalf("unexpected envelope: %s", rec.Body.String())
	}
	rows, ok := env["data"].([]any)
	if !ok || len(rows) != 2 {
		t.Fatalf("data must be an array of 2 items, got %v", env["data"])
	}
	wantKeys := []string{"id", "uuid", "gaugeDesc", "gaugeId"}
	for i, r := range rows {
		row, _ := r.(map[string]any)
		if len(row) != len(wantKeys) {
			t.Fatalf("row %d keys = %v, want exactly %v", i, row, wantKeys)
		}
		for _, k := range wantKeys {
			if _, present := row[k]; !present {
				t.Fatalf("row %d missing %q: %v", i, k, row)
			}
		}
	}
	first, _ := rows[0].(map[string]any)
	if first["id"] != float64(12) || first["uuid"] != testGaugeMasterUUID ||
		first["gaugeDesc"] != "Vernier Caliper 0-150mm" || first["gaugeId"] != "R/Vasai/TRF/VC/0001" {
		t.Fatalf("unexpected first row: %v", first)
	}
}

func TestGaugeMasterHandlers_Dropdown_EmptyResult(t *testing.T) {
	tests := []struct {
		name  string
		items []entity.GaugeMasterDropdownItem
	}{
		{"empty slice", []entity.GaugeMasterDropdownItem{}},
		{"nil slice", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := dropdownGaugeMasterServiceReturning(tt.items)
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, dropdownGaugeMasterURL(nil), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			rows, ok := env["data"].([]any)
			if !ok || len(rows) != 0 {
				t.Fatalf("data must be an empty array, got %v (body=%s)", env["data"], rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"data":[]`) {
				t.Fatalf("data serialized as null: %s", rec.Body.String())
			}
		})
	}
}

func TestGaugeMasterHandlers_Dropdown_NotRoutedToUUID(t *testing.T) {
	svc := dropdownGaugeMasterServiceReturning([]entity.GaugeMasterDropdownItem{})
	getCalled := false
	svc.getFn = func(context.Context, string) (entity.GaugeMaster, errors.Response) {
		getCalled = true
		return entity.GaugeMaster{}, nil
	}
	dropdownCalled := false
	svc.dropdownFn = func(context.Context, entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
		dropdownCalled = true
		return []entity.GaugeMasterDropdownItem{}, nil
	}
	rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, dropdownGaugeMasterURL(nil), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if getCalled || svc.gotUUID != "" {
		t.Fatalf("dropdown was routed to the get handler")
	}
	if !dropdownCalled {
		t.Fatalf("dropdown service was not called")
	}
	if strings.Contains(rec.Body.String(), "invalid gauge uuid") {
		t.Fatalf("unexpected uuid error: %s", rec.Body.String())
	}
}

func TestGaugeMasterHandlers_Dropdown_FiltersReachService(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]string
		want   entity.GaugeMasterDropdownQuery
	}{
		{"no filters gives zero-value query", nil, entity.GaugeMasterDropdownQuery{}},
		{"plantId only", map[string]string{"plantId": "2"}, entity.GaugeMasterDropdownQuery{PlantID: 2}},
		{"buId only", map[string]string{"buId": "3"}, entity.GaugeMasterDropdownQuery{BuID: 3}},
		{"gaugeStatus only", map[string]string{"gaugeStatus": "IN_USE"}, entity.GaugeMasterDropdownQuery{GaugeStatus: "IN_USE"}},
		{"under calibration status", map[string]string{"gaugeStatus": "UNDER_CALIBRATION"}, entity.GaugeMasterDropdownQuery{GaugeStatus: "UNDER_CALIBRATION"}},
		{"q only", map[string]string{"q": "caliper"}, entity.GaugeMasterDropdownQuery{Search: "caliper"}},
		{"q is trimmed", map[string]string{"q": "  R/Vasai  "}, entity.GaugeMasterDropdownQuery{Search: "R/Vasai"}},
		{"q with wildcard chars passed unchanged", map[string]string{"q": "50%_a"}, entity.GaugeMasterDropdownQuery{Search: "50%_a"}},
		{"q of exactly 100 chars", map[string]string{"q": strings.Repeat("a", 100)}, entity.GaugeMasterDropdownQuery{Search: strings.Repeat("a", 100)}},
		{"blank q is ignored", map[string]string{"q": "   "}, entity.GaugeMasterDropdownQuery{}},
		{"empty plantId is ignored", map[string]string{"plantId": ""}, entity.GaugeMasterDropdownQuery{}},
		{"plantId is trimmed", map[string]string{"plantId": " 7 "}, entity.GaugeMasterDropdownQuery{PlantID: 7}},
		{
			"all combined",
			map[string]string{"plantId": "1", "buId": "3", "gaugeStatus": "IN_USE", "q": " vernier "},
			entity.GaugeMasterDropdownQuery{PlantID: 1, BuID: 3, GaugeStatus: "IN_USE", Search: "vernier"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := dropdownGaugeMasterServiceReturning([]entity.GaugeMasterDropdownItem{})
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, dropdownGaugeMasterURL(tt.params), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
			}
			if svc.calls != 1 {
				t.Fatalf("service calls = %d, want 1", svc.calls)
			}
			if svc.gotDropdownQ != tt.want {
				t.Fatalf("query = %+v, want %+v", svc.gotDropdownQ, tt.want)
			}
		})
	}
}

func TestGaugeMasterHandlers_Dropdown_InvalidInputs(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]string
	}{
		{"plantId zero", map[string]string{"plantId": "0"}},
		{"plantId negative", map[string]string{"plantId": "-1"}},
		{"plantId non-numeric", map[string]string{"plantId": "abc"}},
		{"plantId decimal", map[string]string{"plantId": "1.5"}},
		{"plantId huge", map[string]string{"plantId": "99999999999999999999"}},
		{"buId zero", map[string]string{"buId": "0"}},
		{"buId negative", map[string]string{"buId": "-5"}},
		{"buId non-numeric", map[string]string{"buId": "x1"}},
		{"buId huge", map[string]string{"buId": "99999999999999999999"}},
		{"gaugeStatus unknown", map[string]string{"gaugeStatus": "BROKEN"}},
		{"gaugeStatus wrong case", map[string]string{"gaugeStatus": "in_use"}},
		{"gaugeStatus sql", map[string]string{"gaugeStatus": "IN_USE' OR '1'='1"}},
		{"q too long", map[string]string{"q": strings.Repeat("a", 101)}},
		{"valid plantId with invalid buId", map[string]string{"plantId": "1", "buId": "0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := dropdownGaugeMasterServiceReturning([]entity.GaugeMasterDropdownItem{})
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, dropdownGaugeMasterURL(tt.params), "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			if env["status"] != "FAILED" {
				t.Fatalf("status field = %v", env["status"])
			}
			if msg, _ := env["message"].(string); msg == "" {
				t.Fatalf("message must be a non-empty string: %v", env["message"])
			}
			if d, present := env["data"]; present && d != nil {
				t.Fatalf("error response must not carry data: %v", d)
			}
			assertNoInternals(t, rec.Body.String())
			if svc.calls != 0 {
				t.Fatalf("service must not be called, calls = %d", svc.calls)
			}
		})
	}
}

func TestGaugeMasterHandlers_Dropdown_ServiceErrors(t *testing.T) {
	tests := []struct {
		name string
		err  errors.Response
		code int
		msg  string
	}{
		{"internal", errors.ResponseInternalServerError("internal server error"), http.StatusInternalServerError, "internal server error"},
		{"bad request", errors.ResponseBadRequestError("invalid filters"), http.StatusBadRequest, "invalid filters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := okGaugeMasterService()
			svc.dropdownFn = func(context.Context, entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
				return nil, tt.err
			}
			rec := doGaugeMasterRequest(newGaugeMasterRouter(svc), http.MethodGet, dropdownGaugeMasterURL(nil), "")
			if rec.Code != tt.code {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.code, rec.Body.String())
			}
			env := decodeEnvelope(t, rec)
			if env["status"] != "FAILED" || env["message"] != tt.msg {
				t.Fatalf("unexpected envelope: %s", rec.Body.String())
			}
			if d, present := env["data"]; present && d != nil {
				t.Fatalf("error response must not carry data: %v", d)
			}
			assertNoInternals(t, rec.Body.String())
		})
	}
}
