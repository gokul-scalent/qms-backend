package web

import (
	"context"
	"encoding/json"
	"io"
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
	devCreatePath = "/qms-core/deviation-request/"
	devCreateUUID = "3f2b8c1e-5d4a-4e7b-9a10-1c2d3e4f5a6b"
)

// fakeDevCreateService is a hand-written fake of service.DeviationRequestService
// whose CreateDeviationRequest is programmable and records its input.
type fakeDevCreateService struct {
	result  entity.DeviationSubmission
	err     errors.Response
	calls   int
	gotReq  entity.DeviationRequest
	gotMany int
}

func (f *fakeDevCreateService) CreateDeviationRequest(_ context.Context, req entity.DeviationRequest, files []entity.AttachmentInput) (entity.DeviationSubmission, errors.Response) {
	f.calls++
	f.gotReq = req
	f.gotMany = len(files)
	return f.result, f.err
}

func (f *fakeDevCreateService) PartialUpdateDeviationRequest(context.Context, entity.DeviationRequest) errors.Response {
	return nil
}

func (f *fakeDevCreateService) PartialUpdateDeviationRequestWithAttachments(context.Context, string, entity.DeviationRequestPatch, []entity.AttachmentInput, []string, bool) (entity.DeviationSubmission, errors.Response) {
	return entity.DeviationSubmission{}, nil
}

func (f *fakeDevCreateService) DeleteDeviationRequest(context.Context, string) errors.Response {
	return nil
}

func (f *fakeDevCreateService) GetDeviationRequestbyUUID(context.Context, string) (entity.DeviationDetail, errors.Response) {
	return entity.DeviationDetail{}, nil
}

func (f *fakeDevCreateService) DownloadDeviationAttachment(context.Context, string, string) (entity.FileDownload, errors.Response) {
	return entity.FileDownload{}, nil
}

func (f *fakeDevCreateService) ListDeviationRequest(context.Context, *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	return 0, nil, nil
}

func newDevCreateRouter(svc *fakeDevCreateService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := CoreHandlerRegistry{Options: CoreHandlerRegistryOptions{
		DeviationRequestService: svc,
		DeviationAttachmentLimits: coreService.DeviationAttachmentLimits{
			MaxAttachments:   3,
			MaxFileSizeBytes: 1 << 20,
		},
	}}
	r := gin.New()
	r.POST(devCreatePath, h.CreateDeviationRequestHandler)
	return r
}

// devCreateBody returns a valid create body as a map, with status set.
func devCreateBody(status string) map[string]interface{} {
	return map[string]interface{}{
		"type":              "PROCESS",
		"description":       "weld spatter on part",
		"criticality":       "CRITICAL",
		"plantUuid":         devCreateUUID,
		"buUuid":            devCreateUUID,
		"productUuid":       devCreateUUID,
		"affectedQuantity":  "100",
		"requiredCondition": "no spatter",
		"actualDeviation":   "light spatter",
		"reasonForRequest":  "line stoppage",
		"potentialImpact":   "cosmetic",
		"referenceComment":  "n/a",
		"status":            status,
	}
}

func marshalDevCreate(t *testing.T, m map[string]interface{}) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func doDevCreate(r *gin.Engine, contentType string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, devCreatePath, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func assertDevCreateEnvelope(t *testing.T, w *httptest.ResponseRecorder, wantCode int, wantStatus string) {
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
}

func TestDeviationRequestHandler_Create_Success(t *testing.T) {
	tests := []struct {
		name   string
		status string
		result entity.DeviationSubmission
	}{
		{"draft", "DRAFT", entity.DeviationSubmission{UUID: devCreateUUID}},
		{"submitted", "SUBMITTED", entity.DeviationSubmission{UUID: devCreateUUID, DeviationRequestNo: "DEV-2025-0001"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevCreateService{result: tt.result}
			r := newDevCreateRouter(svc)

			w := doDevCreate(r, "application/json", strings.NewReader(marshalDevCreate(t, devCreateBody(tt.status))))

			assertDevCreateEnvelope(t, w, http.StatusOK, "SUCCESS")
			if svc.calls != 1 || svc.gotReq.Status != tt.status || svc.gotReq.PlantUUID != devCreateUUID {
				t.Fatalf("service calls=%d status=%q plant=%q", svc.calls, svc.gotReq.Status, svc.gotReq.PlantUUID)
			}
			var env struct {
				Data map[string]interface{} `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if env.Data["uuid"] != tt.result.UUID || env.Data["deviationRequestNo"] != tt.result.DeviationRequestNo {
				t.Fatalf("data = %v, want uuid %q and no %q", env.Data, tt.result.UUID, tt.result.DeviationRequestNo)
			}
			// No numeric ID key may be exposed (Req 18.12).
			for k, v := range env.Data {
				lk := strings.ToLower(k)
				if lk == "id" || strings.HasSuffix(lk, "id") && lk != "uuid" {
					t.Fatalf("response data exposes id-like key %q", k)
				}
				if _, isNum := v.(float64); isNum {
					t.Fatalf("response data exposes numeric value under %q", k)
				}
			}
		})
	}
}

func TestDeviationRequestHandler_Create_BadRequests(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(m map[string]interface{})
	}{
		{"bad plant uuid", func(m map[string]interface{}) { m["plantUuid"] = "not-a-uuid" }},
		{"bad bu uuid", func(m map[string]interface{}) { m["buUuid"] = "123" }},
		{"bad product uuid", func(m map[string]interface{}) { m["productUuid"] = "' OR 1=1 --" }},
		{"missing description", func(m map[string]interface{}) { delete(m, "description") }},
		{"missing status", func(m map[string]interface{}) { delete(m, "status") }},
		{"invalid status", func(m map[string]interface{}) { m["status"] = "CLOSED" }},
		{"invalid type", func(m map[string]interface{}) { m["type"] = "NOPE" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevCreateService{}
			r := newDevCreateRouter(svc)
			m := devCreateBody("DRAFT")
			tt.mutate(m)

			w := doDevCreate(r, "application/json", strings.NewReader(marshalDevCreate(t, m)))

			assertDevCreateEnvelope(t, w, http.StatusBadRequest, "FAILED")
			if svc.calls != 0 {
				t.Fatalf("service must not be called, calls=%d", svc.calls)
			}
			assertNoDevBaselineInternals(t, w.Body.String())
		})
	}
}

func TestDeviationRequestHandler_Create_InvalidJSON(t *testing.T) {
	svc := &fakeDevCreateService{}
	r := newDevCreateRouter(svc)

	w := doDevCreate(r, "application/json", strings.NewReader(`{"type":`))

	assertDevCreateEnvelope(t, w, http.StatusBadRequest, "FAILED")
	if svc.calls != 0 {
		t.Fatalf("service calls = %d, want 0", svc.calls)
	}
}

func TestDeviationRequestHandler_Create_JSON_CreatedByIgnored(t *testing.T) {
	svc := &fakeDevCreateService{result: entity.DeviationSubmission{UUID: devCreateUUID}}
	r := newDevCreateRouter(svc)
	m := devCreateBody("DRAFT")
	m["createdBy"] = 999

	w := doDevCreate(r, "application/json", strings.NewReader(marshalDevCreate(t, m)))

	assertDevCreateEnvelope(t, w, http.StatusOK, "SUCCESS")
	if svc.calls != 1 {
		t.Fatalf("service calls = %d, want 1", svc.calls)
	}
	if svc.gotReq.CreatedBy == 999 || svc.gotReq.CreatedBy != 0 {
		t.Fatalf("CreatedBy = %d, client value must not reach the service", svc.gotReq.CreatedBy)
	}
}

func TestDeviationRequestHandler_Create_Multipart(t *testing.T) {
	t.Run("valid data", func(t *testing.T) {
		svc := &fakeDevCreateService{result: entity.DeviationSubmission{UUID: devCreateUUID}}
		r := newDevCreateRouter(svc)
		body, ct := buildDevBaselineMultipart(t, []devBaselinePart{
			{field: "data", value: marshalDevCreate(t, devCreateBody("DRAFT"))},
			{field: "attachments", filename: "a.txt", value: "hello"},
			{field: "attachmentTypes", value: "EVIDENCE"},
		})

		w := doDevCreate(r, ct, body)

		assertDevCreateEnvelope(t, w, http.StatusOK, "SUCCESS")
		if svc.calls != 1 || svc.gotMany != 1 {
			t.Fatalf("service calls=%d files=%d, want 1 and 1", svc.calls, svc.gotMany)
		}
	})

	t.Run("createdBy in data is rejected", func(t *testing.T) {
		svc := &fakeDevCreateService{}
		r := newDevCreateRouter(svc)
		m := devCreateBody("DRAFT")
		m["createdBy"] = 999
		body, ct := buildDevBaselineMultipart(t, []devBaselinePart{{field: "data", value: marshalDevCreate(t, m)}})

		w := doDevCreate(r, ct, body)

		assertDevCreateEnvelope(t, w, http.StatusBadRequest, "FAILED")
		if svc.calls != 0 {
			t.Fatalf("service calls = %d, want 0", svc.calls)
		}
	})

	t.Run("missing data part", func(t *testing.T) {
		svc := &fakeDevCreateService{}
		r := newDevCreateRouter(svc)
		body, ct := buildDevBaselineMultipart(t, []devBaselinePart{{field: "attachmentTypes", value: "EVIDENCE"}})

		w := doDevCreate(r, ct, body)

		assertDevCreateEnvelope(t, w, http.StatusBadRequest, "FAILED")
		if svc.calls != 0 {
			t.Fatalf("service calls = %d, want 0", svc.calls)
		}
	})

	t.Run("bad uuid in data", func(t *testing.T) {
		svc := &fakeDevCreateService{}
		r := newDevCreateRouter(svc)
		m := devCreateBody("DRAFT")
		m["plantUuid"] = "bad"
		body, ct := buildDevBaselineMultipart(t, []devBaselinePart{{field: "data", value: marshalDevCreate(t, m)}})

		w := doDevCreate(r, ct, body)

		assertDevCreateEnvelope(t, w, http.StatusBadRequest, "FAILED")
		assertNoDevBaselineInternals(t, w.Body.String())
	})
}

func TestDeviationRequestHandler_Create_UnsupportedContentType(t *testing.T) {
	svc := &fakeDevCreateService{}
	r := newDevCreateRouter(svc)

	w := doDevCreate(r, "text/plain", strings.NewReader("x"))

	assertDevCreateEnvelope(t, w, http.StatusUnsupportedMediaType, "FAILED")
}

func TestDeviationRequestHandler_Create_ServiceErrorPassthrough(t *testing.T) {
	tests := []struct {
		name     string
		err      errors.Response
		wantCode int
	}{
		{"bad request", errors.ResponseBadRequestError("plant not found"), http.StatusBadRequest},
		{"internal", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDevCreateService{err: tt.err}
			r := newDevCreateRouter(svc)

			w := doDevCreate(r, "application/json", strings.NewReader(marshalDevCreate(t, devCreateBody("SUBMITTED"))))

			assertDevCreateEnvelope(t, w, tt.wantCode, "FAILED")
			assertNoDevBaselineInternals(t, w.Body.String())
			if strings.Contains(w.Body.String(), `"data":{`) {
				t.Fatalf("error response must carry no data: %s", w.Body.String())
			}
		})
	}
}
