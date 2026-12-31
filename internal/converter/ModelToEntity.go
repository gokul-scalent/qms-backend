package converter

import (
	"database/sql"
	"strings"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

func nullStringToPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func UserModelToUserEntity(m model.User) entity.User {
	return entity.User{
		ID:               m.ID,
		FirstName:        m.FirstName,
		LastName:         m.LastName.String,
		Mobile:           m.Mobile.String,
		Email:            m.Email.String,
		Password:         m.Password.String,
		IsPasswordSet:    m.IsPasswordSet,
		ProfileImagePath: m.ProfileImagePath.String,
		Gender:           m.Gender.String,
		Status:           m.Status.String,
		Role:             []entity.Role{},
		LastLoginAt:      m.LastLoginAt.Time,
		SessionToken:     m.SessionToken.String,
		CreatedByID:      int(m.CreatedByID.Int64),
		CreatedAt:        m.CreatedAt.Time,
		UpdatedAt:        m.UpdatedAt.Time,
		DeletedAt:        m.DeletedAt.Time,
	}
}

func RoleModelToRoleEntity(m model.Role) entity.Role {
	e := entity.Role{

		ID:        m.ID,
		Name:      m.Name,
		Code:      m.Code,
		Status:    m.Status.String,
		CreatedAt: m.CreatedAt.Time,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func PlantModelToPlantEntity(m model.Plant) entity.Plant {

	return entity.Plant{
		ID:           m.ID,
		UUID:         m.UUID.String,
		PlantName:    strings.TrimSpace(m.PlantName),
		AddressLine1: strings.TrimSpace(m.AddressLine1.String),
		AddressLine2: strings.TrimSpace(m.AddressLine2.String),
		CountryID:    m.CountryID,
		CountryName:  strings.TrimSpace(m.CountryName),
		StateID:      m.StateID,
		StateName:    strings.TrimSpace(m.StateName),
		CityID:       m.CityID,
		CityName:     strings.TrimSpace(m.CityName),
		Pincode:      strings.TrimSpace(m.Pincode.String),
		Status:       strings.TrimSpace(m.Status),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt.Time,
	}
}

func BUModelToBUEntity(m model.BusinessUnit) entity.BusinessUnit {
	return entity.BusinessUnit{
		ID:        m.ID,
		UUID:      strings.TrimSpace(m.UUID),
		PlantID:   m.PlantID,
		PlantUUID: strings.TrimSpace(m.PlantUUID),
		PlantName: strings.TrimSpace(m.PlantName),
		Code:      strings.TrimSpace(m.Code),
		Name:      strings.TrimSpace(m.Name),
		Status:    strings.TrimSpace(m.Status),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func DepartmentModelToDepartmentEntity(m model.Department) entity.Department {
	e := entity.Department{

		ID:             m.ID,
		UUID:           m.UUID.String,
		DepartmentName: m.DepartmentName,
		Status:         m.Status,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt.Time,
		DeletedAt:      m.DeletedAt.Time,
	}
	return e
}

func DocumentCategoryMasterModelToDocumentCategoryMasterEntity(m model.DocumentCategoryMaster) entity.DocumentCategoryMaster {
	e := entity.DocumentCategoryMaster{

		ID:           m.ID,
		UUID:         m.UUID.String,
		Level:        m.Level,
		CategoryName: m.CategoryName,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt.Time,
		DeletedAt:    m.DeletedAt.Time,
	}
	return e
}

func ManufacturingLineModelToManufacturingLineEntity(m model.ManufacturingLine) entity.ManufacturingLine {
	return entity.ManufacturingLine{
		ID:        m.ID,
		UUID:      m.UUID.String,
		Plant:     entity.Plant{ID: m.PlantID, UUID: m.PlantUUID, PlantName: m.PlantName},
		BuID:      m.BuID,
		BuUUID:    m.BuUUID,
		BuName:    m.BuName,
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
}

func ProductModelToProductEntity(m model.Product) entity.Product {
	return entity.Product{
		ID:                 m.ID,
		UUID:               m.UUID.String,
		Plant:              entity.Plant{ID: m.PlantID, UUID: m.PlantUUID, PlantName: m.PlantName},
		BuID:               m.BuID,
		BuUUID:             m.BuUUID,
		BuName:             m.BuName,
		ProductName:        m.ProductName,
		ProductSerialNo:    m.ProductSerialNo.String,
		PartNo:             nullStringToPointer(m.PartNo),
		ProductDescription: m.ProductDescription.String,
		Status:             m.Status,
		CreatedByName:      m.CreatedByName,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt.Time,
		DeletedAt:          m.DeletedAt.Time,
		BatchNo:            nullStringToPointer(m.BatchNo),
	}
}

func PpapLevelDocumentModelToPpapLevelDocumentEntity(m model.PpapLevelDocument) entity.PpapLevelDocument {
	return entity.PpapLevelDocument{
		ID:           m.ID,
		UUID:         m.UUID.String,
		DocumentName: m.DocumentName,
		Level:        m.Level,
		IsMandatory:  m.IsMandatory,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt.Time,
		DeletedAt:    m.DeletedAt.Time,
	}
}

func GaugeMasterModelToGaugeMasterEntity(m model.GaugeMaster) entity.GaugeMaster {
	e := entity.GaugeMaster{

		ID:                         m.ID,
		UUID:                       m.UUID.String,
		GaugeID:                    m.GaugeID,
		GuageDesc:                  m.GuageDesc,
		Plant:                      entity.Plant{ID: m.PlantID},
		BuID:                       m.BuID,
		GaugeType:                  m.GaugeType,
		GoNogo:                     m.GoNogo,
		GaugeLocation:              m.GaugeLocation,
		Make:                       m.Make.String,
		Model:                      m.Model.String,
		SrNo:                       m.SrNo.String,
		Sandards:                   m.Sandards.String,
		Range:                      m.Range.String,
		LC:                         m.LC.String,
		DeptID:                     int(m.DeptID.Int64),
		PaymentConditions:          m.PaymentConditions.String,
		RegistrationDate:           m.RegistrationDate,
		GaugeStatus:                m.GaugeStatus,
		Remark:                     m.Remark.String,
		CalibrationFrequencyMonths: m.CalibrationFrequencyMonths,
		LastCalibrationDate:        m.LastCalibrationDate,
		NextCalibrationDate:        m.NextCalibrationDate,
		MaintenanceRequired:        m.MaintenanceRequired,
		NewlyPurchased:             m.NewlyPurchased,
		PurchaseRemark:             m.PurchaseRemark.String,
		CreatedBy:                  m.CreatedBy,
		UpdatedBy:                  m.UpdatedBy,
		CreatedAt:                  m.CreatedAt,
		UpdatedAt:                  m.UpdatedAt.Time,
		DeletedAt:                  m.DeletedAt.Time,
	}
	return e
}

func GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(m model.GaugeMaintenancePlan) entity.GaugeMaintenancePlan {
	e := entity.GaugeMaintenancePlan{

		ID:                  m.ID,
		UUID:                m.UUID.String,
		GaugeID:             m.GaugeID,
		Frequency:           m.Frequency,
		ByInternal:          m.ByInternal,
		ByExternal:          m.ByExternal,
		ChecksheetPath:      m.ChecksheetPath.String,
		Remark:              m.Remark.String,
		LastMaintenanceDate: m.LastMaintenanceDate.String,
		CreatedBy:           int(m.CreatedBy.Int64),
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt.Time,
		DeletedAt:           m.DeletedAt.Time,
	}
	return e
}

func CountryModelToCountryEntity(m model.Country) entity.Country {
	e := entity.Country{

		ID:        m.ID,
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
	}
	return e
}

func StateModelToStateEntity(m model.State) entity.State {
	e := entity.State{

		ID:        m.ID,
		Country:   entity.Country{ID: m.CountryID},
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func CityModelToCityEntity(m model.City) entity.City {
	e := entity.City{
		ID:        m.ID,
		State:     entity.State{ID: m.StateID},
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
	}
	return e
}

func DeviationRequestModelToDeviationRequestEntity(m model.DeviationRequest) entity.DeviationRequest {
	var supplierName, affectedProcess *string
	var validityTill *time.Time
	if m.SupplierName.Valid {
		supplierName = &m.SupplierName.String
	}
	if m.AffectedProcess.Valid {
		affectedProcess = &m.AffectedProcess.String
	}
	if m.ValidityTill.Valid {
		validityTill = &m.ValidityTill.Time
	}
	e := entity.DeviationRequest{

		ID:                   m.ID,
		UUID:                 m.UUID.String,
		DeviationRequestNo:   m.DeviationRequestNo,
		Type:                 m.Type,
		Description:          m.Description,
		Criticality:          m.Criticality,
		Plant:                entity.Plant{ID: m.PlantID},
		BuID:                 m.BuID,
		Product:              entity.Product{ID: m.ProductID},
		AffectedQuantity:     m.AffectedQuantity,
		SupplierName:         supplierName,
		ValidityTill:         validityTill,
		AffectedProcess:      affectedProcess,
		RequiredCondition:    m.RequiredCondition.String,
		ActualDeviation:      m.ActualDeviation.String,
		ReasonForRequest:     m.ReasonForRequest.String,
		PotentialImpact:      m.PotentialImpact.String,
		ReferenceComment:     m.ReferenceComment.String,
		IsRequestApproved:    m.IsRequestApproved.String,
		ApprovalDetails:      m.ApprovalDetails.String,
		IsCapaEffective:      m.IsCapaEffective.String,
		EffectivenessRemarks: m.EffectivenessRemarks.String,
		Status:               m.Status,
		CreatedBy:            int(m.CreatedBy.Int64),
		UpdatedBy:            int(m.UpdatedBy.Int64),
		CreatedAt:            m.CreatedAt,
		UpdatedAt:            m.UpdatedAt,
		DeletedAt:            m.DeletedAt.Time,
	}
	return e
}

func DeviationAttachmentModelToDeviationAttachmentEntity(m model.DeviationAttachment) entity.DeviationAttachment {
	e := entity.DeviationAttachment{

		ID:                  m.ID,
		UUID:                m.UUID.String,
		DeviationRequest:    entity.DeviationRequest{ID: m.DeviationRequestID},
		DeviationActionPlan: entity.DeviationActionPlan{ID: int(m.DeviationActionPlanID.Int64)},
		AttachmentType:      m.AttachmentType,
		FilePath:            m.FilePath.String,
		CreatedBy:           int(m.CreatedBy.Int64),
		UpdatedBy:           int(m.UpdatedBy.Int64),
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt.Time,
		DeletedAt:           m.DeletedAt.Time,
	}
	return e
}

func DeviationActionPlanModelToDeviationActionPlanEntity(m model.DeviationActionPlan) entity.DeviationActionPlan {
	e := entity.DeviationActionPlan{

		ID:                 m.ID,
		UUID:               m.UUID.String,
		DeviationRequest:   entity.DeviationRequest{ID: m.DeviationRequestID},
		PlanType:           m.PlanType,
		RootCause:          m.RootCause.String,
		ActionPlan:         m.ActionPlan.String,
		TargetDate:         m.TargetDate.Time,
		ImplementationDate: m.ImplementationDate.Time,
		Remark:             m.Remark.String,
		Status:             m.Status,
		ResponsibleUser:    m.ResponsibleUser,
		CreatedBy:          m.CreatedBy,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt.Time,
		DeletedAt:          m.DeletedAt.String,
	}
	return e
}

func DeviationCftMemberModelToDeviationCftMemberEntity(m model.DeviationCftMember) entity.DeviationCftMember {
	e := entity.DeviationCftMember{

		ID:                   m.ID,
		DeviationRequest:     entity.DeviationRequest{ID: m.DeviationRequestID},
		Department:           entity.Department{ID: m.DepartmentID},
		User:                 entity.User{ID: m.UserID},
		IsRequestFeasible:    m.IsRequestFeasible.String,
		FeasibilityRemark:    m.FeasibilityRemark.String,
		RiskStatus:           m.RiskStatus.String,
		IsValIDationRequired: m.IsValIDationRequired.String,
		ValIDationRemark:     m.ValIDationRemark.String,
		CreatedAt:            m.CreatedAt,
		UpdatedAt:            m.UpdatedAt.Time,
		DeletedAt:            m.DeletedAt.Time,
	}
	return e
}

func DeviationWorkflowStepModelToDeviationWorkflowStepEntity(m model.DeviationWorkflowStep) entity.DeviationWorkflowStep {
	e := entity.DeviationWorkflowStep{

		ID:               m.ID,
		DeviationRequest: entity.DeviationRequest{ID: m.DeviationRequestID},
		StepName:         m.StepName,
		SequenceNo:       m.SequenceNo,
		Status:           m.Status,
		StartedAt:        m.StartedAt.Time,
		CompletedAt:      m.CompletedAt.Time,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
	return e
}

func DeviationWorkflowStepsUserModelToDeviationWorkflowStepsUserEntity(m model.DeviationWorkflowStepsUser) entity.DeviationWorkflowStepsUser {
	e := entity.DeviationWorkflowStepsUser{

		ID:                     m.ID,
		DeviationWorkflowSteps: entity.DeviationWorkflowStep{ID: m.DeviationWorkflowStepsID},
		AssignedUserID:         m.AssignedUserID,
		Status:                 m.Status,
		AssignedAt:             m.AssignedAt,
		CompletedAt:            m.CompletedAt.Time,
		CreatedAt:              m.CreatedAt,
		UpdatedAt:              m.UpdatedAt,
	}
	return e
}

func DeviationRequestsLogModelToDeviationRequestsLogEntity(m model.DeviationRequestsLog) entity.DeviationRequestsLog {
	e := entity.DeviationRequestsLog{

		ID:                     m.ID,
		DeviationRequest:       entity.DeviationRequest{ID: m.DeviationRequestID},
		DeviationWorkflowSteps: entity.DeviationWorkflowStep{ID: int(m.DeviationWorkflowStepsID.Int64)},
		DeviationRequestNo:     m.DeviationRequestNo,
		DeviationType:          m.DeviationType,
		DeviationDescription:   m.DeviationDescription,
		Criticality:            m.Criticality,
		Plant:                  entity.Plant{ID: m.PlantID},
		BuID:                   m.BuID,
		Product:                entity.Product{ID: m.ProductID},
		ItemCode:               m.ItemCode,
		BatchNo:                m.BatchNo,
		AffectedQuantity:       m.AffectedQuantity,
		SupplierName:           m.SupplierName.String,
		ValIDityTill:           m.ValIDityTill.Time,
		AffectedProcess:        m.AffectedProcess.String,
		RequiredCondition:      m.RequiredCondition.String,
		ActualDeviation:        m.ActualDeviation.String,
		ReasonForRequest:       m.ReasonForRequest.String,
		PotentialImpact:        m.PotentialImpact.String,
		ReferenceComment:       m.ReferenceComment.String,
		IsRequestFeasible:      m.IsRequestFeasible.String,
		FeasibilityRemark:      m.FeasibilityRemark.String,
		RiskStatus:             m.RiskStatus.String,
		InvestigationRemark:    m.InvestigationRemark.String,
		CapaRemark:             m.CapaRemark.String,
		IsRequestApproved:      m.IsRequestApproved.String,
		ApprovalDetails:        m.ApprovalDetails.String,
		IsCapaEffective:        m.IsCapaEffective.String,
		EffectivenessRemarks:   m.EffectivenessRemarks.String,
		Status:                 m.Status,
		CreatedBy:              int(m.CreatedBy.Int64),
		UpdatedBy:              int(m.UpdatedBy.Int64),
		CreatedAt:              m.CreatedAt,
		UpdatedAt:              m.UpdatedAt.Time,
	}
	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// DeviationAttachmentDetailRowToDeviationAttachmentView maps a joined detail row to its view entity.
func DeviationAttachmentDetailRowToDeviationAttachmentView(m model.DeviationAttachmentDetailRow) entity.DeviationAttachmentView {
	return entity.DeviationAttachmentView{
		UUID:           m.UUID,
		AttachmentType: m.AttachmentType,
		FilePath:       m.FilePath.String,
		CreatedAt:      m.CreatedAt,
		CreatedBy:      int(m.CreatedBy.Int64),
		UploaderName:   m.UploaderName,
		ActionPlanUUID: m.ActionPlanUUID.String,
	}
}
