//go:build integration

package repo

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// Integration tests for PartialUpdateDeviationRequestWithAttachments that are not covered by
// DeviationRequestBaseline_integration_test.go (task 14.3, requirements 6 and 20.12):
// second submit (409), attachment counts after deletions, duplicate attachment (409),
// ErrNoRows (404) and the plant/BU rule for same values.
//
// The plant/BU lock for differing values, the foreign attachment UUID and the missing-request 404
// are tested in the baseline file and are not repeated here.
//
// Environment, skip behaviour and cleanup come from deviationIntegrationHelpers_test.go and
// DeviationAttachment_integration_test.go: without the QMS_TEST_* variables every test is
// skipped as "NOT RUN". Run only against a dedicated test database, after approval.
//
// Assumption: deviation_attachments.uuid is unique in the test schema (the repo maps duplicate
// key 1062 on an attachment insert to 409).

// patchITRequestState is the stored state read back after a patch call.
type patchITRequestState struct {
	Status      string `db:"status"`
	RequestNo   string `db:"deviation_request_no"`
	Description string `db:"description"`
}

func patchITReadState(t *testing.T, e deviationTestEnv, id int) patchITRequestState {
	t.Helper()
	var s patchITRequestState
	if err := e.db.Get(&s, "SELECT status, deviation_request_no, description FROM deviation_requests WHERE id = ?", id); err != nil {
		t.Fatalf("read request state: %v", err)
	}
	return s
}

// patchITAssertSafeMessage fails when a client message carries SQL or driver text.
func patchITAssertSafeMessage(t *testing.T, resp errors.Response) {
	t.Helper()
	if resp == nil {
		return
	}
	msg := strings.ToLower(resp.Error())
	for _, bad := range []string{"sql", "mysql", "deviation_requests", "deviation_attachments", "duplicate entry", "constraint"} {
		if strings.Contains(msg, bad) {
			t.Fatalf("error message leaks internals (%q): %q", bad, resp.Error())
		}
	}
}

// patchITSubmit calls the patch with submit=true as the creator.
func patchITSubmit(repo *DeviationRequestRepoImpl, requestUUID string, patch entity.DeviationRequestPatch) errors.Response {
	_, resp := repo.PartialUpdateDeviationRequestWithAttachments(context.Background(), requestUUID, baselineActingUserID, patch, nil, nil, true)
	return resp
}

func TestDeviationRequestRepoImpl_PatchIT_PlantBUSameValues(t *testing.T) {
	e := openDeviationHarness(t).deviationTestEnv
	repo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	tests := []struct {
		name       string
		status     string
		wantStatus int
	}{
		// A value equal to the stored one is a no-op (R6.10). A DRAFT request is then updated.
		{"draft with same plant and bu is updated", "DRAFT", http.StatusOK},
		// A submitted request passes the plant/BU rule (not 400) and is then refused by the status rule.
		{"submitted with same plant and bu is not a plant/bu rejection", "SUBMITTED", http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, uid := createBaselineRequest(t, e, repo, tt.status, nil)
			plant, bu := e.plantID, e.buID
			desc := "same values " + uid
			patch := entity.DeviationRequestPatch{PlantID: &plant, BuID: &bu, Description: &desc}

			got := patchDeviationRequest(repo, ctx, uid, patch, nil, nil)
			wantRespStatus(t, got, tt.wantStatus)
			patchITAssertSafeMessage(t, got)

			if p := readPlantBU(t, e, id); p.PlantID != e.plantID || p.BuID != e.buID {
				t.Fatalf("plant/bu changed: %+v", p)
			}
			state := patchITReadState(t, e, id)
			if tt.wantStatus == http.StatusOK && state.Description != desc {
				t.Fatalf("description = %q, want %q", state.Description, desc)
			}
			if tt.wantStatus != http.StatusOK && state.Description == desc {
				t.Fatal("rejected patch must not write other fields")
			}
		})
	}
}

func TestDeviationRequestRepoImpl_PatchIT_SecondSubmitConflict(t *testing.T) {
	e := openDeviationHarness(t).deviationTestEnv
	repo, _ := newDeviationRepos(t, e)

	// The request is already past DRAFT, as it is after a first successful submit.
	id, uid := createBaselineRequest(t, e, repo, "SUBMITTED", nil)
	before := patchITReadState(t, e, id)

	// module_request_sequences is where a submit takes the next number. Read it to prove the
	// rejected call does not consume one; skip that check when the table is not readable.
	var devBefore int
	seqErr := e.db.Get(&devBefore, "SELECT dev FROM module_request_sequences LIMIT 1")

	desc := "second submit " + uid
	got := patchITSubmit(repo, uid, entity.DeviationRequestPatch{Description: &desc})
	wantRespStatus(t, got, http.StatusConflict)
	patchITAssertSafeMessage(t, got)

	after := patchITReadState(t, e, id)
	if after != before {
		t.Fatalf("a rejected second submit must change nothing: before %+v, after %+v", before, after)
	}
	if seqErr == nil {
		var devAfter int
		if err := e.db.Get(&devAfter, "SELECT dev FROM module_request_sequences LIMIT 1"); err != nil {
			t.Fatalf("read sequence: %v", err)
		}
		if devAfter != devBefore {
			t.Fatalf("sequence moved from %d to %d on a rejected submit", devBefore, devAfter)
		}
	}
}

func TestDeviationRequestRepoImpl_PatchIT_LimitsAfterDeletions(t *testing.T) {
	e := openDeviationHarness(t).deviationTestEnv
	repo, attRepo := newDeviationRepos(t, e)
	ctx := context.Background()

	a1, a2, a3 := e.newAttachment(e.attachmentType, 0), e.newAttachment(e.attachmentType, 0), e.newAttachment(e.attachmentType, 0)
	id, uid := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{a1, a2, a3})
	if n := activeAttachmentCount(t, e, id); n != 3 {
		t.Fatalf("setup: active attachments = %d, want 3", n)
	}

	// One call deletes two rows and adds one: the service computes "remaining" from the active rows,
	// so the repo must report exactly kept + added afterwards.
	added := e.newAttachment(e.attachmentType, 0)
	_, resp := repo.PartialUpdateDeviationRequestWithAttachments(ctx, uid, baselineActingUserID, entity.DeviationRequestPatch{}, []entity.DeviationAttachment{added}, []string{a1.UUID, a2.UUID}, false)
	wantRespStatus(t, resp, http.StatusOK)

	active, errResp := attRepo.ListActiveByDeviationRequestID(ctx, id)
	if errResp != nil {
		t.Fatalf("list active: %v", errResp)
	}
	if len(active) != 2 {
		t.Fatalf("active attachments = %d, want 2 (one kept, one added)", len(active))
	}
	got := map[string]bool{}
	for _, a := range active {
		got[a.UUID] = true
	}
	if !got[a3.UUID] || !got[added.UUID] || got[a1.UUID] || got[a2.UUID] {
		t.Fatalf("unexpected active set: %v", got)
	}
	// Soft delete keeps every row, so the table count is the sum of all four.
	if n := e.attachmentCount(t, id); n != 4 {
		t.Fatalf("total attachment rows = %d, want 4", n)
	}

	// A deleted attachment no longer counts and cannot be deleted again.
	again := patchDeviationRequest(repo, ctx, uid, entity.DeviationRequestPatch{}, nil, []string{a1.UUID})
	wantRespStatus(t, again, http.StatusBadRequest)
	if n := activeAttachmentCount(t, e, id); n != 2 {
		t.Fatalf("active attachments after repeated delete = %d, want 2", n)
	}
}

func TestDeviationRequestRepoImpl_PatchIT_DuplicateAttachmentConflict(t *testing.T) {
	e := openDeviationHarness(t).deviationTestEnv
	repo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	existing := e.newAttachment(e.attachmentType, 0)
	id, uid := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{existing})
	before := patchITReadState(t, e, id)

	// A new attachment that reuses a stored UUID hits the unique key (MySQL 1062).
	dup := e.newAttachment(e.attachmentType, 0)
	dup.UUID = existing.UUID
	desc := "must roll back " + uid
	_, got := repo.PartialUpdateDeviationRequestWithAttachments(ctx, uid, baselineActingUserID, entity.DeviationRequestPatch{Description: &desc}, []entity.DeviationAttachment{dup}, nil, false)
	wantRespStatus(t, got, http.StatusConflict)
	patchITAssertSafeMessage(t, got)

	if after := patchITReadState(t, e, id); after != before {
		t.Fatalf("duplicate must roll back the whole patch: before %+v, after %+v", before, after)
	}
	if n := activeAttachmentCount(t, e, id); n != 1 {
		t.Fatalf("active attachments = %d, want 1", n)
	}
}

func TestDeviationRequestRepoImpl_PatchIT_NotFound(t *testing.T) {
	e := openDeviationHarness(t).deviationTestEnv
	repo, _ := newDeviationRepos(t, e)
	ctx := context.Background()
	const missing = "00000000-0000-0000-0000-000000000000"

	t.Run("unknown uuid with submit", func(t *testing.T) {
		got := patchITSubmit(repo, missing, entity.DeviationRequestPatch{})
		wantRespStatus(t, got, http.StatusNotFound)
		patchITAssertSafeMessage(t, got)
	})

	t.Run("unknown uuid with attachment changes", func(t *testing.T) {
		got := func() errors.Response {
			_, r := repo.PartialUpdateDeviationRequestWithAttachments(ctx, missing, baselineActingUserID, entity.DeviationRequestPatch{}, []entity.DeviationAttachment{e.newAttachment(e.attachmentType, 0)}, []string{missing}, false)
			return r
		}()
		wantRespStatus(t, got, http.StatusNotFound)
		patchITAssertSafeMessage(t, got)
	})

	t.Run("soft-deleted request", func(t *testing.T) {
		id, uid := createBaselineRequest(t, e, repo, "DRAFT", nil)
		wantRespStatus(t, repo.SoftDeleteDeviationRequestByUUID(ctx, uid), http.StatusOK)

		desc := "after soft delete " + uid
		got := patchDeviationRequest(repo, ctx, uid, entity.DeviationRequestPatch{Description: &desc}, nil, nil)
		wantRespStatus(t, got, http.StatusNotFound)
		patchITAssertSafeMessage(t, got)

		if state := patchITReadState(t, e, id); state.Description == desc {
			t.Fatal("a soft-deleted request must not be updated")
		}
	})
}
