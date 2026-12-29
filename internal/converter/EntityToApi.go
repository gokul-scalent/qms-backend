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

func DeviationRequestEntityToDeviationRequestAPIModelResponse(e entity.DeviationRequest) coreAPIModel.DeviationRequestResponse {
	list := coreAPIModel.DeviationRequestResponse{

		ID:                   e.ID,
		UUID:                 e.UUID,
		DeviationRequestNo:   e.DeviationRequestNo,
		Type:                 e.Type,
		Description:          e.Description,
		Criticality:          e.Criticality,
		PlantID:              e.Plant.ID,
		BuID:                 e.BuID,
		ProductID:            e.Product.ID,
		AffectedQuantity:     e.AffectedQuantity,
		SupplierName:         e.SupplierName,
		ValidityTill:         e.ValidityTill,
		AffectedProcess:      e.AffectedProcess,
		RequiredCondition:    e.RequiredCondition,
		ActualDeviation:      e.ActualDeviation,
		ReasonForRequest:     e.ReasonForRequest,
		PotentialImpact:      e.PotentialImpact,
		ReferenceComment:     e.ReferenceComment,
		IsRequestFeasible:    e.IsRequestFeasible,
		FeasibilityRemark:    e.FeasibilityRemark,
		RiskStatus:           e.RiskStatus,
		InvestigationRemark:  e.InvestigationRemark,
		CapaRemark:           e.CapaRemark,
		IsRequestApproved:    e.IsRequestApproved,
		ApprovalDetails:      e.ApprovalDetails,
		IsCapaEffective:      e.IsCapaEffective,
		EffectivenessRemarks: e.EffectivenessRemarks,
		Status:               e.Status,
		CreatedBy:            e.CreatedBy,
		UpdatedBy:            e.UpdatedBy,
	}
	return list
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
