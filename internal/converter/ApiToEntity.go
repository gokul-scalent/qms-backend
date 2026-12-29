package converter

import (
	"strings"

	"github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
)

func FilterAPIRequestToFilterEntity(request apimodel.ListFiltersRequest) filters.ListFilter {

	tempFilters := []filters.Filter{}
	for _, v := range request.Filters {
		tempFilter := filters.Filter{
			Field:     v.Field,
			Condition: v.Condition,
		}

		var tempFilterValues []string
		for _, filterValue := range v.FilterValues {
			tempFilterValue := strings.TrimSpace(filterValue)
			tempFilterValues = append(tempFilterValues, tempFilterValue)

		}

		tempFilter.FilterValues = tempFilterValues
		tempFilters = append(tempFilters, tempFilter)
	}

	tempSorter := filters.SortOption{
		SortBy:   request.SortOption.SortBy,
		SortType: request.SortOption.SortType,
	}

	filter := filters.ListFilter{
		Page:         request.Page,
		Filters:      tempFilters,
		SortOption:   tempSorter,
		SearchString: strings.TrimSpace(request.SearchString),
	}

	return filter
}

func buildUserRoles(roleID int, roleIDs []int64) []entity.Role {
	roles := make([]entity.Role, 0, len(roleIDs)+1)
	seen := make(map[int]bool, len(roleIDs)+1)

	add := func(id int) {
		if id > 0 && !seen[id] {
			seen[id] = true
			roles = append(roles, entity.Role{ID: id})
		}
	}

	add(roleID)

	for _, id := range roleIDs {
		add(int(id))
	}

	return roles
}

func UserAPIToUserEntity(request *coreAPIModel.User) entity.User {
	return entity.User{
		FirstName:        request.FirstName,
		LastName:         request.LastName,
		Mobile:           request.Mobile,
		Email:            request.Email,
		Password:         request.Password,
		IsPasswordSet:    request.IsPasswordSet,
		ProfileImagePath: request.ProfileImagePath,
		Gender:           request.Gender,
		Status:           request.Status,
		Role:             buildUserRoles(request.RoleID, request.RoleIDs),
		LastLoginAt:      request.LastLoginAt,
		SessionToken:     request.SessionToken,
		CreatedByID:      request.CreatedByID,
	}
}

func UpdateUserAPIRequestToUserEntity(request *coreAPIModel.UpdateUserRequest) entity.User {
	return entity.User{
		FirstName:        request.FirstName,
		LastName:         request.LastName,
		Mobile:           request.Mobile,
		Email:            request.Email,
		Password:         request.Password,
		IsPasswordSet:    request.IsPasswordSet,
		ProfileImagePath: request.ProfileImagePath,
		Gender:           request.Gender,
		Status:           request.Status,
		Role:             buildUserRoles(request.RoleID, request.RoleIDs),
		LastLoginAt:      request.LastLoginAt,
		SessionToken:     request.SessionToken,
		CreatedByID:      request.CreatedByID,
	}
}

func RoleAPIToRoleEntity(request *coreAPIModel.Role) entity.Role {
	e := entity.Role{

		Name:   request.Name,
		Code:   request.Code,
		Status: request.Status,
	}

	return e
}

func UpdateRoleAPIRequestToRoleEntity(request *coreAPIModel.UpdateRoleRequest) entity.Role {
	e := entity.Role{

		Name:   request.Name,
		Code:   request.Code,
		Status: request.Status,
	}

	return e
}

// PlantAPIToPlantEntity maps a plant request to a Plant entity, trimming whitespace
// from every string field. ID is taken from the path by the handler, not the body.
func PlantAPIToPlantEntity(request *coreAPIModel.PlantRequest) entity.Plant {
	return entity.Plant{
		PlantName:    strings.TrimSpace(request.PlantName),
		AddressLine1: strings.TrimSpace(request.AddressLine1),
		AddressLine2: strings.TrimSpace(request.AddressLine2),
		CountryID:    request.CountryID,
		StateID:      request.StateID,
		CityID:       request.CityID,
		Pincode:      strings.TrimSpace(request.Pincode),
		Status:       strings.TrimSpace(request.Status),
	}
}

// BUAPIToBUEntity maps a BU request to a BusinessUnit entity, trimming
// whitespace from the string fields. ID, UUID and PlantID are set by the
// service, not the client.
func BUAPIToBUEntity(request *coreAPIModel.BURequest) entity.BusinessUnit {
	return entity.BusinessUnit{
		PlantUUID:   strings.TrimSpace(request.PlantUUID),
		Code:        strings.TrimSpace(request.Code),
		Name:        strings.TrimSpace(request.Name),
		Description: strings.TrimSpace(request.Description),
		Status:      strings.TrimSpace(request.Status),
	}
}

func DepartmentAPIToDepartmentEntity(request *coreAPIModel.Department) entity.Department {
	e := entity.Department{

		// UUID:           request.UUID,
		DepartmentName: request.DepartmentName,
		Status:         request.Status,
	}

	return e
}
func UpdateDepartmentAPIRequestToDepartmentEntity(request *coreAPIModel.UpdateDepartmentRequest) entity.Department {
	e := entity.Department{

		// UUID:           request.UUID,
		DepartmentName: request.DepartmentName,
		Status:         request.Status,
	}

	return e
}

func DocumentCategoryMasterAPIToDocumentCategoryMasterEntity(request *coreAPIModel.DocumentCategoryMaster) entity.DocumentCategoryMaster {
	e := entity.DocumentCategoryMaster{

		// UUID:         request.UUID,
		Level:        request.Level,
		CategoryName: request.CategoryName,
		Status:       request.Status,
	}

	return e
}
func UpdateDocumentCategoryMasterAPIRequestToDocumentCategoryMasterEntity(request *coreAPIModel.UpdateDocumentCategoryMasterRequest) entity.DocumentCategoryMaster {
	e := entity.DocumentCategoryMaster{

		// UUID:         request.UUID,
		Level:        request.Level,
		CategoryName: request.CategoryName,
		Status:       request.Status,
	}

	return e
}

func ManufacturingLineAPIToManufacturingLineEntity(request *coreAPIModel.ManufacturingLine) entity.ManufacturingLine {
	e := entity.ManufacturingLine{

		// UUID:   request.UUID,
		Name:   request.Name,
		Status: request.Status,
	}

	return e
}
func UpdateManufacturingLineAPIRequestToManufacturingLineEntity(request *coreAPIModel.UpdateManufacturingLineRequest) entity.ManufacturingLine {
	e := entity.ManufacturingLine{

		// UUID:   request.UUID,
		Name:   request.Name,
		Status: request.Status,
	}

	return e
}

func ProductAPIToProductEntity(request *coreAPIModel.Product) entity.Product {
	e := entity.Product{

		// UUID:               request.UUID,
		Plant:              entity.Plant{ID: request.PlantID},
		BuID:               request.BuID,
		ProductName:        request.ProductName,
		ProductSerialNo:    request.ProductSerialNo,
		PartNo:             request.PartNo,
		ProductDescription: request.ProductDescription,
		Status:             request.Status,
		BatchNo:            request.BatchNo,
	}

	return e
}
func UpdateProductAPIRequestToProductEntity(request *coreAPIModel.UpdateProductRequest) entity.Product {
	e := entity.Product{

		// UUID:               request.UUID,
		Plant:              entity.Plant{ID: request.PlantID},
		BuID:               request.BuID,
		ProductName:        request.ProductName,
		ProductSerialNo:    request.ProductSerialNo,
		PartNo:             request.PartNo,
		ProductDescription: request.ProductDescription,
		Status:             request.Status,
		BatchNo:            request.BatchNo,
	}

	return e
}

func DeviationRequestAPIToDeviationRequestEntity(request *coreAPIModel.DeviationRequest) entity.DeviationRequest {
	e := entity.DeviationRequest{

		UUID:                 request.UUID,
		DeviationRequestNo:   request.DeviationRequestNo,
		Type:                 request.Type,
		Description:          request.Description,
		Criticality:          request.Criticality,
		Plant:                entity.Plant{ID: request.PlantID},
		BuID:                 request.BuID,
		Product:              entity.Product{ID: request.ProductID},
		AffectedQuantity:     request.AffectedQuantity,
		SupplierName:         request.SupplierName,
		ValidityTill:         request.ValidityTill,
		AffectedProcess:      request.AffectedProcess,
		RequiredCondition:    request.RequiredCondition,
		ActualDeviation:      request.ActualDeviation,
		ReasonForRequest:     request.ReasonForRequest,
		PotentialImpact:      request.PotentialImpact,
		ReferenceComment:     request.ReferenceComment,
		IsRequestFeasible:    request.IsRequestFeasible,
		FeasibilityRemark:    request.FeasibilityRemark,
		RiskStatus:           request.RiskStatus,
		InvestigationRemark:  request.InvestigationRemark,
		CapaRemark:           request.CapaRemark,
		IsRequestApproved:    request.IsRequestApproved,
		ApprovalDetails:      request.ApprovalDetails,
		IsCapaEffective:      request.IsCapaEffective,
		EffectivenessRemarks: request.EffectivenessRemarks,
		Status:               request.Status,
		CreatedBy:            request.CreatedBy,
		UpdatedBy:            request.UpdatedBy,
	}

	return e
}
func UpdateDeviationRequestAPIRequestToDeviationRequestEntity(request *coreAPIModel.UpdateDeviationRequestRequest) entity.DeviationRequest {
	e := entity.DeviationRequest{

		UUID:                 request.UUID,
		DeviationRequestNo:   request.DeviationRequestNo,
		Type:                 request.Type,
		Description:          request.Description,
		Criticality:          request.Criticality,
		Plant:                entity.Plant{ID: request.PlantID},
		BuID:                 request.BuID,
		Product:              entity.Product{ID: request.ProductID},
		AffectedQuantity:     request.AffectedQuantity,
		SupplierName:         request.SupplierName,
		ValidityTill:         request.ValidityTill,
		AffectedProcess:      request.AffectedProcess,
		RequiredCondition:    request.RequiredCondition,
		ActualDeviation:      request.ActualDeviation,
		ReasonForRequest:     request.ReasonForRequest,
		PotentialImpact:      request.PotentialImpact,
		ReferenceComment:     request.ReferenceComment,
		IsRequestFeasible:    request.IsRequestFeasible,
		FeasibilityRemark:    request.FeasibilityRemark,
		RiskStatus:           request.RiskStatus,
		InvestigationRemark:  request.InvestigationRemark,
		CapaRemark:           request.CapaRemark,
		IsRequestApproved:    request.IsRequestApproved,
		ApprovalDetails:      request.ApprovalDetails,
		IsCapaEffective:      request.IsCapaEffective,
		EffectivenessRemarks: request.EffectivenessRemarks,
		Status:               request.Status,
		CreatedBy:            request.CreatedBy,
		UpdatedBy:            request.UpdatedBy,
	}

	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
