package converter

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/model"
)

func TestDeviationDetailRows_AttachmentAttribution(t *testing.T) {
	cft := []model.DeviationDetailCftRow{{UserID: 10, UserUUID: ns("u-a")}, {UserID: 20, UserUUID: ns("u-b")}}
	tests := []struct {
		name  string
		atts  []entity.DeviationAttachmentView
		wantA []string
		wantB []string
	}{
		{"two of the same creator and type", []entity.DeviationAttachmentView{
			{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, CreatedBy: 10},
			{UUID: "a2", AttachmentType: commonConstants.ATTACHMENT_TYPE_RISK, CreatedBy: 10},
		}, []string{"a1", "a2"}, nil},
		{"unknown creator goes to no member", []entity.DeviationAttachmentView{
			{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, CreatedBy: 99},
		}, nil, nil},
		{"zero creator is never attributed", []entity.DeviationAttachmentView{
			{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_RISK, CreatedBy: 0},
		}, nil, nil},
		{"non assessment types are not attributed", []entity.DeviationAttachmentView{
			{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_CAPA, CreatedBy: 10},
			{UUID: "a2", AttachmentType: commonConstants.ATTACHMENT_TYPE_APPROVAL, CreatedBy: 20},
		}, nil, nil},
		{"split by creator", []entity.DeviationAttachmentView{
			{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, CreatedBy: 20},
			{UUID: "a2", AttachmentType: commonConstants.ATTACHMENT_TYPE_RISK, CreatedBy: 10},
		}, []string{"a2"}, []string{"a1"}},
	}
	uuids := func(v []entity.DeviationAttachmentView) []string {
		var out []string
		for _, a := range v {
			out = append(out, a.UUID)
		}
		return out
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DeviationDetailRowsToDeviationDetail(model.DeviationDetailRequestRow{UUID: "r1"}, nil, cft, nil, tt.atts)
			if g, w := strings.Join(uuids(got.CftMembers[0].Attachments), ","), strings.Join(tt.wantA, ","); g != w {
				t.Fatalf("member A = %q, want %q", g, w)
			}
			if g, w := strings.Join(uuids(got.CftMembers[1].Attachments), ","), strings.Join(tt.wantB, ","); g != w {
				t.Fatalf("member B = %q, want %q", g, w)
			}
			if len(got.Attachments) != len(tt.atts) {
				t.Fatalf("all attachments = %d, want %d", len(got.Attachments), len(tt.atts))
			}
		})
	}
}

func TestDeviationDetailRows_MemberWithoutAssessment(t *testing.T) {
	steps := []model.DeviationDetailStepRow{
		{StepID: 2, StepName: commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, SequenceNo: 2, Status: "IN_PROGRESS"},
	}
	cft := []model.DeviationDetailCftRow{{UserID: 10, UserUUID: ns("u-a"), FirstName: ns("Amy"), DepartmentUUID: ns("d1"), DepartmentName: ns("QA")}}
	d := DeviationDetailRowsToDeviationDetail(model.DeviationDetailRequestRow{UUID: "r1"}, steps, cft, nil, nil)
	m := d.CftMembers[0]
	if m.Status != "" || m.IsRequestFeasible != "" || m.FeasibilityRemark != "" || m.RiskStatus != "" || m.IsValidationRequired != "" || m.ValidationRemark != "" {
		t.Fatalf("expected empty assessment, got %+v", m)
	}
	m2 := marshalMap(t, DeviationDetailEntityToDeviationDetailResponse(d))
	member := m2["step2"].(map[string]any)["members"].([]any)[0].(map[string]any)
	assess := member["assessment"].(map[string]any)
	for k, v := range assess {
		if v != "" {
			t.Errorf("assessment.%s = %v, want empty string", k, v)
		}
	}
	for _, k := range []string{"feasibilityAttachments", "validationAttachments", "mitigationPlans", "investigations", "capaPlans"} {
		if arr, ok := member[k].([]any); !ok || len(arr) != 0 {
			t.Errorf("%s = %v, want []", k, member[k])
		}
	}
}

func TestDeviationDetailRows_EmptyStepsResponse(t *testing.T) {
	d := DeviationDetailRowsToDeviationDetail(model.DeviationDetailRequestRow{UUID: "r1"}, nil, nil, nil, nil)
	if d.CurrentStep != "" || d.ApprovedBy != "" || d.ApprovedAt != nil || d.QAManager != "" {
		t.Fatalf("expected empty derived fields: %+v", d)
	}
	m := marshalMap(t, DeviationDetailEntityToDeviationDetailResponse(d))
	wf := m["workflow"].(map[string]any)
	if steps, ok := wf["steps"].([]any); !ok || len(steps) != 0 {
		t.Fatalf("workflow.steps = %v, want []", wf["steps"])
	}
	for _, k := range []string{"step3", "step4"} {
		if obj, ok := m[k].(map[string]any); !ok || len(obj) != 0 {
			t.Fatalf("%s = %v, want {}", k, m[k])
		}
	}
}

// collectKeys returns every object key found anywhere in a decoded JSON value.
func collectKeys(v any, out map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			out[k] = true
			collectKeys(c, out)
		}
	case []any:
		for _, c := range x {
			collectKeys(c, out)
		}
	}
}

func TestDeviationResponses_NoInternalFieldsInJSON(t *testing.T) {
	at := time.Date(2026, 12, 26, 11, 0, 0, 0, time.UTC)
	nt := sql.NullTime{Time: at, Valid: true}
	steps := []model.DeviationDetailStepRow{
		{StepID: 11, StepName: commonConstants.STEP_NAME_DEVIATION_REQUEST, SequenceNo: 1, Status: "COMPLETED", StartedAt: nt, CompletedAt: nt, UserStatus: ns("COMPLETED"), UserUUID: ns("u-init"), FirstName: ns("Ini")},
		{StepID: 12, StepName: commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, SequenceNo: 2, Status: "IN_PROGRESS", UserStatus: ns("PENDING"), UserUUID: ns("u-a"), FirstName: ns("Amy")},
		{StepID: 13, StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, SequenceNo: 3, Status: "PENDING", UserStatus: ns("PENDING"), UserUUID: ns("u-pq"), FirstName: ns("Pat")},
		{StepID: 14, StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, SequenceNo: 4, Status: "PENDING", UserStatus: ns("PENDING"), UserUUID: ns("u-qa"), FirstName: ns("Quinn")},
	}
	cft := []model.DeviationDetailCftRow{{UserID: 10, UserUUID: ns("u-a"), FirstName: ns("Amy"), DepartmentUUID: ns("d1"), DepartmentName: ns("QA")}}
	plans := []model.DeviationDetailPlanRow{
		{UUID: ns("p1"), PlanType: commonConstants.PLAN_TYPE_MITIGATION_PLAN, CreatedBy: sql.NullInt64{Int64: 10, Valid: true}, CreatedAt: at},
		{UUID: ns("p2"), PlanType: commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN, CreatedBy: sql.NullInt64{Int64: 10, Valid: true}, CreatedAt: at},
		{UUID: ns("p3"), PlanType: commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN, CreatedBy: sql.NullInt64{Int64: 10, Valid: true}, CreatedAt: at},
	}
	atts := []entity.DeviationAttachmentView{
		{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_DRAWING, CreatedBy: 1, FilePath: "secret-bucket/k1.pdf", CreatedAt: at},
		{UUID: "a2", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, CreatedBy: 10, FilePath: "secret-bucket/k2.pdf", CreatedAt: at},
		{UUID: "a3", AttachmentType: commonConstants.ATTACHMENT_TYPE_CAPA, CreatedBy: 1, FilePath: "secret-bucket/k3.pdf", CreatedAt: at},
	}
	req := model.DeviationDetailRequestRow{ID: 4242, UUID: "r1", DeviationRequestNo: "DEV/A/FY27/001", PlantUUID: "p-uuid", CreatorUUID: ns("u-init")}
	detail := DeviationDetailEntityToDeviationDetailResponse(DeviationDetailRowsToDeviationDetail(req, steps, cft, plans, atts))
	list := DeviationListItemEntityToDeviationListItemResponse(DeviationListRowToDeviationListItem(model.DeviationListRow{UUID: "r1", DeviationRequestNo: "DEV/A/FY27/001", CreatedAt: at}))

	forbiddenKeys := map[string]bool{"id": true, "ID": true, "userId": true, "createdBy": true, "stepId": true, "requestId": true,
		"filePath": true, "bucket": true, "key": true, "s3Key": true, "password": true, "Password": true, "sessionToken": true, "SessionToken": true}
	for name, v := range map[string]any{"detail": detail, "list": list} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var decoded any
		if err := json.Unmarshal(b, &decoded); err != nil {
			t.Fatal(err)
		}
		keys := map[string]bool{}
		collectKeys(decoded, keys)
		for k := range keys {
			if forbiddenKeys[k] {
				t.Errorf("%s response has forbidden key %q: %s", name, k, b)
			}
		}
		s := string(b)
		for _, bad := range []string{"secret-bucket", "k1.pdf", "k2.pdf", "k3.pdf", "4242"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s response leaks %q: %s", name, bad, s)
			}
		}
		if strings.Contains(s, "null") {
			t.Errorf("%s response contains null: %s", name, s)
		}
	}
}

func TestDeviationResponses_DateEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		in       time.Time
		wantDate string
		wantTime string
	}{
		{"zero time", time.Time{}, "", ""},
		{"UTC evening rolls to next IST day", time.Date(2026, 12, 26, 20, 0, 0, 0, time.UTC), "27 Dec 2026", "01:30 AM"},
		{"UTC 18:29 stays on same IST day", time.Date(2027, 3, 31, 18, 29, 0, 0, time.UTC), "31 Mar 2027", "11:59 PM"},
		{"IST midnight at FY boundary", time.Date(2027, 3, 31, 18, 30, 0, 0, time.UTC), "01 Apr 2027", "12:00 AM"},
		{"IST noon", time.Date(2026, 1, 5, 6, 30, 0, 0, time.UTC), "05 Jan 2026", "12:00 PM"},
		{"zero padded day", time.Date(2026, 2, 3, 4, 0, 0, 0, time.UTC), "03 Feb 2026", "09:30 AM"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := DeviationListItemEntityToDeviationListItemResponse(entity.DeviationListItem{CreatedAt: tt.in, ApprovedAt: &tt.in})
			if resp.CreatedAt.Date != tt.wantDate || resp.CreatedAt.Time != tt.wantTime {
				t.Fatalf("createdAt = %+v, want %q %q", resp.CreatedAt, tt.wantDate, tt.wantTime)
			}
			if resp.ApprovedAt.Date != tt.wantDate || resp.ApprovedAt.Time != tt.wantTime {
				t.Fatalf("approvedAt = %+v, want %q %q", resp.ApprovedAt, tt.wantDate, tt.wantTime)
			}
		})
	}
}

func TestDeviationDetailResponse_ZeroPlanDatesAndValidity(t *testing.T) {
	d := entity.DeviationDetail{
		Request: entity.DeviationRequest{UUID: "r1"},
		Steps:   []entity.DeviationWorkflowStepView{{StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, SequenceNo: 4, Status: "PENDING"}},
		ActionPlans: []entity.DeviationActionPlan{
			{UUID: "p1", PlanType: commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN},
			{UUID: "p2", PlanType: commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN, TargetDate: time.Date(2027, 3, 31, 18, 30, 0, 0, time.UTC)},
		},
	}
	resp := DeviationDetailEntityToDeviationDetailResponse(d)
	if resp.Step1.Details.ValidityTill != "" {
		t.Fatalf("validityTill = %q, want empty", resp.Step1.Details.ValidityTill)
	}
	b, _ := json.Marshal(resp)
	for _, want := range []string{`"targetDate":""`, `"implementationDate":""`, `"targetDate":"01 Apr 2027"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}
}

func TestDeviationRequestNoForAPI_Cases(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"empty", "", ""},
		{"draft placeholder", commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX + "abc-123", ""},
		{"draft prefix only", commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX, ""},
		{"generated number", "DEV/RPG/FY27/001", "DEV/RPG/FY27/001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DeviationRequestNoForAPI(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDeviationListRowToDeviationListItem_ZeroApprovedAndDraft(t *testing.T) {
	row := model.DeviationListRow{UUID: "r1", DeviationRequestNo: commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX + "x", ApprovedAt: sql.NullTime{}}
	item := DeviationListRowToDeviationListItem(row)
	if item.ApprovedAt != nil {
		t.Fatalf("approvedAt = %v, want nil", item.ApprovedAt)
	}
	resp := DeviationListItemEntityToDeviationListItemResponse(item)
	if resp.DeviationRequestNo != "" || resp.ApprovedAt.Date != "" || resp.CreatedAt.Date != "" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
