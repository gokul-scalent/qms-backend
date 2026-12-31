package converter

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/model"
)

func strPtr(s string) *string { return &s }

// Optional fields: nil (not sent), empty string (sent empty) and a value must stay distinct.
func TestDeviationRequestAPIToEntity_OptionalFields(t *testing.T) {
	ts := time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		supplier     *string
		process      *string
		validity     *time.Time
		wantSupplier *string
		wantProcess  *string
		wantValidity *time.Time
	}{
		{"all nil stay nil", nil, nil, nil, nil, nil, nil},
		{"empty strings stay non-nil empty", strPtr(""), strPtr(""), nil, strPtr(""), strPtr(""), nil},
		{"values preserved", strPtr("Acme"), strPtr("Welding"), &ts, strPtr("Acme"), strPtr("Welding"), &ts},
	}
	for _, tt := range tests {
		t.Run("create: "+tt.name, func(t *testing.T) {
			got := DeviationRequestAPIToDeviationRequestEntity(&coreAPIModel.DeviationRequest{
				SupplierName: tt.supplier, AffectedProcess: tt.process, ValidityTill: tt.validity,
			})
			if !reflect.DeepEqual(got.SupplierName, tt.wantSupplier) ||
				!reflect.DeepEqual(got.AffectedProcess, tt.wantProcess) ||
				!reflect.DeepEqual(got.ValidityTill, tt.wantValidity) {
				t.Fatalf("got %v %v %v", got.SupplierName, got.AffectedProcess, got.ValidityTill)
			}
		})
		t.Run("update: "+tt.name, func(t *testing.T) {
			got := UpdateDeviationRequestAPIRequestToDeviationRequestEntity(&coreAPIModel.UpdateDeviationRequestRequest{
				SupplierName: tt.supplier, AffectedProcess: tt.process, ValidityTill: tt.validity,
			})
			if !reflect.DeepEqual(got.SupplierName, tt.wantSupplier) ||
				!reflect.DeepEqual(got.AffectedProcess, tt.wantProcess) ||
				!reflect.DeepEqual(got.ValidityTill, tt.wantValidity) {
				t.Fatalf("got %v %v %v", got.SupplierName, got.AffectedProcess, got.ValidityTill)
			}
		})
	}
}

// An empty update request must produce an all-zero entity (nothing "sent").
func TestUpdateDeviationRequestAPIToEntity_NilMeansNotSent(t *testing.T) {
	got := UpdateDeviationRequestAPIRequestToDeviationRequestEntity(&coreAPIModel.UpdateDeviationRequestRequest{})
	if got.Type != "" || got.Description != "" || got.PlantUUID != "" || got.BuUUID != "" ||
		got.ProductUUID != "" || got.Status != "" || got.SupplierName != nil ||
		got.AffectedProcess != nil || got.ValidityTill != nil {
		t.Fatalf("expected zero entity, got %+v", got)
	}
}

func TestUpdateDeviationRequestAPIToEntity_Values(t *testing.T) {
	plant, bu, prod := "p-uuid", "b-uuid", "x-uuid"
	got := UpdateDeviationRequestAPIRequestToDeviationRequestEntity(&coreAPIModel.UpdateDeviationRequestRequest{
		Type: strPtr("DESIGN"), PlantUUID: &plant, BuUUID: &bu, ProductUUID: &prod, Status: strPtr("SUBMITTED"),
	})
	if got.Type != "DESIGN" || got.PlantUUID != "p-uuid" || got.BuUUID != "b-uuid" || got.ProductUUID != "x-uuid" || got.Status != "SUBMITTED" {
		t.Fatalf("unexpected entity %+v", got)
	}
}

// NULL columns map to nil pointers; valid (including empty) values map to non-nil pointers.
func TestDeviationRequestModelToEntity_NullableFields(t *testing.T) {
	ts := time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name         string
		in           model.DeviationRequest
		wantSupplier *string
		wantProcess  *string
		wantValidity *time.Time
	}{
		{"NULL columns give nil", model.DeviationRequest{}, nil, nil, nil},
		{
			"empty string is not NULL",
			model.DeviationRequest{
				SupplierName:    sql.NullString{Valid: true},
				AffectedProcess: sql.NullString{Valid: true},
			},
			strPtr(""), strPtr(""), nil,
		},
		{
			"values preserved",
			model.DeviationRequest{
				SupplierName:    sql.NullString{String: "Acme", Valid: true},
				AffectedProcess: sql.NullString{String: "Welding", Valid: true},
				ValidityTill:    sql.NullTime{Time: ts, Valid: true},
			},
			strPtr("Acme"), strPtr("Welding"), &ts,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DeviationRequestModelToDeviationRequestEntity(tt.in)
			if !reflect.DeepEqual(got.SupplierName, tt.wantSupplier) ||
				!reflect.DeepEqual(got.AffectedProcess, tt.wantProcess) ||
				!reflect.DeepEqual(got.ValidityTill, tt.wantValidity) {
				t.Fatalf("got %v %v %v", got.SupplierName, got.AffectedProcess, got.ValidityTill)
			}
		})
	}
}

func TestDeviationRequestModelToEntity_MapsCoreColumns(t *testing.T) {
	got := DeviationRequestModelToDeviationRequestEntity(model.DeviationRequest{
		ID: 7, UUID: sql.NullString{String: "u-1", Valid: true}, DeviationRequestNo: "DEV-1",
		PlantID: 2, BuID: 3, ProductID: 4, Status: "DRAFT",
		RequiredCondition: sql.NullString{String: "rc", Valid: true},
		CreatedBy:         sql.NullInt64{Int64: 9, Valid: true},
	})
	if got.ID != 7 || got.UUID != "u-1" || got.DeviationRequestNo != "DEV-1" || got.Plant.ID != 2 ||
		got.BuID != 3 || got.Product.ID != 4 || got.Status != "DRAFT" ||
		got.RequiredCondition != "rc" || got.CreatedBy != 9 {
		t.Fatalf("unexpected entity %+v", got)
	}
}

// The model must carry exactly the live deviation_requests columns: none dropped,
// and the five removed columns must not come back.
func TestDeviationRequestModel_ColumnSet(t *testing.T) {
	want := []string{
		"id", "uuid", "deviation_request_no", "type", "description", "criticality", "plant_id", "bu_id",
		"product_id", "affected_quantity", "supplier_name", "validity_till", "affected_process",
		"required_condition", "actual_deviation", "reason_for_request", "potential_impact",
		"reference_comment", "is_request_approved", "approval_details", "is_capa_effective",
		"effectiveness_remarks", "status", "created_by", "updated_by", "created_at", "updated_at",
		"deleted_at",
	}
	removed := []string{"is_request_feasible", "feasibility_remark", "risk_status", "investigation_remark", "capa_remark"}

	typ := reflect.TypeOf(model.DeviationRequest{})
	got := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		got[typ.Field(i).Tag.Get("db")] = true
	}
	mapped := map[string]bool{}
	for _, f := range model.DeviationRequestModelMap {
		// The map uses qualified aliases for the joined list query; "dr." is the request table.
		mapped[strings.TrimPrefix(f.FieldName, "dr.")] = true
	}
	for _, c := range want {
		if !got[c] {
			t.Errorf("model missing column %q", c)
		}
		if !mapped[c] {
			t.Errorf("DeviationRequestModelMap missing column %q", c)
		}
	}
	for _, c := range removed {
		if got[c] || mapped[c] {
			t.Errorf("removed column %q still present", c)
		}
	}
	if len(got) != len(want) {
		t.Errorf("model has %d db columns, want %d", len(got), len(want))
	}
}

func TestDeviationRequestNoForAPI(t *testing.T) {
	tests := []struct {
		name   string
		stored string
		want   string
	}{
		{"draft placeholder is hidden", "DRAFT/0b9f3c1e-6a43-4d6f-9d0e-2f0f6b1d7a11", ""},
		{"real number is kept", "DEV/EPD/FY26/001", "DEV/EPD/FY26/001"},
		{"empty stays empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DeviationRequestNoForAPI(tt.stored); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
