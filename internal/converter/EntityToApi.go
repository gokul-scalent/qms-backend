package converter

import (
	apimodel "github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
)

func UserEntityToUserAPIModelResponse(e entity.User) coreAPIModel.UserResponse {
	list := coreAPIModel.UserResponse{

		ID:                e.ID,
		UUID:              e.UUID,
		Email:             e.Email,
		Password:          e.Password,
		IsPasswordSet:     e.IsPasswordSet,
		FirstName:         e.FirstName,
		LastName:          e.LastName,
		Status:            e.Status,
		LastLoginAt:       e.LastLoginAt,
		SessionToken:      e.SessionToken,
		RegisteredFromUrl: e.RegisteredFromUrl,
	}
	return list
}

// RoleToRoleResponse maps a Role entity to its API representation.
// A NULL description is normalized to an empty string.
func RoleToRoleResponse(r entity.Role) apimodel.RoleResponse {
	return apimodel.RoleResponse{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description.String,
	}
}

// RolesToRoleResponses maps roles preserving order. Empty input yields an empty, non-nil slice.
func RolesToRoleResponses(roles []entity.Role) []apimodel.RoleResponse {
	responses := make([]apimodel.RoleResponse, 0, len(roles))
	for _, r := range roles {
		responses = append(responses, RoleToRoleResponse(r))
	}
	return responses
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

func BusinessUnitEntityToBusinessUnitAPIModelResponse(e entity.BusinessUnit) coreAPIModel.BusinessUnitResponse {
	list := coreAPIModel.BusinessUnitResponse{

		ID:          e.ID,
		PlantID:     e.Plant.ID,
		BuCode:      e.BuCode,
		BuName:      e.BuName,
		Description: e.Description,
		Status:      e.Status,
	}
	return list
}

func DepartmentEntityToDepartmentAPIModelResponse(e entity.Department) coreAPIModel.DepartmentResponse {
	list := coreAPIModel.DepartmentResponse{

		ID:             e.ID,
		DepartmentName: e.DepartmentName,
		Status:         e.Status,
	}
	return list
}

func DocumentCategoryMasterEntityToDocumentCategoryMasterAPIModelResponse(e entity.DocumentCategoryMaster) coreAPIModel.DocumentCategoryMasterResponse {
	list := coreAPIModel.DocumentCategoryMasterResponse{

		ID:           e.ID,
		Level:        e.Level,
		CategoryName: e.CategoryName,
		Status:       e.Status,
	}
	return list
}

func ManufacturingLineEntityToManufacturingLineAPIModelResponse(e entity.ManufacturingLine) coreAPIModel.ManufacturingLineResponse {
	list := coreAPIModel.ManufacturingLineResponse{

		ID:     e.ID,
		Name:   e.Name,
		Status: e.Status,
	}
	return list
}

func ProductEntityToProductAPIModelResponse(e entity.Product) coreAPIModel.ProductResponse {
	list := coreAPIModel.ProductResponse{

		ID:                 e.ID,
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
