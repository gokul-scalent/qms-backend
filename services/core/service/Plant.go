package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// PLANT_STATUS_ACTIVE is the status applied when a plant is saved without one.
const PLANT_STATUS_ACTIVE = "ACTIVE"

// plantLocationMismatchMessage is returned when the country, state and city do not exist
// or do not belong together.
const plantLocationMismatchMessage = "country, state and city are invalid or do not belong together"

type PlantServiceImpl struct {
	plantRepo       PlantRepo
	commonFunctions CommonFunctionRepo
}

func NewPlantServiceImpl(plantRepo PlantRepo, commonFunctions CommonFunctionRepo) (*PlantServiceImpl, error) {
	return &PlantServiceImpl{
		plantRepo:       plantRepo,
		commonFunctions: commonFunctions,
	}, nil
}

// checkLocation returns 400 unless the country, state and city exist and belong together.
func (s *PlantServiceImpl) checkLocation(ctx context.Context, plant entity.Plant) errors.Response {
	ok, errResp := s.plantRepo.PlantLocationExists(ctx, plant.CountryID, plant.StateID, plant.CityID)
	if errResp != nil {
		return errResp
	}
	if !ok {
		return errors.ResponseBadRequestError(plantLocationMismatchMessage)
	}
	return nil
}

// CreatePlant checks the location, defaults the status to ACTIVE, stores the plant
// and returns the stored row.
func (s *PlantServiceImpl) CreatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: create plant started", reqID)

	if errResp := s.checkLocation(ctx, plant); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	if plant.Status == "" {
		plant.Status = PLANT_STATUS_ACTIVE
	}

	plantUUID, err := s.commonFunctions.GenerateUUID(ctx, "plants")
	if err != nil {
		log.Error(err.Error(), reqID)
		return entity.Plant{}, errors.ResponseInternalServerError(
			"Unable to add plant. Please try again later.",
		)
	}

	plant.UUID = plantUUID

	plantID, errResp := s.plantRepo.CreatePlant(ctx, plant)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

	stored, errResp := s.plantRepo.GetPlantByID(ctx, plantID)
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

func (s *PlantServiceImpl) ListPlants(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: list plants started", reqID)

	totalRecords, totalFilteredRecords, plants, errResp := s.plantRepo.ListPlants(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}
	log.Info("core>service>plant: list plants completed", reqID)
	return totalRecords, totalFilteredRecords, plants, nil
}

// UpdatePlant checks the location, replaces the editable fields (an omitted status
// becomes ACTIVE) and returns the stored row.
func (s *PlantServiceImpl) UpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) (entity.Plant, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: update plant started", reqID)

	if errResp := s.checkLocation(ctx, plant); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Plant{}, errResp
	}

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

func (s *PlantServiceImpl) PartialUpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>plant: partial update plant started", reqID)

	existingPlant, errResp := s.plantRepo.GetPlantByUUID(ctx, plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	updatedPlant := existingPlant

	if plant.CountryID != 0 {
		updatedPlant.CountryID = plant.CountryID
	}

	if plant.StateID != 0 {
		updatedPlant.StateID = plant.StateID
	}

	if plant.CityID != 0 {
		updatedPlant.CityID = plant.CityID
	}

	if plant.CountryID != 0 ||
		plant.StateID != 0 ||
		plant.CityID != 0 {

		if errResp := s.checkLocation(ctx, updatedPlant); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
	}

	errResp = s.plantRepo.PartialUpdatePlant(ctx, plantUUID, plant)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>plant: partial update plant completed", reqID)
	return nil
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
