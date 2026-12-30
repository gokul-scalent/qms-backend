package converter

import (
	"encoding/base64"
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
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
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
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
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
		PartNo:             e.PartNo,
		ProductDescription: e.ProductDescription,
		Status:             e.Status,
		BatchNo:            e.BatchNo,
	}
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

// DeviationRequestEntityToDeviationRequestAPIModelResponseWithAttachments is used by the
// single-record GET. It always sets Attachments to a non-nil slice so an empty result is
// serialized as []. The list path keeps using the converter above, which leaves it nil.
func DeviationRequestEntityToDeviationRequestAPIModelResponseWithAttachments(e entity.DeviationRequest) coreAPIModel.DeviationRequestResponse {
	resp := DeviationRequestEntityToDeviationRequestAPIModelResponse(e)
	attachments := make([]coreAPIModel.DeviationRequestAttachmentResponse, 0, len(e.Attachments))
	for _, a := range e.Attachments {
		attachments = append(attachments, DeviationAttachmentEntityToDeviationRequestAttachmentAPIModelResponse(a))
	}
	resp.Attachments = &attachments
	return resp
}

// DeviationAttachmentEntityToDeviationRequestAttachmentAPIModelResponse maps an attachment with
// its downloaded content to the inline response. FilePath is never mapped.
func DeviationAttachmentEntityToDeviationRequestAttachmentAPIModelResponse(a entity.DeviationAttachment) coreAPIModel.DeviationRequestAttachmentResponse {
	resp := coreAPIModel.DeviationRequestAttachmentResponse{
		UUID:           a.UUID,
		AttachmentType: a.AttachmentType,
		FileName:       a.FileName,
		ContentType:    a.ContentType,
		FileData:       "data:" + a.ContentType + ";base64," + base64.StdEncoding.EncodeToString(a.Data),
	}
	if a.DeviationActionPlan.ID != 0 {
		id := a.DeviationActionPlan.ID
		resp.DeviationActionPlanID = &id
	}
	return resp
}

func DeviationAttachmentEntityToDeviationAttachmentAPIModelResponse(e entity.DeviationAttachment) coreAPIModel.DeviationAttachmentResponse {
	list := coreAPIModel.DeviationAttachmentResponse{

		ID:                    e.ID,
		UUID:                  e.UUID,
		DeviationRequestID:    e.DeviationRequest.ID,
		DeviationActionPlanID: e.DeviationActionPlan.ID,
		AttachmentType:        e.AttachmentType,
		FilePath:              e.FilePath,
		CreatedBy:             e.CreatedBy,
		UpdatedBy:             e.UpdatedBy,
	}
	return list
}

func DeviationActionPlanEntityToDeviationActionPlanAPIModelResponse(e entity.DeviationActionPlan) coreAPIModel.DeviationActionPlanResponse {
	list := coreAPIModel.DeviationActionPlanResponse{

		ID:                 e.ID,
		UUID:               e.UUID,
		DeviationRequestID: e.DeviationRequest.ID,
		PlanType:           e.PlanType,
		RootCause:          e.RootCause,
		ActionPlan:         e.ActionPlan,
		TargetDate:         e.TargetDate,
		ImplementationDate: e.ImplementationDate,
		Remark:             e.Remark,
		Status:             e.Status,
		ResponsibleUser:    e.ResponsibleUser,
		CreatedBy:          e.CreatedBy,
	}
	return list
}

func DeviationCftMemberEntityToDeviationCftMemberAPIModelResponse(e entity.DeviationCftMember) coreAPIModel.DeviationCftMemberResponse {
	list := coreAPIModel.DeviationCftMemberResponse{

		ID:                   e.ID,
		DeviationRequestID:   e.DeviationRequest.ID,
		DepartmentID:         e.Department.ID,
		UserID:               e.User.ID,
		IsRequestFeasible:    e.IsRequestFeasible,
		FeasibilityRemark:    e.FeasibilityRemark,
		RiskStatus:           e.RiskStatus,
		IsValIDationRequired: e.IsValIDationRequired,
		ValIDationRemark:     e.ValIDationRemark,
	}
	return list
}

func DeviationWorkflowStepEntityToDeviationWorkflowStepAPIModelResponse(e entity.DeviationWorkflowStep) coreAPIModel.DeviationWorkflowStepResponse {
	list := coreAPIModel.DeviationWorkflowStepResponse{

		ID:                 e.ID,
		DeviationRequestID: e.DeviationRequest.ID,
		StepName:           e.StepName,
		SequenceNo:         e.SequenceNo,
		Status:             e.Status,
		StartedAt:          e.StartedAt,
		CompletedAt:        e.CompletedAt,
	}
	return list
}

func DeviationWorkflowStepsUserEntityToDeviationWorkflowStepsUserAPIModelResponse(e entity.DeviationWorkflowStepsUser) coreAPIModel.DeviationWorkflowStepsUserResponse {
	list := coreAPIModel.DeviationWorkflowStepsUserResponse{

		ID:                       e.ID,
		DeviationWorkflowStepsID: e.DeviationWorkflowSteps.ID,
		AssignedUserID:           e.AssignedUserID,
		Status:                   e.Status,
		AssignedAt:               e.AssignedAt,
		CompletedAt:              e.CompletedAt,
	}
	return list
}

func DeviationRequestsLogEntityToDeviationRequestsLogAPIModelResponse(e entity.DeviationRequestsLog) coreAPIModel.DeviationRequestsLogResponse {
	list := coreAPIModel.DeviationRequestsLogResponse{

		ID:                       e.ID,
		DeviationRequestID:       e.DeviationRequest.ID,
		DeviationWorkflowStepsID: e.DeviationWorkflowSteps.ID,
		DeviationRequestNo:       e.DeviationRequestNo,
		DeviationType:            e.DeviationType,
		DeviationDescription:     e.DeviationDescription,
		Criticality:              e.Criticality,
		PlantID:                  e.Plant.ID,
		BuID:                     e.BuID,
		ProductID:                e.Product.ID,
		ItemCode:                 e.ItemCode,
		BatchNo:                  e.BatchNo,
		AffectedQuantity:         e.AffectedQuantity,
		SupplierName:             e.SupplierName,
		ValIDityTill:             e.ValIDityTill,
		AffectedProcess:          e.AffectedProcess,
		RequiredCondition:        e.RequiredCondition,
		ActualDeviation:          e.ActualDeviation,
		ReasonForRequest:         e.ReasonForRequest,
		PotentialImpact:          e.PotentialImpact,
		ReferenceComment:         e.ReferenceComment,
		IsRequestFeasible:        e.IsRequestFeasible,
		FeasibilityRemark:        e.FeasibilityRemark,
		RiskStatus:               e.RiskStatus,
		InvestigationRemark:      e.InvestigationRemark,
		CapaRemark:               e.CapaRemark,
		IsRequestApproved:        e.IsRequestApproved,
		ApprovalDetails:          e.ApprovalDetails,
		IsCapaEffective:          e.IsCapaEffective,
		EffectivenessRemarks:     e.EffectivenessRemarks,
		Status:                   e.Status,
		CreatedBy:                e.CreatedBy,
		UpdatedBy:                e.UpdatedBy,
	}
	return list
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
