package converter

import (
	"strings"
	"time"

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

func CountryAPIToCountryEntity(request *coreAPIModel.Country) entity.Country {
	e := entity.Country{

		Name:   request.Name,
		Status: request.Status,
	}

	return e
}
func UpdateCountryAPIRequestToCountryEntity(request *coreAPIModel.UpdateCountryRequest) entity.Country {
	e := entity.Country{

		Name:   request.Name,
		Status: request.Status,
	}

	return e
}

func StateAPIToStateEntity(request *coreAPIModel.State) entity.State {
	e := entity.State{

		// CountryID: request.CountryID,
		Name:   request.Name,
		Status: request.Status,
	}

	return e
}
func UpdateStateAPIRequestToStateEntity(request *coreAPIModel.UpdateStateRequest) entity.State {
	e := entity.State{

		// CountryID: request.CountryID,
		Name:   request.Name,
		Status: request.Status,
	}

	return e
}

func CityAPIToCityEntity(request *coreAPIModel.City) entity.City {
	e := entity.City{

		State:  entity.State{ID: request.StateID},
		Name:   request.Name,
		Status: request.Status,
	}

	return e
}
func UpdateCityAPIRequestToCityEntity(request *coreAPIModel.UpdateCityRequest) entity.City {
	e := entity.City{

		State:  entity.State{ID: request.StateID},
		Name:   request.Name,
		Status: request.Status,
	}

	return e
}

func DeviationRequestAPIToDeviationRequestEntity(request *coreAPIModel.DeviationRequest) entity.DeviationRequest {
	e := entity.DeviationRequest{

		Type:              request.Type,
		Description:       request.Description,
		Criticality:       request.Criticality,
		Plant:             entity.Plant{UUID: request.PlantUUID},
		Product:           entity.Product{UUID: request.ProductUUID},
		PlantUUID:         request.PlantUUID,
		BuUUID:            request.BuUUID,
		ProductUUID:       request.ProductUUID,
		PartNo:            request.PartNo,
		SerialNo:          request.SerialNo,
		AffectedQuantity:  request.AffectedQuantity,
		SupplierName:      request.SupplierName,
		ValidityTill:      request.ValidityTill,
		AffectedProcess:   request.AffectedProcess,
		RequiredCondition: request.RequiredCondition,
		ActualDeviation:   request.ActualDeviation,
		ReasonForRequest:  request.ReasonForRequest,
		PotentialImpact:   request.PotentialImpact,
		ReferenceComment:  request.ReferenceComment,
		Status:            request.Status,
	}

	return e
}
func UpdateDeviationRequestAPIRequestToDeviationRequestEntity(request *coreAPIModel.UpdateDeviationRequestRequest) entity.DeviationRequest {
	e := entity.DeviationRequest{
		Type:                 derefString(request.Type),
		Description:          derefString(request.Description),
		Criticality:          derefString(request.Criticality),
		PlantUUID:            derefString(request.PlantUUID),
		BuUUID:               derefString(request.BuUUID),
		ProductUUID:          derefString(request.ProductUUID),
		AffectedQuantity:     derefString(request.AffectedQuantity),
		SupplierName:         request.SupplierName,
		ValidityTill:         request.ValidityTill,
		AffectedProcess:      request.AffectedProcess,
		RequiredCondition:    derefString(request.RequiredCondition),
		ActualDeviation:      derefString(request.ActualDeviation),
		ReasonForRequest:     derefString(request.ReasonForRequest),
		PotentialImpact:      derefString(request.PotentialImpact),
		ReferenceComment:     derefString(request.ReferenceComment),
		IsRequestApproved:    derefString(request.IsRequestApproved),
		ApprovalDetails:      derefString(request.ApprovalDetails),
		IsCapaEffective:      derefString(request.IsCapaEffective),
		EffectivenessRemarks: derefString(request.EffectivenessRemarks),
		Status:               derefString(request.Status),
	}

	return e
}

// derefInt returns the pointed-to value, or 0 for nil.
func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func DeviationAttachmentAPIToDeviationAttachmentEntity(request *coreAPIModel.DeviationAttachment) entity.DeviationAttachment {
	e := entity.DeviationAttachment{

		UUID:                request.UUID,
		DeviationRequest:    entity.DeviationRequest{ID: request.DeviationRequestID},
		DeviationActionPlan: entity.DeviationActionPlan{ID: request.DeviationActionPlanID},
		AttachmentType:      request.AttachmentType,
		FilePath:            request.FilePath,
		CreatedBy:           request.CreatedBy,
		UpdatedBy:           request.UpdatedBy,
	}

	return e
}
func UpdateDeviationAttachmentAPIRequestToDeviationAttachmentEntity(request *coreAPIModel.UpdateDeviationAttachmentRequest) entity.DeviationAttachment {
	e := entity.DeviationAttachment{

		UUID:                request.UUID,
		DeviationRequest:    entity.DeviationRequest{ID: request.DeviationRequestID},
		DeviationActionPlan: entity.DeviationActionPlan{ID: request.DeviationActionPlanID},
		AttachmentType:      request.AttachmentType,
		FilePath:            request.FilePath,
		CreatedBy:           request.CreatedBy,
		UpdatedBy:           request.UpdatedBy,
	}

	return e
}

func DeviationActionPlanAPIToDeviationActionPlanEntity(request *coreAPIModel.DeviationActionPlan) entity.DeviationActionPlan {
	e := entity.DeviationActionPlan{

		UUID:               request.UUID,
		DeviationRequest:   entity.DeviationRequest{ID: request.DeviationRequestID},
		PlanType:           request.PlanType,
		RootCause:          request.RootCause,
		ActionPlan:         request.ActionPlan,
		TargetDate:         request.TargetDate,
		ImplementationDate: request.ImplementationDate,
		Remark:             request.Remark,
		Status:             request.Status,
		ResponsibleUser:    request.ResponsibleUser,
		CreatedBy:          request.CreatedBy,
	}

	return e
}
func UpdateDeviationActionPlanAPIRequestToDeviationActionPlanEntity(request *coreAPIModel.UpdateDeviationActionPlanRequest) entity.DeviationActionPlan {
	e := entity.DeviationActionPlan{

		UUID:               request.UUID,
		DeviationRequest:   entity.DeviationRequest{ID: request.DeviationRequestID},
		PlanType:           request.PlanType,
		RootCause:          request.RootCause,
		ActionPlan:         request.ActionPlan,
		TargetDate:         request.TargetDate,
		ImplementationDate: request.ImplementationDate,
		Remark:             request.Remark,
		Status:             request.Status,
		ResponsibleUser:    request.ResponsibleUser,
		CreatedBy:          request.CreatedBy,
	}

	return e
}

func DeviationCftMemberAPIToDeviationCftMemberEntity(request *coreAPIModel.DeviationCftMember) entity.DeviationCftMember {
	e := entity.DeviationCftMember{

		DeviationRequest:     entity.DeviationRequest{ID: request.DeviationRequestID},
		Department:           entity.Department{ID: request.DepartmentID},
		User:                 entity.User{ID: request.UserID},
		IsRequestFeasible:    request.IsRequestFeasible,
		FeasibilityRemark:    request.FeasibilityRemark,
		RiskStatus:           request.RiskStatus,
		IsValIDationRequired: request.IsValIDationRequired,
		ValIDationRemark:     request.ValIDationRemark,
	}

	return e
}
func UpdateDeviationCftMemberAPIRequestToDeviationCftMemberEntity(request *coreAPIModel.UpdateDeviationCftMemberRequest) entity.DeviationCftMember {
	e := entity.DeviationCftMember{

		DeviationRequest:     entity.DeviationRequest{ID: request.DeviationRequestID},
		Department:           entity.Department{ID: request.DepartmentID},
		User:                 entity.User{ID: request.UserID},
		IsRequestFeasible:    request.IsRequestFeasible,
		FeasibilityRemark:    request.FeasibilityRemark,
		RiskStatus:           request.RiskStatus,
		IsValIDationRequired: request.IsValIDationRequired,
		ValIDationRemark:     request.ValIDationRemark,
	}

	return e
}

func DeviationWorkflowStepAPIToDeviationWorkflowStepEntity(request *coreAPIModel.DeviationWorkflowStep) entity.DeviationWorkflowStep {
	e := entity.DeviationWorkflowStep{

		DeviationRequest: entity.DeviationRequest{ID: request.DeviationRequestID},
		StepName:         request.StepName,
		SequenceNo:       request.SequenceNo,
		Status:           request.Status,
		StartedAt:        request.StartedAt,
		CompletedAt:      request.CompletedAt,
	}

	return e
}
func UpdateDeviationWorkflowStepAPIRequestToDeviationWorkflowStepEntity(request *coreAPIModel.UpdateDeviationWorkflowStepRequest) entity.DeviationWorkflowStep {
	e := entity.DeviationWorkflowStep{

		DeviationRequest: entity.DeviationRequest{ID: request.DeviationRequestID},
		StepName:         request.StepName,
		SequenceNo:       request.SequenceNo,
		Status:           request.Status,
		StartedAt:        request.StartedAt,
		CompletedAt:      request.CompletedAt,
	}

	return e
}

func DeviationWorkflowStepsUserAPIToDeviationWorkflowStepsUserEntity(request *coreAPIModel.DeviationWorkflowStepsUser) entity.DeviationWorkflowStepsUser {
	e := entity.DeviationWorkflowStepsUser{

		DeviationWorkflowSteps: entity.DeviationWorkflowStep{ID: request.DeviationWorkflowStepsID},
		AssignedUserID:         request.AssignedUserID,
		Status:                 request.Status,
		AssignedAt:             request.AssignedAt,
		CompletedAt:            request.CompletedAt,
	}

	return e
}
func UpdateDeviationWorkflowStepsUserAPIRequestToDeviationWorkflowStepsUserEntity(request *coreAPIModel.UpdateDeviationWorkflowStepsUserRequest) entity.DeviationWorkflowStepsUser {
	e := entity.DeviationWorkflowStepsUser{

		DeviationWorkflowSteps: entity.DeviationWorkflowStep{ID: request.DeviationWorkflowStepsID},
		AssignedUserID:         request.AssignedUserID,
		Status:                 request.Status,
		AssignedAt:             request.AssignedAt,
		CompletedAt:            request.CompletedAt,
	}

	return e
}

func DeviationRequestsLogAPIToDeviationRequestsLogEntity(request *coreAPIModel.DeviationRequestsLog) entity.DeviationRequestsLog {
	e := entity.DeviationRequestsLog{

		DeviationRequest:       entity.DeviationRequest{ID: request.DeviationRequestID},
		DeviationWorkflowSteps: entity.DeviationWorkflowStep{ID: request.DeviationWorkflowStepsID},
		DeviationRequestNo:     request.DeviationRequestNo,
		DeviationType:          request.DeviationType,
		DeviationDescription:   request.DeviationDescription,
		Criticality:            request.Criticality,
		Plant:                  entity.Plant{ID: request.PlantID},
		BuID:                   request.BuID,
		Product:                entity.Product{ID: request.ProductID},
		ItemCode:               request.ItemCode,
		BatchNo:                request.BatchNo,
		AffectedQuantity:       request.AffectedQuantity,
		SupplierName:           request.SupplierName,
		ValIDityTill:           request.ValIDityTill,
		AffectedProcess:        request.AffectedProcess,
		RequiredCondition:      request.RequiredCondition,
		ActualDeviation:        request.ActualDeviation,
		ReasonForRequest:       request.ReasonForRequest,
		PotentialImpact:        request.PotentialImpact,
		ReferenceComment:       request.ReferenceComment,
		IsRequestFeasible:      request.IsRequestFeasible,
		FeasibilityRemark:      request.FeasibilityRemark,
		RiskStatus:             request.RiskStatus,
		InvestigationRemark:    request.InvestigationRemark,
		CapaRemark:             request.CapaRemark,
		IsRequestApproved:      request.IsRequestApproved,
		ApprovalDetails:        request.ApprovalDetails,
		IsCapaEffective:        request.IsCapaEffective,
		EffectivenessRemarks:   request.EffectivenessRemarks,
		Status:                 request.Status,
		CreatedBy:              request.CreatedBy,
		UpdatedBy:              request.UpdatedBy,
	}

	return e
}
func UpdateDeviationRequestsLogAPIRequestToDeviationRequestsLogEntity(request *coreAPIModel.UpdateDeviationRequestsLogRequest) entity.DeviationRequestsLog {
	e := entity.DeviationRequestsLog{

		DeviationRequest:       entity.DeviationRequest{ID: request.DeviationRequestID},
		DeviationWorkflowSteps: entity.DeviationWorkflowStep{ID: request.DeviationWorkflowStepsID},
		DeviationRequestNo:     request.DeviationRequestNo,
		DeviationType:          request.DeviationType,
		DeviationDescription:   request.DeviationDescription,
		Criticality:            request.Criticality,
		Plant:                  entity.Plant{ID: request.PlantID},
		BuID:                   request.BuID,
		Product:                entity.Product{ID: request.ProductID},
		ItemCode:               request.ItemCode,
		BatchNo:                request.BatchNo,
		AffectedQuantity:       request.AffectedQuantity,
		SupplierName:           request.SupplierName,
		ValIDityTill:           request.ValIDityTill,
		AffectedProcess:        request.AffectedProcess,
		RequiredCondition:      request.RequiredCondition,
		ActualDeviation:        request.ActualDeviation,
		ReasonForRequest:       request.ReasonForRequest,
		PotentialImpact:        request.PotentialImpact,
		ReferenceComment:       request.ReferenceComment,
		IsRequestFeasible:      request.IsRequestFeasible,
		FeasibilityRemark:      request.FeasibilityRemark,
		RiskStatus:             request.RiskStatus,
		InvestigationRemark:    request.InvestigationRemark,
		CapaRemark:             request.CapaRemark,
		IsRequestApproved:      request.IsRequestApproved,
		ApprovalDetails:        request.ApprovalDetails,
		IsCapaEffective:        request.IsCapaEffective,
		EffectivenessRemarks:   request.EffectivenessRemarks,
		Status:                 request.Status,
		CreatedBy:              request.CreatedBy,
		UpdatedBy:              request.UpdatedBy,
	}

	return e
}

// apiDateLayout is the date format of workflow request fields.
const apiDateLayout = "2006-01-02"

// parseAPIDate parses a "2006-01-02" request date. The result is midnight UTC.
func parseAPIDate(s string) (time.Time, error) {
	return time.Parse(apiDateLayout, strings.TrimSpace(s))
}

// parseOptionalAPIDate parses a date that may be absent (nil stays nil).
func parseOptionalAPIDate(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	t, err := parseAPIDate(*s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// trimOptional trims a sent string; nil stays nil.
func trimOptional(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

// CftAssessmentAPIToCftAssessmentEntity maps the assessment body to the domain type.
func CftAssessmentAPIToCftAssessmentEntity(request *coreAPIModel.CftAssessmentRequest) entity.CftAssessment {
	return entity.CftAssessment{
		IsRequestFeasible:    trimOptional(request.IsRequestFeasible),
		FeasibilityRemark:    trimOptional(request.FeasibilityRemark),
		RiskStatus:           trimOptional(request.RiskStatus),
		IsValidationRequired: trimOptional(request.IsValidationRequired),
		ValidationRemark:     trimOptional(request.ValidationRemark),
	}
}

// ActionPlanAPIToActionPlanInputEntity maps a new action plan body to the domain type.
// A date that does not match 2006-01-02 returns an error.
func ActionPlanAPIToActionPlanInputEntity(request *coreAPIModel.ActionPlanRequest) (entity.ActionPlanInput, error) {
	target, err := parseAPIDate(request.TargetDate)
	if err != nil {
		return entity.ActionPlanInput{}, err
	}
	impl, err := parseOptionalAPIDate(request.ImplementationDate)
	if err != nil {
		return entity.ActionPlanInput{}, err
	}
	e := entity.ActionPlanInput{
		PlanType:                  strings.TrimSpace(request.PlanType),
		RootCause:                 strings.TrimSpace(request.RootCause),
		ActionPlan:                strings.TrimSpace(request.ActionPlan),
		ResponsibleUserUUID:       strings.TrimSpace(request.ResponsibleUserUUID),
		ResponsibleDepartmentUUID: strings.TrimSpace(request.ResponsibleDepartmentUUID),
		TargetDate:                target,
		ImplementationDate:        impl,
		Status:                    derefString(request.Status),
		Remark:                    derefString(request.Remark),
	}
	return e, nil
}

// ActionPlanPatchAPIToActionPlanPatchEntity maps a partial action plan body to the domain type.
// A date that does not match 2006-01-02 returns an error.
func ActionPlanPatchAPIToActionPlanPatchEntity(request *coreAPIModel.ActionPlanPatchRequest) (entity.ActionPlanPatch, error) {
	target, err := parseOptionalAPIDate(request.TargetDate)
	if err != nil {
		return entity.ActionPlanPatch{}, err
	}
	impl, err := parseOptionalAPIDate(request.ImplementationDate)
	if err != nil {
		return entity.ActionPlanPatch{}, err
	}
	return entity.ActionPlanPatch{
		RootCause:                 trimOptional(request.RootCause),
		ActionPlan:                trimOptional(request.ActionPlan),
		ResponsibleUserUUID:       trimOptional(request.ResponsibleUserUUID),
		ResponsibleDepartmentUUID: trimOptional(request.ResponsibleDepartmentUUID),
		TargetDate:                target,
		ImplementationDate:        impl,
		Status:                    trimOptional(request.Status),
		Remark:                    trimOptional(request.Remark),
	}, nil
}

// CapaImplementationAPIToCapaImplementationEntity maps the CAPA implementation body to the
// domain type. A date that does not match 2006-01-02 returns an error.
func CapaImplementationAPIToCapaImplementationEntity(request *coreAPIModel.CapaImplementationRequest) (entity.CapaImplementation, error) {
	out := entity.CapaImplementation{}
	for i := range request.PlanUpdates {
		u := &request.PlanUpdates[i]
		impl, err := parseOptionalAPIDate(u.ImplementationDate)
		if err != nil {
			return entity.CapaImplementation{}, err
		}
		out.PlanUpdates = append(out.PlanUpdates, entity.PlanImplementationUpdate{
			PlanUUID:           strings.TrimSpace(u.PlanUUID),
			ImplementationDate: impl,
			Remark:             trimOptional(u.Remark),
			Status:             trimOptional(u.Status),
		})
	}
	for i := range request.ImplementationPlans {
		plan, err := ActionPlanAPIToActionPlanInputEntity(&request.ImplementationPlans[i])
		if err != nil {
			return entity.CapaImplementation{}, err
		}
		out.ImplementationPlans = append(out.ImplementationPlans, plan)
	}
	return out, nil
}

// EffectivenessAPIToEffectivenessDecisionEntity maps the effectiveness body to the domain type.
func EffectivenessAPIToEffectivenessDecisionEntity(request *coreAPIModel.EffectivenessRequest) entity.EffectivenessDecision {
	return entity.EffectivenessDecision{
		IsCapaEffective: strings.TrimSpace(request.IsCapaEffective),
		Remark:          strings.TrimSpace(request.Remark),
	}
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// ApprovalAPIToApprovalDecisionEntity maps the approval body to the domain type.
func ApprovalAPIToApprovalDecisionEntity(request *coreAPIModel.ApprovalRequest) entity.ApprovalDecision {
	return entity.ApprovalDecision{
		IsRequestApproved: strings.TrimSpace(request.IsRequestApproved),
		Remark:            strings.TrimSpace(request.Remark),
	}
}
