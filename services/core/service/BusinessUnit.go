package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// BU_STATUS_ACTIVE is the status applied when a business unit is created
// without one.
const BU_STATUS_ACTIVE = "ACTIVE"

// PLANT_NOT_FOUND_ERROR is the validation message returned when the plant
// referenced by plantUuid does not exist (or is soft-deleted).
const PLANT_NOT_FOUND_ERROR = "plant not found"

type BUServiceImpl struct {
	buRepo          BURepo
	plantRepo       PlantRepo
	commonFunctions CommonFunctionRepo
}

func NewBUServiceImpl(buRepo BURepo, plantRepo PlantRepo, commonFunctions CommonFunctionRepo) (*BUServiceImpl, error) {
	return &BUServiceImpl{
		buRepo:          buRepo,
		plantRepo:       plantRepo,
		commonFunctions: commonFunctions,
	}, nil
}

// resolvePlant looks up the plant by its public uuid and returns the stored
// plant. The repo 404 is remapped to a 400 validation error so the client
// sees "plant not found" instead of a resource 404.
func (s *BUServiceImpl) resolvePlant(ctx context.Context, plantUUID string) (entity.Plant, errors.Response) {
	plant, errResp := s.plantRepo.GetPlantByUUID(ctx, plantUUID)
	if errResp != nil {
		return entity.Plant{}, errors.ResponseBadRequestError(PLANT_NOT_FOUND_ERROR)
	}
	return plant, nil
}

// CreateBU assigns a UUID, defaults the status to ACTIVE, resolves the plant
// and stores the business unit, returning the stored row.
func (s *BUServiceImpl) CreateBU(ctx context.Context, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>bu: create bu started", reqID)

	// Validate and resolve plant.
	plant, errResp := s.resolvePlant(ctx, bu.PlantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	// Generate UUID using common function repository.
	buUUID, err := s.commonFunctions.GenerateUUID(ctx, "business_units")
	if err != nil {
		log.Error("core>service>bu: uuid generation failed: "+err.Error(), reqID)
		return entity.BusinessUnit{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	bu.UUID = buUUID
	bu.PlantID = plant.ID

	if bu.Status == "" {
		bu.Status = BU_STATUS_ACTIVE
	}

	// Insert business unit.
	createdUUID, errResp := s.buRepo.CreateBU(ctx, bu)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	// Fetch the created record using its UUID.
	stored, errResp := s.buRepo.GetBUByUUID(ctx, createdUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	log.Info("core>service>bu: create bu completed", reqID)
	return stored, nil
}

func (s *BUServiceImpl) GetBUByUUID(ctx context.Context, buUUID string) (entity.BusinessUnit, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>bu: get bu started", reqID)

	bu, errResp := s.buRepo.GetBUByUUID(ctx, buUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	log.Info("core>service>bu: get bu completed", reqID)
	return bu, nil
}

// ListBUs returns the total matching count and one page of business units.
// plantUUID is optional; when set, only rows of that plant are returned.
func (s *BUServiceImpl) ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, int, []entity.BusinessUnit, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>bu: list bus started", reqID)

	totalRecords, totalFilteredRecords, bus, errResp := s.buRepo.ListBUs(ctx, filter, plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>bu: list bus completed", reqID)
	return totalRecords, totalFilteredRecords, bus, nil
}

// UpdateBU replaces the editable fields, defaulting an omitted status to
// ACTIVE, resolves the target plant (allowing a move to another plant) and
// returns the stored row.
func (s *BUServiceImpl) UpdateBU(ctx context.Context, buUUID string, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>bu: update bu started", reqID)

	// Resolve plant only when plantUuid is supplied.
	// This allows PATCH requests to update other fields without plantUuid.
	if bu.PlantUUID != "" {
		plant, errResp := s.resolvePlant(ctx, bu.PlantUUID)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return entity.BusinessUnit{}, errResp
		}

		bu.PlantID = plant.ID
	}

	if errResp := s.buRepo.UpdateBU(ctx, buUUID, bu); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	// Return the updated record.
	stored, errResp := s.buRepo.GetBUByUUID(ctx, buUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	log.Info("core>service>bu: update bu completed", reqID)
	return stored, nil
}

func (s *BUServiceImpl) DeleteBU(ctx context.Context, buUUID string) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>bu: delete bu started", reqID)

	if errResp := s.buRepo.DeleteBU(ctx, buUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>bu: delete bu completed", reqID)
	return nil
}
