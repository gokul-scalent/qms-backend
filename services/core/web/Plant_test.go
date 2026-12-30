package web

import (
	"context"
	"encoding/json"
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

const (
	testPlantBase = "/qms-core/api/v1/plants"
	testPlantID   = "3f2b8c1e-5d4a-4e7b-9a10-1c2d3e4f5a6b"
)

// fakePlantService is a hand-written fake of service.PlantService.
type fakePlantService struct {
	createFn  func(ctx context.Context, p entity.Plant) (entity.Plant, errors.Response)
	getFn     func(ctx context.Context, id string) (entity.Plant, errors.Response)
	listFn    func(ctx context.Context, f *filters.ListFilter) (int, int, []entity.Plant, errors.Response)
	updateFn  func(ctx context.Context, id string, p entity.Plant) (entity.Plant, errors.Response)
	partialFn func(ctx context.Context, id string, p entity.Plant) errors.Response
	deleteFn  func(ctx context.Context, id string) errors.Response
	calls     int
}

func (f *fakePlantService) CreatePlant(ctx context.Context, p entity.Plant) (entity.Plant, errors.Response) {
	f.calls++
	return f.createFn(ctx, p)
}

func (f *fakePlantService) GetPlantByUUID(ctx context.Context, id string) (entity.Plant, errors.Response) {
	f.calls++
	return f.getFn(ctx, id)
}

func (f *fakePlantService) ListPlants(ctx context.Context, fl *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
	f.calls++
	return f.listFn(ctx, fl)
}

func (f *fakePlantService) UpdatePlant(ctx context.Context, id string, p entity.Plant) (entity.Plant, errors.Response) {
	f.calls++
	return f.updateFn(ctx, id, p)
}

func (f *fakePlantService) PartialUpdatePlant(ctx context.Context, id string, p entity.Plant) errors.Response {
	f.calls++
	return f.partialFn(ctx, id, p)
}

func (f *fakePlantService) DeletePlant(ctx context.Context, id string) errors.Response {
	f.calls++
	return f.deleteFn(ctx, id)
}

func samplePlant() entity.Plant {
	return entity.Plant{
		ID:           7,
		PlantName:    "Pune Plant",
		AddressLine1: "Plot 1",
		CountryID:    1,
		CountryName:  "India",
		StateID:      2,
		StateName:    "Maharashtra",
		CityID:       3,
		CityName:     "Pune",
		Pincode:      "411001",
		Status:       "ACTIVE",
	}
}

// okPlantService returns a fake whose every method succeeds.
func okPlantService() *fakePlantService {
	return &fakePlantService{
		createFn: func(context.Context, entity.Plant) (entity.Plant, errors.Response) { return samplePlant(), nil },
		getFn:    func(context.Context, string) (entity.Plant, errors.Response) { return samplePlant(), nil },
		listFn: func(context.Context, *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
			return 1, 1, []entity.Plant{samplePlant()}, nil
		},
		updateFn:  func(context.Context, string, entity.Plant) (entity.Plant, errors.Response) { return samplePlant(), nil },
		partialFn: func(context.Context, string, entity.Plant) errors.Response { return nil },
		deleteFn:  func(context.Context, string) errors.Response { return nil },
	}
}

func newPlantRouter(svc *fakePlantService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{PlantService: svc}}
	router := gin.New()
	g := router.Group("/qms-core").Group("/api/v1/plants")
	g.POST("/", h.CreatePlantHandler)
	g.GET("/", h.ListPlantHandler)
	g.GET("/:id", h.GetPlantByIDHandler)
	g.PUT("/:id", h.UpdatePlantHandler)
	g.DELETE("/:id", h.DeletePlantHandler)
	return router
}

func doPlantRequest(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var env map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body is not JSON: %v; body=%q", err, rec.Body.String())
	}
	for _, k := range []string{"code", "status", "message"} {
		if _, ok := env[k]; !ok {
			t.Fatalf("envelope missing %q: %s", k, rec.Body.String())
		}
	}
	if int(env["code"].(float64)) != rec.Code {
		t.Fatalf("envelope code %v != HTTP status %d", env["code"], rec.Code)
	}
	return env
}

func assertNoInternals(t *testing.T, body string) {
	t.Helper()
	lower := strings.ToLower(body)
	for _, bad := range []string{"select ", "insert ", "update plants", "sql", "mysql", "driver", "error 1452", "foreign key", "goroutine", ".go:"} {
		if strings.Contains(lower, bad) {
			t.Fatalf("response leaks internals (%q): %s", bad, body)
		}
	}
}

func TestPlantHandlers_Create(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	const loc = `"countryId":1,"stateId":2,"cityId":3`
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCalls  int
	}{
		{"valid", `{"plantName":"Pune Plant","addressLine1":"Plot 1","addressLine2":"MIDC",` + loc + `,"pincode":"411001","status":"ACTIVE"}`, http.StatusCreated, 1},
		{"valid minimal", `{"plantName":"Pune Plant",` + loc + `}`, http.StatusCreated, 1},
		{"invalid json", `{"plantName":`, http.StatusBadRequest, 0},
		{"empty body", ``, http.StatusBadRequest, 0},
		{"missing plantName", `{` + loc + `}`, http.StatusBadRequest, 0},
		{"whitespace plantName", `{"plantName":"   ",` + loc + `}`, http.StatusBadRequest, 0},
		{"missing countryId", `{"plantName":"Pune Plant","stateId":2,"cityId":3}`, http.StatusBadRequest, 0},
		{"missing stateId", `{"plantName":"Pune Plant","countryId":1,"cityId":3}`, http.StatusBadRequest, 0},
		{"missing cityId", `{"plantName":"Pune Plant","countryId":1,"stateId":2}`, http.StatusBadRequest, 0},
		{"zero countryId", `{"plantName":"Pune Plant","countryId":0,"stateId":2,"cityId":3}`, http.StatusBadRequest, 0},
		{"negative cityId", `{"plantName":"Pune Plant","countryId":1,"stateId":2,"cityId":-3}`, http.StatusBadRequest, 0},
		{"countryId is a string", `{"plantName":"Pune Plant","countryId":"1","stateId":2,"cityId":3}`, http.StatusBadRequest, 0},
		{"bad status", `{"plantName":"Pune Plant",` + loc + `,"status":"DELETED"}`, http.StatusBadRequest, 0},
		{"plantName too long", `{"plantName":"` + long(151) + `",` + loc + `}`, http.StatusBadRequest, 0},
		{"plantName at max", `{"plantName":"` + long(150) + `",` + loc + `}`, http.StatusCreated, 1},
		{"addressLine1 too long", `{"plantName":"Pune Plant","addressLine1":"` + long(256) + `",` + loc + `}`, http.StatusBadRequest, 0},
		{"addressLine2 too long", `{"plantName":"Pune Plant","addressLine2":"` + long(256) + `",` + loc + `}`, http.StatusBadRequest, 0},
		{"addressLine2 at max", `{"plantName":"Pune Plant","addressLine2":"` + long(255) + `",` + loc + `}`, http.StatusCreated, 1},
		{"pincode too long", `{"plantName":"Pune Plant","pincode":"1234567",` + loc + `}`, http.StatusBadRequest, 0},
		{"pincode at max", `{"plantName":"Pune Plant","pincode":"123456",` + loc + `}`, http.StatusCreated, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := okPlantService()
			rec := doPlantRequest(newPlantRouter(svc), http.MethodPost, testPlantBase+"/", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if svc.calls != tt.wantCalls {
				t.Fatalf("service calls = %d, want %d", svc.calls, tt.wantCalls)
			}
			env := decodeEnvelope(t, rec)
			if tt.wantStatus == http.StatusCreated {
				if env["status"] != "SUCCESS" {
					t.Fatalf("status field = %v", env["status"])
				}
				if env["data"] != nil {
					t.Fatalf("create should not return data: %s", rec.Body.String())
				}
				return
			}
			if env["status"] != "FAILED" {
				t.Fatalf("status field = %v", env["status"])
			}
			assertNoInternals(t, rec.Body.String())
		})
	}
}

func TestPlantHandlers_Create_PassesTrimmedEntity(t *testing.T) {
	var got entity.Plant
	svc := okPlantService()
	svc.createFn = func(_ context.Context, p entity.Plant) (entity.Plant, errors.Response) {
		got = p
		return samplePlant(), nil
	}
	body := `{"plantName":"  Pune Plant ","addressLine1":" Plot 1 ","countryId":1,"stateId":2,"cityId":3,"pincode":"411001"}`
	rec := doPlantRequest(newPlantRouter(svc), http.MethodPost, testPlantBase+"/", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
	}
	if got.PlantName != "Pune Plant" || got.AddressLine1 != "Plot 1" || got.Pincode != "411001" ||
		got.CountryID != 1 || got.StateID != 2 || got.CityID != 3 {
		t.Fatalf("service received %+v", got)
	}
}

func TestPlantHandlers_Create_ValidationFieldErrors(t *testing.T) {
	rec := doPlantRequest(newPlantRouter(okPlantService()), http.MethodPost, testPlantBase+"/", `{"plantName":"Pune Plant","stateId":2,"cityId":3}`)
	env := decodeEnvelope(t, rec)
	msgs, ok := env["message"].([]any)
	if !ok || len(msgs) == 0 {
		t.Fatalf("message should be a list of field errors: %s", rec.Body.String())
	}
	found := false
	for _, m := range msgs {
		if f, _ := m.(map[string]any)["Field"].(string); f == "countryId" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected field error for countryId: %s", rec.Body.String())
	}
}

func TestPlantHandlers_InvalidID(t *testing.T) {
	body := `{"plantName":"Pune Plant","countryId":1,"stateId":2,"cityId":3}`
	tests := []struct {
		name   string
		method string
		body   string
	}{
		{"get", http.MethodGet, ""},
		{"update", http.MethodPut, body},
		{"delete", http.MethodDelete, ""},
	}
	for _, id := range []string{"abc", "0", "-1", "1.5", "4294967296", "7"} {
		for _, tt := range tests {
			t.Run(tt.name+" "+id, func(t *testing.T) {
				svc := okPlantService()
				rec := doPlantRequest(newPlantRouter(svc), tt.method, testPlantBase+"/"+id, tt.body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
				}
				if svc.calls != 0 {
					t.Fatalf("service must not be called, calls=%d", svc.calls)
				}
				if env := decodeEnvelope(t, rec); env["status"] != "FAILED" {
					t.Fatalf("status field = %v", env["status"])
				}
				assertNoInternals(t, rec.Body.String())
			})
		}
	}
}

func TestPlantHandlers_ServiceErrors(t *testing.T) {
	body := `{"plantName":"Pune Plant","countryId":1,"stateId":2,"cityId":3}`
	svcErrs := []struct {
		name string
		err  errors.Response
		want int
	}{
		{"not found", errors.ResponseNotFoundError("plant not found"), http.StatusNotFound},
		{"bad location", errors.ResponseBadRequestError("country, state and city are invalid or do not belong together"), http.StatusBadRequest},
		{"internal", errors.ResponseInternalServerError("internal server error"), http.StatusInternalServerError},
	}
	ops := []struct {
		name   string
		method string
		path   string
		body   string
		set    func(f *fakePlantService, e errors.Response)
	}{
		{"create", http.MethodPost, testPlantBase + "/", body, func(f *fakePlantService, e errors.Response) {
			f.createFn = func(context.Context, entity.Plant) (entity.Plant, errors.Response) { return entity.Plant{}, e }
		}},
		{"get", http.MethodGet, testPlantBase + "/" + testPlantID, "", func(f *fakePlantService, e errors.Response) {
			f.getFn = func(context.Context, string) (entity.Plant, errors.Response) { return entity.Plant{}, e }
		}},
		{"list", http.MethodGet, testPlantBase + "/", "", func(f *fakePlantService, e errors.Response) {
			f.listFn = func(context.Context, *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
				return 0, 0, nil, e
			}
		}},
		{"update", http.MethodPut, testPlantBase + "/" + testPlantID, body, func(f *fakePlantService, e errors.Response) {
			f.updateFn = func(context.Context, string, entity.Plant) (entity.Plant, errors.Response) { return entity.Plant{}, e }
		}},
		{"delete", http.MethodDelete, testPlantBase + "/" + testPlantID, "", func(f *fakePlantService, e errors.Response) {
			f.deleteFn = func(context.Context, string) errors.Response { return e }
		}},
	}
	for _, op := range ops {
		for _, se := range svcErrs {
			t.Run(op.name+" "+se.name, func(t *testing.T) {
				svc := okPlantService()
				op.set(svc, se.err)
				rec := doPlantRequest(newPlantRouter(svc), op.method, op.path, op.body)
				if rec.Code != se.want {
					t.Fatalf("status = %d, want %d; body=%s", rec.Code, se.want, rec.Body.String())
				}
				env := decodeEnvelope(t, rec)
				if env["status"] != "FAILED" {
					t.Fatalf("status field = %v", env["status"])
				}
				if env["message"] != se.err.Error() {
					t.Fatalf("message = %v, want %q", env["message"], se.err.Error())
				}
				assertNoInternals(t, rec.Body.String())
			})
		}
	}
}

func TestPlantHandlers_GetUpdateDeleteSuccess(t *testing.T) {
	body := `{"plantName":"Pune Plant","countryId":1,"stateId":2,"cityId":3}`
	tests := []struct {
		name     string
		method   string
		body     string
		wantData bool
	}{
		{"get", http.MethodGet, "", true},
		{"update", http.MethodPut, body, false},
		{"delete", http.MethodDelete, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotID string
			svc := okPlantService()
			svc.getFn = func(_ context.Context, id string) (entity.Plant, errors.Response) {
				gotID = id
				return samplePlant(), nil
			}
			svc.updateFn = func(_ context.Context, id string, _ entity.Plant) (entity.Plant, errors.Response) {
				gotID = id
				return samplePlant(), nil
			}
			svc.deleteFn = func(_ context.Context, id string) errors.Response {
				gotID = id
				return nil
			}
			rec := doPlantRequest(newPlantRouter(svc), tt.method, testPlantBase+"/"+testPlantID, tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
			}
			if gotID != testPlantID {
				t.Fatalf("service got id %q", gotID)
			}
			env := decodeEnvelope(t, rec)
			if env["status"] != "SUCCESS" {
				t.Fatalf("status field = %v", env["status"])
			}
			if tt.wantData && env["data"] == nil {
				t.Fatalf("data missing: %s", rec.Body.String())
			}
			if !tt.wantData && env["data"] != nil {
				t.Fatalf("delete should not return data: %s", rec.Body.String())
			}
		})
	}
}

func TestPlantHandlers_List(t *testing.T) {
	t.Run("success with default page", func(t *testing.T) {
		var got *filters.ListFilter
		svc := okPlantService()
		svc.listFn = func(_ context.Context, f *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
			got = f
			return 1, 1, []entity.Plant{samplePlant()}, nil
		}
		rec := doPlantRequest(newPlantRouter(svc), http.MethodGet, testPlantBase+"/", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
		}
		env := decodeEnvelope(t, rec)
		data, ok := env["data"].(map[string]any)
		if !ok {
			t.Fatalf("data missing: %s", rec.Body.String())
		}
		if data["totalRecords"].(float64) != 1 || data["totalFilteredRecords"].(float64) != 1 || data["noOfRecordsPerPage"].(float64) != 10 {
			t.Fatalf("unexpected pagination: %v", data)
		}
		if items, _ := data["plants"].([]any); len(items) != 1 {
			t.Fatalf("plants = %v", data["plants"])
		}
		if got == nil || got.Page != 1 {
			t.Fatalf("service filter = %+v", got)
		}
	})

	t.Run("empty list is an empty array", func(t *testing.T) {
		svc := okPlantService()
		svc.listFn = func(context.Context, *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
			return 0, 0, nil, nil
		}
		rec := doPlantRequest(newPlantRouter(svc), http.MethodGet, testPlantBase+"/", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
		data := decodeEnvelope(t, rec)["data"].(map[string]any)
		if items, ok := data["plants"].([]any); !ok || len(items) != 0 {
			t.Fatalf("plants = %v", data["plants"])
		}
	})

	t.Run("passes page search filters and sort", func(t *testing.T) {
		var got *filters.ListFilter
		svc := okPlantService()
		svc.listFn = func(_ context.Context, f *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
			got = f
			return 0, 0, nil, nil
		}
		q := url.Values{}
		q.Set("page", "3")
		q.Set("search", " pune ")
		q.Set("filtersJSON", `[{"field":"Status","condition":"equals","filterValues":["ACTIVE"]}]`)
		q.Set("sortOptionJSON", `{"sortBy":"PlantName","sortType":"asc"}`)
		rec := doPlantRequest(newPlantRouter(svc), http.MethodGet, testPlantBase+"/?"+q.Encode(), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d; body=%s", rec.Code, rec.Body.String())
		}
		if got == nil || got.Page != 3 || got.SearchString != "pune" || len(got.Filters) != 1 {
			t.Fatalf("service filter = %+v", got)
		}
	})

	manyFilters := "[" + strings.TrimSuffix(strings.Repeat(`{"field":"Status","condition":"equals","filterValues":["ACTIVE"]},`, 11), ",") + "]"
	bad := []struct {
		name  string
		key   string
		value string
	}{
		{"non-numeric page", "page", "abc"},
		{"zero page", "page", "0"},
		{"negative page", "page", "-1"},
		{"huge page", "page", "100001"},
		{"malformed filtersJSON", "filtersJSON", `[{"field":`},
		{"filtersJSON wrong type", "filtersJSON", `{"field":"Status"}`},
		{"too many filters", "filtersJSON", manyFilters},
		{"oversized filtersJSON", "filtersJSON", "[" + strings.Repeat(" ", 5000) + "]"},
		{"malformed sortOptionJSON", "sortOptionJSON", `{"sortBy":`},
		{"sortOptionJSON wrong type", "sortOptionJSON", `[1,2]`},
		{"search too long", "search", strings.Repeat("a", 101)},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			svc := okPlantService()
			q := url.Values{}
			q.Set(tt.key, tt.value)
			rec := doPlantRequest(newPlantRouter(svc), http.MethodGet, testPlantBase+"/?"+q.Encode(), "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			if svc.calls != 0 {
				t.Fatalf("service must not be called, calls=%d", svc.calls)
			}
			if env := decodeEnvelope(t, rec); env["status"] != "FAILED" {
				t.Fatalf("status field = %v", env["status"])
			}
			assertNoInternals(t, rec.Body.String())
		})
	}
}
