package service

import (
	"fmt"
	"sort"
	"testing"
	"testing/quick"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// Feature: deviation-management-workflow, Property 11: Attachment changes are atomic
// Validates: Requirements 3.13, 3.14, 6.6, 6.7, 6.16
func TestProperty_DeviationAttachmentChangesAreAtomic(t *testing.T) {
	prop := func(activeN, filesN, deleteN, mode uint8) bool {
		nActive := int(activeN % 4)
		nFiles := int(filesN%3) + 1
		nDelete := int(deleteN) % (nActive + 1)
		// mode 0: success, 1: a delete UUID is foreign (repo 400), 2: repo write fails (500)
		mode %= 3

		active := make([]string, 0, nActive)
		for i := 0; i < nActive; i++ {
			active = append(active, fmt.Sprintf("attachAtomic-u%d", i))
		}
		deletes := append([]string{}, active[:nDelete]...)
		reqRepo := &fakeBaselineRequestRepo{activeUUIDs: map[string]struct{}{}}
		for _, u := range active {
			reqRepo.activeUUIDs[u] = struct{}{}
		}
		wantStatus := 0
		switch mode {
		case 1:
			deletes = append(deletes, "attachAtomic-foreign")
			wantStatus = 400
		case 2:
			reqRepo.err = errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			wantStatus = 500
		}

		storage := &fakeBaselineStorage{}
		attRepo := &fakeBaselineAttachmentRepo{active: baselineActive(active...)}
		svc, _ := NewDeviationRequestServiceImpl(reqRepo, attRepo, storage, fakeBaselineBuckets{}, DeviationAttachmentLimits{
			MaxAttachments:      20,
			MaxFileSizeBytes:    1 << 20,
			AllowedContentTypes: DefaultDeviationAllowedContentTypes(),
		}, &Config{}, nil, nil)

		files := make([]entity.AttachmentInput, 0, nFiles)
		for i := 0; i < nFiles; i++ {
			files = append(files, baselinePDF())
		}

		_, errResp := svc.PartialUpdateDeviationRequestWithAttachments(createSessionCtx(7), "request-uuid", entity.DeviationRequestPatch{}, files, deletes, false)

		if len(storage.uploaded) != nFiles {
			return false
		}
		if mode == 0 {
			return errResp == nil && len(storage.deleted) == 0 &&
				len(reqRepo.attachments) == nFiles && len(reqRepo.deleted) == len(deletes)
		}
		if errResp == nil || errResp.StatusCode() != wantStatus {
			return false
		}
		// Nothing deleted or inserted, and exactly the uploaded keys removed from storage.
		if len(reqRepo.attachments) != 0 || len(reqRepo.deleted) != 0 {
			return false
		}
		up := append([]string{}, storage.uploaded...)
		del := append([]string{}, storage.deleted...)
		sort.Strings(up)
		sort.Strings(del)
		if len(up) != len(del) {
			return false
		}
		for i := range up {
			if up[i] != del[i] {
				return false
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}
