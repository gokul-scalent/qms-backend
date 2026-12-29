package converter

import (
	"strings"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/utils"
)

func UserEntityToUserAPIModelResponse(e entity.User) coreAPIModel.UserResponse {
	roles := make([]coreAPIModel.RoleResponse, 0, len(e.Role))

	for _, role := range e.Role {
		roles = append(roles, RoleEntityToRoleAPIModelResponse(role))
	}

	return coreAPIModel.UserResponse{
		ID:               e.ID,
		FirstName:        e.FirstName,
		LastName:         e.LastName,
		FullName:         strings.TrimSpace(e.FirstName + " " + e.LastName),
		Mobile:           e.Mobile,
		Email:            e.Email,
		IsPasswordSet:    e.IsPasswordSet,
		ProfileImagePath: e.ProfileImagePath,
		Gender:           e.Gender,
		Status:           e.Status,
		Role:             roles,
		LastLoginAt:      utils.ConvertDBDateTimeToHumanReadableIST(e.LastLoginAt),
		CreatedByID:      e.CreatedByID,
		CreatedBy:        e.CreatedBy,
	}
}

func RoleEntityToRoleAPIModelResponse(e entity.Role) coreAPIModel.RoleResponse {
	list := coreAPIModel.RoleResponse{

		ID:     e.ID,
		Name:   e.Name,
		Code:   e.Code,
		Status: e.Status,
	}
	return list
}

// PlantEntityToPlantAPIModelResponse maps a Plant entity to its API representation.
func PlantEntityToPlantAPIModelResponse(e entity.Plant) coreAPIModel.PlantResponse {
	return coreAPIModel.PlantResponse{
		ID:           e.ID,
		PlantName:    e.PlantName,
		AddressLine1: e.AddressLine1,
		AddressLine2: e.AddressLine2,
		CountryID:    e.CountryID,
		CountryName:  e.CountryName,
		StateID:      e.StateID,
		StateName:    e.StateName,
		CityID:       e.CityID,
		CityName:     e.CityName,
		Pincode:      e.Pincode,
		Status:       e.Status,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

// BUEntityToBUResponse maps a BusinessUnit entity to its API representation,
// including the joined plant identifiers.
func BUEntityToBUResponse(e entity.BusinessUnit) coreAPIModel.BUResponse {
	return coreAPIModel.BUResponse{
		UUID:        e.UUID,
		PlantUUID:   e.PlantUUID,
		PlantCode:   e.PlantCode,
		PlantName:   e.PlantName,
		Code:        e.Code,
		Name:        e.Name,
		Description: e.Description,
		Status:      e.Status,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

func DepartmentEntityToDepartmentAPIModelResponse(e entity.Department) coreAPIModel.DepartmentResponse {
	list := coreAPIModel.DepartmentResponse{

		ID:             e.ID,
		UUID:           e.UUID,
		DepartmentName: e.DepartmentName,
		Status:         e.Status,
	}
	return list
}

func DocumentCategoryMasterEntityToDocumentCategoryMasterAPIModelResponse(e entity.DocumentCategoryMaster) coreAPIModel.DocumentCategoryMasterResponse {
	list := coreAPIModel.DocumentCategoryMasterResponse{

		ID:           e.ID,
		UUID:         e.UUID,
		Level:        e.Level,
		CategoryName: e.CategoryName,
		Status:       e.Status,
	}
	return list
}

func ManufacturingLineEntityToManufacturingLineAPIModelResponse(e entity.ManufacturingLine) coreAPIModel.ManufacturingLineResponse {
	list := coreAPIModel.ManufacturingLineResponse{

		ID:     e.ID,
		UUID:   e.UUID,
		Name:   e.Name,
		Status: e.Status,
	}
	return list
}

func ProductEntityToProductAPIModelResponse(e entity.Product) coreAPIModel.ProductResponse {
	list := coreAPIModel.ProductResponse{

		ID:                 e.ID,
		UUID:               e.UUID,
		PlantID:            e.Plant.ID,
		BuID:               e.BuID,
		ProductName:        e.ProductName,
		ProductSerialNo:    e.ProductSerialNo,
		PartNo:             e.PartNo,
		ProductDescription: e.ProductDescription,
		Status:             e.Status,
		BatchNo:            e.BatchNo,
		PlantName:          e.Plant.PlantName,
		BuName:             e.BuName,
	}
	return list
}

func GaugeMasterEntityToGaugeMasterAPIModelResponse(e entity.GaugeMaster) coreAPIModel.GaugeMasterResponse {
	gaugeMaintenancePlans := make([]coreAPIModel.GaugeMaintenancePlanResponse, 0, len(e.GaugeMaintenancePlan))
	for _, plan := range e.GaugeMaintenancePlan {
		gaugeMaintenancePlans = append(gaugeMaintenancePlans, GaugeMaintenancePlanEntityToGaugeMaintenancePlanAPIModelResponse(plan))
	}

	list := coreAPIModel.GaugeMasterResponse{
		ID:                         e.ID,
		UUID:                       e.UUID,
		GaugeID:                    e.GaugeID,
		GuageDesc:                  e.GuageDesc,
		PlantID:                    e.Plant.ID,
		BuID:                       e.BuID,
		GaugeType:                  e.GaugeType,
		GoNogo:                     e.GoNogo,
		GaugeLocation:              e.GaugeLocation,
		Make:                       e.Make,
		Model:                      e.Model,
		SrNo:                       e.SrNo,
		Sandards:                   e.Sandards,
		Range:                      e.Range,
		LC:                         e.LC,
		DeptID:                     e.DeptID,
		PaymentConditions:          e.PaymentConditions,
		RegistrationDate:           e.RegistrationDate,
		GaugeStatus:                e.GaugeStatus,
		Remark:                     e.Remark,
		CalibrationFrequencyMonths: e.CalibrationFrequencyMonths,
		LastCalibrationDate:        e.LastCalibrationDate,
		NextCalibrationDate:        e.NextCalibrationDate,
		MaintenanceRequired:        e.MaintenanceRequired,
		NewlyPurchased:             e.NewlyPurchased,
		PurchaseRemark:             e.PurchaseRemark,
		CreatedBy:                  e.CreatedBy,
		UpdatedBy:                  e.UpdatedBy,
		GaugeMaintenancePlan:       gaugeMaintenancePlans,
	}
	return list
}

func GaugeMaintenancePlanEntityToGaugeMaintenancePlanAPIModelResponse(e entity.GaugeMaintenancePlan) coreAPIModel.GaugeMaintenancePlanResponse {
	list := coreAPIModel.GaugeMaintenancePlanResponse{

		ID:                  e.ID,
		UUID:                e.UUID,
		GaugeID:             e.GaugeID,
		Frequency:           e.Frequency,
		ByInternal:          e.ByInternal,
		ByExternal:          e.ByExternal,
		ChecksheetPath:      e.ChecksheetPath,
		Remark:              e.Remark,
		LastMaintenanceDate: e.LastMaintenanceDate,
		CreatedBy:           e.CreatedBy,
	}
	return list
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
