package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// PLANT_STATUS_ACTIVE is the status applied when a plant is created without one.
const PLANT_STATUS_ACTIVE = "ACTIVE"

type PlantServiceImpl struct {
	plantRepo PlantRepo
}

func NewPlantServiceImpl(plantRepo PlantRepo) (*PlantServiceImpl, error) {
	return &PlantServiceImpl{plantRepo: plantRepo}, nil
}

// CreatePlant assigns a UUID, defaults the status to ACTIVE, stores the plant
// and returns the stored row.
func (s *PlantServiceImpl) CreatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: create plant started", reqID)

	plant.UUID = uuid.NewString()
	if plant.Status == "" {
		plant.Status = PLANT_STATUS_ACTIVE
	}

	plantUUID, errResp := s.plantRepo.CreatePlant(ctx, plant)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	stored, errResp := s.plantRepo.GetPlantByUUID(ctx, plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	log.Info("core>service>plant: create plant completed", reqID)
	return stored, nil
}

func (s *PlantServiceImpl) GetPlantByUUID(ctx context.Context, plantUUID string) (entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: get plant started", reqID)

	plant, errResp := s.plantRepo.GetPlantByUUID(ctx, plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	log.Info("core>service>plant: get plant completed", reqID)
	return plant, nil
}

func (s *PlantServiceImpl) ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: list plants started", reqID)

	total, plants, errResp := s.plantRepo.ListPlants(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>plant: list plants completed", reqID)
	return total, plants, nil
}

// UpdatePlant replaces the editable fields, defaulting an omitted status to
// ACTIVE, and returns the stored row.
func (s *PlantServiceImpl) UpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) (entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: update plant started", reqID)

	if plant.Status == "" {
		plant.Status = PLANT_STATUS_ACTIVE
	}

	if errResp := s.plantRepo.UpdatePlant(ctx, plantUUID, plant); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	stored, errResp := s.plantRepo.GetPlantByUUID(ctx, plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	log.Info("core>service>plant: update plant completed", reqID)
	return stored, nil
}

func (s *PlantServiceImpl) DeletePlant(ctx context.Context, plantUUID string) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: delete plant started", reqID)

	if errResp := s.plantRepo.DeletePlant(ctx, plantUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>plant: delete plant completed", reqID)
	return nil
}
