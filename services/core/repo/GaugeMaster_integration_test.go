//go:build integration

package repo

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
)

// GaugeMaster repo integration tests. They run on the dedicated test database
// configured by QMS_TEST_DB_HOST, QMS_TEST_DB_USER, QMS_TEST_DB_PASS,
// QMS_TEST_DB_NAME (and optional QMS_TEST_DB_PORT), through openPlantTestDB,
// which skips when they are unset and refuses the dev database name or any
// name without "test". These tests never run migrations and never DROP or
// TRUNCATE. They need these tables to already exist in the test database:
// plants, business_units, departments, users, gauge_master and
// gauge_id_sequences (the gauge migration applied).
//
// Assumptions: departments has (uuid, department_name, status) as written by
// repo/Department.go, and a users row with id 1 (the static gauge actor)
// exists or can be inserted with just id, first_name, last_name and email.
// If a prerequisite is missing the test is skipped with a message.

// gaugeDevDBName is the dev database name used by the Makefile.
const gaugeDevDBName = "qms_db"

// gaugeEnv holds the parent rows one test created and the repo under test.
type gaugeEnv struct {
	db      *sqlx.DB
	repo    *GaugeMasterRepoImpl
	token   string
	plantID int64
	buID    int64
	deptID  int64
}

// newGaugeMasterEnv creates a plant, business unit and department with unique
// values, makes sure user 1 exists, and registers cleanup of every gauge row
// and parent row it created. Cleanup order is children before parents.
func newGaugeMasterEnv(t *testing.T) *gaugeEnv {
	t.Helper()
	// openPlantTestDB refuses "qmsdb" and names without "test"; also refuse the
	// Makefile's dev database name before any connection is opened.
	if name := os.Getenv("QMS_TEST_DB_NAME"); strings.EqualFold(name, gaugeDevDBName) {
		t.Fatalf("refusing to run: QMS_TEST_DB_NAME must not be the dev database %q", gaugeDevDBName)
	}
	db := openPlantTestDB(t)
	for _, table := range []string{"plants", "business_units", "departments", "users", "gauge_master", "gauge_id_sequences"} {
		if !tableExists(t, db, table) {
			t.Skipf("table %s does not exist in the test database; apply the schema and the gauge migration first", table)
		}
	}
	ensureLocationTables(t, db)
	token := uniqueToken()
	loc := insertLocation(t, db, token)

	env := &gaugeEnv{db: db, token: token}
	repo, err := NewGaugeMasterRepoImpl(db)
	if err != nil {
		t.Fatalf("new gauge repo: %v", err)
	}
	env.repo = repo

	var users int
	if err := db.Get(&users, "SELECT COUNT(*) FROM users WHERE id = ?", commonConstants.GaugeStaticUserID); err != nil {
		t.Fatalf("check user: %v", err)
	}
	createdUser := false
	if users == 0 {
		if _, err := db.Exec("INSERT INTO users (id, first_name, last_name, email) VALUES (?, ?, ?, ?)",
			commonConstants.GaugeStaticUserID, "GaugeMaster", "Tester", "gauge-test-"+token+"@example.invalid"); err != nil {
			t.Skipf("users row id %d is missing and could not be inserted (schema differs): %v", commonConstants.GaugeStaticUserID, err)
		}
		createdUser = true
	}

	res, err := db.Exec("INSERT INTO plants (plant_name, country_id, state_id, city_id, status) VALUES (?, ?, ?, ?, 'ACTIVE')",
		"GP"+token, loc.CountryID, loc.StateID, loc.CityID)
	if err != nil {
		t.Fatalf("insert plant: %v", err)
	}
	env.plantID, _ = res.LastInsertId()
	res, err = db.Exec("INSERT INTO business_units (uuid, plant_id, code, name, status) VALUES (?, ?, ?, ?, 'ACTIVE')",
		uuid.NewString(), env.plantID, "GB"+token, "GBU "+token)
	if err != nil {
		t.Fatalf("insert business unit: %v", err)
	}
	env.buID, _ = res.LastInsertId()
	res, err = db.Exec("INSERT INTO departments (uuid, department_name, status) VALUES (?, ?, 'ACTIVE')",
		uuid.NewString(), "GD "+token)
	if err != nil {
		t.Skipf("cannot insert a department (schema assumption failed): %v", err)
	}
	env.deptID, _ = res.LastInsertId()

	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM gauge_master WHERE plant_id = ?", env.plantID)
		_, _ = db.Exec("DELETE FROM gauge_id_sequences WHERE stem LIKE ?", "R/"+token+"/%")
		_, _ = db.Exec("DELETE FROM business_units WHERE id = ?", env.buID)
		_, _ = db.Exec("DELETE FROM departments WHERE id = ?", env.deptID)
		_, _ = db.Exec("DELETE FROM plants WHERE id = ?", env.plantID)
		if createdUser {
			_, _ = db.Exec("DELETE FROM users WHERE id = ?", commonConstants.GaugeStaticUserID)
		}
	})
	return env
}

// stem returns a unique GaugeMaster ID stem for this test, such as R/<token>/<name>.
func (e *gaugeEnv) stem(name string) string {
	return "R/" + e.token + "/" + name
}

// newGaugeMaster returns a valid gauge entity bound to the env parents.
func (e *gaugeEnv) newGaugeMaster(stem, desc string) entity.GaugeMaster {
	reg := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	dept := e.deptID
	return entity.GaugeMaster{
		UUID:                       uuid.NewString(),
		IDStem:                     stem,
		GaugeDesc:                  desc,
		PlantID:                    e.plantID,
		BuID:                       e.buID,
		GaugeType:                  commonConstants.GaugeTypeVariable,
		GoNogo:                     commonConstants.GaugeNo,
		GaugeLocation:              commonConstants.GaugeLocationInProcess,
		DeptID:                     &dept,
		RegistrationDate:           reg,
		GaugeStatus:                commonConstants.GaugeStatusInUse,
		CalibrationFrequencyMonths: 12,
		NextCalibrationDate:        reg.AddDate(1, 0, 0),
		MaintenanceRequired:        commonConstants.GaugeNo,
		NewlyPurchased:             commonConstants.GaugeNo,
		ActorID:                    commonConstants.GaugeStaticUserID,
	}
}

func (e *gaugeEnv) mustCreate(t *testing.T, g entity.GaugeMaster) string {
	t.Helper()
	id, errResp := e.repo.CreateGaugeMaster(context.Background(), g)
	if errResp != nil {
		t.Fatalf("create gauge %q: %v", g.GaugeDesc, errResp)
	}
	return id
}

func (e *gaugeEnv) mustGet(t *testing.T, uuid string) entity.GaugeMaster {
	t.Helper()
	g, errResp := e.repo.GetGaugeMasterByUUID(context.Background(), uuid)
	if errResp != nil {
		t.Fatalf("get gauge %s: %v", uuid, errResp)
	}
	return g
}

// listDescs lists with the search term and filter and returns total and descriptions in order.
func (e *gaugeEnv) listDescs(t *testing.T, f *filters.ListFilter) (int, []string) {
	t.Helper()
	total, items, errResp := e.repo.ListGaugeMasters(context.Background(), f)
	wantStatus(t, errResp, 0)
	descs := make([]string, 0, len(items))
	for _, it := range items {
		descs = append(descs, it.GaugeDesc)
	}
	return total, descs
}

func equalStrings(a, b []string) bool {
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

func TestGaugeMasterRepoImpl_Integration_ConcurrentCreates(t *testing.T) {
	e := newGaugeMasterEnv(t)
	stem := e.stem("CC")
	const n = 10
	uuids := make([]string, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id, errResp := e.repo.CreateGaugeMaster(context.Background(), e.newGaugeMaster(stem, fmt.Sprintf("Concurrent %s %d", e.token, i)))
			if errResp != nil {
				errs[i] = fmt.Errorf("status %d: %v", errResp.StatusCode(), errResp)
				return
			}
			uuids[i] = id
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d: %v", i, err)
		}
	}
	got := make([]string, 0, n)
	for _, u := range uuids {
		got = append(got, e.mustGet(t, u).GaugeID)
	}
	sort.Strings(got)
	want := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		want = append(want, fmt.Sprintf("%s/%04d", stem, i))
	}
	if !equalStrings(got, want) {
		t.Fatalf("gauge ids not distinct and sequential\n got: %v\nwant: %v", got, want)
	}
}

func TestGaugeMasterRepoImpl_Integration_SoftDeleteExcludesAndKeepsSerial(t *testing.T) {
	e := newGaugeMasterEnv(t)
	stem := e.stem("SD")
	first := e.mustCreate(t, e.newGaugeMaster(stem, "Del first "+e.token))
	second := e.mustCreate(t, e.newGaugeMaster(stem, "Del second "+e.token))

	if errResp := e.repo.DeleteGaugeMaster(context.Background(), first, commonConstants.GaugeStaticUserID); errResp != nil {
		t.Fatalf("delete: %v", errResp)
	}
	_, errResp := e.repo.GetGaugeMasterByUUID(context.Background(), first)
	wantStatus(t, errResp, http.StatusNotFound)

	total, descs := e.listDescs(t, &filters.ListFilter{Page: 1, SearchString: e.token})
	if total != 1 || !equalStrings(descs, []string{"Del second " + e.token}) {
		t.Fatalf("list after delete: total=%d descs=%v", total, descs)
	}
	items, errResp := e.repo.ListGaugeMasterDropdown(context.Background(), entity.GaugeMasterDropdownQuery{PlantID: e.plantID})
	wantStatus(t, errResp, 0)
	if len(items) != 1 || items[0].UUID != second {
		t.Fatalf("dropdown after delete: %+v", items)
	}

	// Deleting again is a 404, and the serial of the deleted gauge is not reused.
	wantStatus(t, e.repo.DeleteGaugeMaster(context.Background(), first, commonConstants.GaugeStaticUserID), http.StatusNotFound)
	third := e.mustCreate(t, e.newGaugeMaster(stem, "Del third "+e.token))
	if got, want := e.mustGet(t, third).GaugeID, stem+"/0003"; got != want {
		t.Fatalf("next gauge id = %s, want %s", got, want)
	}
}

func TestGaugeMasterRepoImpl_Integration_DuplicateMapsToConflict(t *testing.T) {
	e := newGaugeMasterEnv(t)
	stem := e.stem("DK")
	first := e.newGaugeMaster(stem, "Dup first "+e.token)
	e.mustCreate(t, first)

	// Same uuid: the insert fails, the transaction rolls back and the serial is not consumed.
	dupUUID := e.newGaugeMaster(stem, "Dup uuid "+e.token)
	dupUUID.UUID = first.UUID
	_, errResp := e.repo.CreateGaugeMaster(context.Background(), dupUUID)
	wantStatus(t, errResp, http.StatusConflict)
	next := e.mustCreate(t, e.newGaugeMaster(stem, "Dup next "+e.token))
	if got, want := e.mustGet(t, next).GaugeID, stem+"/0002"; got != want {
		t.Fatalf("serial after rolled back create = %s, want %s", got, want)
	}

	// Same gauge_id: rewind the counter so the next serial collides with 0001.
	if _, err := e.db.Exec("UPDATE gauge_id_sequences SET last_serial = 0 WHERE stem = ?", stem); err != nil {
		t.Fatalf("rewind counter: %v", err)
	}
	_, errResp = e.repo.CreateGaugeMaster(context.Background(), e.newGaugeMaster(stem, "Dup id "+e.token))
	wantStatus(t, errResp, http.StatusConflict)
}

func TestGaugeMasterRepoImpl_Integration_InvalidForeignKeysMapToBadRequest(t *testing.T) {
	e := newGaugeMasterEnv(t)
	const missing int64 = 2000000000
	tests := []struct {
		name   string
		mutate func(g *entity.GaugeMaster)
	}{
		{"unknown plant", func(g *entity.GaugeMaster) { g.PlantID = missing }},
		{"unknown business unit", func(g *entity.GaugeMaster) { g.BuID = missing }},
		{"unknown department", func(g *entity.GaugeMaster) { d := missing; g.DeptID = &d }},
		{"unknown user", func(g *entity.GaugeMaster) { g.ActorID = missing }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := e.newGaugeMaster(e.stem("FK"), "FK "+e.token)
			tt.mutate(&g)
			_, errResp := e.repo.CreateGaugeMaster(context.Background(), g)
			wantStatus(t, errResp, http.StatusBadRequest)
		})
	}
	// Failed creates roll back their serial.
	ok := e.mustCreate(t, e.newGaugeMaster(e.stem("FK"), "FK ok "+e.token))
	if got, want := e.mustGet(t, ok).GaugeID, e.stem("FK")+"/0001"; got != want {
		t.Fatalf("gauge id after failed creates = %s, want %s", got, want)
	}
}

func TestGaugeMasterRepoImpl_Integration_UpdateKeepsIdentity(t *testing.T) {
	e := newGaugeMasterEnv(t)
	u := e.mustCreate(t, e.newGaugeMaster(e.stem("UP"), "Update before "+e.token))
	before := e.mustGet(t, u)

	changed := e.newGaugeMaster(e.stem("OTHER"), "Update after "+e.token) // IDStem and UUID must be ignored
	changed.GaugeStatus = commonConstants.GaugeStatusInStock
	last := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	changed.LastCalibrationDate = &last
	changed.NextCalibrationDate = last.AddDate(1, 0, 0)
	wantStatus(t, e.repo.UpdateGaugeMaster(context.Background(), u, changed), 0)

	after := e.mustGet(t, u)
	if after.GaugeID != before.GaugeID || after.UUID != before.UUID {
		t.Fatalf("identity changed: before %s/%s after %s/%s", before.GaugeID, before.UUID, after.GaugeID, after.UUID)
	}
	if after.GaugeDesc != "Update after "+e.token || after.GaugeStatus != commonConstants.GaugeStatusInStock {
		t.Fatalf("fields not updated: %+v", after)
	}
	if after.UpdatedAt == nil {
		t.Fatalf("updated_at not set")
	}
}

func TestGaugeMasterRepoImpl_Integration_NotFound(t *testing.T) {
	e := newGaugeMasterEnv(t)
	missing := uuid.NewString()
	_, errResp := e.repo.GetGaugeMasterByUUID(context.Background(), missing)
	wantStatus(t, errResp, http.StatusNotFound)

	g := e.newGaugeMaster(e.stem("NF"), "NF "+e.token)
	last := g.RegistrationDate
	g.LastCalibrationDate = &last
	wantStatus(t, e.repo.UpdateGaugeMaster(context.Background(), missing, g), http.StatusNotFound)
	wantStatus(t, e.repo.DeleteGaugeMaster(context.Background(), missing, commonConstants.GaugeStaticUserID), http.StatusNotFound)

	// An update without lastCalibrationDate is rejected before any SQL.
	g.LastCalibrationDate = nil
	wantStatus(t, e.repo.UpdateGaugeMaster(context.Background(), missing, g), http.StatusBadRequest)
}

func TestGaugeMasterRepoImpl_Integration_ListFilterSortWhitelist(t *testing.T) {
	e := newGaugeMasterEnv(t)
	stem := e.stem("LS")
	descs := []string{"B " + e.token, "A " + e.token, "C " + e.token}
	statuses := []string{commonConstants.GaugeStatusInUse, commonConstants.GaugeStatusInStock, commonConstants.GaugeStatusInUse}
	for i, d := range descs {
		g := e.newGaugeMaster(stem, d)
		g.GaugeStatus = statuses[i]
		e.mustCreate(t, g)
	}
	search := &filters.ListFilter{Page: 1, SearchString: e.token}

	total, got := e.listDescs(t, search)
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	// Default order is newest first (created_at DESC, id DESC): reverse of creation.
	if want := []string{descs[2], descs[1], descs[0]}; !equalStrings(got, want) {
		t.Fatalf("default order = %v, want %v", got, want)
	}

	// Whitelisted filter.
	f := &filters.ListFilter{Page: 1, SearchString: e.token,
		Filters: []filters.Filter{{Field: "GaugeStatus", Condition: "eq", FilterValues: []string{commonConstants.GaugeStatusInStock}}}}
	if total, got := e.listDescs(t, f); total != 1 || !equalStrings(got, []string{"A " + e.token}) {
		t.Fatalf("status filter: total=%d got=%v", total, got)
	}

	// Whitelisted sort, both directions.
	for dir, want := range map[string][]string{
		"ASC":  {"A " + e.token, "B " + e.token, "C " + e.token},
		"DESC": {"C " + e.token, "B " + e.token, "A " + e.token},
	} {
		s := &filters.ListFilter{Page: 1, SearchString: e.token, SortOption: filters.SortOption{SortBy: "GaugeDesc", SortType: dir}}
		if _, got := e.listDescs(t, s); !equalStrings(got, want) {
			t.Fatalf("sort %s = %v, want %v", dir, got, want)
		}
	}

	// Non-whitelisted filter fields, sort fields and sort types are ignored, not interpolated.
	bad := &filters.ListFilter{Page: 1, SearchString: e.token,
		Filters:    []filters.Filter{{Field: "g.id; DROP TABLE gauge_master", Condition: "eq", FilterValues: []string{"1"}}},
		SortOption: filters.SortOption{SortBy: "Uuid", SortType: "ASC; DROP TABLE gauge_master"}}
	total, got = e.listDescs(t, bad)
	if total != 3 || !equalStrings(got, []string{descs[2], descs[1], descs[0]}) {
		t.Fatalf("non-whitelisted input changed the result: total=%d got=%v", total, got)
	}
	var n int
	if err := e.db.Get(&n, "SELECT COUNT(*) FROM gauge_master WHERE plant_id = ?", e.plantID); err != nil || n != 3 {
		t.Fatalf("gauge_master damaged or unreadable: n=%d err=%v", n, err)
	}
}

func TestGaugeMasterRepoImpl_Integration_SearchEscapesWildcards(t *testing.T) {
	e := newGaugeMasterEnv(t)
	stem := e.stem("LK")
	pct := "A%B " + e.token
	under := "A_B " + e.token
	plain := "AxxB " + e.token
	for _, d := range []string{pct, under, plain} {
		e.mustCreate(t, e.newGaugeMaster(stem, d))
	}
	tests := []struct {
		search string
		want   string
	}{
		{"A%B " + e.token, pct},
		{"A_B " + e.token, under},
	}
	for _, tt := range tests {
		t.Run(tt.search, func(t *testing.T) {
			total, got := e.listDescs(t, &filters.ListFilter{Page: 1, SearchString: tt.search})
			if total != 1 || !equalStrings(got, []string{tt.want}) {
				t.Fatalf("list search %q: total=%d got=%v, want only %q", tt.search, total, got, tt.want)
			}
			items, errResp := e.repo.ListGaugeMasterDropdown(context.Background(), entity.GaugeMasterDropdownQuery{PlantID: e.plantID, Search: tt.search})
			wantStatus(t, errResp, 0)
			if len(items) != 1 || items[0].GaugeDesc != tt.want {
				t.Fatalf("dropdown search %q: %+v, want only %q", tt.search, items, tt.want)
			}
		})
	}
}
