package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// Field-level messages for gauge reference validation (Requirements 3.6, 4.5, 4.6).
const (
	gaugePlantInvalidMessage    = "plantId: plant does not exist"
	gaugeBUInvalidMessage       = "buId: business unit does not exist or does not belong to the plant"
	gaugeDeptInvalidMessage     = "deptId: department does not exist"
	gaugeIDTooLongMessage       = "plantId: generated gauge id is too long for the selected plant"
	gaugeStaticUserNotSetNotice = "core>service>gauge: actor id not set, using static user"
)

// GaugeMasterServiceImpl holds the GaugeMaster Master business rules.
type GaugeMasterServiceImpl struct {
	gaugeRepo GaugeMasterRepo
	checkers  []GaugeMasterReferenceChecker
}

func NewGaugeMasterServiceImpl(gaugeRepo GaugeMasterRepo, checkers []GaugeMasterReferenceChecker) (*GaugeMasterServiceImpl, error) {
	return &GaugeMasterServiceImpl{gaugeRepo: gaugeRepo, checkers: checkers}, nil
}

// notFoundToBadRequest turns a 404 from a reference lookup into a 400 with a
// field-level message. Other errors pass through unchanged.
func notFoundToBadRequest(errResp errors.Response, msg string) errors.Response {
	if errResp != nil && errResp.StatusCode() == http.StatusNotFound {
		return errors.ResponseBadRequestError(msg)
	}
	return errResp
}

// checkGaugeMasterReferences validates plant, business unit and department, and returns
// the plant name and BU code used to build the GaugeMaster ID stem.
func (s *GaugeMasterServiceImpl) checkGaugeMasterReferences(ctx context.Context, gauge entity.GaugeMaster) (string, string, errors.Response) {
	plantName, errResp := s.gaugeRepo.GetPlantNameByID(ctx, gauge.PlantID)
	if errResp != nil {
		return "", "", notFoundToBadRequest(errResp, gaugePlantInvalidMessage)
	}
	buCode, buPlantID, errResp := s.gaugeRepo.GetBusinessUnitForGaugeMaster(ctx, gauge.BuID)
	if errResp != nil {
		return "", "", notFoundToBadRequest(errResp, gaugeBUInvalidMessage)
	}
	if buPlantID != gauge.PlantID {
		return "", "", errors.ResponseBadRequestError(gaugeBUInvalidMessage)
	}
	if gauge.DeptID != nil {
		exists, errResp := s.gaugeRepo.DepartmentExists(ctx, *gauge.DeptID)
		if errResp != nil {
			return "", "", errResp
		}
		if !exists {
			return "", "", errors.ResponseBadRequestError(gaugeDeptInvalidMessage)
		}
	}
	return plantName, buCode, nil
}

// CreateGaugeMaster validates references, builds the GaugeMaster ID stem, derives the
// calibration dates, stores the gauge and returns the stored row.
func (s *GaugeMasterServiceImpl) CreateGaugeMaster(ctx context.Context, gauge entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gauge: create gauge started", reqID)

	plantName, buCode, errResp := s.checkGaugeMasterReferences(ctx, gauge)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}

	stem := BuildGaugeIDStem(plantName, buCode, BuildGaugePrefix(gauge.GaugeDesc))
	if !GaugeIDFitsColumn(stem) {
		errResp := errors.ResponseBadRequestError(gaugeIDTooLongMessage)
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}
	gauge.IDStem = stem

	if gauge.LastCalibrationDate == nil {
		last := gauge.RegistrationDate
		gauge.LastCalibrationDate = &last
	}
	gauge.NextCalibrationDate = AddMonthsClamped(*gauge.LastCalibrationDate, gauge.CalibrationFrequencyMonths)

	// The handler sets ActorID; fall back to the static user only if it did not.
	if gauge.ActorID == 0 {
		log.Debug(gaugeStaticUserNotSetNotice, reqID)
		gauge.ActorID = commonConstants.GaugeStaticUserID
	}
	gauge.UUID = uuid.NewString()

	newUUID, errResp := s.gaugeRepo.CreateGaugeMaster(ctx, gauge)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}
	stored, errResp := s.gaugeRepo.GetGaugeMasterByUUID(ctx, newUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}
	log.Info("core>service>gauge: create gauge completed", reqID)
	return stored, nil
}

const gaugeLastCalibrationRequiredMessage = "lastCalibrationDate: is required"

// UpdateGaugeMaster replaces the editable fields of a gauge. gauge_id, uuid and the
// created_* columns are never changed. next_calibration_date is recomputed only
// when the last calibration date or the frequency differs from the stored values.
func (s *GaugeMasterServiceImpl) UpdateGaugeMaster(ctx context.Context, gaugeUUID string, gauge entity.GaugeMaster) (entity.GaugeMaster, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gauge: update gauge started", reqID)

	existing, errResp := s.gaugeRepo.GetGaugeMasterByUUID(ctx, gaugeUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}

	if gauge.LastCalibrationDate == nil {
		errResp := errors.ResponseBadRequestError(gaugeLastCalibrationRequiredMessage)
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}

	if _, _, errResp := s.checkGaugeMasterReferences(ctx, gauge); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}

	// Identity fields always come from the stored record, never from the request.
	gauge.ID = existing.ID
	gauge.UUID = existing.UUID
	gauge.GaugeID = existing.GaugeID
	gauge.IDStem = ""

	datesUnchanged := existing.LastCalibrationDate != nil &&
		existing.LastCalibrationDate.Equal(*gauge.LastCalibrationDate) &&
		existing.CalibrationFrequencyMonths == gauge.CalibrationFrequencyMonths
	if datesUnchanged {
		gauge.NextCalibrationDate = existing.NextCalibrationDate
	} else {
		gauge.NextCalibrationDate = AddMonthsClamped(*gauge.LastCalibrationDate, gauge.CalibrationFrequencyMonths)
	}

	if gauge.ActorID == 0 {
		log.Debug(gaugeStaticUserNotSetNotice, reqID)
		gauge.ActorID = commonConstants.GaugeStaticUserID
	}

	if errResp := s.gaugeRepo.UpdateGaugeMaster(ctx, existing.UUID, gauge); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}
	stored, errResp := s.gaugeRepo.GetGaugeMasterByUUID(ctx, existing.UUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}
	log.Info("core>service>gauge: update gauge completed", reqID)
	return stored, nil
}

// GetGaugeMasterByUUID returns one non-deleted gauge.
func (s *GaugeMasterServiceImpl) GetGaugeMasterByUUID(ctx context.Context, gaugeUUID string) (entity.GaugeMaster, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gauge: get gauge started", reqID)

	gauge, errResp := s.gaugeRepo.GetGaugeMasterByUUID(ctx, gaugeUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}
	log.Info("core>service>gauge: get gauge completed", reqID)
	return gauge, nil
}

// ListGaugeMasters returns one page of gauges and the total count for the filter.
func (s *GaugeMasterServiceImpl) ListGaugeMasters(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gauge: list gauges started", reqID)

	total, items, errResp := s.gaugeRepo.ListGaugeMasters(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}
	log.Info("core>service>gauge: list gauges completed", reqID)
	return total, items, nil
}

// ListGaugeMasterDropdown returns the unpaginated gauge dropdown for the given query.
func (s *GaugeMasterServiceImpl) ListGaugeMasterDropdown(ctx context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gauge: list gauge dropdown started", reqID)

	items, errResp := s.gaugeRepo.ListGaugeMasterDropdown(ctx, q)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return nil, errResp
	}
	log.Info("core>service>gauge: list gauge dropdown completed", reqID)
	return items, nil
}

const gaugeReferencedMessage = "gauge is referenced by an open record"

var _ GaugeMasterService = (*GaugeMasterServiceImpl)(nil)

// DeleteGaugeMaster soft-deletes a gauge unless a registered checker reports an open
// record that uses it. With no checkers registered the delete always proceeds.
func (s *GaugeMasterServiceImpl) DeleteGaugeMaster(ctx context.Context, gaugeUUID string) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gauge: delete gauge started", reqID)

	gauge, errResp := s.gaugeRepo.GetGaugeMasterByUUID(ctx, gaugeUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	for _, checker := range s.checkers {
		referenced, errResp := checker.IsGaugeMasterReferenced(ctx, gauge.ID)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		if referenced {
			errResp := errors.ResponseConflictError(gaugeReferencedMessage)
			log.Error(errResp.Error(), reqID)
			return errResp
		}
	}

	// The service interface carries no actor, so the static user is used until sessions are enabled.
	log.Debug(gaugeStaticUserNotSetNotice, reqID)
	if errResp := s.gaugeRepo.DeleteGaugeMaster(ctx, gauge.UUID, commonConstants.GaugeStaticUserID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	log.Info("core>service>gauge: delete gauge completed", reqID)
	return nil
}
