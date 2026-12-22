package converter

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

func TestGaugeMasterAPIToGaugeMasterEntity(t *testing.T) {
	base := func() coreAPIModel.GaugeMasterRequest {
		return coreAPIModel.GaugeMasterRequest{
			GaugeDesc: "  Vernier Caliper  ", PlantID: 1, BuID: 3, RegistrationDate: "2026-04-01",
			CalibrationFrequencyMonths: 12,
		}
	}
	tests := []struct {
		name     string
		mutate   func(*coreAPIModel.GaugeMasterRequest)
		wantErr  bool
		wantLast string
	}{
		{"valid without last calibration date", func(*coreAPIModel.GaugeMasterRequest) {}, false, ""},
		{"valid with last calibration date", func(r *coreAPIModel.GaugeMasterRequest) { r.LastCalibrationDate = "2026-03-31" }, false, "2026-03-31"},
		{"bad registration date", func(r *coreAPIModel.GaugeMasterRequest) { r.RegistrationDate = "01/04/2026" }, true, ""},
		{"impossible date", func(r *coreAPIModel.GaugeMasterRequest) { r.RegistrationDate = "2026-02-30" }, true, ""},
		{"bad last calibration date", func(r *coreAPIModel.GaugeMasterRequest) { r.LastCalibrationDate = "tomorrow" }, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := base()
			tt.mutate(&req)
			got, err := GaugeMasterAPIToGaugeMasterEntity(&req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got.GaugeDesc != "Vernier Caliper" {
				t.Errorf("GaugeDesc not trimmed: %q", got.GaugeDesc)
			}
			if got.RegistrationDate.Format(GaugeDateLayout) != "2026-04-01" {
				t.Errorf("RegistrationDate = %v", got.RegistrationDate)
			}
			if tt.wantLast == "" && got.LastCalibrationDate != nil {
				t.Errorf("LastCalibrationDate should be nil")
			}
			if tt.wantLast != "" && (got.LastCalibrationDate == nil || got.LastCalibrationDate.Format(GaugeDateLayout) != tt.wantLast) {
				t.Errorf("LastCalibrationDate = %v", got.LastCalibrationDate)
			}
			if got.ID != 0 || got.UUID != "" || got.GaugeID != "" || got.ActorID != 0 {
				t.Errorf("server-owned fields must stay unset: %+v", got)
			}
		})
	}
}

func TestGaugeMasterEntityToGaugeMasterAPIModelResponse(t *testing.T) {
	reg := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		in          entity.GaugeMaster
		wantLast    string
		wantUpdated bool
	}{
		{"dates formatted, updatedAt set", entity.GaugeMaster{RegistrationDate: reg, LastCalibrationDate: &last, NextCalibrationDate: reg, UpdatedAt: &updated}, "2026-03-31", true},
		{"nil last date and updatedAt", entity.GaugeMaster{RegistrationDate: reg, NextCalibrationDate: reg}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.in.ID = 99
			got := GaugeMasterEntityToGaugeMasterAPIModelResponse(tt.in)
			if got.RegistrationDate != "2026-04-01" || got.NextCalibrationDate != "2026-04-01" {
				t.Errorf("dates = %q / %q", got.RegistrationDate, got.NextCalibrationDate)
			}
			if got.LastCalibrationDate != tt.wantLast {
				t.Errorf("LastCalibrationDate = %q", got.LastCalibrationDate)
			}
			if (got.UpdatedAt != nil) != tt.wantUpdated {
				t.Errorf("UpdatedAt = %v", got.UpdatedAt)
			}
			b, _ := json.Marshal(got)
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			if _, ok := m["id"]; ok {
				t.Error("response must not contain id")
			}
			if v, ok := m["updatedAt"]; !ok || (v == nil) == tt.wantUpdated {
				t.Errorf("updatedAt = %v", v)
			}
		})
	}
}

func TestGaugeMasterDropdownItemsEntityToAPIModel(t *testing.T) {
	if got := GaugeMasterDropdownItemsEntityToAPIModel(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil input must give empty non-nil slice, got %#v", got)
	}
	got := GaugeMasterDropdownItemsEntityToAPIModel([]entity.GaugeMasterDropdownItem{{ID: 12, UUID: "u", GaugeDesc: "d", GaugeID: "g"}})
	b, _ := json.Marshal(got)
	if string(b) != `[{"id":12,"uuid":"u","gaugeDesc":"d","gaugeId":"g"}]` {
		t.Errorf("json = %s", b)
	}
}

func TestGaugeMasterListItemEntityToGaugeMasterListItemAPIModel(t *testing.T) {
	now := time.Now()
	got := GaugeMasterListItemEntityToGaugeMasterListItemAPIModel(entity.GaugeMasterListItem{UUID: "u", GaugeID: "g", GaugeDesc: "d", GaugeType: "VARIABLE", PlantName: "p", BuName: "b", CreatedAt: now, CreatedByName: "n", GaugeStatus: "IN_USE"})
	want := coreAPIModel.GaugeMasterListItem{UUID: "u", GaugeID: "g", GaugeDesc: "d", GaugeType: "VARIABLE", PlantName: "p", BuName: "b", CreatedAt: now, CreatedByName: "n", GaugeStatus: "IN_USE"}
	if got != want {
		t.Errorf("got %+v", got)
	}
}

func TestGaugeMasterModelToGaugeMasterEntity(t *testing.T) {
	d := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		in          model.GaugeMaster
		wantDept    *int64
		wantUpdated bool
		wantMake    string
	}{
		{"nulls", model.GaugeMaster{LastCalibrationDate: d}, nil, false, ""},
		{"values", model.GaugeMaster{
			Make: sql.NullString{String: "Mitutoyo", Valid: true}, DeptID: sql.NullInt64{Int64: 2, Valid: true},
			UpdatedAt: sql.NullTime{Time: d, Valid: true}, LastCalibrationDate: d,
		}, func() *int64 { v := int64(2); return &v }(), true, "Mitutoyo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GaugeMasterModelToGaugeMasterEntity(tt.in)
			if (got.DeptID == nil) != (tt.wantDept == nil) || (got.DeptID != nil && *got.DeptID != *tt.wantDept) {
				t.Errorf("DeptID = %v", got.DeptID)
			}
			if (got.UpdatedAt != nil) != tt.wantUpdated {
				t.Errorf("UpdatedAt = %v", got.UpdatedAt)
			}
			if got.Make != tt.wantMake {
				t.Errorf("Make = %q", got.Make)
			}
			if got.LastCalibrationDate == nil || !got.LastCalibrationDate.Equal(d) {
				t.Errorf("LastCalibrationDate = %v", got.LastCalibrationDate)
			}
		})
	}
}

func TestGaugeMasterRowModelsToEntity(t *testing.T) {
	if got := GaugeMasterDropdownRowModelToGaugeMasterDropdownItemEntity(model.GaugeMasterDropdownRow{ID: 1, UUID: "u", GaugeDesc: "d", GaugeID: "g"}); got != (entity.GaugeMasterDropdownItem{ID: 1, UUID: "u", GaugeDesc: "d", GaugeID: "g"}) {
		t.Errorf("dropdown = %+v", got)
	}
	if got := GaugeMasterListRowModelToGaugeMasterListItemEntity(model.GaugeMasterListRow{UUID: "u", GaugeID: "g", GaugeStatus: "IN_USE"}); got.UUID != "u" || got.GaugeID != "g" || got.GaugeStatus != "IN_USE" {
		t.Errorf("list = %+v", got)
	}
}
