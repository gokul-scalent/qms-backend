//go:build integration

package repo

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// Run with a dedicated, empty-purpose test database:
//
//	QMS_TEST_DB_HOST, QMS_TEST_DB_USER, QMS_TEST_DB_PASS, QMS_TEST_DB_NAME
//	(optional) QMS_TEST_DB_PORT, default 3306
//	go test -tags=integration ./services/core/repo/...
//
// The database name must contain "test" and must not be the dev database.
// The plants table is created from deployments/migrations if it is missing,
// and the migration test drops and recreates it, so never point this at a
// database that holds real data.

const (
	devDBName         = "qmsdb"
	migrationsRelPath = "../../../deployments/migrations"
	plantsUpFile      = "000001_create_plants_table.up.sql"
	plantsDownFile    = "000001_create_plants_table.down.sql"
)

func openPlantTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	host := os.Getenv("QMS_TEST_DB_HOST")
	user := os.Getenv("QMS_TEST_DB_USER")
	pass := os.Getenv("QMS_TEST_DB_PASS")
	name := os.Getenv("QMS_TEST_DB_NAME")
	port := os.Getenv("QMS_TEST_DB_PORT")
	if host == "" || user == "" || name == "" {
		t.Skip("QMS_TEST_DB_HOST, QMS_TEST_DB_USER and QMS_TEST_DB_NAME are not set; skipping integration test (no test database)")
	}
	if strings.EqualFold(name, devDBName) {
		t.Fatalf("refusing to run: QMS_TEST_DB_NAME must not be the dev database %q", devDBName)
	}
	if !strings.Contains(strings.ToLower(name), "test") {
		t.Fatalf("refusing to run: QMS_TEST_DB_NAME %q must contain \"test\"", name)
	}
	if port == "" {
		port = "3306"
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=false", user, pass, host, port, name)
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		t.Fatalf("cannot connect to test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// readStatements loads a migration file and splits it into statements,
// dropping "--" comment lines.
func readStatements(t *testing.T, kind, file string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(migrationsRelPath, kind, file))
	if err != nil {
		t.Fatalf("read migration %s: %v", file, err)
	}
	var sb strings.Builder
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	var out []string
	for _, s := range strings.Split(sb.String(), ";") {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

func applyMigration(t *testing.T, db *sqlx.DB, kind, file string) {
	t.Helper()
	for _, stmt := range readStatements(t, kind, file) {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("apply %s/%s: %v", kind, file, err)
		}
	}
}

func plantsTableExists(t *testing.T, db *sqlx.DB) bool {
	t.Helper()
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'plants'"); err != nil {
		t.Fatalf("check plants table: %v", err)
	}
	return n == 1
}

// newPlantTestRepo returns a repo on the test DB, creating the table if needed.
func newPlantTestRepo(t *testing.T) (*PlantRepoImpl, *sqlx.DB) {
	t.Helper()
	db := openPlantTestDB(t)
	if !plantsTableExists(t, db) {
		applyMigration(t, db, "up", plantsUpFile)
	}
	r, err := NewPlantRepoImpl(db)
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	return r, db
}

// uniqueToken returns a short unique string used inside plant codes.
func uniqueToken() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

// trackPlants hard deletes the rows with the given codes after the test.
func trackPlants(t *testing.T, db *sqlx.DB, token string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM plants WHERE plant_code LIKE ?", "%"+token+"%")
	})
}

func newPlant(code string) entity.Plant {
	return entity.Plant{
		UUID:      uuid.NewString(),
		PlantCode: code,
		PlantName: "Plant " + code,
		Status:    "ACTIVE",
	}
}

func mustCreate(t *testing.T, r *PlantRepoImpl, p entity.Plant) {
	t.Helper()
	if _, errResp := r.CreatePlant(context.Background(), p); errResp != nil {
		t.Fatalf("create %s: %v", p.PlantCode, errResp)
	}
}

func wantStatus(t *testing.T, got errors.Response, want int) {
	t.Helper()
	if got == nil {
		t.Fatalf("expected status %d, got nil error", want)
	}
	if got.StatusCode() != want {
		t.Fatalf("expected status %d, got %d (%s)", want, got.StatusCode(), got.Error())
	}
}

func listCodes(t *testing.T, r *PlantRepoImpl, f *filters.ListFilter) (int, []string) {
	t.Helper()
	total, plants, errResp := r.ListPlants(context.Background(), f)
	if errResp != nil {
		t.Fatalf("list: %v", errResp)
	}
	codes := make([]string, 0, len(plants))
	for _, p := range plants {
		codes = append(codes, p.PlantCode)
	}
	return total, codes
}

func TestPlantRepoImpl_Integration_CreateAndGet(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)

	p := newPlant("P-" + token)
	p.City = "Pune"
	p.ContactEmail = "a@example.com"
	mustCreate(t, r, p)

	got, errResp := r.GetPlantByUUID(context.Background(), p.UUID)
	if errResp != nil {
		t.Fatalf("get: %v", errResp)
	}
	if got.PlantCode != p.PlantCode || got.PlantName != p.PlantName || got.City != "Pune" ||
		got.ContactEmail != "a@example.com" || got.Status != "ACTIVE" || got.UUID != p.UUID {
		t.Fatalf("read-back mismatch: %+v", got)
	}
	if got.Description != "" || got.Address != "" {
		t.Fatalf("unset optional fields should read back empty: %+v", got)
	}
	if got.CreatedAt.IsZero() {
		t.Fatal("created_at not set")
	}

	_, errResp = r.GetPlantByUUID(context.Background(), uuid.NewString())
	wantStatus(t, errResp, http.StatusNotFound)
}

func TestPlantRepoImpl_Integration_DuplicateCode(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)

	mustCreate(t, r, newPlant("D-"+token))
	_, errResp := r.CreatePlant(context.Background(), newPlant("D-"+token))
	wantStatus(t, errResp, http.StatusConflict)

	// Update to another active plant's code is also a conflict.
	other := newPlant("E-" + token)
	mustCreate(t, r, other)
	upd := other
	upd.PlantCode = "D-" + token
	wantStatus(t, r.UpdatePlant(context.Background(), other.UUID, upd), http.StatusConflict)
}

func TestPlantRepoImpl_Integration_SoftDelete(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)
	ctx := context.Background()

	p := newPlant("S-" + token)
	mustCreate(t, r, p)

	if errResp := r.DeletePlant(ctx, p.UUID); errResp != nil {
		t.Fatalf("delete: %v", errResp)
	}

	// Excluded from get, update, repeat delete.
	_, errResp := r.GetPlantByUUID(ctx, p.UUID)
	wantStatus(t, errResp, http.StatusNotFound)
	wantStatus(t, r.UpdatePlant(ctx, p.UUID, p), http.StatusNotFound)
	wantStatus(t, r.DeletePlant(ctx, p.UUID), http.StatusNotFound)

	// Excluded from list and count.
	total, codes := listCodes(t, r, &filters.ListFilter{Page: 1, SearchString: token})
	if total != 0 || len(codes) != 0 {
		t.Fatalf("soft-deleted plant listed: total=%d codes=%v", total, codes)
	}

	// The row is retained with deleted_at set.
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM plants WHERE uuid = ? AND deleted_at IS NOT NULL", p.UUID); err != nil || n != 1 {
		t.Fatalf("expected retained soft-deleted row, n=%d err=%v", n, err)
	}

	// The code can be created again.
	again := newPlant("S-" + token)
	mustCreate(t, r, again)
	got, errResp := r.GetPlantByUUID(ctx, again.UUID)
	if errResp != nil || got.PlantCode != again.PlantCode {
		t.Fatalf("re-created plant not readable: %+v %v", got, errResp)
	}
}

func TestPlantRepoImpl_Integration_UpdateUnchangedValues(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)
	ctx := context.Background()

	p := newPlant("U-" + token)
	p.City = "Chennai"
	mustCreate(t, r, p)

	// Identical values: MySQL reports 0 affected rows, which must not be a 404.
	if errResp := r.UpdatePlant(ctx, p.UUID, p); errResp != nil {
		t.Fatalf("unchanged update should succeed, got %v", errResp)
	}

	p.PlantName = "Renamed " + token
	p.City = ""
	p.Status = "INACTIVE"
	if errResp := r.UpdatePlant(ctx, p.UUID, p); errResp != nil {
		t.Fatalf("update: %v", errResp)
	}
	got, errResp := r.GetPlantByUUID(ctx, p.UUID)
	if errResp != nil {
		t.Fatalf("get: %v", errResp)
	}
	if got.PlantName != p.PlantName || got.City != "" || got.Status != "INACTIVE" {
		t.Fatalf("update not persisted: %+v", got)
	}

	// Unknown uuid is a 404.
	wantStatus(t, r.UpdatePlant(ctx, uuid.NewString(), p), http.StatusNotFound)
}

func TestPlantRepoImpl_Integration_ListFilterSearchSortPaginate(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)

	// Status filter.
	a := newPlant("A-" + token)
	b := newPlant("B-" + token)
	b.Status = "INACTIVE"
	mustCreate(t, r, a)
	mustCreate(t, r, b)

	total, codes := listCodes(t, r, &filters.ListFilter{
		Page:         1,
		SearchString: token,
		Filters:      []filters.Filter{{Field: "Status", Condition: "eq", FilterValues: []string{"INACTIVE"}}},
	})
	if total != 1 || len(codes) != 1 || codes[0] != b.PlantCode {
		t.Fatalf("status filter: total=%d codes=%v", total, codes)
	}

	// Filter on a field outside the whitelist is ignored, not injected.
	total, _ = listCodes(t, r, &filters.ListFilter{
		Page:         1,
		SearchString: token,
		Filters:      []filters.Filter{{Field: "uuid; DROP TABLE plants", Condition: "eq", FilterValues: []string{"x"}}},
	})
	if total != 2 {
		t.Fatalf("non-whitelisted filter should be ignored, total=%d", total)
	}

	// Sort whitelist: DESC by PlantCode, then an invalid field falls back to id ASC.
	_, codes = listCodes(t, r, &filters.ListFilter{
		Page: 1, SearchString: token,
		SortOption: filters.SortOption{SortBy: "PlantCode", SortType: "DESC"},
	})
	if len(codes) != 2 || codes[0] != b.PlantCode || codes[1] != a.PlantCode {
		t.Fatalf("sort desc: %v", codes)
	}
	_, codes = listCodes(t, r, &filters.ListFilter{
		Page: 1, SearchString: token,
		SortOption: filters.SortOption{SortBy: "plant_code; DROP TABLE plants", SortType: "DESC"},
	})
	if len(codes) != 2 || codes[0] != a.PlantCode || codes[1] != b.PlantCode {
		t.Fatalf("invalid sort should fall back to id ASC: %v", codes)
	}
	if !plantsTableExists(t, db) {
		t.Fatal("plants table missing after injection attempt")
	}
}

func TestPlantRepoImpl_Integration_SearchEscapesWildcards(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)

	pct := newPlant("T%" + token)
	pctOther := newPlant("TX" + token)
	und := newPlant("T_" + token)
	undOther := newPlant("TZ" + token)
	for _, p := range []entity.Plant{pct, pctOther, und, undOther} {
		mustCreate(t, r, p)
	}

	tests := []struct {
		name   string
		search string
		want   []string
	}{
		{"percent is literal", "T%" + token, []string{pct.PlantCode}},
		{"underscore is literal", "T_" + token, []string{und.PlantCode}},
		{"plain term matches all", token, []string{pct.PlantCode, pctOther.PlantCode, und.PlantCode, undOther.PlantCode}},
		{"match on name", "Plant TX" + token, []string{pctOther.PlantCode}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			total, codes := listCodes(t, r, &filters.ListFilter{Page: 1, SearchString: tt.search})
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

func TestPlantRepoImpl_Integration_Pagination(t *testing.T) {
	r, db := newPlantTestRepo(t)
	token := uniqueToken()
	trackPlants(t, db, token)

	const created = 12
	for i := 0; i < created; i++ {
		mustCreate(t, r, newPlant(fmt.Sprintf("G%02d-%s", i, token)))
	}

	total, page1 := listCodes(t, r, &filters.ListFilter{Page: 1, SearchString: token})
	if total != created || len(page1) != 10 {
		t.Fatalf("page 1: total=%d len=%d", total, len(page1))
	}
	total, page2 := listCodes(t, r, &filters.ListFilter{Page: 2, SearchString: token})
	if total != created || len(page2) != 2 {
		t.Fatalf("page 2: total=%d len=%d", total, len(page2))
	}
	_, page3 := listCodes(t, r, &filters.ListFilter{Page: 3, SearchString: token})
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

// TestPlantsMigration_UpThenDown applies down, up, down on the dedicated test
// database and restores the table afterwards. It drops the plants table.
func TestPlantsMigration_UpThenDown(t *testing.T) {
	db := openPlantTestDB(t)

	// Start from an empty state.
	applyMigration(t, db, "down", plantsDownFile)
	if plantsTableExists(t, db) {
		t.Fatal("plants table should not exist after down")
	}

	applyMigration(t, db, "up", plantsUpFile)
	if !plantsTableExists(t, db) {
		t.Fatal("plants table should exist after up")
	}

	var cols int
	if err := db.Get(&cols, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'plants'"); err != nil {
		t.Fatalf("count columns: %v", err)
	}
	if cols != 18 {
		t.Fatalf("expected 18 columns, got %d", cols)
	}
	for _, idx := range []string{"uq_plants_uuid", "uq_plants_active_plant_code", "idx_plants_status"} {
		var n int
		if err := db.Get(&n, "SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'plants' AND index_name = ?", idx); err != nil || n == 0 {
			t.Fatalf("index %s missing (n=%d err=%v)", idx, n, err)
		}
	}

	applyMigration(t, db, "down", plantsDownFile)
	if plantsTableExists(t, db) {
		t.Fatal("plants table should not exist after second down")
	}

	// Leave the schema in place for the other tests.
	applyMigration(t, db, "up", plantsUpFile)
}
