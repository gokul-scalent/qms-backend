package service

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// fakeGaugeMasterRepo is a hand-written GaugeMasterRepo. Every method records its input and
// returns the configured value.
type fakeGaugeMasterRepo struct {
	plantName   string
	plantErr    errors.Response
	buCode      string
	buPlantID   int64
	buErr       errors.Response
	deptExists  bool
	deptErr     errors.Response
	createErr   errors.Response
	createdUUID string
	stored      entity.GaugeMaster
	getErr      errors.Response
	getErrOnNth int // when >0, getErr applies only from this call number onward
	getCalls    int
	updateErr   errors.Response
	deleteErr   errors.Response
	listTotal   int
	listItems   []entity.GaugeMasterListItem
	listErr     errors.Response
	dropItems   []entity.GaugeMasterDropdownItem
	dropErr     errors.Response

	createCalls  int
	createdInput entity.GaugeMaster
	updateCalls  int
	updatedUUID  string
	updatedInput entity.GaugeMaster
	deleteCalls  int
	deletedUUID  string
	deletedUser  int64
	gotFilter    *filters.ListFilter
	gotDropQuery entity.GaugeMasterDropdownQuery
}

func (f *fakeGaugeMasterRepo) CreateGaugeMaster(_ context.Context, g entity.GaugeMaster) (string, errors.Response) {
	f.createCalls++
	f.createdInput = g
	if f.createErr != nil {
		return "", f.createErr
	}
	if f.createdUUID != "" {
		return f.createdUUID, nil
	}
	return g.UUID, nil
}

func (f *fakeGaugeMasterRepo) GetGaugeMasterByUUID(_ context.Context, _ string) (entity.GaugeMaster, errors.Response) {
	f.getCalls++
	if f.getErr != nil && (f.getErrOnNth == 0 || f.getCalls >= f.getErrOnNth) {
		return entity.GaugeMaster{}, f.getErr
	}
	return f.stored, nil
}

func (f *fakeGaugeMasterRepo) ListGaugeMasters(_ context.Context, filter *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
	f.gotFilter = filter
	return f.listTotal, f.listItems, f.listErr
}

func (f *fakeGaugeMasterRepo) ListGaugeMasterDropdown(_ context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
	f.gotDropQuery = q
	return f.dropItems, f.dropErr
}

func (f *fakeGaugeMasterRepo) UpdateGaugeMaster(_ context.Context, id string, g entity.GaugeMaster) errors.Response {
	f.updateCalls++
	f.updatedUUID = id
	f.updatedInput = g
	return f.updateErr
}

func (f *fakeGaugeMasterRepo) DeleteGaugeMaster(_ context.Context, id string, userID int64) errors.Response {
	f.deleteCalls++
	f.deletedUUID = id
	f.deletedUser = userID
	return f.deleteErr
}

func (f *fakeGaugeMasterRepo) GetPlantNameByID(context.Context, int64) (string, errors.Response) {
	return f.plantName, f.plantErr
}

func (f *fakeGaugeMasterRepo) GetBusinessUnitForGaugeMaster(context.Context, int64) (string, int64, errors.Response) {
	return f.buCode, f.buPlantID, f.buErr
}

func (f *fakeGaugeMasterRepo) DepartmentExists(context.Context, int64) (bool, errors.Response) {
	return f.deptExists, f.deptErr
}

// fakeGaugeMasterChecker is a hand-written GaugeMasterReferenceChecker.
type fakeGaugeMasterChecker struct {
	referenced bool
	err        errors.Response
	calls      int
	gotID      int64
}

func (c *fakeGaugeMasterChecker) IsGaugeMasterReferenced(_ context.Context, id int64) (bool, errors.Response) {
	c.calls++
	c.gotID = id
	return c.referenced, c.err
}

func newGaugeMasterRepo() *fakeGaugeMasterRepo {
	return &fakeGaugeMasterRepo{plantName: "Vasai", buCode: "TRF", buPlantID: 1, deptExists: true}
}

func newGaugeMasterSvc(t *testing.T, repo GaugeMasterRepo, checkers ...GaugeMasterReferenceChecker) *GaugeMasterServiceImpl {
	t.Helper()
	svc, err := NewGaugeMasterServiceImpl(repo, checkers)
	if err != nil {
		t.Fatalf("NewGaugeMasterServiceImpl: %v", err)
	}
	return svc
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func dayPtr(y int, m time.Month, d int) *time.Time {
	t := day(y, m, d)
	return &t
}

func int64Ptr(v int64) *int64 { return &v }

func validGaugeMaster() entity.GaugeMaster {
	return entity.GaugeMaster{
		GaugeDesc:                  "Vernier Caliper 0-150mm",
		PlantID:                    1,
		BuID:                       3,
		RegistrationDate:           day(2026, time.April, 1),
		CalibrationFrequencyMonths: 12,
	}
}

func statusOf(t *testing.T, errResp errors.Response, want int) {
	t.Helper()
	if errResp == nil {
		t.Fatalf("expected status %d, got nil error", want)
	}
	if errResp.StatusCode() != want {
		t.Fatalf("status = %d, want %d (%v)", errResp.StatusCode(), want, errResp)
	}
}

func TestGaugeMasterServiceImpl_CreateGaugeMaster_Success(t *testing.T) {
	repo := newGaugeMasterRepo()
	repo.stored = entity.GaugeMaster{GaugeID: "R/Vasai/TRF/VC/0001"}
	svc := newGaugeMasterSvc(t, repo)

	got, errResp := svc.CreateGaugeMaster(context.Background(), validGaugeMaster())
	if errResp != nil {
		t.Fatalf("unexpected error: %v", errResp)
	}
	if got.GaugeID != "R/Vasai/TRF/VC/0001" {
		t.Errorf("returned gauge is not the reloaded row: %+v", got)
	}
	in := repo.createdInput
	if in.IDStem != "R/Vasai/TRF/VC" {
		t.Errorf("IDStem = %q, want R/Vasai/TRF/VC", in.IDStem)
	}
	if _, err := uuid.Parse(in.UUID); err != nil {
		t.Errorf("UUID %q is not a valid uuid: %v", in.UUID, err)
	}
	if in.LastCalibrationDate == nil || !in.LastCalibrationDate.Equal(day(2026, time.April, 1)) {
		t.Errorf("LastCalibrationDate = %v, want registration date", in.LastCalibrationDate)
	}
	if !in.NextCalibrationDate.Equal(day(2027, time.April, 1)) {
		t.Errorf("NextCalibrationDate = %v, want 2027-04-01", in.NextCalibrationDate)
	}
	if in.ActorID != commonConstants.GaugeStaticUserID {
		t.Errorf("ActorID = %d, want static user", in.ActorID)
	}
}

func TestGaugeMasterServiceImpl_CreateGaugeMaster_Dates(t *testing.T) {
	tests := []struct {
		name     string
		last     *time.Time
		months   int
		wantLast time.Time
		wantNext time.Time
	}{
		{"31 Jan + 1 month clamps to 28 Feb", dayPtr(2026, time.January, 31), 1, day(2026, time.January, 31), day(2026, time.February, 28)},
		{"29 Feb + 12 months clamps to 28 Feb", dayPtr(2024, time.February, 29), 12, day(2024, time.February, 29), day(2025, time.February, 28)},
		{"31 Jan + 1 month in leap year gives 29 Feb", dayPtr(2024, time.January, 31), 1, day(2024, time.January, 31), day(2024, time.February, 29)},
		{"nil last date defaults to registration date", nil, 6, day(2026, time.April, 1), day(2026, time.October, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			svc := newGaugeMasterSvc(t, repo)
			g := validGaugeMaster()
			g.LastCalibrationDate = tt.last
			g.CalibrationFrequencyMonths = tt.months
			if _, errResp := svc.CreateGaugeMaster(context.Background(), g); errResp != nil {
				t.Fatalf("unexpected error: %v", errResp)
			}
			in := repo.createdInput
			if !in.LastCalibrationDate.Equal(tt.wantLast) {
				t.Errorf("last = %v, want %v", in.LastCalibrationDate, tt.wantLast)
			}
			if !in.NextCalibrationDate.Equal(tt.wantNext) {
				t.Errorf("next = %v, want %v", in.NextCalibrationDate, tt.wantNext)
			}
		})
	}
}

func TestGaugeMasterServiceImpl_CreateGaugeMaster_KeepsHandlerActor(t *testing.T) {
	repo := newGaugeMasterRepo()
	svc := newGaugeMasterSvc(t, repo)
	g := validGaugeMaster()
	g.ActorID = 42
	if _, errResp := svc.CreateGaugeMaster(context.Background(), g); errResp != nil {
		t.Fatalf("unexpected error: %v", errResp)
	}
	if repo.createdInput.ActorID != 42 {
		t.Errorf("ActorID = %d, want 42", repo.createdInput.ActorID)
	}
}

func TestGaugeMasterServiceImpl_CreateGaugeMaster_Errors(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster)
		wantStatus int
		wantCreate bool
	}{
		{"plant not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.plantErr = errors.ResponseNotFoundError("x")
		}, http.StatusBadRequest, false},
		{"plant lookup fails", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.plantErr = errors.ResponseInternalServerError("x")
		}, http.StatusInternalServerError, false},
		{"business unit not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.buErr = errors.ResponseNotFoundError("x")
		}, http.StatusBadRequest, false},
		{"business unit belongs to another plant", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.buPlantID = 2
		}, http.StatusBadRequest, false},
		{"business unit lookup fails", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.buErr = errors.ResponseInternalServerError("x")
		}, http.StatusInternalServerError, false},
		{"department not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			g.DeptID = int64Ptr(9)
			r.deptExists = false
		}, http.StatusBadRequest, false},
		{"department lookup fails", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			g.DeptID = int64Ptr(9)
			r.deptErr = errors.ResponseInternalServerError("x")
		}, http.StatusInternalServerError, false},
		{"gauge id too long", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.plantName = strings.Repeat("P", 60)
		}, http.StatusBadRequest, false},
		{"repo create conflict", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.createErr = errors.ResponseConflictError("dup")
		}, http.StatusConflict, true},
		{"repo create internal error", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.createErr = errors.ResponseInternalServerError("db")
		}, http.StatusInternalServerError, true},
		{"reload fails after create", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.getErr = errors.ResponseInternalServerError("db")
		}, http.StatusInternalServerError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			g := validGaugeMaster()
			tt.setup(repo, &g)
			svc := newGaugeMasterSvc(t, repo)
			_, errResp := svc.CreateGaugeMaster(context.Background(), g)
			statusOf(t, errResp, tt.wantStatus)
			if (repo.createCalls > 0) != tt.wantCreate {
				t.Errorf("createCalls = %d, wantCreate = %v", repo.createCalls, tt.wantCreate)
			}
		})
	}
}

func TestGaugeMasterServiceImpl_CreateGaugeMaster_StemBoundary(t *testing.T) {
	// "R/" + plant + "/TRF/VC" + "/0001": fixed part is 2+1+3+1+2+5 = 14 characters.
	max := commonConstants.GaugeIDMaxLength - 14
	tests := []struct {
		name       string
		plantLen   int
		wantStatus int
	}{
		{"exactly at the limit", max, 0},
		{"one over the limit", max + 1, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			repo.plantName = strings.Repeat("P", tt.plantLen)
			svc := newGaugeMasterSvc(t, repo)
			_, errResp := svc.CreateGaugeMaster(context.Background(), validGaugeMaster())
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error: %v", errResp)
				}
				return
			}
			statusOf(t, errResp, tt.wantStatus)
		})
	}
}

func storedGaugeMaster() entity.GaugeMaster {
	return entity.GaugeMaster{
		ID:                         7,
		UUID:                       "11111111-1111-1111-1111-111111111111",
		GaugeID:                    "R/Vasai/TRF/VC/0001",
		LastCalibrationDate:        dayPtr(2026, time.April, 1),
		CalibrationFrequencyMonths: 12,
		NextCalibrationDate:        day(2027, time.April, 1),
	}
}

func updateInput() entity.GaugeMaster {
	g := validGaugeMaster()
	g.LastCalibrationDate = dayPtr(2026, time.April, 1)
	g.ID = 999
	g.UUID = "client-uuid"
	g.GaugeID = "client-gauge-id"
	g.IDStem = "client-stem"
	return g
}

func TestGaugeMasterServiceImpl_UpdateGaugeMaster_Success(t *testing.T) {
	repo := newGaugeMasterRepo()
	repo.stored = storedGaugeMaster()
	svc := newGaugeMasterSvc(t, repo)

	got, errResp := svc.UpdateGaugeMaster(context.Background(), repo.stored.UUID, updateInput())
	if errResp != nil {
		t.Fatalf("unexpected error: %v", errResp)
	}
	if got.UUID != repo.stored.UUID {
		t.Errorf("returned gauge is not the reloaded row: %+v", got)
	}
	in := repo.updatedInput
	if repo.updatedUUID != repo.stored.UUID {
		t.Errorf("updated uuid = %q", repo.updatedUUID)
	}
	if in.GaugeID != "R/Vasai/TRF/VC/0001" || in.UUID != repo.stored.UUID || in.ID != 7 {
		t.Errorf("identity fields not taken from stored row: %+v", in)
	}
	if in.IDStem != "" {
		t.Errorf("IDStem = %q, want empty", in.IDStem)
	}
	if in.ActorID != commonConstants.GaugeStaticUserID {
		t.Errorf("ActorID = %d, want static user", in.ActorID)
	}
}

func TestGaugeMasterServiceImpl_UpdateGaugeMaster_NextDate(t *testing.T) {
	tests := []struct {
		name     string
		last     *time.Time
		months   int
		stored   time.Time
		wantNext time.Time
	}{
		{"unchanged keeps stored next date", dayPtr(2026, time.April, 1), 12, day(2027, time.May, 15), day(2027, time.May, 15)},
		{"changed last date recomputes", dayPtr(2026, time.June, 30), 12, day(2027, time.April, 1), day(2027, time.June, 30)},
		{"changed frequency recomputes", dayPtr(2026, time.April, 1), 6, day(2027, time.April, 1), day(2026, time.October, 1)},
		{"clamps to month end", dayPtr(2026, time.January, 31), 1, day(2027, time.April, 1), day(2026, time.February, 28)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			repo.stored = storedGaugeMaster()
			repo.stored.NextCalibrationDate = tt.stored
			svc := newGaugeMasterSvc(t, repo)
			g := updateInput()
			g.LastCalibrationDate = tt.last
			g.CalibrationFrequencyMonths = tt.months
			if _, errResp := svc.UpdateGaugeMaster(context.Background(), repo.stored.UUID, g); errResp != nil {
				t.Fatalf("unexpected error: %v", errResp)
			}
			if !repo.updatedInput.NextCalibrationDate.Equal(tt.wantNext) {
				t.Errorf("next = %v, want %v", repo.updatedInput.NextCalibrationDate, tt.wantNext)
			}
		})
	}
}

func TestGaugeMasterServiceImpl_UpdateGaugeMaster_Errors(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster)
		wantStatus int
		wantUpdate bool
	}{
		{"gauge not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.getErr = errors.ResponseNotFoundError("nf")
		}, http.StatusNotFound, false},
		{"last calibration date missing", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			g.LastCalibrationDate = nil
		}, http.StatusBadRequest, false},
		{"plant not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.plantErr = errors.ResponseNotFoundError("x")
		}, http.StatusBadRequest, false},
		{"business unit of another plant", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.buPlantID = 2
		}, http.StatusBadRequest, false},
		{"department not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			g.DeptID = int64Ptr(9)
			r.deptExists = false
		}, http.StatusBadRequest, false},
		{"repo update error", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.updateErr = errors.ResponseInternalServerError("db")
		}, http.StatusInternalServerError, true},
		{"repo update not found", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.updateErr = errors.ResponseNotFoundError("nf")
		}, http.StatusNotFound, true},
		{"reload fails after update", func(r *fakeGaugeMasterRepo, g *entity.GaugeMaster) {
			r.getErr = errors.ResponseInternalServerError("db")
			r.getErrOnNth = 2
		}, http.StatusInternalServerError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			repo.stored = storedGaugeMaster()
			g := updateInput()
			tt.setup(repo, &g)
			svc := newGaugeMasterSvc(t, repo)
			_, errResp := svc.UpdateGaugeMaster(context.Background(), repo.stored.UUID, g)
			statusOf(t, errResp, tt.wantStatus)
			if (repo.updateCalls > 0) != tt.wantUpdate {
				t.Errorf("updateCalls = %d, wantUpdate = %v", repo.updateCalls, tt.wantUpdate)
			}
		})
	}
}

func TestGaugeMasterServiceImpl_GetGaugeMasterByUUID(t *testing.T) {
	tests := []struct {
		name       string
		getErr     errors.Response
		wantStatus int
	}{
		{"success", nil, 0},
		{"not found", errors.ResponseNotFoundError("nf"), http.StatusNotFound},
		{"repo error", errors.ResponseInternalServerError("db"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			repo.stored = storedGaugeMaster()
			repo.getErr = tt.getErr
			svc := newGaugeMasterSvc(t, repo)
			got, errResp := svc.GetGaugeMasterByUUID(context.Background(), repo.stored.UUID)
			if tt.wantStatus == 0 {
				if errResp != nil || got.GaugeID != repo.stored.GaugeID {
					t.Fatalf("got %+v, %v", got, errResp)
				}
				return
			}
			statusOf(t, errResp, tt.wantStatus)
		})
	}
}

func TestGaugeMasterServiceImpl_ListGaugeMasters(t *testing.T) {
	t.Run("pass-through", func(t *testing.T) {
		repo := newGaugeMasterRepo()
		repo.listTotal = 2
		repo.listItems = []entity.GaugeMasterListItem{{UUID: "a"}, {UUID: "b"}}
		svc := newGaugeMasterSvc(t, repo)
		f := &filters.ListFilter{}
		total, items, errResp := svc.ListGaugeMasters(context.Background(), f)
		if errResp != nil || total != 2 || len(items) != 2 {
			t.Fatalf("got %d, %v, %v", total, items, errResp)
		}
		if repo.gotFilter != f {
			t.Error("filter was not passed to the repo")
		}
	})
	t.Run("repo error", func(t *testing.T) {
		repo := newGaugeMasterRepo()
		repo.listErr = errors.ResponseInternalServerError("db")
		svc := newGaugeMasterSvc(t, repo)
		total, items, errResp := svc.ListGaugeMasters(context.Background(), &filters.ListFilter{})
		statusOf(t, errResp, http.StatusInternalServerError)
		if total != 0 || items != nil {
			t.Errorf("got %d, %v on error", total, items)
		}
	})
}

func TestGaugeMasterServiceImpl_ListGaugeMasterDropdown(t *testing.T) {
	t.Run("pass-through", func(t *testing.T) {
		repo := newGaugeMasterRepo()
		repo.dropItems = []entity.GaugeMasterDropdownItem{{ID: 1, UUID: "a"}}
		svc := newGaugeMasterSvc(t, repo)
		q := entity.GaugeMasterDropdownQuery{PlantID: 1, BuID: 3, GaugeStatus: "IN_USE", Search: "vern"}
		items, errResp := svc.ListGaugeMasterDropdown(context.Background(), q)
		if errResp != nil || len(items) != 1 {
			t.Fatalf("got %v, %v", items, errResp)
		}
		if repo.gotDropQuery != q {
			t.Errorf("query = %+v, want %+v", repo.gotDropQuery, q)
		}
	})
	t.Run("repo error", func(t *testing.T) {
		repo := newGaugeMasterRepo()
		repo.dropErr = errors.ResponseInternalServerError("db")
		svc := newGaugeMasterSvc(t, repo)
		items, errResp := svc.ListGaugeMasterDropdown(context.Background(), entity.GaugeMasterDropdownQuery{})
		statusOf(t, errResp, http.StatusInternalServerError)
		if items != nil {
			t.Errorf("items = %v on error", items)
		}
	})
}

func TestGaugeMasterServiceImpl_DeleteGaugeMaster(t *testing.T) {
	tests := []struct {
		name         string
		getErr       errors.Response
		checkers     []*fakeGaugeMasterChecker
		deleteErr    errors.Response
		wantStatus   int
		wantDeletes  int
		wantCheckers []int // expected call count per checker
	}{
		{"no checkers deletes", nil, nil, nil, 0, 1, nil},
		{"not found", errors.ResponseNotFoundError("nf"), []*fakeGaugeMasterChecker{{}}, nil, http.StatusNotFound, 0, []int{0}},
		{"referenced returns 409", nil, []*fakeGaugeMasterChecker{{referenced: true}}, nil, http.StatusConflict, 0, []int{1}},
		{"checker error returns 500", nil, []*fakeGaugeMasterChecker{{err: errors.ResponseInternalServerError("db")}}, nil, http.StatusInternalServerError, 0, []int{1}},
		{"unreferenced checkers delete", nil, []*fakeGaugeMasterChecker{{}, {}}, nil, 0, 1, []int{1, 1}},
		{"second checker blocks", nil, []*fakeGaugeMasterChecker{{}, {referenced: true}}, nil, http.StatusConflict, 0, []int{1, 1}},
		{"first checker blocks and stops", nil, []*fakeGaugeMasterChecker{{referenced: true}, {}}, nil, http.StatusConflict, 0, []int{1, 0}},
		{"repo delete error", nil, nil, errors.ResponseInternalServerError("db"), http.StatusInternalServerError, 1, nil},
		{"repo delete not found", nil, nil, errors.ResponseNotFoundError("nf"), http.StatusNotFound, 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newGaugeMasterRepo()
			repo.stored = storedGaugeMaster()
			repo.getErr = tt.getErr
			repo.deleteErr = tt.deleteErr
			var cs []GaugeMasterReferenceChecker
			for _, c := range tt.checkers {
				cs = append(cs, c)
			}
			svc := newGaugeMasterSvc(t, repo, cs...)

			errResp := svc.DeleteGaugeMaster(context.Background(), repo.stored.UUID)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("unexpected error: %v", errResp)
				}
			} else {
				statusOf(t, errResp, tt.wantStatus)
			}
			if repo.deleteCalls != tt.wantDeletes {
				t.Errorf("deleteCalls = %d, want %d", repo.deleteCalls, tt.wantDeletes)
			}
			for i, c := range tt.checkers {
				if c.calls != tt.wantCheckers[i] {
					t.Errorf("checker %d calls = %d, want %d", i, c.calls, tt.wantCheckers[i])
				}
				if c.calls > 0 && c.gotID != 7 {
					t.Errorf("checker %d got id %d, want internal id 7", i, c.gotID)
				}
			}
			if tt.wantDeletes > 0 {
				if repo.deletedUUID != repo.stored.UUID || repo.deletedUser != commonConstants.GaugeStaticUserID {
					t.Errorf("delete got uuid %q user %d", repo.deletedUUID, repo.deletedUser)
				}
			}
		})
	}
}
