package converter

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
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

func CountryEntityToCountryAPIModelResponse(e entity.Country) coreAPIModel.CountryResponse {
	list := coreAPIModel.CountryResponse{

		ID:     e.ID,
		Name:   e.Name,
		Status: e.Status,
	}
	return list
}

func StateEntityToStateAPIModelResponse(e entity.State) coreAPIModel.StateResponse {
	list := coreAPIModel.StateResponse{

		ID:     e.ID,
		Name:   e.Name,
		Status: e.Status,
		CountryResponse: coreAPIModel.CountryResponse{
			ID:     e.Country.ID,
			Name:   e.Country.Name,
			Status: e.Country.Status,
		},
	}
	return list
}

func CityEntityToCityAPIModelResponse(e entity.City) coreAPIModel.CityResponse {
	list := coreAPIModel.CityResponse{

		ID:     e.ID,
		Name:   e.Name,
		Status: e.Status,
		StateResponse: coreAPIModel.StateResponse{
			ID:     e.State.ID,
			Name:   e.State.Name,
			Status: e.State.Status,
		},
	}
	return list
}

func DeviationRequestEntityToDeviationRequestAPIModelResponse(e entity.DeviationRequest) coreAPIModel.DeviationRequestResponse {
	list := coreAPIModel.DeviationRequestResponse{

		ID:                   e.ID,
		UUID:                 e.UUID,
		DeviationRequestNo:   DeviationRequestNoForAPI(e.DeviationRequestNo),
		Type:                 e.Type,
		Description:          e.Description,
		Criticality:          e.Criticality,
		PlantID:              e.Plant.ID,
		BuID:                 e.BuID,
		ProductID:            e.Product.ID,
		AffectedQuantity:     e.AffectedQuantity,
		SupplierName:         derefString(e.SupplierName),
		ValidityTill:         derefTime(e.ValidityTill),
		AffectedProcess:      derefString(e.AffectedProcess),
		RequiredCondition:    e.RequiredCondition,
		ActualDeviation:      e.ActualDeviation,
		ReasonForRequest:     e.ReasonForRequest,
		PotentialImpact:      e.PotentialImpact,
		ReferenceComment:     e.ReferenceComment,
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

// deviationAttachmentDownloadPathFormat is the relative download route of an attachment.
const deviationAttachmentDownloadPathFormat = "/qms-core/deviation-request/%s/attachments/%s"

// deviationTimestamp formats an event time as {date, time} in IST. Nil or zero gives empty strings.
func deviationTimestamp(t *time.Time) coreAPIModel.DeviationTimestamp {
	if t == nil {
		return coreAPIModel.DeviationTimestamp{}
	}
	return coreAPIModel.DeviationTimestamp{Date: utils.FormatDateIST(*t), Time: utils.FormatTimeIST(*t)}
}

func deviationTimestampValue(t time.Time) coreAPIModel.DeviationTimestamp {
	return deviationTimestamp(&t)
}

func deviationAttachmentItems(requestUUID string, views []entity.DeviationAttachmentView, types ...string) []coreAPIModel.DeviationAttachmentItem {
	items := make([]coreAPIModel.DeviationAttachmentItem, 0, len(views))
	for _, v := range views {
		match := false
		for _, t := range types {
			if v.AttachmentType == t {
				match = true
				break
			}
		}
		if !match {
			continue
		}
		items = append(items, coreAPIModel.DeviationAttachmentItem{
			UUID:         v.UUID,
			Category:     v.AttachmentType,
			UploadedBy:   v.UploaderName,
			UploadedAt:   deviationTimestampValue(v.CreatedAt),
			DownloadPath: fmt.Sprintf(deviationAttachmentDownloadPathFormat, requestUUID, v.UUID),
		})
	}
	return items
}

func deviationPlanItems(plans []entity.DeviationActionPlan, planType string) []coreAPIModel.DeviationPlanItem {
	items := make([]coreAPIModel.DeviationPlanItem, 0, len(plans))
	for _, p := range plans {
		if p.PlanType != planType {
			continue
		}
		items = append(items, coreAPIModel.DeviationPlanItem{
			UUID:               p.UUID,
			RootCause:          p.RootCause,
			ActionPlan:         p.ActionPlan,
			ResponsibleUser:    p.ResponsibleUserName,
			TargetDate:         utils.FormatDateIST(p.TargetDate),
			ImplementationDate: utils.FormatDateIST(p.ImplementationDate),
			Status:             p.Status,
			Remark:             p.Remark,
		})
	}
	return items
}

// DeviationDetailEntityToDeviationDetailResponse converts the detail read model to the step-wise response.
// Collections are never nil. Step 3 and step 4 are empty objects until their workflow step exists.
// Investigations are always empty: no investigation plan type is defined yet (design M5).
func DeviationDetailEntityToDeviationDetailResponse(d entity.DeviationDetail) coreAPIModel.DeviationDetailResponse {
	r := d.Request
	steps := make([]coreAPIModel.DeviationDetailWorkflowStep, 0, len(d.Steps))
	var step3Exists, step4Exists bool
	var step3Status, step4Status string
	for _, s := range d.Steps {
		users := make([]coreAPIModel.DeviationDetailWorkflowStepUser, 0, len(s.Users))
		for _, u := range s.Users {
			users = append(users, coreAPIModel.DeviationDetailWorkflowStepUser{Name: u.Name, Status: u.Status})
		}
		steps = append(steps, coreAPIModel.DeviationDetailWorkflowStep{
			Name:        s.StepName,
			SequenceNo:  s.SequenceNo,
			Status:      s.Status,
			StartedAt:   deviationTimestamp(s.StartedAt),
			CompletedAt: deviationTimestamp(s.CompletedAt),
			Users:       users,
		})
		switch s.StepName {
		case commonConstants.STEP_NAME_DEVIATION_APPROVAL:
			step3Exists, step3Status = true, s.Status
		case commonConstants.STEP_NAME_CAPA_IMPLEMENTATION:
			step4Exists, step4Status = true, s.Status
		}
	}

	cftRefs := make([]coreAPIModel.DeviationCftMemberRef, 0, len(d.CftMembers))
	members := make([]coreAPIModel.DeviationStep2Member, 0, len(d.CftMembers))
	for _, m := range d.CftMembers {
		cftRefs = append(cftRefs, coreAPIModel.DeviationCftMemberRef{
			Name:       m.Name,
			Department: coreAPIModel.DeviationRef{UUID: m.DepartmentUUID, Name: m.DepartmentName},
		})
		members = append(members, coreAPIModel.DeviationStep2Member{
			Name:       m.Name,
			Department: m.DepartmentName,
			Status:     m.Status,
			Assessment: coreAPIModel.DeviationAssessment{
				IsRequestFeasible:    m.IsRequestFeasible,
				FeasibilityRemark:    m.FeasibilityRemark,
				RiskStatus:           m.RiskStatus,
				IsValidationRequired: m.IsValidationRequired,
				ValidationRemark:     m.ValidationRemark,
			},
			FeasibilityAttachments: deviationAttachmentItems(r.UUID, m.Attachments, commonConstants.ATTACHMENT_TYPE_FEASIBILITY),
			ValidationAttachments:  deviationAttachmentItems(r.UUID, m.Attachments, commonConstants.ATTACHMENT_TYPE_RISK),
			MitigationPlans:        deviationPlanItems(m.Plans, commonConstants.PLAN_TYPE_MITIGATION_PLAN),
			Investigations:         []coreAPIModel.DeviationPlanItem{},
			CapaPlans:              deviationPlanItems(m.Plans, commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN),
		})
	}

	resp := coreAPIModel.DeviationDetailResponse{
		UUID:               r.UUID,
		DeviationRequestNo: DeviationRequestNoForAPI(r.DeviationRequestNo),
		Status:             r.Status,
		Workflow:           coreAPIModel.DeviationWorkflow{CurrentStep: d.CurrentStep, Steps: steps},
		Step1: coreAPIModel.DeviationStep1{
			Details: coreAPIModel.DeviationDetails{
				Type:              r.Type,
				Description:       r.Description,
				Criticality:       r.Criticality,
				AffectedQuantity:  r.AffectedQuantity,
				SupplierName:      derefString(r.SupplierName),
				ValidityTill:      utils.FormatDateIST(derefTime(r.ValidityTill)),
				AffectedProcess:   derefString(r.AffectedProcess),
				RequiredCondition: r.RequiredCondition,
				ActualDeviation:   r.ActualDeviation,
				ReasonForRequest:  r.ReasonForRequest,
				PotentialImpact:   r.PotentialImpact,
				ReferenceComment:  r.ReferenceComment,
			},
			Plant:        coreAPIModel.DeviationRef{UUID: r.Plant.UUID, Name: r.Plant.PlantName},
			BusinessUnit: coreAPIModel.DeviationRef{UUID: r.BuUUID, Name: r.BuName},
			Product: coreAPIModel.DeviationProductRef{
				UUID: r.Product.UUID, Name: r.Product.ProductName,
				PartNo: derefString(r.Product.PartNo), SerialNo: r.Product.ProductSerialNo,
			},
			Initiator: coreAPIModel.DeviationPersonRef{Name: d.InitiatorName},
			Attachments: deviationAttachmentItems(r.UUID, d.Attachments,
				commonConstants.ATTACHMENT_TYPE_DRAWING, commonConstants.ATTACHMENT_TYPE_REF_DOCUMENT, commonConstants.ATTACHMENT_TYPE_IMMEDIATE_ACTION),
			CftMembers: cftRefs,
		},
		Step2: coreAPIModel.DeviationStep2{Members: members},
		Step3: struct{}{},
		Step4: struct{}{},
	}
	if step3Exists {
		resp.Step3 = coreAPIModel.DeviationStep3{
			Status:            step3Status,
			IsRequestApproved: r.IsRequestApproved,
			Remark:            r.ApprovalDetails,
			ApprovedBy:        d.ApprovedBy,
			ApprovedAt:        deviationTimestamp(d.ApprovedAt),
			Attachments:       deviationAttachmentItems(r.UUID, d.Attachments, commonConstants.ATTACHMENT_TYPE_APPROVAL),
		}
	}
	if step4Exists {
		resp.Step4 = coreAPIModel.DeviationStep4{
			Status:              step4Status,
			Plans:               deviationPlanItems(d.ActionPlans, commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN),
			ImplementationPlans: deviationPlanItems(d.ActionPlans, commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN),
			IsCapaEffective:     r.IsCapaEffective,
			Remark:              r.EffectivenessRemarks,
			QAManager:           d.QAManager,
			Attachments: deviationAttachmentItems(r.UUID, d.Attachments,
				commonConstants.ATTACHMENT_TYPE_CAPA, commonConstants.ATTACHMENT_TYPE_EFFECTIVENESS),
		}
	}
	return resp
}

// DeviationListItemEntityToDeviationListItemResponse converts one list row to its response.
func DeviationListItemEntityToDeviationListItemResponse(e entity.DeviationListItem) coreAPIModel.DeviationListItemResponse {
	return coreAPIModel.DeviationListItemResponse{
		UUID:               e.UUID,
		DeviationRequestNo: DeviationRequestNoForAPI(e.DeviationRequestNo),
		Type:               e.Type,
		Criticality:        e.Criticality,
		Status:             e.Status,
		CurrentStep:        e.CurrentStep,
		Plant:              coreAPIModel.DeviationRef{UUID: e.PlantUUID, Name: e.PlantName},
		BusinessUnit:       coreAPIModel.DeviationRef{UUID: e.BuUUID, Name: e.BuName},
		Product:            coreAPIModel.DeviationRef{UUID: e.ProductUUID, Name: e.ProductName},
		Initiator:          coreAPIModel.DeviationRef{UUID: e.InitiatorUUID, Name: e.InitiatorName},
		Approver:           coreAPIModel.DeviationRef{UUID: e.ApproverUUID, Name: e.ApproverName},
		ApprovedAt:         deviationTimestamp(e.ApprovedAt),
		CreatedAt:          deviationTimestampValue(e.CreatedAt),
		UpdatedAt:          deviationTimestampValue(e.UpdatedAt),
	}
}

// DeviationListEntityToDeviationListResponse builds the paginated list response. The item
// slice is never nil, so an empty page serializes as [].
func DeviationListEntityToDeviationListResponse(totalRecords, perPage int, items []entity.DeviationListItem) coreAPIModel.DeviationListResponse {
	resp := coreAPIModel.DeviationListResponse{
		TotalRecords:       totalRecords,
		NoOfRecordsPerPage: perPage,
		DeviationRequests:  make([]coreAPIModel.DeviationListItemResponse, 0, len(items)),
	}
	for _, item := range items {
		resp.DeviationRequests = append(resp.DeviationRequests, DeviationListItemEntityToDeviationListItemResponse(item))
	}
	return resp
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// derefString returns the pointed-to value, or "" for nil.
func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// derefTime returns the pointed-to value, or the zero time for nil.
func derefTime(p *time.Time) time.Time {
	if p == nil {
		return time.Time{}
	}
	return *p
}

// DeviationRequestNoForAPI returns the request number to show to clients. The draft placeholder
// stored in the database (see commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX) is shown as "".
func DeviationRequestNoForAPI(stored string) string {
	if strings.HasPrefix(stored, commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX) {
		return ""
	}
	return stored
}
