package converter

import (
	"database/sql"
	"strings"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

// DeviationListRowToDeviationListItem converts one joined list row to the list entity.
// Names are first and last name joined by a space; null joins give empty values.
func DeviationListRowToDeviationListItem(row model.DeviationListRow) entity.DeviationListItem {
	var approvedAt *time.Time
	if row.ApprovedAt.Valid {
		t := row.ApprovedAt.Time
		approvedAt = &t
	}
	return entity.DeviationListItem{
		UUID:               row.UUID,
		DeviationRequestNo: row.DeviationRequestNo,
		Type:               row.Type,
		Criticality:        row.Criticality,
		Status:             row.Status,
		CurrentStep:        row.CurrentStepName.String,
		PlantUUID:          row.PlantUUID,
		PlantName:          row.PlantName,
		BuUUID:             row.BuUUID,
		BuName:             row.BuName,
		ProductUUID:        row.ProductUUID,
		ProductName:        row.ProductName,
		InitiatorUUID:      row.CreatorUUID.String,
		InitiatorName:      joinPersonName(row.CreatorFirstName, row.CreatorLastName),
		CreatedAt:          row.CreatedAt,
		ApprovedAt:         approvedAt,
		ApproverUUID:       row.ApproverUUID.String,
		ApproverName:       joinPersonName(row.ApproverFirstName, row.ApproverLastName),
	}
}

func joinPersonName(first, last sql.NullString) string {
	return strings.TrimSpace(first.String + " " + last.String)
}
