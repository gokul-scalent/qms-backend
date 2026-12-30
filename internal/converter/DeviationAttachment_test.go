package converter

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
)

func TestDeviationRequestEntityToResponseWithAttachments(t *testing.T) {
	tests := []struct {
		name        string
		in          []entity.DeviationAttachment
		wantLen     int
		wantFileURI string
		wantPlanID  int
	}{
		{name: "no attachments gives empty non-nil slice", in: nil, wantLen: 0},
		{
			name: "attachment with action plan",
			in: []entity.DeviationAttachment{{
				UUID: "u1", AttachmentType: "EVIDENCE", FilePath: "deviation/secret-key",
				FileName: "a.pdf", ContentType: "application/pdf", Data: []byte("hello"),
				DeviationActionPlan: entity.DeviationActionPlan{ID: 7},
			}},
			wantLen:     1,
			wantFileURI: "data:application/pdf;base64,aGVsbG8=",
			wantPlanID:  7,
		},
		{
			name: "attachment without action plan and empty data",
			in: []entity.DeviationAttachment{{
				UUID: "u2", AttachmentType: "EVIDENCE", ContentType: "image/png",
			}},
			wantLen:     1,
			wantFileURI: "data:image/png;base64,",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := DeviationRequestEntityToDeviationRequestAPIModelResponseWithAttachments(
				entity.DeviationRequest{ID: 1, Attachments: tt.in})
			if resp.Attachments == nil || *resp.Attachments == nil {
				t.Fatal("Attachments must be a pointer to a non-nil slice")
			}
			got := *resp.Attachments
			if len(got) != tt.wantLen {
				t.Fatalf("len = %d, want %d", len(got), tt.wantLen)
			}
			body, err := json.Marshal(resp)
			if err != nil {
				t.Fatal(err)
			}
			s := string(body)
			if !strings.Contains(s, `"attachments":[`) {
				t.Fatalf("attachments missing from JSON: %s", s)
			}
			if strings.Contains(s, "secret-key") || strings.Contains(strings.ToLower(s), "filepath") {
				t.Fatalf("file path leaked: %s", s)
			}
			if tt.wantLen == 0 {
				return
			}
			if got[0].FileData != tt.wantFileURI {
				t.Errorf("FileData = %q, want %q", got[0].FileData, tt.wantFileURI)
			}
			if tt.wantPlanID == 0 && got[0].DeviationActionPlanID != nil {
				t.Errorf("action plan ID should be nil")
			}
			if tt.wantPlanID != 0 && (got[0].DeviationActionPlanID == nil || *got[0].DeviationActionPlanID != tt.wantPlanID) {
				t.Errorf("action plan ID = %v, want %d", got[0].DeviationActionPlanID, tt.wantPlanID)
			}
		})
	}
}

func TestDeviationRequestEntityToResponse_ListLeavesAttachmentsNil(t *testing.T) {
	resp := DeviationRequestEntityToDeviationRequestAPIModelResponse(
		entity.DeviationRequest{ID: 1, Attachments: []entity.DeviationAttachment{{UUID: "u"}}})
	if resp.Attachments != nil {
		t.Fatal("list converter must leave Attachments nil")
	}
	body, _ := json.Marshal(resp)
	if strings.Contains(string(body), "attachments") {
		t.Fatalf("attachments must be omitted from list output: %s", body)
	}
}
