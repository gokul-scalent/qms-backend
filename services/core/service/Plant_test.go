package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

type fakePlantRepo struct {
	createFn   func(ctx context.Context, plant entity.Plant) (int64, errors.Response)
	getFn      func(ctx context.Context, id int64) (entity.Plant, errors.Response)
	locationFn func(ctx context.Context, countryID, stateID, cityID int64) (bool, errors.Response)
	listFn     func(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Plant, errors.Response)
	updateFn   func(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response
	deleteFn   func(ctx context.Context, plantUUID string) errors.Response
	getUUIDFn  func(ctx context.Context, plantUUID string) (entity.Plant, errors.Response)
	partialFn  func(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response
}

type fakeCommonFunctionRepo struct {
	generateFn func(ctx context.Context, tableName string) (string, error)
}

func (f *fakeCommonFunctionRepo) GenerateUUID(ctx context.Context, tableName string) (string, error) {
	if f.generateFn == nil {
		return "generated-uuid", nil
	}
	return f.generateFn(ctx, tableName)
}

func (f *fakePlantRepo) CreatePlant(ctx context.Context, plant entity.Plant) (int64, errors.Response) {
	return f.createFn(ctx, plant)
}
func (f *fakePlantRepo) GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response) {
	return f.getFn(ctx, id)
}
func (f *fakePlantRepo) PlantLocationExists(ctx context.Context, countryID, stateID, cityID int64) (bool, errors.Response) {
	if f.locationFn == nil {
		return true, nil
	}
	return f.locationFn(ctx, countryID, stateID, cityID)
}
func (f *fakePlantRepo) ListPlants(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
	return f.listFn(ctx, filter)
}
func (f *fakePlantRepo) UpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response {
	return f.updateFn(ctx, plantUUID, plant)
}
func (f *fakePlantRepo) DeletePlant(ctx context.Context, plantUUID string) errors.Response {
	return f.deleteFn(ctx, plantUUID)
}

func (f *fakePlantRepo) GetPlantByUUID(ctx context.Context, plantUUID string) (entity.Plant, errors.Response) {
	if f.getUUIDFn == nil {
		return entity.Plant{}, nil
	}
	return f.getUUIDFn(ctx, plantUUID)
}

func (f *fakePlantRepo) PartialUpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response {
	if f.partialFn == nil {
		return nil
	}
	return f.partialFn(ctx, plantUUID, plant)
}

func newPlantSvc(t *testing.T, repo *fakePlantRepo) *PlantServiceImpl {
	t.Helper()
	svc, err := NewPlantServiceImpl(repo, &fakeCommonFunctionRepo{})
	if err != nil {
		t.Fatalf("NewPlantServiceImpl: %v", err)
	}
	return svc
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
		t.Fatalf("expected status %d, got %d", want, got.StatusCode())
	}
}

var errCases = []struct {
	name string
	err  errors.Response
	want int
}{
	{"not found", errors.ResponseNotFoundError("nf"), http.StatusNotFound},
	{"bad request", errors.ResponseBadRequestError("bad"), http.StatusBadRequest},
	{"internal", errors.ResponseInternalServerError("x"), http.StatusInternalServerError},
}

var samplePlantInput = entity.Plant{PlantName: "Pune", CountryID: 1, StateID: 2, CityID: 3}

func TestPlantServiceImpl_CreatePlant_Defaults(t *testing.T) {
	tests := []struct {
		name       string
		inStatus   string
		wantStatus string
	}{
		{"empty status defaults to ACTIVE", "", PLANT_STATUS_ACTIVE},
		{"explicit status preserved", "INACTIVE", "INACTIVE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent entity.Plant
			repo := &fakePlantRepo{
				createFn: func(_ context.Context, p entity.Plant) (int64, errors.Response) {
					sent = p
					return 42, nil
				},
				getFn: func(_ context.Context, id int64) (entity.Plant, errors.Response) {
					return entity.Plant{ID: int(id), Status: sent.Status}, nil
				},
			}
			in := samplePlantInput
			in.Status = tt.inStatus
			got, err := newPlantSvc(t, repo).CreatePlant(context.Background(), in)
			wantStatus(t, err, 0)
			if sent.Status != tt.wantStatus || got.Status != tt.wantStatus {
				t.Fatalf("status sent=%q got=%q want=%q", sent.Status, got.Status, tt.wantStatus)
			}
			if got.ID != 42 {
				t.Fatalf("returned id %d, want the id from the repo (42)", got.ID)
			}
		})
	}
}

func TestPlantServiceImpl_LocationCheck(t *testing.T) {
	for _, op := range []string{"create", "update"} {
		t.Run(op+" rejects a location that does not match", func(t *testing.T) {
			called := false
			repo := &fakePlantRepo{
				locationFn: func(_ context.Context, countryID, stateID, cityID int64) (bool, errors.Response) {
					if countryID != 1 || stateID != 2 || cityID != 3 {
						t.Fatalf("location check got %d/%d/%d", countryID, stateID, cityID)
					}
					return false, nil
				},
				createFn: func(context.Context, entity.Plant) (int64, errors.Response) { called = true; return 1, nil },
				updateFn: func(context.Context, string, entity.Plant) errors.Response { called = true; return nil },
			}
			svc := newPlantSvc(t, repo)
			var err errors.Response
			if op == "create" {
				_, err = svc.CreatePlant(context.Background(), samplePlantInput)
			} else {
				_, err = svc.UpdatePlant(context.Background(), "plant-uuid", samplePlantInput)
			}
			wantStatus(t, err, http.StatusBadRequest)
			if called {
				t.Fatal("the repo write must not run when the location is invalid")
			}
		})
		for _, tt := range errCases {
			t.Run(op+" location check error "+tt.name, func(t *testing.T) {
				repo := &fakePlantRepo{
					locationFn: func(context.Context, int64, int64, int64) (bool, errors.Response) { return false, tt.err },
				}
				svc := newPlantSvc(t, repo)
				var err errors.Response
				if op == "create" {
					_, err = svc.CreatePlant(context.Background(), samplePlantInput)
				} else {
					_, err = svc.UpdatePlant(context.Background(), "plant-uuid", samplePlantInput)
				}
				wantStatus(t, err, tt.want)
			})
		}
	}
}

func TestPlantServiceImpl_CreatePlant_Errors(t *testing.T) {
	for _, tt := range errCases {
		t.Run("repo create "+tt.name, func(t *testing.T) {
			getCalled := false
			repo := &fakePlantRepo{
				createFn: func(context.Context, entity.Plant) (int64, errors.Response) { return 0, tt.err },
				getFn: func(context.Context, int64) (entity.Plant, errors.Response) {
					getCalled = true
					return entity.Plant{}, nil
				},
			}
			got, err := newPlantSvc(t, repo).CreatePlant(context.Background(), samplePlantInput)
			wantStatus(t, err, tt.want)
			if got != (entity.Plant{}) {
				t.Fatalf("expected zero plant, got %+v", got)
			}
			if getCalled {
				t.Fatal("get must not be called after create failure")
			}
		})
		t.Run("repo get after create "+tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{
				createFn: func(context.Context, entity.Plant) (int64, errors.Response) { return 1, nil },
				getFn:    func(context.Context, int64) (entity.Plant, errors.Response) { return entity.Plant{}, tt.err },
			}
			_, err := newPlantSvc(t, repo).CreatePlant(context.Background(), samplePlantInput)
			wantStatus(t, err, tt.want)
		})
	}
}

func TestPlantServiceImpl_GetPlantByUUID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &fakePlantRepo{getUUIDFn: func(_ context.Context, plantUUID string) (entity.Plant, errors.Response) {
			return entity.Plant{UUID: plantUUID, PlantName: "P1"}, nil
		}}
		got, err := newPlantSvc(t, repo).GetPlantByUUID(context.Background(), "u-9")
		wantStatus(t, err, 0)
		if got.UUID != "u-9" || got.PlantName != "P1" {
			t.Fatalf("unexpected plant %+v", got)
		}
	})
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{getUUIDFn: func(context.Context, string) (entity.Plant, errors.Response) {
				return entity.Plant{ID: 99}, tt.err
			}}
			got, err := newPlantSvc(t, repo).GetPlantByUUID(context.Background(), "u-9")
			wantStatus(t, err, tt.want)
			if got != (entity.Plant{}) {
				t.Fatalf("expected zero plant, got %+v", got)
			}
		})
	}
}

func TestPlantServiceImpl_ListPlants(t *testing.T) {
	t.Run("success passes filter and results through", func(t *testing.T) {
		in := &filters.ListFilter{}
		var gotFilter *filters.ListFilter
		repo := &fakePlantRepo{listFn: func(_ context.Context, f *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
			gotFilter = f
			return 25, 2, []entity.Plant{{ID: 1}, {ID: 2}}, nil
		}}
		total, filtered, plants, err := newPlantSvc(t, repo).ListPlants(context.Background(), in)
		wantStatus(t, err, 0)
		if gotFilter != in || total != 25 || filtered != 2 || len(plants) != 2 {
			t.Fatalf("unexpected result total=%d filtered=%d len=%d", total, filtered, len(plants))
		}
	})
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{listFn: func(context.Context, *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
				return 5, 5, []entity.Plant{{}}, tt.err
			}}
			total, filtered, plants, err := newPlantSvc(t, repo).ListPlants(context.Background(), &filters.ListFilter{})
			wantStatus(t, err, tt.want)
			if total != 0 || filtered != 0 || plants != nil {
				t.Fatalf("expected empty result, got %d %d %v", total, filtered, plants)
			}
		})
	}
}

func TestPlantServiceImpl_UpdatePlant(t *testing.T) {
	tests := []struct {
		name       string
		inStatus   string
		wantStatus string
	}{
		{"empty status defaults to ACTIVE", "", PLANT_STATUS_ACTIVE},
		{"explicit status preserved", "INACTIVE", "INACTIVE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sentUUID string
			var sent entity.Plant
			repo := &fakePlantRepo{
				updateFn: func(_ context.Context, plantUUID string, p entity.Plant) errors.Response {
					sentUUID, sent = plantUUID, p
					return nil
				},
				getUUIDFn: func(_ context.Context, plantUUID string) (entity.Plant, errors.Response) {
					return entity.Plant{UUID: plantUUID, Status: sent.Status}, nil
				},
			}
			in := samplePlantInput
			in.Status = tt.inStatus
			got, err := newPlantSvc(t, repo).UpdatePlant(context.Background(), "u-5", in)
			wantStatus(t, err, 0)
			if sentUUID != "u-5" || sent.Status != tt.wantStatus || got.Status != tt.wantStatus {
				t.Fatalf("uuid=%q sent=%q got=%q want=%q", sentUUID, sent.Status, got.Status, tt.wantStatus)
			}
		})
	}
	for _, tt := range errCases {
		t.Run("repo update "+tt.name, func(t *testing.T) {
			getCalled := false
			repo := &fakePlantRepo{
				updateFn: func(context.Context, string, entity.Plant) errors.Response { return tt.err },
				getUUIDFn: func(context.Context, string) (entity.Plant, errors.Response) {
					getCalled = true
					return entity.Plant{}, nil
				},
			}
			got, err := newPlantSvc(t, repo).UpdatePlant(context.Background(), "u-5", samplePlantInput)
			wantStatus(t, err, tt.want)
			if got != (entity.Plant{}) || getCalled {
				t.Fatalf("expected zero plant and no get; got %+v getCalled=%v", got, getCalled)
			}
		})
		t.Run("repo get after update "+tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{
				updateFn:  func(context.Context, string, entity.Plant) errors.Response { return nil },
				getUUIDFn: func(context.Context, string) (entity.Plant, errors.Response) { return entity.Plant{}, tt.err },
			}
			_, err := newPlantSvc(t, repo).UpdatePlant(context.Background(), "u-5", samplePlantInput)
			wantStatus(t, err, tt.want)
		})
	}
}

func TestPlantServiceImpl_DeletePlant(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotUUID string
		repo := &fakePlantRepo{deleteFn: func(_ context.Context, plantUUID string) errors.Response {
			gotUUID = plantUUID
			return nil
		}}
		wantStatus(t, newPlantSvc(t, repo).DeletePlant(context.Background(), "u-5"), 0)
		if gotUUID != "u-5" {
			t.Fatalf("repo received uuid %q", gotUUID)
		}
	})
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{deleteFn: func(context.Context, string) errors.Response { return tt.err }}
			wantStatus(t, newPlantSvc(t, repo).DeletePlant(context.Background(), "u-5"), tt.want)
		})
	}
}
