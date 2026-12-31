package converter

import (
	"database/sql"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/model"
)

func TestDeviationListRowToDeviationListItem(t *testing.T) {
	at := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := []struct {
		name         string
		row          model.DeviationListRow
		wantInit     string
		wantApprover string
		wantApproved bool
		wantStep     string
	}{
		{"null joins give empty values", model.DeviationListRow{UUID: "r1"}, "", "", false, ""},
		{"approved request", model.DeviationListRow{
			UUID: "r2", PlantName: "Plant A", ProductName: "Prod", BuName: "BU",
			CreatorFirstName: ns("Ini"), CreatorLastName: ns("Tiator"),
			CurrentStepName:   ns("CAPA_IMPLEMENTATION"),
			ApprovedAt:        sql.NullTime{Time: at, Valid: true},
			ApproverFirstName: ns("Pat"), ApproverLastName: ns("Head"),
		}, "Ini Tiator", "Pat Head", true, "CAPA_IMPLEMENTATION"},
		{"first name only is trimmed", model.DeviationListRow{CreatorFirstName: ns("Solo")}, "Solo", "", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DeviationListRowToDeviationListItem(tt.row)
			if got.InitiatorName != tt.wantInit || got.ApproverName != tt.wantApprover || got.CurrentStep != tt.wantStep {
				t.Fatalf("got init=%q approver=%q step=%q", got.InitiatorName, got.ApproverName, got.CurrentStep)
			}
			if (got.ApprovedAt != nil) != tt.wantApproved {
				t.Fatalf("approvedAt = %v", got.ApprovedAt)
			}
			if tt.wantApproved && !got.ApprovedAt.Equal(at) {
				t.Fatalf("approvedAt = %v, want %v", got.ApprovedAt, at)
			}
			if got.PlantName != tt.row.PlantName || got.ProductName != tt.row.ProductName || got.BuName != tt.row.BuName {
				t.Fatalf("names not copied: %+v", got)
			}
		})
	}
}
