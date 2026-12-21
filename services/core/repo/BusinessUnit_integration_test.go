//go:build integration

package repo

import (
	"context"
	stdErrors "errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
)

// Runs on the same dedicated test database as Plant_integration_test.go:
//
//	QMS_TEST_DB_HOST, QMS_TEST_DB_USER, QMS_TEST_DB_PASS, QMS_TEST_DB_NAME
//	(optional) QMS_TEST_DB_PORT, default 3306
//	go test -tags=integration ./services/core/repo/...
//
// TestMain applies migrations 000001 then 000002 up before the tests and
// their downs (000002 then 000001) at teardown. The migration test also
// drops and recreates business_units, so never point this at a database
// that holds real data.

const (
	buUpFile   = "000002_create_business_units_table.up.sql"
	buDownFile = "000002_create_business_units_table.down.sql"

	// mysqlFKChildExists is the MySQL error number returned when deleting
	// a parent row that dependent child rows still reference.
	mysqlFKChildExists = 1451
)

// dbTableExists reports whether the named table exists in the current schema.
func dbTableExists(db *sqlx.DB, table string) bool {
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", table); err != nil {
		return false
	}
	return n == 1
}

// buTableExists reports whether business_units exists in the current schema.
func buTableExists(db *sqlx.DB) bool {
	return dbTableExists(db, "business_units")
}

// dbApplyMigration applies one migration file outside a *testing.T context
// (used by TestMain). Comment lines are dropped and statements are split
// on ";" and executed one by one.
func dbApplyMigration(db *sqlx.DB, kind, file string) {
	raw, err := os.ReadFile(migrationsRelPath + "/" + kind + "/" + file)
	if err != nil {
		panic(fmt.Sprintf("read migration %s: %v", file, err))
	}
	var sb strings.Builder
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	for _, s := range strings.Split(sb.String(), ";") {
		if strings.TrimSpace(s) != "" {
			if _, err := db.Exec(s); err != nil {
				panic(fmt.Sprintf("apply %s/%s: %v", kind, file, err))
			}
		}
	}
}

func TestMain(m *testing.M) {
	var db *sqlx.DB
	if buTestDBConfigured() {
		if d := openBUTestDB(); d != nil {
			db = d
			// Up: 000001 then 000002, when missing.
			if !dbTableExists(db, "plants") {
				dbApplyMigration(db, "up", plantsUpFile)
			}
			if !buTableExists(db) {
				dbApplyMigration(db, "up", buUpFile)
			}
		}
	}
	code := m.Run()
	if db != nil {
		// Down at teardown: 000002 then 000001.
		dbApplyMigration(db, "down", buDownFile)
		dbApplyMigration(db, "down", plantsDownFile)
		_ = db.Close()
	}
	os.Exit(code)
}

// buTestDBConfigured reports whether the QMS_TEST_DB_* variables are set.
func buTestDBConfigured() bool {
	return os.Getenv("QMS_TEST_DB_HOST") != "" &&
		os.Getenv("QMS_TEST_DB_USER") != "" &&
		os.Getenv("QMS_TEST_DB_NAME") != ""
}

// openBUTestDB connects to the test database with the same guards as
// openPlantTestDB, returning nil when unreachable.
func openBUTestDB() *sqlx.DB {
	name := os.Getenv("QMS_TEST_DB_NAME")
	if strings.EqualFold(name, devDBName) {
		return nil
	}
	if !strings.Contains(strings.ToLower(name), "test") {
		return nil
	}
	host := os.Getenv("QMS_TEST_DB_HOST")
	user := os.Getenv("QMS_TEST_DB_USER")
	pass := os.Getenv("QMS_TEST_DB_PASS")
	port := os.Getenv("QMS_TEST_DB_PORT")
	if port == "" {
		port = "3306"
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=false", user, pass, host, port, name)
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil
	}
	return db
}

// newBUTestEnv returns the BU and plant repos on the test DB, creating the
// tables if needed.
func newBUTestEnv(t *testing.T) (*BURepoImpl, *PlantRepoImpl, *sqlx.DB) {
	t.Helper()
	db := openPlantTestDB(t)
	if !plantsTableExists(t, db) {
		applyMigration(t, db, "up", plantsUpFile)
	}
	if !buTableExists(db) {
		applyMigration(t, db, "up", buUpFile)
	}
	plantRepo, err := NewPlantRepoImpl(db)
	if err != nil {
		t.Fatalf("new plant repo: %v", err)
	}
	buRepo, err := NewBURepoImpl(db)
	if err != nil {
		t.Fatalf("new bu repo: %v", err)
	}
	return buRepo, plantRepo, db
}

// trackBUs hard deletes the BUs and plants created with this token after
// the test, in FK-safe order (children before parents).
func trackBUs(t *testing.T, db *sqlx.DB, token string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM business_units WHERE code LIKE ?", "%"+token+"%")
		_, _ = db.Exec("DELETE FROM plants WHERE plant_code LIKE ?", "%"+token+"%")
	})
}

// createTestPlant inserts a plant and returns its stored entity (with ID).
func createTestPlant(t *testing.T, r *PlantRepoImpl, code string) entity.Plant {
	t.Helper()
	p := newPlant(code)
	mustCreate(t, r, p)
	stored, errResp := r.GetPlantByUUID(context.Background(), p.UUID)
	if errResp != nil {
		t.Fatalf("get plant %s: %v", code, errResp)
	}
	return stored
}

// newBU returns a business unit entity bound to the given plant.
func newBU(plant entity.Plant, code string) entity.BusinessUnit {
	return entity.BusinessUnit{
		UUID:        uuid.NewString(),
		PlantID:     plant.ID,
		PlantUUID:   plant.UUID,
		Code:        code,
		Name:        "BU " + code,
		Description: "Description of " + code,
		Status:      "ACTIVE",
	}
}

func mustCreateBU(t *testing.T, r *BURepoImpl, bu entity.BusinessUnit) {
	t.Helper()
	if _, errResp := r.CreateBU(context.Background(), bu); errResp != nil {
		t.Fatalf("create bu %s: %v", bu.Code, errResp)
	}
}

func listBUCodes(t *testing.T, r *BURepoImpl, f *filters.ListFilter, plantUUID string) (int, []string) {
	t.Helper()
	total, bus, errResp := r.ListBUs(context.Background(), f, plantUUID)
	if errResp != nil {
		t.Fatalf("list bus: %v", errResp)
	}
	codes := make([]string, 0, len(bus))
	for _, b := range bus {
		codes = append(codes, b.Code)
	}
	return total, codes
}

func TestBURepoImpl_Integration_CreateAndGet(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)
	ctx := context.Background()

	plant := createTestPlant(t, pr, "P-"+token)
	bu := newBU(plant, "B-"+token)
	mustCreateBU(t, r, bu)

	got, errResp := r.GetBUByUUID(ctx, bu.UUID)
	if errResp != nil {
		t.Fatalf("get bu: %v", errResp)
	}
	if got.Code != bu.Code || got.Name != bu.Name || got.Description != bu.Description ||
		got.Status != "ACTIVE" || got.UUID != bu.UUID {
		t.Fatalf("read-back mismatch: %+v", got)
	}
	if got.PlantUUID != plant.UUID || got.PlantCode != plant.PlantCode || got.PlantName != plant.PlantName {
		t.Fatalf("joined plant columns mismatch: %+v", got)
	}
	if got.CreatedAt.IsZero() {
		t.Fatal("created_at not set")
	}

	_, errResp = r.GetBUByUUID(ctx, uuid.NewString())
	wantStatus(t, errResp, http.StatusNotFound)
}

func TestBURepoImpl_Integration_DuplicateCode(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)
	ctx := context.Background()

	plant := createTestPlant(t, pr, "P-"+token)
	mustCreateBU(t, r, newBU(plant, "D-"+token))
	_, errResp := r.CreateBU(ctx, newBU(plant, "D-"+token))
	wantStatus(t, errResp, http.StatusConflict)

	// Update to another active BU's code is also a conflict.
	other := newBU(plant, "E-"+token)
	mustCreateBU(t, r, other)
	upd := other
	upd.Code = "D-" + token
	wantStatus(t, r.UpdateBU(ctx, other.UUID, upd), http.StatusConflict)
}

func TestBURepoImpl_Integration_UpdateUnchangedValuesAndPlantMove(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)
	ctx := context.Background()

	plant1 := createTestPlant(t, pr, "P1-"+token)
	plant2 := createTestPlant(t, pr, "P2-"+token)

	bu := newBU(plant1, "U-"+token)
	mustCreateBU(t, r, bu)

	// Identical values: MySQL reports 0 affected rows, which must not be a 404.
	if errResp := r.UpdateBU(ctx, bu.UUID, bu); errResp != nil {
		t.Fatalf("unchanged update should succeed, got %v", errResp)
	}

	// Plant move via update: rebind to plant2.
	moved := bu
	moved.PlantID = plant2.ID
	moved.PlantUUID = plant2.UUID
	moved.Name = "Renamed " + token
	moved.Status = "INACTIVE"
	if errResp := r.UpdateBU(ctx, bu.UUID, moved); errResp != nil {
		t.Fatalf("update: %v", errResp)
	}
	got, errResp := r.GetBUByUUID(ctx, bu.UUID)
	if errResp != nil {
		t.Fatalf("get: %v", errResp)
	}
	if got.PlantUUID != plant2.UUID || got.PlantCode != plant2.PlantCode {
		t.Fatalf("plant move not persisted: %+v", got)
	}
	if got.Name != moved.Name || got.Status != "INACTIVE" {
		t.Fatalf("update not persisted: %+v", got)
	}

	// Unknown uuid is a 404.
	wantStatus(t, r.UpdateBU(ctx, uuid.NewString(), moved), http.StatusNotFound)
}

func TestBURepoImpl_Integration_SoftDelete(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)
	ctx := context.Background()

	plant := createTestPlant(t, pr, "P-"+token)
	bu := newBU(plant, "S-"+token)
	mustCreateBU(t, r, bu)

	if errResp := r.DeleteBU(ctx, bu.UUID); errResp != nil {
		t.Fatalf("delete: %v", errResp)
	}

	_, errResp := r.GetBUByUUID(ctx, bu.UUID)
	wantStatus(t, errResp, http.StatusNotFound)
	wantStatus(t, r.UpdateBU(ctx, bu.UUID, bu), http.StatusNotFound)
	wantStatus(t, r.DeleteBU(ctx, bu.UUID), http.StatusNotFound)

	// Excluded from list and count.
	total, codes := listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: token}, "")
	if total != 0 || len(codes) != 0 {
		t.Fatalf("soft-deleted bu listed: total=%d codes=%v", total, codes)
	}

	// The row is retained with deleted_at set.
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM business_units WHERE uuid = ? AND deleted_at IS NOT NULL", bu.UUID); err != nil || n != 1 {
		t.Fatalf("expected retained soft-deleted row, n=%d err=%v", n, err)
	}

	// The code can be created again (the unique index only covers active rows).
	again := newBU(plant, "S-"+token)
	mustCreateBU(t, r, again)
	got, errResp := r.GetBUByUUID(ctx, again.UUID)
	if errResp != nil || got.Code != again.Code {
		t.Fatalf("re-created bu not readable: %+v %v", got, errResp)
	}
}

func TestBURepoImpl_Integration_ListFilterSearchSortPaginate(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)

	plant := createTestPlant(t, pr, "P-"+token)
	a := newBU(plant, "A-"+token)
	b := newBU(plant, "B-"+token)
	b.Status = "INACTIVE"
	mustCreateBU(t, r, a)
	mustCreateBU(t, r, b)

	// Status filter.
	total, codes := listBUCodes(t, r, &filters.ListFilter{
		Page:         1,
		SearchString: token,
		Filters:      []filters.Filter{{Field: "Status", Condition: "eq", FilterValues: []string{"INACTIVE"}}},
	}, "")
	if total != 1 || len(codes) != 1 || codes[0] != b.Code {
		t.Fatalf("status filter: total=%d codes=%v", total, codes)
	}

	// Filter on a field outside the whitelist is ignored, not injected.
	total, _ = listBUCodes(t, r, &filters.ListFilter{
		Page:         1,
		SearchString: token,
		Filters:      []filters.Filter{{Field: "uuid; DROP TABLE business_units", Condition: "eq", FilterValues: []string{"x"}}},
	}, "")
	if total != 2 {
		t.Fatalf("non-whitelisted filter should be ignored, total=%d", total)
	}
	if !buTableExists(db) {
		t.Fatal("business_units table missing after injection attempt")
	}

	// Search by code and by name.
	_, codes = listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: "A-" + token}, "")
	if len(codes) != 1 || codes[0] != a.Code {
		t.Fatalf("search by code: %v", codes)
	}
	_, codes = listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: "BU B-" + token}, "")
	if len(codes) != 1 || codes[0] != b.Code {
		t.Fatalf("search by name: %v", codes)
	}

	// Sort whitelist: DESC by Code, then an invalid field falls back to id ASC.
	_, codes = listBUCodes(t, r, &filters.ListFilter{
		Page: 1, SearchString: token,
		SortOption: filters.SortOption{SortBy: "Code", SortType: "DESC"},
	}, "")
	if len(codes) != 2 || codes[0] != b.Code || codes[1] != a.Code {
		t.Fatalf("sort desc: %v", codes)
	}
	_, codes = listBUCodes(t, r, &filters.ListFilter{
		Page: 1, SearchString: token,
		SortOption: filters.SortOption{SortBy: "bu.code; DROP TABLE business_units", SortType: "DESC"},
	}, "")
	if len(codes) != 2 || codes[0] != a.Code || codes[1] != b.Code {
		t.Fatalf("invalid sort should fall back to id ASC: %v", codes)
	}
}

func TestBURepoImpl_Integration_SearchEscapesWildcards(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)

	plant := createTestPlant(t, pr, "P-"+token)
	pct := newBU(plant, "T%"+token)
	pctOther := newBU(plant, "TX"+token)
	und := newBU(plant, "T_"+token)
	undOther := newBU(plant, "TZ"+token)
	for _, bu := range []entity.BusinessUnit{pct, pctOther, und, undOther} {
		mustCreateBU(t, r, bu)
	}

	tests := []struct {
		name   string
		search string
		want   []string
	}{
		{"percent is literal", "T%" + token, []string{pct.Code}},
		{"underscore is literal", "T_" + token, []string{und.Code}},
		{"plain term matches all", token, []string{pct.Code, pctOther.Code, und.Code, undOther.Code}},
		{"match on name", "BU TX" + token, []string{pctOther.Code}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			total, codes := listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: tt.search}, "")
			if total != len(tt.want) || len(codes) != len(tt.want) {
				t.Fatalf("total=%d codes=%v want=%v", total, codes, tt.want)
			}
			have := map[string]bool{}
			for _, c := range codes {
				have[c] = true
			}
			for _, w := range tt.want {
				if !have[w] {
					t.Fatalf("missing %s in %v", w, codes)
				}
			}
		})
	}
}

func TestBURepoImpl_Integration_Pagination(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)

	plant := createTestPlant(t, pr, "P-"+token)
	const created = 12
	for i := 0; i < created; i++ {
		mustCreateBU(t, r, newBU(plant, fmt.Sprintf("G%02d-%s", i, token)))
	}

	total, page1 := listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: token}, "")
	if total != created || len(page1) != 10 {
		t.Fatalf("page 1: total=%d len=%d", total, len(page1))
	}
	total, page2 := listBUCodes(t, r, &filters.ListFilter{Page: 2, SearchString: token}, "")
	if total != created || len(page2) != 2 {
		t.Fatalf("page 2: total=%d len=%d", total, len(page2))
	}
	_, page3 := listBUCodes(t, r, &filters.ListFilter{Page: 3, SearchString: token}, "")
	if len(page3) != 0 {
		t.Fatalf("page 3 should be empty, got %d", len(page3))
	}
	seen := map[string]bool{}
	for _, c := range append(page1, page2...) {
		if seen[c] {
			t.Fatalf("duplicate %s across pages", c)
		}
		seen[c] = true
	}
}

func TestBURepoImpl_Integration_PlantUUIDScope(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)

	plantA := createTestPlant(t, pr, "PA-"+token)
	plantB := createTestPlant(t, pr, "PB-"+token)
	mustCreateBU(t, r, newBU(plantA, "AA-"+token))
	mustCreateBU(t, r, newBU(plantA, "AB-"+token))
	mustCreateBU(t, r, newBU(plantB, "BC-"+token))

	total, codes := listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: token}, plantA.UUID)
	if total != 2 || len(codes) != 2 {
		t.Fatalf("plant scope: total=%d codes=%v", total, codes)
	}
	for _, c := range codes {
		if !strings.HasPrefix(c, "A") {
			t.Fatalf("unexpected code in plant A scope: %v", codes)
		}
	}

	// An unknown plant uuid yields an empty page, not an error.
	total, codes = listBUCodes(t, r, &filters.ListFilter{Page: 1, SearchString: token}, uuid.NewString())
	if total != 0 || len(codes) != 0 {
		t.Fatalf("unknown plant scope should be empty: total=%d codes=%v", total, codes)
	}
}

func TestBURepoImpl_Integration_PlantDeleteRestricted(t *testing.T) {
	r, pr, db := newBUTestEnv(t)
	token := uniqueToken()
	trackBUs(t, db, token)
	ctx := context.Background()

	plant := createTestPlant(t, pr, "P-"+token)
	bu := newBU(plant, "F-"+token)
	mustCreateBU(t, r, bu)

	// A hard delete of a plant that still owns business units is blocked by
	// the FK RESTRICT constraint, even when the BU is soft-deleted.
	if errResp := r.DeleteBU(ctx, bu.UUID); errResp != nil {
		t.Fatalf("soft delete bu: %v", errResp)
	}
	if _, err := db.Exec("DELETE FROM plants WHERE uuid = ?", plant.UUID); err == nil {
		t.Fatal("hard delete of plant with (soft-deleted) BUs should be blocked by FK RESTRICT")
	} else {
		var myErr *mysql.MySQLError
		if !stdErrors.As(err, &myErr) || myErr.Number != mysqlFKChildExists {
			t.Fatalf("expected FK error 1451, got %v", err)
		}
	}

	// Once the child rows are gone, the plant can be hard deleted.
	if _, err := db.Exec("DELETE FROM business_units WHERE code LIKE ?", "%"+token+"%"); err != nil {
		t.Fatalf("delete bus: %v", err)
	}
	if _, err := db.Exec("DELETE FROM plants WHERE uuid = ?", plant.UUID); err != nil {
		t.Fatalf("hard delete plant after removing BUs: %v", err)
	}
}

// TestBusinessUnitsMigration_UpThenDown applies the 000002 down and up
// migrations directly. It drops the business_units table and leaves it
// dropped, so the later plants migration test can drop plants (FK).
func TestBusinessUnitsMigration_UpThenDown(t *testing.T) {
	db := openPlantTestDB(t)

	// Start from a state where plants exists and business_units does not.
	if !plantsTableExists(t, db) {
		applyMigration(t, db, "up", plantsUpFile)
	}
	applyMigration(t, db, "down", buDownFile)
	if buTableExists(db) {
		t.Fatal("business_units should not exist after down")
	}

	// Up recreates it with the full column set, indexes and the plant FK.
	applyMigration(t, db, "up", buUpFile)
	if !buTableExists(db) {
		t.Fatal("business_units should exist after up")
	}
	var cols int
	if err := db.Get(&cols, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'business_units'"); err != nil {
		t.Fatalf("count columns: %v", err)
	}
	if cols != 11 {
		t.Fatalf("expected 11 columns, got %d", cols)
	}
	for _, idx := range []string{"uq_business_units_uuid", "uq_business_units_active_code", "idx_business_units_plant_id", "idx_business_units_status"} {
		var n int
		if err := db.Get(&n, "SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'business_units' AND index_name = ?", idx); err != nil || n == 0 {
			t.Fatalf("index %s missing (n=%d err=%v)", idx, n, err)
		}
	}
	var fk int
	if err := db.Get(&fk, "SELECT COUNT(*) FROM information_schema.referential_constraints WHERE constraint_schema = DATABASE() AND table_name = 'business_units' AND referenced_table_name = 'plants'"); err != nil || fk == 0 {
		t.Fatalf("fk_business_units_plant missing (n=%d err=%v)", fk, err)
	}

	// A row round trip works on the migrated schema.
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM business_units"); err != nil {
		t.Fatalf("select from migrated table: %v", err)
	}

	// Down drops the table again; it stays dropped so the plants
	// migration test can drop its parent table.
	applyMigration(t, db, "down", buDownFile)
	if buTableExists(db) {
		t.Fatal("business_units should not exist after second down")
	}
}
