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
	}
	return list
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// GaugeMasterEntityToGaugeMasterAPIModelResponse maps a gauge to its response. Dates are
// YYYY-MM-DD; a missing last calibration date is an empty string. Internal and
// user ids are not copied.
func GaugeMasterEntityToGaugeMasterAPIModelResponse(e entity.GaugeMaster) coreAPIModel.GaugeMasterResponse {
	lastCalibration := ""
	if e.LastCalibrationDate != nil {
		lastCalibration = e.LastCalibrationDate.Format(GaugeDateLayout)
	}
	return coreAPIModel.GaugeMasterResponse{
		UUID:                       e.UUID,
		GaugeID:                    e.GaugeID,
		GaugeDesc:                  e.GaugeDesc,
		PlantID:                    e.PlantID,
		PlantName:                  e.PlantName,
		BuID:                       e.BuID,
		BuCode:                     e.BuCode,
		BuName:                     e.BuName,
		GaugeType:                  e.GaugeType,
		GoNogo:                     e.GoNogo,
		GaugeLocation:              e.GaugeLocation,
		Make:                       e.Make,
		Model:                      e.Model,
		SrNo:                       e.SrNo,
		Standards:                  e.Standards,
		Range:                      e.Range,
		LC:                         e.LC,
		DeptID:                     e.DeptID,
		DepartmentName:             e.DepartmentName,
		PaymentConditions:          e.PaymentConditions,
		RegistrationDate:           e.RegistrationDate.Format(GaugeDateLayout),
		GaugeStatus:                e.GaugeStatus,
		Remark:                     e.Remark,
		CalibrationFrequencyMonths: e.CalibrationFrequencyMonths,
		LastCalibrationDate:        lastCalibration,
		NextCalibrationDate:        e.NextCalibrationDate.Format(GaugeDateLayout),
		MaintenanceRequired:        e.MaintenanceRequired,
		NewlyPurchased:             e.NewlyPurchased,
		PurchaseRemark:             e.PurchaseRemark,
		CreatedByName:              e.CreatedByName,
		UpdatedByName:              e.UpdatedByName,
		CreatedAt:                  e.CreatedAt,
		UpdatedAt:                  e.UpdatedAt,
	}
}

// GaugeMasterListItemEntityToGaugeMasterListItemAPIModel maps one list row.
func GaugeMasterListItemEntityToGaugeMasterListItemAPIModel(e entity.GaugeMasterListItem) coreAPIModel.GaugeMasterListItem {
	return coreAPIModel.GaugeMasterListItem{
		UUID:          e.UUID,
		GaugeID:       e.GaugeID,
		GaugeDesc:     e.GaugeDesc,
		GaugeType:     e.GaugeType,
		PlantName:     e.PlantName,
		BuName:        e.BuName,
		CreatedAt:     e.CreatedAt,
		CreatedByName: e.CreatedByName,
		GaugeStatus:   e.GaugeStatus,
	}
}

// GaugeMasterDropdownItemsEntityToAPIModel maps dropdown entries. The result is never nil, so JSON is [] when empty.
func GaugeMasterDropdownItemsEntityToAPIModel(items []entity.GaugeMasterDropdownItem) []coreAPIModel.GaugeMasterDropdownItem {
	out := make([]coreAPIModel.GaugeMasterDropdownItem, 0, len(items))
	for _, it := range items {
		out = append(out, coreAPIModel.GaugeMasterDropdownItem{ID: it.ID, UUID: it.UUID, GaugeDesc: it.GaugeDesc, GaugeID: it.GaugeID})
	}
	return out
}
