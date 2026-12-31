package converter

import (
	"strings"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/utils"
)

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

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

func PlantEntityToPlantAPIModelResponse(e entity.Plant) coreAPIModel.PlantResponse {
	return coreAPIModel.PlantResponse{
		ID:           e.ID,
		UUID:         e.UUID,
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
		CreatedAt:    utils.ConvertDBDateTimeToHumanReadableIST(e.CreatedAt),
		UpdatedAt:    utils.ConvertDBDateTimeToHumanReadableIST(e.UpdatedAt),
	}
}

func BUEntityToBUResponse(e entity.BusinessUnit) coreAPIModel.BUResponse {
	return coreAPIModel.BUResponse{
		UUID:      e.UUID,
		PlantUUID: e.PlantUUID,
		PlantName: e.PlantName,
		Code:      e.Code,
		Name:      e.Name,
		Status:    e.Status,
		CreatedAt: utils.ConvertDBDateTimeToHumanReadableIST(e.CreatedAt),
		UpdatedAt: utils.ConvertDBDateTimeToHumanReadableIST(e.UpdatedAt),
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
	return coreAPIModel.ManufacturingLineResponse{
		ID:        e.ID,
		UUID:      e.UUID,
		PlantUUID: e.Plant.UUID,
		PlantName: e.Plant.PlantName,
		BuUUID:    e.BuUUID,
		BuName:    e.BuName,
		Name:      e.Name,
		Status:    e.Status,
	}
}

func ProductEntityToProductAPIModelResponse(e entity.Product) coreAPIModel.ProductResponse {
	return coreAPIModel.ProductResponse{
		ID:                 e.ID,
		UUID:               e.UUID,
		PlantUUID:          e.Plant.UUID,
		PlantName:          e.Plant.PlantName,
		BuUUID:             e.BuUUID,
		BuName:             e.BuName,
		ProductName:        e.ProductName,
		ProductSerialNo:    e.ProductSerialNo,
		PartNo:             stringValue(e.PartNo),
		ProductDescription: e.ProductDescription,
		Status:             e.Status,
		BatchNo:            stringValue(e.BatchNo),
		CreatedByName:      e.CreatedByName,
		CreatedAt:          utils.ConvertDBDateTimeToHumanReadableIST(e.CreatedAt),
	}
}

func PpapLevelDocumentEntityToPpapLevelDocumentAPIModelResponse(e entity.PpapLevelDocument) coreAPIModel.PpapLevelDocumentResponse {
	return coreAPIModel.PpapLevelDocumentResponse{
		ID:           e.ID,
		UUID:         e.UUID,
		DocumentName: e.DocumentName,
		Level:        e.Level,
		IsMandatory:  e.IsMandatory,
		Status:       e.Status,
	}
}

func BusinessUnitDepartmentEntityToBusinessUnitDepartmentAPIModelResponse(e entity.BusinessUnitDepartment) coreAPIModel.BusinessUnitDepartmentResponse {
	return coreAPIModel.BusinessUnitDepartmentResponse{
		UUID: e.UUID,
		Plant: coreAPIModel.BUDPlantResponse{
			UUID:      e.Plant.UUID,
			PlantName: e.Plant.PlantName,
			Address:   e.Plant.AddressLine1,
			Status:    e.Plant.Status,
		},
		Bu: coreAPIModel.BUDBusinessUnitResponse{ 
			UUID:   e.Bu.UUID,
			Code:   e.Bu.Code,
			Name:   e.Bu.Name,
			Status: e.Bu.Status,
		},
		Department: coreAPIModel.BUDDepartmentResponse{
			UUID:           e.Department.UUID,
			DepartmentName: e.Department.DepartmentName,
			Status:         e.Department.Status,
		},
	}
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
