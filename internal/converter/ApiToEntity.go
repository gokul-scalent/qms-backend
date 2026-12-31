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

func BUAPIToBUEntity(request *coreAPIModel.CreateBURequest) entity.BusinessUnit {
	return entity.BusinessUnit{
		PlantUUID: strings.TrimSpace(request.PlantUUID),
		Code:      strings.TrimSpace(request.Code),
		Name:      strings.TrimSpace(request.Name),
		Status:    strings.TrimSpace(request.Status),
	}
}

func UpdateBUAPIToBUEntity(request *coreAPIModel.UpdateBURequest) entity.BusinessUnit {
	return entity.BusinessUnit{
		PlantUUID: strings.TrimSpace(request.PlantUUID),
		Code:      strings.TrimSpace(request.Code),
		Name:      strings.TrimSpace(request.Name),
		Status:    strings.TrimSpace(request.Status),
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
	return entity.ManufacturingLine{
		Plant:  entity.Plant{UUID: request.PlantUUID},
		BuUUID: request.BuUUID,
		Name:   request.Name,
		Status: request.Status,
	}
}

func UpdateManufacturingLineAPIRequestToManufacturingLineEntity(request *coreAPIModel.UpdateManufacturingLineRequest) entity.ManufacturingLine {
	return entity.ManufacturingLine{
		Plant:  entity.Plant{UUID: request.PlantUUID},
		BuUUID: request.BuUUID,
		Name:   request.Name,
		Status: request.Status,
	}
}

func ProductAPIToProductEntity(request *coreAPIModel.Product) entity.Product {
	return entity.Product{
		Plant:              entity.Plant{UUID: request.PlantUUID},
		BuUUID:             request.BuUUID,
		ProductName:        request.ProductName,
		ProductSerialNo:    request.ProductSerialNo,
		PartNo:             &request.PartNo,
		ProductDescription: request.ProductDescription,
		Status:             request.Status,
		BatchNo:            &request.BatchNo,
	}
}

func UpdateProductAPIRequestToProductEntity(request *coreAPIModel.UpdateProductRequest) entity.Product {
	return entity.Product{
		Plant:              entity.Plant{UUID: request.PlantUUID},
		BuUUID:             request.BuUUID,
		ProductName:        request.ProductName,
		ProductSerialNo:    request.ProductSerialNo,
		PartNo:             request.PartNo,
		ProductDescription: request.ProductDescription,
		Status:             request.Status,
		BatchNo:            request.BatchNo,
	}
}

func GaugeMasterAPIToGaugeMasterEntity(request *coreAPIModel.GaugeMaster) entity.GaugeMaster {
	e := entity.GaugeMaster{

		GaugeID:                    request.GaugeID, // needs to create dynamic gaugeID
		GuageDesc:                  request.GuageDesc,
		Plant:                      entity.Plant{ID: request.PlantID},
		BuID:                       request.BuID,
		GaugeType:                  request.GaugeType,
		GoNogo:                     request.GoNogo,
		GaugeLocation:              request.GaugeLocation,
		Make:                       request.Make,
		Model:                      request.Model,
		SrNo:                       request.SrNo,
		Sandards:                   request.Sandards,
		Range:                      request.Range,
		LC:                         request.LC,
		DeptID:                     request.DeptID,
		PaymentConditions:          request.PaymentConditions,
		RegistrationDate:           request.RegistrationDate,
		GaugeStatus:                request.GaugeStatus,
		Remark:                     request.Remark,
		CalibrationFrequencyMonths: request.CalibrationFrequencyMonths,
		LastCalibrationDate:        request.LastCalibrationDate,
		NextCalibrationDate:        request.NextCalibrationDate,
		MaintenanceRequired:        request.MaintenanceRequired,
		NewlyPurchased:             request.NewlyPurchased,
		PurchaseRemark:             request.PurchaseRemark,
		GaugeMaintenancePlan:       GaugeMaintenancePlanAPIToGaugeMaintenancePlanEntity(request.GaugeMaintenancePlan),
		CreatedBy:                  0,
		UpdatedBy:                  0,
	}

	return e
}
func UpdateGaugeMasterAPIRequestToGaugeMasterEntity(request *coreAPIModel.UpdateGaugeMasterRequest) entity.GaugeMaster {
	e := entity.GaugeMaster{

		GuageDesc:                  request.GuageDesc,
		Plant:                      entity.Plant{ID: request.PlantID},
		BuID:                       request.BuID,
		GaugeType:                  request.GaugeType,
		GoNogo:                     request.GoNogo,
		GaugeLocation:              request.GaugeLocation,
		Make:                       request.Make,
		Model:                      request.Model,
		SrNo:                       request.SrNo,
		Sandards:                   request.Sandards,
		Range:                      request.Range,
		LC:                         request.LC,
		DeptID:                     request.DeptID,
		PaymentConditions:          request.PaymentConditions,
		RegistrationDate:           request.RegistrationDate,
		GaugeStatus:                request.GaugeStatus,
		Remark:                     request.Remark,
		CalibrationFrequencyMonths: request.CalibrationFrequencyMonths,
		LastCalibrationDate:        request.LastCalibrationDate,
		NextCalibrationDate:        request.NextCalibrationDate,
		MaintenanceRequired:        request.MaintenanceRequired,
		NewlyPurchased:             request.NewlyPurchased,
		PurchaseRemark:             request.PurchaseRemark,
		UpdatedBy:                  request.UpdatedBy,
		GaugeMaintenancePlan:       GaugeMaintenancePlanAPIToGaugeMaintenancePlanEntity(request.GaugeMaintenancePlan),
	}

	return e
}

func GaugeMaintenancePlanAPIToGaugeMaintenancePlanEntity(gaugeMaintenancePlans []coreAPIModel.GaugeMaintenancePlan) []entity.GaugeMaintenancePlan {
	var entities []entity.GaugeMaintenancePlan
	for _, gaugeMaintenancePlan := range gaugeMaintenancePlans {
		e := entity.GaugeMaintenancePlan{

			Frequency:           gaugeMaintenancePlan.Frequency,
			ByInternal:          gaugeMaintenancePlan.ByInternal,
			ByExternal:          gaugeMaintenancePlan.ByExternal,
			ChecksheetPath:      gaugeMaintenancePlan.ChecksheetPath,
			Remark:              gaugeMaintenancePlan.Remark,
			LastMaintenanceDate: gaugeMaintenancePlan.LastMaintenanceDate,
		}
		entities = append(entities, e)
	}

	return entities
}
func UpdateGaugeMaintenancePlanAPIRequestToGaugeMaintenancePlanEntity(request *coreAPIModel.UpdateGaugeMaintenancePlanRequest) entity.GaugeMaintenancePlan {
	e := entity.GaugeMaintenancePlan{

		GaugeID:             request.GaugeID,
		Frequency:           request.Frequency,
		ByInternal:          request.ByInternal,
		ByExternal:          request.ByExternal,
		ChecksheetPath:      request.ChecksheetPath,
		Remark:              request.Remark,
		LastMaintenanceDate: request.LastMaintenanceDate,
		CreatedBy:           request.CreatedBy,
	}

	return e
}

func PpapLevelDocumentAPIToPpapLevelDocumentEntity(request *coreAPIModel.PpapLevelDocument) entity.PpapLevelDocument {

	isMandatory := true

	if request.IsMandatory != nil {
		isMandatory = *request.IsMandatory
	}

	return entity.PpapLevelDocument{
		DocumentName: request.DocumentName,
		Level:        request.Level,
		IsMandatory:  isMandatory,
		Status:       request.Status,
	}
}

func UpdatePpapLevelDocumentAPIRequestToPpapLevelDocumentEntity(request *coreAPIModel.UpdatePpapLevelDocumentRequest) entity.PpapLevelDocument {
	ppapLevelDocument := entity.PpapLevelDocument{
		DocumentName: request.DocumentName,
		Level:        request.Level,
		Status:       request.Status,
	}

	if request.IsMandatory != nil {
		ppapLevelDocument.IsMandatory = *request.IsMandatory
		ppapLevelDocument.IsMandatorySet = true
	}

	return ppapLevelDocument
}

func ModuleAPIToModuleEntity(request *coreAPIModel.Module) entity.Module {
	e := entity.Module{

		UUID:       request.UUID,
		ModuleName: request.ModuleName,
		Status:     request.Status,
		CreatedBy:  request.CreatedBy,
		UpdatedBy:  request.UpdatedBy,
	}

	return e
}
func UpdateModuleAPIRequestToModuleEntity(request *coreAPIModel.UpdateModuleRequest) entity.Module {
	e := entity.Module{

		UUID:       request.UUID,
		ModuleName: request.ModuleName,
		Status:     request.Status,
		CreatedBy:  request.CreatedBy,
		UpdatedBy:  request.UpdatedBy,
	}

	return e
}

func FunctionalityAPIToFunctionalityEntity(request *coreAPIModel.Functionality) entity.Functionality {
	e := entity.Functionality{

		UUID:              request.UUID,
		FunctionalityName: request.FunctionalityName,
		Module:            entity.Module{ID: request.ModuleID},
		ApiEndpoint:       request.ApiEndpoint,
		ApiMethod:         request.ApiMethod,
		Status:            request.Status,
		CreatedBy:         request.CreatedBy,
		UpdatedBy:         request.UpdatedBy,
	}

	return e
}
func UpdateFunctionalityAPIRequestToFunctionalityEntity(request *coreAPIModel.UpdateFunctionalityRequest) entity.Functionality {
	e := entity.Functionality{

		UUID:              request.UUID,
		FunctionalityName: request.FunctionalityName,
		Module:            entity.Module{ID: request.ModuleID},
		ApiEndpoint:       request.ApiEndpoint,
		ApiMethod:         request.ApiMethod,
		Status:            request.Status,
		CreatedBy:         request.CreatedBy,
		UpdatedBy:         request.UpdatedBy,
	}

	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
