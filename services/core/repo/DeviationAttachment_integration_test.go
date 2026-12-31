//go:build integration

package repo

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/scalent.io/qms-backend/entity"
)

// Integration tests for the deviation request and attachment repositories.
//
// Run with a dedicated test database (never the dev database or config.yaml):
//
//	QMS_TEST_DB_HOST, QMS_TEST_DB_USER, QMS_TEST_DB_PASS, QMS_TEST_DB_NAME   (name must contain "test")
//	(optional) QMS_TEST_DB_PORT, default 3306
//	QMS_TEST_DEVIATION_PLANT_ID, QMS_TEST_DEVIATION_BU_ID, QMS_TEST_DEVIATION_PRODUCT_ID
//	    IDs of existing rows in the test database that satisfy the deviation_requests foreign keys
//	QMS_TEST_ATTACHMENT_TYPE
//	    a value accepted by the deviation_attachments.attachment_type enum in the test database
//	go test -tags=integration ./services/core/repo/ -run Deviation
//
// The schema of deviation_requests and deviation_attachments is not in this repository, so the
// test database must already contain both tables. The tests create their own rows (unique UUIDs)
// and delete them on cleanup. No migration is applied.

const deviationTestDevDBName = "qmsdb"

type deviationTestEnv struct {
	db             *sqlx.DB
	plantID        int
	buID           int
	productID      int
	attachmentType string
}

func openDeviationTestEnv(t *testing.T) deviationTestEnv {
	t.Helper()
	host := os.Getenv("QMS_TEST_DB_HOST")
	user := os.Getenv("QMS_TEST_DB_USER")
	pass := os.Getenv("QMS_TEST_DB_PASS")
	name := os.Getenv("QMS_TEST_DB_NAME")
	port := os.Getenv("QMS_TEST_DB_PORT")
	if host == "" || user == "" || name == "" {
		t.Skip("NOT RUN: QMS_TEST_DB_HOST, QMS_TEST_DB_USER and QMS_TEST_DB_NAME are not set (no test database)")
	}
	if strings.EqualFold(name, deviationTestDevDBName) {
		t.Fatalf("refusing to run: QMS_TEST_DB_NAME must not be the dev database %q", deviationTestDevDBName)
	}
	if !strings.Contains(strings.ToLower(name), "test") {
		t.Fatalf("refusing to run: QMS_TEST_DB_NAME %q must contain \"test\"", name)
	}

	env := deviationTestEnv{attachmentType: os.Getenv("QMS_TEST_ATTACHMENT_TYPE")}
	ids := map[string]*int{
		"QMS_TEST_DEVIATION_PLANT_ID":   &env.plantID,
		"QMS_TEST_DEVIATION_BU_ID":      &env.buID,
		"QMS_TEST_DEVIATION_PRODUCT_ID": &env.productID,
	}
	for key, dst := range ids {
		v, err := strconv.Atoi(os.Getenv(key))
		if err != nil || v <= 0 {
			t.Skipf("NOT RUN: %s is not set to a positive integer (needs an existing parent row in the test database)", key)
		}
		*dst = v
	}
	if env.attachmentType == "" {
		t.Skip("NOT RUN: QMS_TEST_ATTACHMENT_TYPE is not set (a valid attachment_type enum value is required)")
	}

	if port == "" {
		port = "3306"
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, pass, host, port, name)
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		t.Fatalf("cannot connect to test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	env.db = db
	return env
}

// newDeviationRequestEntity builds a request with a unique UUID and request number.
func (e deviationTestEnv) newDeviationRequestEntity() entity.DeviationRequest {
	return entity.DeviationRequest{
		UUID:               uuid.NewString(),
		DeviationRequestNo: "IT-" + uuid.NewString(),
		Type:               "DESIGN",
		Description:        "integration test deviation",
		Criticality:        "NON_CRITICAL",
		Plant:              entity.Plant{ID: e.plantID},
		BuID:               e.buID,
		Product:            entity.Product{ID: e.productID},
		AffectedQuantity:   "1",
		ValidityTill:       func() *time.Time { t := time.Now().Add(24 * time.Hour); return &t }(),
		Status:             "DRAFT",
	}
}

func (e deviationTestEnv) newAttachment(attachmentType string, actionPlanID int) entity.DeviationAttachment {
	return entity.DeviationAttachment{
		UUID:                uuid.NewString(),
		AttachmentType:      attachmentType,
		FilePath:            "deviation/" + uuid.NewString(),
		DeviationActionPlan: entity.DeviationActionPlan{ID: actionPlanID},
	}
}

// registerCleanup removes the rows created for a request (own data only), children first.
func (e deviationTestEnv) registerCleanup(t *testing.T, requestUUID string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = e.db.Exec("DELETE FROM deviation_attachments WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE uuid = ?)", requestUUID)
		_, _ = e.db.Exec("DELETE FROM deviation_requests WHERE uuid = ?", requestUUID)
	})
}

func (e deviationTestEnv) requestCount(t *testing.T, requestUUID string) int {
	t.Helper()
	var n int
	if err := e.db.Get(&n, "SELECT COUNT(*) FROM deviation_requests WHERE uuid = ?", requestUUID); err != nil {
		t.Fatalf("count deviation_requests: %v", err)
	}
	return n
}

func (e deviationTestEnv) attachmentCount(t *testing.T, requestID int) int {
	t.Helper()
	var n int
	if err := e.db.Get(&n, "SELECT COUNT(*) FROM deviation_attachments WHERE deviation_request_id = ?", requestID); err != nil {
		t.Fatalf("count deviation_attachments: %v", err)
	}
	return n
}

func newDeviationRepos(t *testing.T, e deviationTestEnv) (*DeviationRequestRepoImpl, *DeviationAttachmentRepoImpl) {
	t.Helper()
	reqRepo, err := NewDeviationRequestRepoImpl(e.db)
	if err != nil {
		t.Fatalf("new request repo: %v", err)
	}
	attRepo, err := NewDeviationAttachmentRepoImpl(e.db)
	if err != nil {
		t.Fatalf("new attachment repo: %v", err)
	}
	return reqRepo, attRepo
}

func TestDeviationRepo_CreateWithAttachments_Commit(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, attRepo := newDeviationRepos(t, e)
	ctx := context.Background()

	req := e.newDeviationRequestEntity()
	e.registerCleanup(t, req.UUID)
	atts := []entity.DeviationAttachment{
		e.newAttachment(e.attachmentType, 0),
		e.newAttachment(e.attachmentType, 0),
	}

	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, atts)
	if errResp != nil {
		t.Fatalf("create failed: %v", errResp)
	}
	if id <= 0 {
		t.Fatalf("expected a positive request id, got %d", id)
	}

	got, errResp := attRepo.ListActiveByDeviationRequestID(ctx, id)
	if errResp != nil {
		t.Fatalf("list failed: %v", errResp)
	}
	if len(got) != len(atts) {
		t.Fatalf("expected %d attachments, got %d", len(atts), len(got))
	}
	for i, a := range got {
		if a.FilePath != atts[i].FilePath {
			t.Errorf("attachment %d file path = %q, want %q", i, a.FilePath, atts[i].FilePath)
		}
		if a.UUID != atts[i].UUID {
			t.Errorf("attachment %d uuid = %q, want %q", i, a.UUID, atts[i].UUID)
		}
		if a.AttachmentType != e.attachmentType {
			t.Errorf("attachment %d type = %q, want %q", i, a.AttachmentType, e.attachmentType)
		}
	}
}

func TestDeviationRepo_CreateWithAttachments_NullActionPlanAndCreatedBy(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	req := e.newDeviationRequestEntity()
	e.registerCleanup(t, req.UUID)

	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, []entity.DeviationAttachment{e.newAttachment(e.attachmentType, 0)})
	if errResp != nil {
		t.Fatalf("create failed: %v", errResp)
	}

	var row struct {
		ActionPlan *int `db:"deviation_action_plan_id"`
		CreatedBy  *int `db:"created_by"`
	}
	if err := e.db.Get(&row, "SELECT deviation_action_plan_id, created_by FROM deviation_attachments WHERE deviation_request_id = ?", id); err != nil {
		t.Fatalf("read back attachment: %v", err)
	}
	if row.ActionPlan != nil {
		t.Errorf("deviation_action_plan_id = %d, want NULL", *row.ActionPlan)
	}
	if row.CreatedBy != nil {
		t.Errorf("created_by = %d, want NULL", *row.CreatedBy)
	}
}

func TestDeviationRepo_CreateWithAttachments_RollbackOnInvalidType(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	req := e.newDeviationRequestEntity()
	e.registerCleanup(t, req.UUID)
	// The first attachment is valid, the second has a value outside the enum.
	atts := []entity.DeviationAttachment{
		e.newAttachment(e.attachmentType, 0),
		e.newAttachment("NOT_A_VALID_TYPE_"+uuid.NewString(), 0),
	}

	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, atts)
	if errResp == nil {
		t.Fatalf("expected an error for an invalid attachment type, got request id %d", id)
	}
	// The enum error maps to 400 (strict SQL mode). Anything else must still be a safe error and roll back.
	if errResp.StatusCode() != http.StatusBadRequest {
		t.Errorf("status = %d, want %d (is the test database in strict SQL mode?)", errResp.StatusCode(), http.StatusBadRequest)
	}
	if msg := strings.ToLower(errResp.Error()); strings.Contains(msg, "sql") || strings.Contains(msg, "mysql") || strings.Contains(msg, "deviation_attachments") {
		t.Errorf("error message leaks driver or SQL text: %q", errResp.Error())
	}
	if n := e.requestCount(t, req.UUID); n != 0 {
		t.Fatalf("expected no deviation request row after rollback, found %d", n)
	}
}

func TestDeviationRepo_CreateWithAttachments_ForeignKeyErrorMapsTo400(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, _ := newDeviationRepos(t, e)
	ctx := context.Background()

	req := e.newDeviationRequestEntity()
	e.registerCleanup(t, req.UUID)
	// An action plan ID that does not exist violates the foreign key.
	atts := []entity.DeviationAttachment{e.newAttachment(e.attachmentType, 2147483000)}

	_, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, atts)
	if errResp == nil {
		t.Fatal("expected an error for a missing action plan")
	}
	if errResp.StatusCode() != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", errResp.StatusCode(), http.StatusBadRequest)
	}
	if n := e.requestCount(t, req.UUID); n != 0 {
		t.Fatalf("expected no deviation request row after rollback, found %d", n)
	}
}

func TestDeviationRepo_CreateWithAttachments_NoAttachments(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, attRepo := newDeviationRepos(t, e)
	ctx := context.Background()

	req := e.newDeviationRequestEntity()
	e.registerCleanup(t, req.UUID)

	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, nil)
	if errResp != nil {
		t.Fatalf("create failed: %v", errResp)
	}
	got, errResp := attRepo.ListActiveByDeviationRequestID(ctx, id)
	if errResp != nil {
		t.Fatalf("list failed: %v", errResp)
	}
	if len(got) != 0 {
		t.Fatalf("expected an empty list, got %d", len(got))
	}
}

func TestDeviationRepo_ListActiveByDeviationRequestID_ExcludesSoftDeleted(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, attRepo := newDeviationRepos(t, e)
	ctx := context.Background()

	req := e.newDeviationRequestEntity()
	e.registerCleanup(t, req.UUID)
	keep := e.newAttachment(e.attachmentType, 0)
	drop := e.newAttachment(e.attachmentType, 0)

	id, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, req, []entity.DeviationAttachment{keep, drop})
	if errResp != nil {
		t.Fatalf("create failed: %v", errResp)
	}
	if _, err := e.db.Exec("UPDATE deviation_attachments SET deleted_at = ? WHERE uuid = ?", time.Now(), drop.UUID); err != nil {
		t.Fatalf("soft delete attachment: %v", err)
	}

	got, errResp := attRepo.ListActiveByDeviationRequestID(ctx, id)
	if errResp != nil {
		t.Fatalf("list failed: %v", errResp)
	}
	if len(got) != 1 || got[0].UUID != keep.UUID {
		t.Fatalf("expected only the active attachment %s, got %+v", keep.UUID, got)
	}
	if n := e.attachmentCount(t, id); n != 2 {
		t.Errorf("soft delete must keep the row: expected 2 rows in the table, got %d", n)
	}
}

func TestDeviationRepo_ListActiveByDeviationRequestID_OtherRequestNotReturned(t *testing.T) {
	e := openDeviationTestEnv(t)
	reqRepo, attRepo := newDeviationRepos(t, e)
	ctx := context.Background()

	first := e.newDeviationRequestEntity()
	second := e.newDeviationRequestEntity()
	e.registerCleanup(t, first.UUID)
	e.registerCleanup(t, second.UUID)

	firstID, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, first, []entity.DeviationAttachment{e.newAttachment(e.attachmentType, 0)})
	if errResp != nil {
		t.Fatalf("create first failed: %v", errResp)
	}
	secondID, errResp := reqRepo.CreateDeviationRequestWithAttachments(ctx, second, nil)
	if errResp != nil {
		t.Fatalf("create second failed: %v", errResp)
	}

	got, errResp := attRepo.ListActiveByDeviationRequestID(ctx, secondID)
	if errResp != nil {
		t.Fatalf("list failed: %v", errResp)
	}
	if len(got) != 0 {
		t.Fatalf("second request (id %d) must have no attachments, got %d", secondID, len(got))
	}
	if n := e.attachmentCount(t, firstID); n != 1 {
		t.Errorf("first request must keep its attachment, got %d", n)
	}
}
