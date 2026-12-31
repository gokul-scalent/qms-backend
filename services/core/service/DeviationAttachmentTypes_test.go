package service

import (
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
)

func TestValidateAttachmentTypes(t *testing.T) {
	in := func(types ...string) []entity.AttachmentInput {
		out := make([]entity.AttachmentInput, 0, len(types))
		for _, ty := range types {
			out = append(out, entity.AttachmentInput{AttachmentType: ty})
		}
		return out
	}
	tests := []struct {
		name     string
		files    []entity.AttachmentInput
		allowed  []string
		wantErr  bool
		wantText string
	}{
		{"no files", nil, CreatePatchAttachmentTypes, false, ""},
		{"create drawing", in("DRAWING", "REF_DOCUMENT", "IMMEDIATE_ACTION"), CreatePatchAttachmentTypes, false, ""},
		{"create rejects approval", in("DRAWING", "APPROVAL"), CreatePatchAttachmentTypes, true, "APPROVAL"},
		{"assessment risk", in("RISK", "FEASIBILITY"), AssessmentAttachmentTypes, false, ""},
		{"assessment rejects capa", in("CAPA"), AssessmentAttachmentTypes, true, "CAPA"},
		{"approval ok", in("APPROVAL"), ApprovalAttachmentTypes, false, ""},
		{"capa ok", in("CAPA"), CapaAttachmentTypes, false, ""},
		{"effectiveness rejects empty type", in(""), EffectivenessAttachmentTypes, true, "attachment"},
		{"effectiveness ok", in("EFFECTIVENESS"), EffectivenessAttachmentTypes, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAttachmentTypes(tt.files, tt.allowed)
			if (err != nil) != tt.wantErr {
				t.Fatalf("got %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				if err.StatusCode() != 400 {
					t.Fatalf("status %d, want 400", err.StatusCode())
				}
				if !strings.Contains(err.Error(), tt.wantText) {
					t.Fatalf("message %q does not name %q", err.Error(), tt.wantText)
				}
			}
		})
	}
}
