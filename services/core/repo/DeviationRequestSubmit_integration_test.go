//go:build integration

package repo

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"regexp"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/pkg/utils"
)

// Integration tests for the deviation submit path (SubmitDeviationRequest, CreateDraftDeviationRequest).
// Task 14.2; requirements 1.10, 2, 4, 5.
//
// They use the harness in deviationIntegrationHelpers_test.go and skip when the QMS_TEST_* environment
// is absent. Run only against a dedicated test database, after approval.
//
// Every test builds its own business unit, departments, users, product and cft_members rows under the
// configured test plant, so real CFT configuration never leaks into the result, and removes them on cleanup.
//
// Assumed (not recorded in the repo, so check against the test schema):
//   - "INACTIVE" is a valid value of users.status and cft_members.status;
//   - the INSERT column lists below are enough for the NOT NULL columns of cft_members, products, users
//     and departments (only columns used by repo code are named);
//   - the DRAWING value is accepted by deviation_attachments.attachment_type;
//   - module_request_sequences.dev is not reset by cleanup (the counter only moves forward).

const (
	submitITInactive = "INACTIVE"
	submitITActive   = "ACTIVE"
)

// submitITFixture is the per-test data: a private BU with a code, an initiator user, and refs.
type submitITFixture struct {
	h         deviationHarness
	repo      *DeviationRequestRepoImpl
	plantUUID string
	buID      int
	buUUID    string
	buCode    string
	initiator int
}

func newSubmitITFixture(t *testing.T) *submitITFixture {
	t.Helper()
	h := openDeviationHarness(t)
	r, err := NewDeviationRequestRepoImpl(h.DB())
	if err != nil {
		t.Fatalf("new request repo: %v", err)
	}
	f := &submitITFixture{h: h, repo: r, buUUID: uuid.NewString()}
	f.buCode = fmt.Sprintf("T%07X", rand.Uint32()&0xFFFFFFF)
	if err := h.DB().Get(&f.plantUUID, "SELECT uuid FROM plants WHERE id = ? AND deleted_at IS NULL", h.plantID); err != nil {
		t.Fatalf("read test plant uuid: %v", err)
	}
	res, err := h.DB().Exec("INSERT INTO business_units (uuid, plant_id, code, name, status) VALUES (?, ?, ?, ?, ?)",
		f.buUUID, h.plantID, f.buCode, h.Token, submitITActive)
	if err != nil {
		t.Fatalf("insert business unit: %v", err)
	}
	id, _ := res.LastInsertId()
	f.buID = int(id)
	t.Cleanup(func() {
		if _, err := h.DB().Exec("DELETE FROM business_units WHERE id = ?", f.buID); err != nil {
			t.Logf("cleanup business_units: %v", err)
		}
	})
	f.initiator = f.newUser(t, submitITActive, false)
	// Registered last, so it runs first: removes every request of the private BU with its children.
	t.Cleanup(func() {
		stmts := []string{
			"DELETE FROM deviation_attachments WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE bu_id = ?)",
			"DELETE FROM deviation_workflow_steps_users WHERE deviation_workflow_steps_id IN (SELECT id FROM deviation_workflow_steps WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE bu_id = ?))",
			"DELETE FROM deviation_workflow_steps WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE bu_id = ?)",
			"DELETE FROM deviation_cft_members WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE bu_id = ?)",
			"DELETE FROM deviation_action_plan WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE bu_id = ?)",
			"DELETE FROM deviation_requests_log WHERE deviation_request_id IN (SELECT id FROM deviation_requests WHERE bu_id = ?)",
			"DELETE FROM deviation_requests WHERE bu_id = ?",
		}
		for _, s := range stmts {
			if _, err := h.DB().Exec(s, f.buID); err != nil {
				t.Logf("cleanup request data: %v", err)
			}
		}
	})
	return f
}

// newUser inserts a user with a unique email. When deleted is true the row is soft-deleted.
func (f *submitITFixture) newUser(t *testing.T, status string, deleted bool) int {
	t.Helper()
	email := f.h.Unique("it") + "@example.test"
	mobile := fmt.Sprintf("9%09d", rand.Intn(1000000000))
	res, err := f.h.DB().Exec("INSERT INTO users (first_name, mobile, email, password, is_password_set, status) VALUES (?, ?, ?, '', 'NO', ?)",
		f.h.Token, mobile, email, status)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	id64, _ := res.LastInsertId()
	id := int(id64)
	if deleted {
		if _, err := f.h.DB().Exec("UPDATE users SET deleted_at = NOW() WHERE id = ?", id); err != nil {
			t.Fatalf("soft delete user: %v", err)
		}
	}
	t.Cleanup(func() {
		if _, err := f.h.DB().Exec("DELETE FROM users WHERE id = ?", id); err != nil {
			t.Logf("cleanup users: %v", err)
		}
	})
	return id
}

func (f *submitITFixture) newDepartment(t *testing.T) int {
	t.Helper()
	res, err := f.h.DB().Exec("INSERT INTO departments (uuid, department_name, status) VALUES (?, ?, ?)",
		uuid.NewString(), f.h.Unique("dept"), submitITActive)
	if err != nil {
		t.Fatalf("insert department: %v", err)
	}
	id64, _ := res.LastInsertId()
	id := int(id64)
	t.Cleanup(func() {
		if _, err := f.h.DB().Exec("DELETE FROM departments WHERE id = ?", id); err != nil {
			t.Logf("cleanup departments: %v", err)
		}
	})
	return id
}

// newCft inserts one cft_members row of the private BU. devType "" stores NULL (all types).
func (f *submitITFixture) newCft(t *testing.T, userID, deptID int, devType, status string, deleted bool) {
	t.Helper()
	var dt interface{}
	if devType != "" {
		dt = devType
	}
	res, err := f.h.DB().Exec("INSERT INTO cft_members (module, bu_id, user_id, department_id, deviation_type, status) VALUES (?, ?, ?, ?, ?, ?)",
		cftModuleDeviation, f.buID, userID, deptID, dt, status)
	if err != nil {
		t.Fatalf("insert cft_members: %v", err)
	}
	id, _ := res.LastInsertId()
	if deleted {
		if _, err := f.h.DB().Exec("UPDATE cft_members SET deleted_at = NOW() WHERE id = ?", id); err != nil {
			t.Fatalf("soft delete cft_members: %v", err)
		}
	}
	t.Cleanup(func() {
		if _, err := f.h.DB().Exec("DELETE FROM cft_members WHERE id = ?", id); err != nil {
			t.Logf("cleanup cft_members: %v", err)
		}
	})
}

// newProduct inserts a product of the private BU. Empty part/serial are stored as empty strings.
func (f *submitITFixture) newProduct(t *testing.T, part, serial string) (id int, productUUID string) {
	t.Helper()
	productUUID = uuid.NewString()
	res, err := f.h.DB().Exec("INSERT INTO products (uuid, plant_id, bu_id, product_name, product_serial_no, part_no, product_description, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		productUUID, f.h.plantID, f.buID, f.h.Unique("prod"), serial, part, "integration test", submitITActive)
	if err != nil {
		t.Fatalf("insert product: %v", err)
	}
	id64, _ := res.LastInsertId()
	id = int(id64)
	t.Cleanup(func() {
		if _, err := f.h.DB().Exec("DELETE FROM products WHERE id = ?", id); err != nil {
			t.Logf("cleanup products: %v", err)
		}
	})
	return id, productUUID
}

// request builds a complete submit request for the given product. part and serial are the values
// supplied in the body (nil when not sent).
func (f *submitITFixture) request(productUUID string, part, serial *string) entity.DeviationRequest {
	return entity.DeviationRequest{
		Type:              commonConstants.DEVIATION_TYPE_DESIGN,
		Description:       "integration test deviation",
		Criticality:       commonConstants.DEVIATION_CRITICALITY_NON_CRITICAL,
		PlantUUID:         f.plantUUID,
		BuUUID:            f.buUUID,
		ProductUUID:       productUUID,
		PartNo:            part,
		SerialNo:          serial,
		AffectedQuantity:  "1",
		RequiredCondition: "required",
		ActualDeviation:   "actual",
		ReasonForRequest:  "reason",
		PotentialImpact:   "impact",
		ReferenceComment:  "reference",
	}
}

func (f *submitITFixture) drawing() []entity.DeviationAttachment {
	return []entity.DeviationAttachment{{
		UUID:           uuid.NewString(),
		AttachmentType: commonConstants.ATTACHMENT_TYPE_DRAWING,
		FilePath:       "deviation/" + uuid.NewString(),
	}}
}

func (f *submitITFixture) dev(t *testing.T) int {
	t.Helper()
	var dev int
	if err := f.h.DB().Get(&dev, "SELECT dev FROM module_request_sequences LIMIT 1"); err != nil {
		t.Fatalf("read module_request_sequences.dev (is the sequence row seeded?): %v", err)
	}
	return dev
}

func (f *submitITFixture) requestCount(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.h.DB().Get(&n, "SELECT COUNT(*) FROM deviation_requests WHERE bu_id = ?", f.buID); err != nil {
		t.Fatalf("count requests: %v", err)
	}
	return n
}

func (f *submitITFixture) product(t *testing.T, id int) (part, serial string) {
	t.Helper()
	var row struct {
		Part   string `db:"part_no"`
		Serial string `db:"product_serial_no"`
	}
	if err := f.h.DB().Get(&row, "SELECT COALESCE(part_no, '') AS part_no, COALESCE(product_serial_no, '') AS product_serial_no FROM products WHERE id = ?", id); err != nil {
		t.Fatalf("read product: %v", err)
	}
	return row.Part, row.Serial
}

func (f *submitITFixture) cftUsers(t *testing.T, requestUUID string) []int {
	t.Helper()
	var ids []int
	err := f.h.DB().Select(&ids, "SELECT cm.user_id FROM deviation_cft_members cm JOIN deviation_requests dr ON dr.id = cm.deviation_request_id WHERE dr.uuid = ? ORDER BY cm.user_id", requestUUID)
	if err != nil {
		t.Fatalf("read cft rows: %v", err)
	}
	return ids
}

func submitITSorted(in []int) []int {
	out := append([]int{}, in...)
	sort.Ints(out)
	return out
}

func submitITEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func submitITStr(s string) *string { return &s }

// A failed submit (no CFT configured) rolls everything back: the sequence, the request, the
// product fill and any CFT/step rows (requirements 1.10, 2, 4, 5).
func TestDeviationSubmit_NoCFT_RollsBack(t *testing.T) {
	f := newSubmitITFixture(t)
	productID, productUUID := f.newProduct(t, "", "")
	devBefore := f.dev(t)

	_, errResp := f.repo.SubmitDeviationRequest(context.Background(), f.request(productUUID, submitITStr("P-1"), submitITStr("S-1")), f.initiator, f.drawing())
	if errResp == nil {
		t.Fatal("expected an error when no CFT member matches")
	}
	if errResp.StatusCode() != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", errResp.StatusCode())
	}
	if got := f.dev(t); got != devBefore {
		t.Errorf("dev = %d, want unchanged %d", got, devBefore)
	}
	if n := f.requestCount(t); n != 0 {
		t.Errorf("requests of the BU = %d, want 0 (rolled back)", n)
	}
	if part, serial := f.product(t, productID); part != "" || serial != "" {
		t.Errorf("product part/serial = %q/%q, want unchanged empty (rolled back)", part, serial)
	}
}

// A write failure after the number is built (duplicate request number) rolls back, and the
// sequence row keeps its value (requirement 2: the sequence update is the last write).
func TestDeviationSubmit_DuplicateNumber_RollsBackSequence(t *testing.T) {
	f := newSubmitITFixture(t)
	_, productUUID := f.newProduct(t, "P", "S")
	f.newCft(t, f.newUser(t, submitITActive, false), f.newDepartment(t), "", submitITActive, false)
	ctx := context.Background()

	// Occupy the number the next submit will build.
	draftUUID, errResp := f.repo.CreateDraftDeviationRequest(ctx, f.request(productUUID, nil, nil), f.initiator, nil)
	if errResp != nil {
		t.Fatalf("create draft: %v", errResp)
	}
	devBefore := f.dev(t)
	taken := entity.FormatDeviationRequestNo(f.buCode, utils.FinancialYearIST(time.Now()), devBefore+1)
	if _, err := f.h.DB().Exec("UPDATE deviation_requests SET deviation_request_no = ? WHERE uuid = ?", taken, draftUUID); err != nil {
		t.Fatalf("occupy request number: %v", err)
	}

	_, errResp = f.repo.SubmitDeviationRequest(ctx, f.request(productUUID, nil, nil), f.initiator, f.drawing())
	if errResp == nil {
		t.Fatal("expected a duplicate-number error")
	}
	if errResp.StatusCode() != http.StatusConflict {
		t.Fatalf("status = %d, want 409", errResp.StatusCode())
	}
	if got := f.dev(t); got != devBefore {
		t.Errorf("dev = %d, want unchanged %d", got, devBefore)
	}
	if n := f.requestCount(t); n != 1 {
		t.Errorf("requests of the BU = %d, want 1 (only the seeded draft)", n)
	}
}

// Two successful submits get distinct numbers in the DEV/<code>/FY<yy>/<nnn> format, each one
// above the previous sequence value, and the sequence ends at the last number (requirements 2, 4).
func TestDeviationSubmit_NumberFormatAndUniqueness(t *testing.T) {
	f := newSubmitITFixture(t)
	_, productUUID := f.newProduct(t, "P", "S")
	f.newCft(t, f.newUser(t, submitITActive, false), f.newDepartment(t), "", submitITActive, false)
	ctx := context.Background()
	devBefore := f.dev(t)
	fy := utils.FinancialYearIST(time.Now())
	pattern := regexp.MustCompile(`^DEV/` + regexp.QuoteMeta(f.buCode) + `/FY\d{2}/\d{3,}$`)

	seen := map[string]bool{}
	for i := 1; i <= 2; i++ {
		got, errResp := f.repo.SubmitDeviationRequest(ctx, f.request(productUUID, nil, nil), f.initiator, f.drawing())
		if errResp != nil {
			t.Fatalf("submit %d: %v", i, errResp)
		}
		want := entity.FormatDeviationRequestNo(f.buCode, fy, devBefore+i)
		if got.DeviationRequestNo != want {
			t.Errorf("submit %d number = %q, want %q", i, got.DeviationRequestNo, want)
		}
		if !pattern.MatchString(got.DeviationRequestNo) {
			t.Errorf("submit %d number %q does not match %s", i, got.DeviationRequestNo, pattern)
		}
		if seen[got.DeviationRequestNo] {
			t.Errorf("number %q was issued twice", got.DeviationRequestNo)
		}
		seen[got.DeviationRequestNo] = true
		var stored string
		if err := f.h.DB().Get(&stored, "SELECT deviation_request_no FROM deviation_requests WHERE uuid = ? AND status = ?", got.UUID, commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED); err != nil || stored != got.DeviationRequestNo {
			t.Errorf("stored number = %q (err %v), want %q with status SUBMITTED", stored, err, got.DeviationRequestNo)
		}
	}
	if got := f.dev(t); got != devBefore+2 {
		t.Errorf("dev = %d, want %d", got, devBefore+2)
	}
}

// CFT selection: users with a NULL or matching deviation_type are picked, a non-matching type is
// not, and a user with several rows is kept once with the lowest department (requirement 5).
func TestDeviationSubmit_CFTSelectionAndDedupe(t *testing.T) {
	f := newSubmitITFixture(t)
	_, productUUID := f.newProduct(t, "P", "S")
	deptLow, deptHigh := f.newDepartment(t), f.newDepartment(t)
	if deptLow > deptHigh {
		deptLow, deptHigh = deptHigh, deptLow
	}
	dup := f.newUser(t, submitITActive, false)       // two rows, different departments
	allTypes := f.newUser(t, submitITActive, false)  // deviation_type NULL
	otherType := f.newUser(t, submitITActive, false) // SUPPLIER only, excluded for DESIGN
	f.newCft(t, dup, deptHigh, commonConstants.DEVIATION_TYPE_DESIGN, submitITActive, false)
	f.newCft(t, dup, deptLow, "", submitITActive, false)
	f.newCft(t, allTypes, deptHigh, "", submitITActive, false)
	f.newCft(t, otherType, deptHigh, commonConstants.DEVIATION_TYPE_SUPPLIER, submitITActive, false)

	got, errResp := f.repo.SubmitDeviationRequest(context.Background(), f.request(productUUID, nil, nil), f.initiator, f.drawing())
	if errResp != nil {
		t.Fatalf("submit: %v", errResp)
	}
	want := submitITSorted([]int{dup, allTypes})
	if ids := submitITSorted(got.CftUserIDs); !submitITEqual(ids, want) {
		t.Errorf("returned CFT users = %v, want %v", ids, want)
	}
	if ids := f.cftUsers(t, got.UUID); !submitITEqual(ids, want) {
		t.Errorf("deviation_cft_members users = %v, want %v (one row per user)", ids, want)
	}
	var dept int
	err := f.h.DB().Get(&dept, "SELECT cm.department_id FROM deviation_cft_members cm JOIN deviation_requests dr ON dr.id = cm.deviation_request_id WHERE dr.uuid = ? AND cm.user_id = ?", got.UUID, dup)
	if err != nil || dept != deptLow {
		t.Errorf("department of the deduped user = %d (err %v), want lowest %d", dept, err, deptLow)
	}
	var pendingStep2 int
	err = f.h.DB().Get(&pendingStep2, "SELECT COUNT(*) FROM deviation_workflow_steps_users su JOIN deviation_workflow_steps s ON s.id = su.deviation_workflow_steps_id JOIN deviation_requests dr ON dr.id = s.deviation_request_id WHERE dr.uuid = ? AND s.sequence_no = 2 AND su.status = ?", got.UUID, commonConstants.STEP_USER_STATUS_PENDING)
	if err != nil || pendingStep2 != len(want) {
		t.Errorf("pending step 2 users = %d (err %v), want %d", pendingStep2, err, len(want))
	}
}

// Inactive and soft-deleted users, and inactive or soft-deleted cft_members rows, are never selected
// (requirement 5). If only excluded rows exist the submit fails and rolls back.
func TestDeviationSubmit_ExcludedUsersAndRows(t *testing.T) {
	f := newSubmitITFixture(t)
	_, productUUID := f.newProduct(t, "P", "S")
	dept := f.newDepartment(t)
	good := f.newUser(t, submitITActive, false)
	f.newCft(t, good, dept, "", submitITActive, false)
	f.newCft(t, f.newUser(t, submitITInactive, false), dept, "", submitITActive, false) // inactive user
	f.newCft(t, f.newUser(t, submitITActive, true), dept, "", submitITActive, false)    // soft-deleted user
	f.newCft(t, f.newUser(t, submitITActive, false), dept, "", submitITInactive, false) // inactive cft row
	f.newCft(t, f.newUser(t, submitITActive, false), dept, "", submitITActive, true)    // soft-deleted cft row

	got, errResp := f.repo.SubmitDeviationRequest(context.Background(), f.request(productUUID, nil, nil), f.initiator, f.drawing())
	if errResp != nil {
		t.Fatalf("submit: %v", errResp)
	}
	if ids := f.cftUsers(t, got.UUID); !submitITEqual(ids, []int{good}) {
		t.Errorf("CFT users = %v, want only [%d]", ids, good)
	}
}

// A supplied part/serial fills an empty stored value and never replaces a stored one (requirement 4).
func TestDeviationSubmit_ProductFillAndNonOverwrite(t *testing.T) {
	f := newSubmitITFixture(t)
	f.newCft(t, f.newUser(t, submitITActive, false), f.newDepartment(t), "", submitITActive, false)
	emptyID, emptyUUID := f.newProduct(t, "", "")
	storedID, storedUUID := f.newProduct(t, "STORED-P", "STORED-S")
	halfID, halfUUID := f.newProduct(t, "HALF-P", "")
	ctx := context.Background()

	tests := []struct {
		name               string
		productID          int
		productUUID        string
		wantPart, wantSer  string
		suppliedPart, ser  string
		supplyPart, supply bool
	}{
		{"empty stored values are filled", emptyID, emptyUUID, "NEW-P", "NEW-S", "NEW-P", "NEW-S", true, true},
		{"stored values are not overwritten", storedID, storedUUID, "STORED-P", "STORED-S", "OTHER-P", "OTHER-S", true, true},
		{"only the empty field is filled", halfID, halfUUID, "HALF-P", "NEW-S2", "OTHER-P", "NEW-S2", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var part, serial *string
			if tt.supplyPart {
				part = submitITStr(tt.suppliedPart)
			}
			if tt.supply {
				serial = submitITStr(tt.ser)
			}
			if _, errResp := f.repo.SubmitDeviationRequest(ctx, f.request(tt.productUUID, part, serial), f.initiator, f.drawing()); errResp != nil {
				t.Fatalf("submit: %v", errResp)
			}
			gotPart, gotSerial := f.product(t, tt.productID)
			if gotPart != tt.wantPart || gotSerial != tt.wantSer {
				t.Errorf("product part/serial = %q/%q, want %q/%q", gotPart, gotSerial, tt.wantPart, tt.wantSer)
			}
		})
	}
}

// A draft never writes the products row, the sequence, the CFT rows or a real request number
// (requirements 1.10, 2, 4).
func TestDeviationSubmit_DraftWritesNoProductNoSequence(t *testing.T) {
	f := newSubmitITFixture(t)
	productID, productUUID := f.newProduct(t, "", "")
	f.newCft(t, f.newUser(t, submitITActive, false), f.newDepartment(t), "", submitITActive, false)
	devBefore := f.dev(t)

	draftUUID, errResp := f.repo.CreateDraftDeviationRequest(context.Background(), f.request(productUUID, submitITStr("DRAFT-P"), submitITStr("DRAFT-S")), f.initiator, nil)
	if errResp != nil {
		t.Fatalf("create draft: %v", errResp)
	}
	if got := f.dev(t); got != devBefore {
		t.Errorf("dev = %d, want unchanged %d", got, devBefore)
	}
	if part, serial := f.product(t, productID); part != "" || serial != "" {
		t.Errorf("product part/serial = %q/%q, want unchanged empty", part, serial)
	}
	var row struct {
		Status string `db:"status"`
		No     string `db:"deviation_request_no"`
	}
	if err := f.h.DB().Get(&row, "SELECT status, deviation_request_no FROM deviation_requests WHERE uuid = ?", draftUUID); err != nil {
		t.Fatalf("read draft: %v", err)
	}
	if row.Status != commonConstants.DEVIATION_REQUEST_STATUS_DRAFT {
		t.Errorf("status = %q, want DRAFT", row.Status)
	}
	if want := commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX + draftUUID; row.No != want {
		t.Errorf("request number = %q, want placeholder %q", row.No, want)
	}
	if ids := f.cftUsers(t, draftUUID); len(ids) != 0 {
		t.Errorf("draft has CFT rows %v, want none", ids)
	}
}
