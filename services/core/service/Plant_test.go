package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

type fakePlantRepo struct {
	createFn func(ctx context.Context, plant entity.Plant) (string, errors.Response)
	getFn    func(ctx context.Context, uuid string) (entity.Plant, errors.Response)
	listFn   func(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	updateFn func(ctx context.Context, uuid string, plant entity.Plant) errors.Response
	deleteFn func(ctx context.Context, uuid string) errors.Response
}

func (f *fakePlantRepo) CreatePlant(ctx context.Context, plant entity.Plant) (string, errors.Response) {
	return f.createFn(ctx, plant)
}

func (f *fakePlantRepo) GetPlantByUUID(ctx context.Context, id string) (entity.Plant, errors.Response) {
	return f.getFn(ctx, id)
}

func (f *fakePlantRepo) ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response) {
	return f.listFn(ctx, filter)
}

func (f *fakePlantRepo) UpdatePlant(ctx context.Context, id string, plant entity.Plant) errors.Response {
	return f.updateFn(ctx, id, plant)
}

func (f *fakePlantRepo) DeletePlant(ctx context.Context, id string) errors.Response {
	return f.deleteFn(ctx, id)
}

func newPlantSvc(t *testing.T, repo *fakePlantRepo) *PlantServiceImpl {
	t.Helper()
	svc, err := NewPlantServiceImpl(repo)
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
	{"conflict", errors.ResponseConflictError("dup"), http.StatusConflict},
	{"internal", errors.ResponseInternalServerError("x"), http.StatusInternalServerError},
}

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
				createFn: func(_ context.Context, p entity.Plant) (string, errors.Response) {
					sent = p
					return p.UUID, nil
				},
				getFn: func(_ context.Context, id string) (entity.Plant, errors.Response) {
					return entity.Plant{UUID: id, Status: sent.Status}, nil
				},
			}
			got, err := newPlantSvc(t, repo).CreatePlant(context.Background(), entity.Plant{PlantCode: "P1", Status: tt.inStatus, UUID: "client-supplied"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sent.Status != tt.wantStatus || got.Status != tt.wantStatus {
				t.Fatalf("status sent=%q got=%q want=%q", sent.Status, got.Status, tt.wantStatus)
			}
			if _, perr := uuid.Parse(sent.UUID); perr != nil {
				t.Fatalf("repo received invalid uuid %q: %v", sent.UUID, perr)
			}
			if sent.UUID == "client-supplied" {
				t.Fatal("service must generate the uuid, not keep the caller's")
			}
			if got.UUID != sent.UUID {
				t.Fatalf("returned uuid %q != stored %q", got.UUID, sent.UUID)
			}
		})
	}
}

func TestPlantServiceImpl_CreatePlant_UniqueUUIDs(t *testing.T) {
	seen := map[string]bool{}
	repo := &fakePlantRepo{
		createFn: func(_ context.Context, p entity.Plant) (string, errors.Response) {
			if seen[p.UUID] {
				t.Fatalf("duplicate uuid generated: %s", p.UUID)
			}
			seen[p.UUID] = true
			return p.UUID, nil
		},
		getFn: func(_ context.Context, id string) (entity.Plant, errors.Response) {
			return entity.Plant{UUID: id}, nil
		},
	}
	svc := newPlantSvc(t, repo)
	for i := 0; i < 20; i++ {
		if _, err := svc.CreatePlant(context.Background(), entity.Plant{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}

func TestPlantServiceImpl_CreatePlant_Errors(t *testing.T) {
	for _, tt := range errCases {
		t.Run("repo create "+tt.name, func(t *testing.T) {
			getCalled := false
			repo := &fakePlantRepo{
				createFn: func(context.Context, entity.Plant) (string, errors.Response) { return "", tt.err },
				getFn: func(context.Context, string) (entity.Plant, errors.Response) {
					getCalled = true
					return entity.Plant{}, nil
				},
			}
			got, err := newPlantSvc(t, repo).CreatePlant(context.Background(), entity.Plant{})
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
				createFn: func(_ context.Context, p entity.Plant) (string, errors.Response) { return p.UUID, nil },
				getFn:    func(context.Context, string) (entity.Plant, errors.Response) { return entity.Plant{}, tt.err },
			}
			_, err := newPlantSvc(t, repo).CreatePlant(context.Background(), entity.Plant{})
			wantStatus(t, err, tt.want)
		})
	}
}

func TestPlantServiceImpl_GetPlantByUUID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &fakePlantRepo{getFn: func(_ context.Context, id string) (entity.Plant, errors.Response) {
			return entity.Plant{UUID: id, PlantCode: "P1"}, nil
		}}
		got, err := newPlantSvc(t, repo).GetPlantByUUID(context.Background(), "u1")
		wantStatus(t, err, 0)
		if got.UUID != "u1" || got.PlantCode != "P1" {
			t.Fatalf("unexpected plant %+v", got)
		}
	})
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{getFn: func(context.Context, string) (entity.Plant, errors.Response) {
				return entity.Plant{UUID: "leak"}, tt.err
			}}
			got, err := newPlantSvc(t, repo).GetPlantByUUID(context.Background(), "u1")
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
		repo := &fakePlantRepo{listFn: func(_ context.Context, f *filters.ListFilter) (int, []entity.Plant, errors.Response) {
			gotFilter = f
			return 25, []entity.Plant{{UUID: "a"}, {UUID: "b"}}, nil
		}}
		total, plants, err := newPlantSvc(t, repo).ListPlants(context.Background(), in)
		wantStatus(t, err, 0)
		if gotFilter != in || total != 25 || len(plants) != 2 {
			t.Fatalf("unexpected result total=%d len=%d", total, len(plants))
		}
	})
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{listFn: func(context.Context, *filters.ListFilter) (int, []entity.Plant, errors.Response) {
				return 5, []entity.Plant{{}}, tt.err
			}}
			total, plants, err := newPlantSvc(t, repo).ListPlants(context.Background(), &filters.ListFilter{})
			wantStatus(t, err, tt.want)
			if total != 0 || plants != nil {
				t.Fatalf("expected empty result, got %d %v", total, plants)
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
				updateFn: func(_ context.Context, id string, p entity.Plant) errors.Response {
					sentUUID, sent = id, p
					return nil
				},
				getFn: func(_ context.Context, id string) (entity.Plant, errors.Response) {
					return entity.Plant{UUID: id, Status: sent.Status}, nil
				},
			}
			got, err := newPlantSvc(t, repo).UpdatePlant(context.Background(), "u1", entity.Plant{Status: tt.inStatus})
			wantStatus(t, err, 0)
			if sentUUID != "u1" || sent.Status != tt.wantStatus || got.Status != tt.wantStatus {
				t.Fatalf("uuid=%q sent=%q got=%q want=%q", sentUUID, sent.Status, got.Status, tt.wantStatus)
			}
		})
	}
	for _, tt := range errCases {
		t.Run("repo update "+tt.name, func(t *testing.T) {
			getCalled := false
			repo := &fakePlantRepo{
				updateFn: func(context.Context, string, entity.Plant) errors.Response { return tt.err },
				getFn: func(context.Context, string) (entity.Plant, errors.Response) {
					getCalled = true
					return entity.Plant{}, nil
				},
			}
			got, err := newPlantSvc(t, repo).UpdatePlant(context.Background(), "u1", entity.Plant{})
			wantStatus(t, err, tt.want)
			if got != (entity.Plant{}) || getCalled {
				t.Fatalf("expected zero plant and no get; got %+v getCalled=%v", got, getCalled)
			}
		})
		t.Run("repo get after update "+tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{
				updateFn: func(context.Context, string, entity.Plant) errors.Response { return nil },
				getFn:    func(context.Context, string) (entity.Plant, errors.Response) { return entity.Plant{}, tt.err },
			}
			_, err := newPlantSvc(t, repo).UpdatePlant(context.Background(), "u1", entity.Plant{})
			wantStatus(t, err, tt.want)
		})
	}
}

func TestPlantServiceImpl_DeletePlant(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotUUID string
		repo := &fakePlantRepo{deleteFn: func(_ context.Context, id string) errors.Response {
			gotUUID = id
			return nil
		}}
		wantStatus(t, newPlantSvc(t, repo).DeletePlant(context.Background(), "u1"), 0)
		if gotUUID != "u1" {
			t.Fatalf("repo received uuid %q", gotUUID)
		}
	})
	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakePlantRepo{deleteFn: func(context.Context, string) errors.Response { return tt.err }}
			wantStatus(t, newPlantSvc(t, repo).DeletePlant(context.Background(), "u1"), tt.want)
		})
	}
}
