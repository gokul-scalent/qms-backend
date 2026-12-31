package converter

import (
	"database/sql"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/model"
)

func ns(s string) sql.NullString { return sql.NullString{String: s, Valid: true} }

func TestDeviationDetailRowsToDeviationDetail_GroupsByCreator(t *testing.T) {
	now := time.Now()
	steps := []model.DeviationDetailStepRow{
		{StepID: 1, StepName: commonConstants.STEP_NAME_DEVIATION_REQUEST, SequenceNo: 1, Status: "COMPLETED", UserStatus: ns("COMPLETED"), UserUUID: ns("u-init"), FirstName: ns("Ini"), LastName: ns("Tiator")},
		{StepID: 2, StepName: commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, SequenceNo: 2, Status: "IN_PROGRESS", UserStatus: ns("COMPLETED"), UserUUID: ns("u-a"), FirstName: ns("Amy")},
		{StepID: 2, StepName: commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, SequenceNo: 2, Status: "IN_PROGRESS", UserStatus: ns("PENDING"), UserUUID: ns("u-b"), FirstName: ns("Bob")},
	}
	cft := []model.DeviationDetailCftRow{
		{UserID: 10, UserUUID: ns("u-a"), FirstName: ns("Amy"), DepartmentUUID: ns("d-1"), DepartmentName: ns("QA")},
		{UserID: 20, UserUUID: ns("u-b"), FirstName: ns("Bob"), DepartmentUUID: ns("d-2"), DepartmentName: ns("Eng")},
	}
	plans := []model.DeviationDetailPlanRow{
		{UUID: ns("p1"), PlanType: commonConstants.PLAN_TYPE_MITIGATION_PLAN, CreatedBy: sql.NullInt64{Int64: 10, Valid: true}, CreatedAt: now},
		{UUID: ns("p2"), PlanType: commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN, CreatedBy: sql.NullInt64{Int64: 20, Valid: true}, CreatedAt: now},
		{UUID: ns("p3"), PlanType: commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN, CreatedBy: sql.NullInt64{Int64: 10, Valid: true}, CreatedAt: now},
	}
	atts := []entity.DeviationAttachmentView{
		{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, CreatedBy: 10},
		{UUID: "a2", AttachmentType: commonConstants.ATTACHMENT_TYPE_RISK, CreatedBy: 20},
		{UUID: "a3", AttachmentType: commonConstants.ATTACHMENT_TYPE_DRAWING, CreatedBy: 10},
	}

	got := DeviationDetailRowsToDeviationDetail(model.DeviationDetailRequestRow{ID: 99, UUID: "r1", CreatorUUID: ns("u-init")}, steps, cft, plans, atts)

	if got.CurrentStep != commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT {
		t.Fatalf("current step = %q", got.CurrentStep)
	}
	if len(got.Steps) != 2 || len(got.Steps[1].Users) != 2 {
		t.Fatalf("steps/users grouping wrong: %+v", got.Steps)
	}
	if len(got.CftMembers) != 2 {
		t.Fatalf("members = %d", len(got.CftMembers))
	}
	a, b := got.CftMembers[0], got.CftMembers[1]
	if a.Status != "COMPLETED" || b.Status != "PENDING" {
		t.Fatalf("member statuses = %q, %q", a.Status, b.Status)
	}
	if len(a.Plans) != 1 || a.Plans[0].UUID != "p1" || len(b.Plans) != 1 || b.Plans[0].UUID != "p2" {
		t.Fatalf("plans not attributed by creator: %+v / %+v", a.Plans, b.Plans)
	}
	if len(a.Attachments) != 1 || a.Attachments[0].UUID != "a1" || len(b.Attachments) != 1 || b.Attachments[0].UUID != "a2" {
		t.Fatalf("attachments not attributed by creator: %+v / %+v", a.Attachments, b.Attachments)
	}
	if len(got.ActionPlans) != 3 || len(got.Attachments) != 3 {
		t.Fatalf("all plans/attachments expected, got %d/%d", len(got.ActionPlans), len(got.Attachments))
	}
	for _, p := range got.ActionPlans {
		if p.CreatedBy != 0 || p.ID != 0 {
			t.Fatalf("internal id leaked in plan: %+v", p)
		}
	}
	for _, x := range got.Attachments {
		if x.CreatedBy != 0 {
			t.Fatalf("internal id leaked in attachment: %+v", x)
		}
	}
	if got.Request.ID != 0 || got.InitiatorUUID != "u-init" {
		t.Fatalf("request id leaked or initiator missing: %+v", got)
	}
}

func TestDeviationDetailRowsToDeviationDetail_EmptyCollectionsNotNil(t *testing.T) {
	got := DeviationDetailRowsToDeviationDetail(model.DeviationDetailRequestRow{UUID: "r1"}, nil, []model.DeviationDetailCftRow{{UserID: 1}}, nil, nil)
	if got.Steps == nil || got.ActionPlans == nil || got.Attachments == nil {
		t.Fatal("collections must be empty, not nil")
	}
	if got.CftMembers[0].Plans == nil || got.CftMembers[0].Attachments == nil {
		t.Fatal("member collections must be empty, not nil")
	}
}

func TestDeviationDetailRowsToDeviationDetail_ApprovalAndQAManager(t *testing.T) {
	done := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	nt := sql.NullTime{Time: done, Valid: true}
	approval := func(status string, completed sql.NullTime, userStatus string) model.DeviationDetailStepRow {
		return model.DeviationDetailStepRow{StepID: 3, StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, SequenceNo: 3, Status: status, CompletedAt: completed,
			UserStatus: ns(userStatus), UserUUID: ns("u-pq"), FirstName: ns("Pat"), LastName: ns("Head")}
	}
	capa := model.DeviationDetailStepRow{StepID: 4, StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, SequenceNo: 4, Status: "PENDING",
		UserStatus: ns("PENDING"), UserUUID: ns("u-qa"), FirstName: ns("Quinn"), LastName: ns("Manager")}

	tests := []struct {
		name   string
		steps  []model.DeviationDetailStepRow
		wantBy string
		wantAt *time.Time
		wantQA string
	}{
		{"no steps", nil, "", nil, ""},
		{"approval completed and QA assigned", []model.DeviationDetailStepRow{approval("COMPLETED", nt, "COMPLETED"), capa}, "Pat Head", &done, "Quinn Manager"},
		{"approval pending", []model.DeviationDetailStepRow{approval("PENDING", sql.NullTime{}, "PENDING")}, "", nil, ""},
		{"approval rejected", []model.DeviationDetailStepRow{approval("REJECTED", nt, "REJECTED")}, "", nil, ""},
		{"completed step without completed user", []model.DeviationDetailStepRow{approval("COMPLETED", nt, "PENDING")}, "", &done, ""},
		{"QA step without user", []model.DeviationDetailStepRow{{StepID: 4, StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, SequenceNo: 4, Status: "PENDING"}}, "", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DeviationDetailRowsToDeviationDetail(model.DeviationDetailRequestRow{UUID: "r1"}, tt.steps, nil, nil, nil)
			if got.ApprovedBy != tt.wantBy || got.QAManager != tt.wantQA {
				t.Fatalf("approvedBy=%q qaManager=%q, want %q/%q", got.ApprovedBy, got.QAManager, tt.wantBy, tt.wantQA)
			}
			if (got.ApprovedAt == nil) != (tt.wantAt == nil) || (tt.wantAt != nil && !got.ApprovedAt.Equal(*tt.wantAt)) {
				t.Fatalf("approvedAt = %v, want %v", got.ApprovedAt, tt.wantAt)
			}
		})
	}
}
