package converter

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
)

func ist(t *testing.T, s string) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Skip("tzdata unavailable")
	}
	tm, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func marshalMap(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "null") {
		t.Fatalf("response contains null: %s", b)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDeviationDetailResponse_EmptyNotNull(t *testing.T) {
	tests := []struct {
		name string
		in   entity.DeviationDetail
	}{
		{"zero value", entity.DeviationDetail{}},
		{"only step 1", entity.DeviationDetail{Steps: []entity.DeviationWorkflowStepView{{StepName: commonConstants.STEP_NAME_DEVIATION_REQUEST, SequenceNo: 1}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := marshalMap(t, DeviationDetailEntityToDeviationDetailResponse(tt.in))
			for _, k := range []string{"step3", "step4"} {
				obj, ok := m[k].(map[string]any)
				if !ok || len(obj) != 0 {
					t.Fatalf("%s = %v, want {}", k, m[k])
				}
			}
			if s, ok := m["step2"].(map[string]any)["members"].([]any); !ok || len(s) != 0 {
				t.Fatalf("step2.members = %v, want []", m["step2"])
			}
		})
	}
}

func TestDeviationDetailResponse_FullShapes(t *testing.T) {
	started := ist(t, "2026-12-26 16:30")
	d := entity.DeviationDetail{
		Request: entity.DeviationRequest{
			UUID: "r1", DeviationRequestNo: "DEV/RPG/FY27/001", Status: "SUBMITTED",
			ValidityTill: &started,
			Plant:        entity.Plant{UUID: "p1", PlantName: "Plant"},
		},
		CurrentStep: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION,
		Steps: []entity.DeviationWorkflowStepView{
			{StepName: commonConstants.STEP_NAME_DEVIATION_APPROVAL, SequenceNo: 3, Status: "COMPLETED", StartedAt: &started},
			{StepName: commonConstants.STEP_NAME_CAPA_IMPLEMENTATION, SequenceNo: 4, Status: "PENDING"},
		},
		CftMembers: []entity.DeviationCftMemberView{{Name: "A", DepartmentUUID: "d1", DepartmentName: "QA",
			Attachments: []entity.DeviationAttachmentView{{UUID: "a2", AttachmentType: commonConstants.ATTACHMENT_TYPE_FEASIBILITY, CreatedAt: started}}}},
		Attachments: []entity.DeviationAttachmentView{{UUID: "a1", AttachmentType: commonConstants.ATTACHMENT_TYPE_DRAWING,
			FilePath: "bucket/key.pdf", UploaderName: "Init", CreatedAt: started}},
	}
	m := marshalMap(t, DeviationDetailEntityToDeviationDetailResponse(d))
	b, _ := json.Marshal(m)
	s := string(b)

	for _, bad := range []string{"bucket/key.pdf", "filePath", `"id"`, `"ID"`} {
		if strings.Contains(s, bad) {
			t.Errorf("response contains %q: %s", bad, s)
		}
	}
	for _, want := range []string{
		`"validityTill":"26 Dec 2026"`,
		`"startedAt":{"date":"26 Dec 2026","time":"04:30 PM"}`,
		`"completedAt":{"date":"","time":""}`,
		`"downloadPath":"/qms-core/deviation-request/r1/attachments/a1"`,
		`"uploadedBy":"Init"`,
		`"step3":{"approvedAt"`,
		`"step4":{"attachments":[]`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in %s", want, s)
		}
	}
	step1Att := m["step1"].(map[string]any)["attachments"].([]any)
	if len(step1Att) != 1 {
		t.Fatalf("step1 attachments = %d, want 1", len(step1Att))
	}
	member := m["step2"].(map[string]any)["members"].([]any)[0].(map[string]any)
	if len(member["feasibilityAttachments"].([]any)) != 1 || len(member["validationAttachments"].([]any)) != 0 {
		t.Errorf("member attachments split wrong: %v", member)
	}
}

func TestDeviationListItemResponse(t *testing.T) {
	created := ist(t, "2026-12-26 16:30")
	tests := []struct {
		name       string
		in         entity.DeviationListItem
		wantNo     string
		wantApprAt string
	}{
		{"draft placeholder hidden, no approval", entity.DeviationListItem{UUID: "u", DeviationRequestNo: commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX + "x", CreatedAt: created}, "", `"approvedAt":{"date":"","time":""}`},
		{"approved", entity.DeviationListItem{UUID: "u", DeviationRequestNo: "DEV/A/FY27/001", CreatedAt: created, ApprovedAt: &created}, "DEV/A/FY27/001", `"approvedAt":{"date":"26 Dec 2026","time":"04:30 PM"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := DeviationListItemEntityToDeviationListItemResponse(tt.in)
			if resp.DeviationRequestNo != tt.wantNo {
				t.Errorf("no = %q, want %q", resp.DeviationRequestNo, tt.wantNo)
			}
			b, _ := json.Marshal(resp)
			s := string(b)
			if !strings.Contains(s, tt.wantApprAt) {
				t.Errorf("missing %s in %s", tt.wantApprAt, s)
			}
			if strings.Contains(s, `"id"`) || strings.Contains(s, "null") {
				t.Errorf("unexpected id or null: %s", s)
			}
			if !strings.Contains(s, `"updatedAt":{"date":"","time":""}`) {
				t.Errorf("zero updatedAt should be empty strings: %s", s)
			}
		})
	}
}
