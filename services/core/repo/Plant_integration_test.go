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

// Run with a dedicated test database (never the dev database):
//
//	QMS_TEST_DB_HOST, QMS_TEST_DB_USER, QMS_TEST_DB_PASS, QMS_TEST_DB_NAME
//	(optional) QMS_TEST_DB_PORT, default 3306
//	go test -tags=integration ./services/core/repo/...
//
// The database name must contain "test" and must not be the dev database.
// The countries, states and cities tables are created when missing (they are not created by
// a migration in this repository). The migration test drops and recreates the plants table,
// so never point this at a database that holds real data.
const (
	devDBName         = "qmsdb"
	migrationsRelPath = "../../../deployments/migrations"
	plantsUpFile      = "000002_plants_use_location_ids.up.sql"
	plantsDownFile    = "000002_plants_use_location_ids.down.sql"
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

// readStatements loads a migration file and splits it into statements, dropping "--" comment lines.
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

func tableExists(t *testing.T, db *sqlx.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.Get(&n, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", name); err != nil {
		t.Fatalf("check table %s: %v", name, err)
	}
	return n == 1
}

// ensureLocationTables creates the lookup tables used by the plants foreign keys when missing.
func ensureLocationTables(t *testing.T, db *sqlx.DB) {
	t.Helper()
	stmts := []string{
		"CREATE TABLE IF NOT EXISTS countries (id INT UNSIGNED NOT NULL AUTO_INCREMENT, name VARCHAR(50) NOT NULL, status ENUM('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE', created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), updated_at DATETIME(3) NULL, PRIMARY KEY (id)) ENGINE=InnoDB",
		"CREATE TABLE IF NOT EXISTS states (id INT UNSIGNED NOT NULL AUTO_INCREMENT, country_id INT UNSIGNED NOT NULL, name VARCHAR(50) NOT NULL, status ENUM('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE', created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), updated_at DATETIME(3) NULL, deleted_at DATETIME(3) NULL, PRIMARY KEY (id)) ENGINE=InnoDB",
		"CREATE TABLE IF NOT EXISTS cities (id INT UNSIGNED NOT NULL AUTO_INCREMENT, country_id INT UNSIGNED NOT NULL, state_id INT UNSIGNED NOT NULL, name VARCHAR(50) NOT NULL, latitude DECIMAL(10,7) NULL, longitude DECIMAL(10,7) NULL, status ENUM('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE', created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3), updated_at DATETIME(3) NULL, PRIMARY KEY (id)) ENGINE=InnoDB",
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("create lookup table: %v", err)
		}
	}
}

// testLocation is one country with a state and a city, inserted for a test and removed after it.
type testLocation struct {
	CountryID, StateID, CityID int64
	CountryName, StateName     string
	CityName                   string
}

func insertLocation(t *testing.T, db *sqlx.DB, token string) testLocation {
	t.Helper()
	loc := testLocation{CountryName: "C-" + token, StateName: "S-" + token, CityName: "Ci-" + token}
	res, err := db.Exec("INSERT INTO countries (name) VALUES (?)", loc.CountryName)
	if err != nil {
		t.Fatalf("insert country: %v", err)
	}
	loc.CountryID, _ = res.LastInsertId()
	res, err = db.Exec("INSERT INTO states (country_id, name) VALUES (?, ?)", loc.CountryID, loc.StateName)
	if err != nil {
		t.Fatalf("insert state: %v", err)
	}
	loc.StateID, _ = res.LastInsertId()
	res, err = db.Exec("INSERT INTO cities (country_id, state_id, name) VALUES (?, ?, ?)", loc.CountryID, loc.StateID, loc.CityName)
	if err != nil {
		t.Fatalf("insert city: %v", err)
	}
	loc.CityID, _ = res.LastInsertId()
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM plants WHERE country_id = ?", loc.CountryID)
		_, _ = db.Exec("DELETE FROM cities WHERE id = ?", loc.CityID)
		_, _ = db.Exec("DELETE FROM states WHERE id = ?", loc.StateID)
		_, _ = db.Exec("DELETE FROM countries WHERE id = ?", loc.CountryID)
	})
	return loc
}

func uniqueToken() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

// newPlantTestRepo returns a repo on the test DB, preparing the lookup tables and the plants table.
func newPlantTestRepo(t *testing.T) (*PlantRepoImpl, *sqlx.DB) {
	t.Helper()
	db := openPlantTestDB(t)
	ensureLocationTables(t, db)
	if !tableExists(t, db, "plants") {
		applyMigration(t, db, "up", plantsUpFile)
	}
	r, err := NewPlantRepoImpl(db)
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	return r, db
}

func plantAt(name string, loc testLocation) entity.Plant {
	return entity.Plant{
		PlantName:    name,
		AddressLine1: "Plot 1",
		AddressLine2: "Industrial Area",
		CountryID:    loc.CountryID,
		StateID:      loc.StateID,
		CityID:       loc.CityID,
		Pincode:      "411001",
		Status:       "ACTIVE",
	}
}

func mustCreate(t *testing.T, r *PlantRepoImpl, p entity.Plant) int64 {
	t.Helper()
	id, err := r.CreatePlant(context.Background(), p)
	if err != nil {
		t.Fatalf("create %q: %v", p.PlantName, err)
	}
	return id
}

func wantStatus(t *testing.T, got errors.Response, want int) {
	t.Helper()
	if want == 0 {
		if got != nil {
			t.Fatalf("expected nil error, got %v", got)
		}
		return
	}
	if got == nil {
		t.Fatalf("expected status %d, got nil", want)
	}
	if got.StatusCode() != want {
		t.Fatalf("expected status %d, got %d (%v)", want, got.StatusCode(), got)
	}
}

func listNames(t *testing.T, r *PlantRepoImpl, f *filters.ListFilter) (int, []string) {
	t.Helper()
	total, plants, err := r.ListPlants(context.Background(), f)
	wantStatus(t, err, 0)
	names := make([]string, 0, len(plants))
	for _, p := range plants {
		names = append(names, p.PlantName)
	}
	return total, names
}

func TestPlantRepoImpl_Integration_CreateAndGet(t *testing.T) {
	r, db := newPlantTestRepo(t)
	loc := insertLocation(t, db, uniqueToken())
	ctx := context.Background()

	id := mustCreate(t, r, plantAt("Plant "+loc.CountryName, loc))
	got, err := r.GetPlantByID(ctx, id)
	wantStatus(t, err, 0)
	if got.ID != id || got.PlantName != "Plant "+loc.CountryName || got.AddressLine1 != "Plot 1" || got.AddressLine2 != "Industrial Area" || got.Pincode != "411001" || got.Status != "ACTIVE" {
		t.Fatalf("unexpected plant %+v", got)
	}
	if got.CountryName != loc.CountryName || got.StateName != loc.StateName || got.CityName != loc.CityName {
		t.Fatalf("location names not joined: %+v", got)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt != nil {
		t.Fatalf("created_at must be set and updated_at nil on a new plant: %+v", got)
	}

	min := entity.Plant{PlantName: "Min " + loc.CountryName, CountryID: loc.CountryID, StateID: loc.StateID, CityID: loc.CityID}
	id2 := mustCreate(t, r, min)
	got2, err := r.GetPlantByID(ctx, id2)
	wantStatus(t, err, 0)
	if got2.AddressLine1 != "" || got2.AddressLine2 != "" || got2.Pincode != "" || got2.Status != "ACTIVE" {
		t.Fatalf("optional columns must be empty and status default ACTIVE: %+v", got2)
	}

	_, err = r.GetPlantByID(ctx, 987654321)
	wantStatus(t, err, http.StatusNotFound)
}

func TestPlantRepoImpl_Integration_InvalidLocationIDs(t *testing.T) {
	r, db := newPlantTestRepo(t)
	loc := insertLocation(t, db, uniqueToken())
	bad := plantAt("Bad "+loc.CountryName, loc)
	bad.CityID = 987654321
	_, err := r.CreatePlant(context.Background(), bad)
	wantStatus(t, err, http.StatusBadRequest)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "constraint") {
		t.Fatalf("response leaks database text: %v", err)
	}

	id := mustCreate(t, r, plantAt("Ok "+loc.CountryName, loc))
	bad.CityID = loc.CityID
	bad.StateID = 987654321
	wantStatus(t, r.UpdatePlant(context.Background(), id, bad), http.StatusBadRequest)
}

func TestPlantRepoImpl_Integration_PlantLocationExists(t *testing.T) {
	r, db := newPlantTestRepo(t)
	a := insertLocation(t, db, uniqueToken())
	b := insertLocation(t, db, uniqueToken())
	ctx := context.Background()
	tests := []struct {
		name                   string
		country, state, cityID int64
		want                   bool
	}{
		{"matching set", a.CountryID, a.StateID, a.CityID, true},
		{"state of another country", a.CountryID, b.StateID, a.CityID, false},
		{"city of another state", a.CountryID, a.StateID, b.CityID, false},
		{"country of another set", b.CountryID, a.StateID, a.CityID, false},
		{"unknown ids", 987654321, 987654322, 987654323, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.PlantLocationExists(ctx, tt.country, tt.state, tt.cityID)
			wantStatus(t, err, 0)
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
	if _, err := db.Exec("UPDATE states SET deleted_at = CURRENT_TIMESTAMP WHERE id = ?", a.StateID); err != nil {
		t.Fatalf("soft delete state: %v", err)
	}
	got, err := r.PlantLocationExists(ctx, a.CountryID, a.StateID, a.CityID)
	wantStatus(t, err, 0)
	if got {
		t.Fatal("a soft-deleted state must not count as existing")
	}
}

func TestPlantRepoImpl_Integration_UpdateAndUnchanged(t *testing.T) {
	r, db := newPlantTestRepo(t)
	a := insertLocation(t, db, uniqueToken())
	b := insertLocation(t, db, uniqueToken())
	ctx := context.Background()

	p := plantAt("Orig "+a.CountryName, a)
	id := mustCreate(t, r, p)

	// Unchanged values: MySQL reports 0 affected rows, which must not become 404.
	wantStatus(t, r.UpdatePlant(ctx, id, p), 0)

	next := plantAt("Renamed "+a.CountryName, b)
	next.AddressLine2 = ""
	next.Pincode = ""
	next.Status = "INACTIVE"
	wantStatus(t, r.UpdatePlant(ctx, id, next), 0)
	got, err := r.GetPlantByID(ctx, id)
	wantStatus(t, err, 0)
	if got.PlantName != next.PlantName || got.AddressLine2 != "" || got.Pincode != "" || got.Status != "INACTIVE" ||
		got.CountryID != b.CountryID || got.CityName != b.CityName {
		t.Fatalf("update not applied: %+v", got)
	}
	if got.UpdatedAt == nil {
		t.Fatalf("updated_at must be set after an update: %+v", got)
	}

	wantStatus(t, r.UpdatePlant(ctx, 987654321, next), http.StatusNotFound)
}

func TestPlantRepoImpl_Integration_SoftDelete(t *testing.T) {
	r, db := newPlantTestRepo(t)
	loc := insertLocation(t, db, uniqueToken())
	ctx := context.Background()
	id := mustCreate(t, r, plantAt("Del "+loc.CountryName, loc))

	wantStatus(t, r.DeletePlant(ctx, id), 0)
	_, err := r.GetPlantByID(ctx, id)
	wantStatus(t, err, http.StatusNotFound)
	wantStatus(t, r.DeletePlant(ctx, id), http.StatusNotFound)
	wantStatus(t, r.UpdatePlant(ctx, id, plantAt("X", loc)), http.StatusNotFound)

	var deletedAt *string
	if e := db.Get(&deletedAt, "SELECT CAST(deleted_at AS CHAR) FROM plants WHERE id = ?", id); e != nil || deletedAt == nil {
		t.Fatalf("row must stay with deleted_at set (soft delete): %v %v", e, deletedAt)
	}
	total, names := listNames(t, r, &filters.ListFilter{Page: 1, SearchString: "Del " + loc.CountryName})
	if total != 0 || len(names) != 0 {
		t.Fatalf("deleted plant must not be listed: %d %v", total, names)
	}
}

func TestPlantRepoImpl_Integration_ListFilterSearchSort(t *testing.T) {
	r, db := newPlantTestRepo(t)
	a := insertLocation(t, db, uniqueToken())
	b := insertLocation(t, db, uniqueToken())
	tok := a.CountryName
	pa := plantAt("Alpha "+tok, a)
	pb := plantAt("Beta "+tok, b)
	pb.Status = "INACTIVE"
	pc := plantAt("Gamma "+tok, a)
	mustCreate(t, r, pa)
	mustCreate(t, r, pb)
	mustCreate(t, r, pc)

	f := func(field, cond string, values ...string) filters.Filter {
		return filters.Filter{Field: field, Condition: cond, FilterValues: values}
	}
	tests := []struct {
		name   string
		filter filters.ListFilter
		want   []string
	}{
		{"search by name", filters.ListFilter{Page: 1, SearchString: tok}, []string{"Alpha " + tok, "Beta " + tok, "Gamma " + tok}},
		{"status eq", filters.ListFilter{Page: 1, SearchString: tok, Filters: []filters.Filter{f("Status", "eq", "INACTIVE")}}, []string{"Beta " + tok}},
		{"country id eq", filters.ListFilter{Page: 1, SearchString: tok, Filters: []filters.Filter{f("CountryID", "eq", fmt.Sprint(a.CountryID))}}, []string{"Alpha " + tok, "Gamma " + tok}},
		{"name like", filters.ListFilter{Page: 1, SearchString: tok, Filters: []filters.Filter{f("PlantName", "like", "amm")}}, []string{"Gamma " + tok}},
		{"unknown field ignored", filters.ListFilter{Page: 1, SearchString: tok, Filters: []filters.Filter{f("plant_code", "eq", "x"), f("DeletedAt", "eq", "x")}}, []string{"Alpha " + tok, "Beta " + tok, "Gamma " + tok}},
		{"sort name desc", filters.ListFilter{Page: 1, SearchString: tok, SortOption: filters.SortOption{SortBy: "PlantName", SortType: "DESC"}}, []string{"Gamma " + tok, "Beta " + tok, "Alpha " + tok}},
		{"sort by unknown field falls back to id", filters.ListFilter{Page: 1, SearchString: tok, SortOption: filters.SortOption{SortBy: "plant_name; DROP TABLE plants", SortType: "ASC"}}, []string{"Alpha " + tok, "Beta " + tok, "Gamma " + tok}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ft := tt.filter
			total, names := listNames(t, r, &ft)
			if total != len(tt.want) || strings.Join(names, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("total=%d names=%v, want %v", total, names, tt.want)
			}
		})
	}
}

func TestPlantRepoImpl_Integration_SearchEscapesWildcards(t *testing.T) {
	r, db := newPlantTestRepo(t)
	loc := insertLocation(t, db, uniqueToken())
	tok := loc.CountryName
	mustCreate(t, r, plantAt("Pct 100% "+tok, loc))
	mustCreate(t, r, plantAt("Pct 100X "+tok, loc))
	total, names := listNames(t, r, &filters.ListFilter{Page: 1, SearchString: "100% " + tok})
	if total != 1 || len(names) != 1 || names[0] != "Pct 100% "+tok {
		t.Fatalf("a literal %% must match only itself: %d %v", total, names)
	}
}

func TestPlantRepoImpl_Integration_Pagination(t *testing.T) {
	r, db := newPlantTestRepo(t)
	loc := insertLocation(t, db, uniqueToken())
	tok := loc.CountryName
	for i := 1; i <= 12; i++ {
		mustCreate(t, r, plantAt(fmt.Sprintf("Pg%02d %s", i, tok), loc))
	}
	sorted := filters.SortOption{SortBy: "PlantName", SortType: "ASC"}
	total1, page1 := listNames(t, r, &filters.ListFilter{Page: 1, SearchString: tok, SortOption: sorted})
	total2, page2 := listNames(t, r, &filters.ListFilter{Page: 2, SearchString: tok, SortOption: sorted})
	if total1 != 12 || total2 != 12 || len(page1) != 10 || len(page2) != 2 {
		t.Fatalf("totals %d/%d, page sizes %d/%d", total1, total2, len(page1), len(page2))
	}
	if page1[0] != "Pg01 "+tok || page2[1] != "Pg12 "+tok {
		t.Fatalf("unexpected order: %v / %v", page1, page2)
	}
	_, past := listNames(t, r, &filters.ListFilter{Page: 9, SearchString: tok})
	if len(past) != 0 {
		t.Fatalf("a page past the end must be empty: %v", past)
	}
}

func TestPlantsMigration_UpThenDownThenUp(t *testing.T) {
	db := openPlantTestDB(t)
	ensureLocationTables(t, db)
	applyMigration(t, db, "up", plantsUpFile)
	if !tableExists(t, db, "plants") {
		t.Fatal("plants table missing after up")
	}
	var cols []string
	if err := db.Select(&cols, "SELECT column_name FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'plants' ORDER BY ordinal_position"); err != nil {
		t.Fatalf("read columns: %v", err)
	}
	want := "id,plant_name,address_line_1,address_line_2,country_id,state_id,city_id,pincode,status,created_at,updated_at,deleted_at"
	if strings.Join(cols, ",") != want {
		t.Fatalf("columns = %v, want %s", cols, want)
	}
	var fks int
	if err := db.Get(&fks, "SELECT COUNT(*) FROM information_schema.table_constraints WHERE table_schema = DATABASE() AND table_name = 'plants' AND constraint_type = 'FOREIGN KEY'"); err != nil || fks != 3 {
		t.Fatalf("foreign keys = %d (%v), want 3", fks, err)
	}
	applyMigration(t, db, "down", plantsDownFile)
	var hasUUID int
	if err := db.Get(&hasUUID, "SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'plants' AND column_name = 'uuid'"); err != nil || hasUUID != 1 {
		t.Fatalf("down must restore the 000001 table (uuid column): %d %v", hasUUID, err)
	}
	applyMigration(t, db, "up", plantsUpFile)
	if !tableExists(t, db, "plants") {
		t.Fatal("plants table missing after the second up")
	}
}
