package service

import (
	"bytes"
	"strings"
	"testing"
	"testing/quick"

	"github.com/scalent.io/qms-backend/entity"
)

func validatorLimits() DeviationAttachmentLimits {
	return DeviationAttachmentLimits{
		MaxAttachments:      15,
		MaxPerCategory:      DEFAULT_DEVIATION_MAX_PER_CATEGORY,
		MaxFileSizeBytes:    100 * bytesPerMB,
		AllowedExtensions:   DefaultDeviationAllowedExtensions(),
		AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
	}
}

func validatorFile(category, name string, body []byte, size int64) entity.AttachmentInput {
	return entity.AttachmentInput{Body: bytes.NewReader(body), Size: size, FileName: name, AttachmentType: category}
}

func TestValidateDeviationAttachments(t *testing.T) {
	pdf := []byte("%PDF-1.4 test")
	png := []byte("\x89PNG\r\n\x1a\n0000")
	many := func(cat string, n int) []entity.AttachmentInput {
		out := make([]entity.AttachmentInput, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, validatorFile(cat, "a.pdf", pdf, int64(len(pdf))))
		}
		return out
	}
	tests := []struct {
		name     string
		files    []entity.AttachmentInput
		existing map[string]int
		wantMsg  string // empty means success
	}{
		{"pdf and png accepted", []entity.AttachmentInput{
			validatorFile("DRAWING", "a.PDF", pdf, int64(len(pdf))),
			validatorFile("DRAWING", "b.png", png, int64(len(png))),
		}, nil, ""},
		{"five per category accepted", many("DRAWING", 5), nil, ""},
		{"sixth in category rejected", many("DRAWING", 6), nil, "DRAWING: at most 5"},
		{"existing counts included", many("DRAWING", 2), map[string]int{"DRAWING": 4}, "DRAWING: at most 5"},
		{"other category not affected", many("OTHER", 1), map[string]int{"DRAWING": 5}, ""},
		{"disallowed extension", []entity.AttachmentInput{validatorFile("DRAWING", "a.docx", pdf, int64(len(pdf)))}, nil, "only PDF, PNG, JPG and JPEG"},
		{"extension ok but content is text", []entity.AttachmentInput{validatorFile("DRAWING", "a.pdf", []byte("hello"), 5)}, nil, "only PDF, PNG, JPG and JPEG"},
		{"empty file", []entity.AttachmentInput{validatorFile("DRAWING", "a.pdf", nil, 0)}, nil, "DRAWING: empty files"},
		{"too large", []entity.AttachmentInput{validatorFile("DRAWING", "a.pdf", pdf, 101*bytesPerMB)}, nil, "at most 100 MB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateDeviationAttachments(tt.files, validatorLimits(), tt.existing)
			if tt.wantMsg == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || err.StatusCode() != 400 || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Fatalf("got %v, want 400 containing %q", err, tt.wantMsg)
			}
		})
	}
}

// attachValidatorCategories are the categories used by the property test.
var attachValidatorCategories = [3]string{"CAT_A", "CAT_B", "CAT_C"}

// Feature: deviation-management-workflow, Property 10: Attachment validation
// Validates: Requirements 3.3, 3.4, 3.5, 3.6, 6.5, 6.16
func TestProperty_DeviationAttachmentValidation(t *testing.T) {
	pdf := []byte("%PDF-1.4 test")
	png := []byte("\x89PNG\r\n\x1a\n0000")
	jpg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01")
	limits := validatorLimits()
	limits.MaxAttachments = 100

	prop := func(spec []uint8, existingSeed [3]uint8) bool {
		if len(spec) > 12 {
			spec = spec[:12]
		}
		existing := map[string]int{}
		for i, c := range attachValidatorCategories {
			existing[c] = int(existingSeed[i] % 6)
		}
		files := make([]entity.AttachmentInput, 0, len(spec))
		fileOK := make([]bool, len(spec))
		cats := make([]string, len(spec))
		for i, b := range spec {
			cat := attachValidatorCategories[int(b)%3]
			cats[i] = cat
			var f entity.AttachmentInput
			fileOK[i] = true
			switch (b >> 2) % 16 {
			case 13: // disallowed extension
				f = validatorFile(cat, "a.docx", pdf, int64(len(pdf)))
				fileOK[i] = false
			case 14: // allowed extension, text content
				f = validatorFile(cat, "a.pdf", []byte("hello world"), 11)
				fileOK[i] = false
			case 15: // empty
				f = validatorFile(cat, "a.pdf", nil, 0)
				fileOK[i] = false
			case 12: // oversize
				f = validatorFile(cat, "a.pdf", pdf, limits.MaxFileSizeBytes+1)
				fileOK[i] = false
			case 1, 2, 3, 4:
				f = validatorFile(cat, "a.png", png, int64(len(png)))
			case 5, 6, 7, 8:
				f = validatorFile(cat, "a.JPG", jpg, int64(len(jpg)))
			default:
				f = validatorFile(cat, "a.pdf", pdf, int64(len(pdf)))
			}
			files = append(files, f)
		}

		// Expected outcome and the categories that may be named on rejection.
		offending := map[string]bool{}
		newCounts := map[string]int{}
		for i := range files {
			if !fileOK[i] {
				offending[cats[i]] = true
			}
			newCounts[cats[i]]++
		}
		for c, n := range newCounts {
			if existing[c]+n > limits.MaxPerCategory {
				offending[c] = true
			}
		}
		wantAccept := len(offending) == 0

		got, err := ValidateDeviationAttachments(files, limits, existing)
		if wantAccept {
			return err == nil && len(got) == len(files)
		}
		if err == nil || err.StatusCode() != 400 || got != nil {
			return false
		}
		for c := range offending {
			if strings.Contains(err.Error(), c) {
				return true
			}
		}
		return false
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}
