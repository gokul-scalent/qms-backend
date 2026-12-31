//go:build integration

package repo

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// Integration tests for DeviationRequestRepoImpl.PartialUpdateDeviationRequestWithAttachments
// (plant/BU lock, row lock, 404) and softDeleteDeviationAttachmentsTx (foreign UUIDs).
//
// They reuse the environment and helpers of DeviationAttachment_integration_test.go
// (QMS_TEST_DB_*, QMS_TEST_DEVIATION_*, QMS_TEST_ATTACHMENT_TYPE) and are skipped when unset.
// Additionally, the Draft plant/BU change case needs existing rows different from the defaults:
//
//	QMS_TEST_DEVIATION_ALT_PLANT_ID, QMS_TEST_DEVIATION_ALT_BU_ID
//
// Requests are created with unique UUIDs and removed on cleanup. Run only against a dedicated
// test database, after approval.

// baselineActingUserID is the creator recorded on test requests and the acting user in updates.
const baselineActingUserID = 0

// patchDeviationRequest calls PartialUpdateDeviationRequestWithAttachments as the creator without submitting
// and returns only the error response.
func patchDeviationRequest(repo *DeviationRequestRepoImpl, ctx context.Context, requestUUID string, patch entity.DeviationRequestPatch, files []entity.DeviationAttachment, deleteUUIDs []string) errors.Response {
	_, errResp := repo.PartialUpdateDeviationRequestWithAttachments(ctx, requestUUID, baselineActingUserID, patch, files, deleteUUIDs, false)
	return errResp
}

func altDeviationID(t *testing.T, key string) int {
	t.Helper()
	v, err := strconv.Atoi(os.Getenv(key))
	if err != nil || v <= 0 {
		t.Skipf("NOT RUN: %s is not set to a positive integer (needs an existing row different from the default)", key)
	}
	return v
}

// createBaselineRequest inserts a request with the given status and returns its ID and UUID.
func createBaselineRequest(t *testing.T, e deviationTestEnv, repo *DeviationRequestRepoImpl, status string, atts []entity.DeviationAttachment) (int, string) {
	t.Helper()
	req := e.newDeviationRequestEntity()
	req.Status = status
	req.CreatedBy = baselineActingUserID
	e.registerCleanup(t, req.UUID)
	id, errResp := repo.CreateDeviationRequestWithAttachments(context.Background(), req, atts)
	if errResp != nil {
		t.Fatalf("create %s request: %v", status, errResp)
	}
	return id, req.UUID
}

func wantRespStatus(t *testing.T, got errors.Response, want int) {
	t.Helper()
	if want == http.StatusOK {
		if got != nil {
			t.Fatalf("expected success, got %v", got)
		}
		return
	}
	if got == nil {
		t.Fatalf("expected status %d, got success", want)
	}
	if got.StatusCode() != want {
		t.Fatalf("expected status %d, got %d (%v)", want, got.StatusCode(), got)
	}
}

type plantBURow struct {
	PlantID int `db:"plant_id"`
	BuID    int `db:"bu_id"`
}

func readPlantBU(t *testing.T, e deviationTestEnv, id int) plantBURow {
	t.Helper()
	var row plantBURow
	if err := e.db.Get(&row, "SELECT plant_id, bu_id FROM deviation_requests WHERE id = ?", id); err != nil {
		t.Fatalf("read plant/bu: %v", err)
	}
	return row
}

func activeAttachmentCount(t *testing.T, e deviationTestEnv, requestID int) int {
	t.Helper()
	var n int
	if err := e.db.Get(&n, "SELECT COUNT(*) FROM deviation_attachments WHERE deviation_request_id = ? AND deleted_at IS NULL", requestID); err != nil {
		t.Fatalf("count active attachments: %v", err)
	}
	return n
}

func TestDeviationRequestRepoImpl_PartialUpdate_DraftPlantBUChangeAllowed(t *testing.T) {
	e := openDeviationTestEnv(t)
	altPlant := altDeviationID(t, "QMS_TEST_DEVIATION_ALT_PLANT_ID")
	altBU := altDeviationID(t, "QMS_TEST_DEVIATION_ALT_BU_ID")
	repo, _ := newDeviationRepos(t, e)
	id, uid := createBaselineRequest(t, e, repo, "DRAFT", nil)

	patch := entity.DeviationRequestPatch{PlantID: &altPlant, BuID: &altBU}
	wantRespStatus(t, patchDeviationRequest(repo, context.Background(), uid, patch, nil, nil), http.StatusOK)

	got := readPlantBU(t, e, id)
	if got.PlantID != altPlant || got.BuID != altBU {
		t.Fatalf("plant/bu not updated: got %+v, want plant %d bu %d", got, altPlant, altBU)
	}
}

func TestDeviationRequestRepoImpl_PartialUpdate_SubmittedPlantBU(t *testing.T) {
	e := openDeviationTestEnv(t)
	repo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	tests := []struct {
		name       string
		plantDelta int
		buDelta    int
		wantStatus int
	}{
		{"different plant rejected", 1000000, 0, http.StatusBadRequest},
		{"different bu rejected", 0, 1000000, http.StatusBadRequest},
		{"same values accepted", 0, 0, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, uid := createBaselineRequest(t, e, repo, "SUBMITTED", nil)
			plant, bu := e.plantID+tt.plantDelta, e.buID+tt.buDelta
			desc := "updated " + tt.name
			patch := entity.DeviationRequestPatch{PlantID: &plant, BuID: &bu, Description: &desc}

			wantRespStatus(t, patchDeviationRequest(repo, ctx, uid, patch, nil, nil), tt.wantStatus)

			got := readPlantBU(t, e, id)
			if got.PlantID != e.plantID || got.BuID != e.buID {
				t.Fatalf("plant/bu must stay unchanged: got %+v", got)
			}
			var gotDesc string
			if err := e.db.Get(&gotDesc, "SELECT description FROM deviation_requests WHERE id = ?", id); err != nil {
				t.Fatalf("read description: %v", err)
			}
			if tt.wantStatus == http.StatusOK && gotDesc != desc {
				t.Fatalf("description = %q, want %q", gotDesc, desc)
			}
			if tt.wantStatus != http.StatusOK && gotDesc == desc {
				t.Fatal("rejected update must not write other fields")
			}
		})
	}
}

func TestDeviationRequestRepoImpl_PartialUpdate_MissingRequest(t *testing.T) {
	e := openDeviationTestEnv(t)
	repo, _ := newDeviationRepos(t, e)
	desc := "x"
	patch := entity.DeviationRequestPatch{Description: &desc}
	wantRespStatus(t, patchDeviationRequest(repo, context.Background(), "00000000-0000-0000-0000-000000000000", patch, nil, nil), http.StatusNotFound)
}

func TestDeviationRequestRepoImpl_PartialUpdate_SoftDeletesOwnAttachment(t *testing.T) {
	e := openDeviationTestEnv(t)
	repo, _ := newDeviationRepos(t, e)
	keep, drop := e.newAttachment(e.attachmentType, 0), e.newAttachment(e.attachmentType, 0)
	id, uid := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{keep, drop})

	wantRespStatus(t, patchDeviationRequest(repo, context.Background(), uid, entity.DeviationRequestPatch{}, nil, []string{drop.UUID}), http.StatusOK)

	if n := activeAttachmentCount(t, e, id); n != 1 {
		t.Fatalf("active attachments = %d, want 1", n)
	}
	// The row is kept with deleted_at set.
	if n := e.attachmentCount(t, id); n != 2 {
		t.Fatalf("total attachment rows = %d, want 2", n)
	}
}

func TestDeviationRequestRepoImpl_PartialUpdate_ForeignAttachmentUUIDDeletesNothing(t *testing.T) {
	e := openDeviationTestEnv(t)
	repo, _ := newDeviationRepos(t, e)
	own := e.newAttachment(e.attachmentType, 0)
	foreign := e.newAttachment(e.attachmentType, 0)
	idA, uidA := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{own})
	idB, _ := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{foreign})

	desc := "must be rolled back"
	patch := entity.DeviationRequestPatch{Description: &desc}
	// The request's own attachment is listed first; the foreign one must still stop the whole call.
	got := patchDeviationRequest(repo, context.Background(), uidA, patch, nil, []string{own.UUID, foreign.UUID})
	wantRespStatus(t, got, http.StatusBadRequest)

	if n := activeAttachmentCount(t, e, idA); n != 1 {
		t.Fatalf("own attachment must stay active, active = %d", n)
	}
	if n := activeAttachmentCount(t, e, idB); n != 1 {
		t.Fatalf("foreign attachment must stay active, active = %d", n)
	}
	var gotDesc string
	if err := e.db.Get(&gotDesc, "SELECT description FROM deviation_requests WHERE id = ?", idA); err != nil {
		t.Fatalf("read description: %v", err)
	}
	if gotDesc == desc {
		t.Fatal("field update must roll back together with the rejected delete")
	}
}

func TestSoftDeleteDeviationAttachmentsTx(t *testing.T) {
	e := openDeviationTestEnv(t)
	repo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	own := e.newAttachment(e.attachmentType, 0)
	foreign := e.newAttachment(e.attachmentType, 0)
	idA, _ := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{own})
	idB, _ := createBaselineRequest(t, e, repo, "DRAFT", []entity.DeviationAttachment{foreign})

	run := func(requestID int, uuids []string) errors.Response {
		tx, err := e.db.BeginTxx(ctx, nil)
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		resp := softDeleteDeviationAttachmentsTx(ctx, tx, requestID, uuids)
		if resp != nil {
			_ = tx.Rollback()
			return resp
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit: %v", err)
		}
		return nil
	}

	// A UUID of another request is rejected and nothing is deleted.
	wantRespStatus(t, run(idA, []string{foreign.UUID}), http.StatusBadRequest)
	if activeAttachmentCount(t, e, idB) != 1 || activeAttachmentCount(t, e, idA) != 1 {
		t.Fatal("foreign uuid must delete nothing")
	}

	// An unknown UUID is rejected the same way.
	wantRespStatus(t, run(idA, []string{"00000000-0000-0000-0000-000000000000"}), http.StatusBadRequest)
	if activeAttachmentCount(t, e, idA) != 1 {
		t.Fatal("unknown uuid must delete nothing")
	}

	// The request's own UUID is soft-deleted; the row stays.
	wantRespStatus(t, run(idA, []string{own.UUID}), http.StatusOK)
	if activeAttachmentCount(t, e, idA) != 0 || e.attachmentCount(t, idA) != 1 {
		t.Fatal("own attachment must be soft-deleted and retained")
	}

	// Deleting it again is rejected because it is no longer active.
	wantRespStatus(t, run(idA, []string{own.UUID}), http.StatusBadRequest)
}
