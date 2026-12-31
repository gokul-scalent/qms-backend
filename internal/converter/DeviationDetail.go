package converter

import (
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/model"
)

// DeviationDetailRowsToDeviationDetail assembles the detail read model from the rows of the detail
// queries. It is pure and does no I/O.
//   - Steps keep the order of the rows (sequence ascending); each step collects its users.
//   - A CFT member gets the plans of the CFT types (mitigation, prepare CAPA) and the attachments of
//     the assessment types (feasibility, risk) that the member created (created_by = user_id).
//   - ActionPlans holds every plan of the request. Attachments holds every attachment.
//   - Internal numeric IDs used for grouping are cleared before returning.
func DeviationDetailRowsToDeviationDetail(
	req model.DeviationDetailRequestRow,
	stepRows []model.DeviationDetailStepRow,
	cftRows []model.DeviationDetailCftRow,
	planRows []model.DeviationDetailPlanRow,
	attachments []entity.DeviationAttachmentView,
) entity.DeviationDetail {
	steps := make([]entity.DeviationWorkflowStepView, 0, len(stepRows))
	stepIndex := make(map[int]int, len(stepRows))
	for _, row := range stepRows {
		i, ok := stepIndex[row.StepID]
		if !ok {
			steps = append(steps, entity.DeviationWorkflowStepView{
				StepName:    row.StepName,
				SequenceNo:  row.SequenceNo,
				Status:      row.Status,
				StartedAt:   timePtr(row.StartedAt.Valid, row.StartedAt.Time),
				CompletedAt: timePtr(row.CompletedAt.Valid, row.CompletedAt.Time),
				Users:       []entity.DeviationStepUserView{},
			})
			i = len(steps) - 1
			stepIndex[row.StepID] = i
		}
		if row.UserStatus.Valid {
			steps[i].Users = append(steps[i].Users, entity.DeviationStepUserView{
				UserUUID: row.UserUUID.String,
				Name:     joinPersonName(row.FirstName, row.LastName),
				Status:   row.UserStatus.String,
			})
		}
	}
	currentStep := ""
	maxSeq := -1
	for _, s := range steps {
		if s.SequenceNo > maxSeq {
			maxSeq = s.SequenceNo
			currentStep = s.StepName
		}
	}

	plans := make([]entity.DeviationActionPlan, 0, len(planRows))
	plansByCreator := make(map[int][]entity.DeviationActionPlan)
	for _, row := range planRows {
		creator := int(row.CreatedBy.Int64)
		p := entity.DeviationActionPlan{
			UUID:                row.UUID.String,
			PlanType:            row.PlanType,
			RootCause:           row.RootCause.String,
			ActionPlan:          row.ActionPlan.String,
			Remark:              row.Remark.String,
			Status:              row.Status,
			CreatedAt:           row.CreatedAt,
			ResponsibleUserUUID: row.ResponsibleUUID.String,
			ResponsibleUserName: joinPersonName(row.ResponsibleFirst, row.ResponsibleLast),
		}
		if row.TargetDate.Valid {
			p.TargetDate = row.TargetDate.Time
		}
		if row.ImplementationDate.Valid {
			p.ImplementationDate = row.ImplementationDate.Time
		}
		plans = append(plans, p)
		if row.PlanType == commonConstants.PLAN_TYPE_MITIGATION_PLAN || row.PlanType == commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN {
			plansByCreator[creator] = append(plansByCreator[creator], p)
		}
	}

	allAttachments := make([]entity.DeviationAttachmentView, 0, len(attachments))
	attachmentsByCreator := make(map[int][]entity.DeviationAttachmentView)
	for _, a := range attachments {
		if a.CreatedBy != 0 && (a.AttachmentType == commonConstants.ATTACHMENT_TYPE_FEASIBILITY || a.AttachmentType == commonConstants.ATTACHMENT_TYPE_RISK) {
			attachmentsByCreator[a.CreatedBy] = append(attachmentsByCreator[a.CreatedBy], clearAttachmentCreator(a))
		}
		allAttachments = append(allAttachments, clearAttachmentCreator(a))
	}

	members := make([]entity.DeviationCftMemberView, 0, len(cftRows))
	for _, row := range cftRows {
		m := entity.DeviationCftMemberView{
			UserUUID:             row.UserUUID.String,
			Name:                 joinPersonName(row.FirstName, row.LastName),
			DepartmentUUID:       row.DepartmentUUID.String,
			DepartmentName:       row.DepartmentName.String,
			Status:               stepUserStatus(steps, row.UserUUID.String),
			IsRequestFeasible:    row.IsRequestFeasible.String,
			FeasibilityRemark:    row.FeasibilityRemark.String,
			RiskStatus:           row.RiskStatus.String,
			IsValidationRequired: row.IsValidationRequired.String,
			ValidationRemark:     row.ValidationRemark.String,
			Attachments:          attachmentsByCreator[row.UserID],
			Plans:                plansByCreator[row.UserID],
		}
		if m.Attachments == nil {
			m.Attachments = []entity.DeviationAttachmentView{}
		}
		if m.Plans == nil {
			m.Plans = []entity.DeviationActionPlan{}
		}
		members = append(members, m)
	}

	r := entity.DeviationRequest{
		UUID:                 req.UUID,
		DeviationRequestNo:   req.DeviationRequestNo,
		Type:                 req.Type,
		Description:          req.Description,
		Criticality:          req.Criticality,
		Plant:                entity.Plant{UUID: req.PlantUUID, PlantName: req.PlantName},
		BuUUID:               req.BuUUID,
		BuName:               req.BuName,
		Product:              entity.Product{UUID: req.ProductUUID, ProductName: req.ProductName, PartNo: nullStringToPointer(req.PartNo), ProductSerialNo: req.SerialNo.String},
		AffectedQuantity:     req.AffectedQuantity,
		RequiredCondition:    req.RequiredCondition.String,
		ActualDeviation:      req.ActualDeviation.String,
		ReasonForRequest:     req.ReasonForRequest.String,
		PotentialImpact:      req.PotentialImpact.String,
		ReferenceComment:     req.ReferenceComment.String,
		IsRequestApproved:    req.IsRequestApproved.String,
		ApprovalDetails:      req.ApprovalDetails.String,
		IsCapaEffective:      req.IsCapaEffective.String,
		EffectivenessRemarks: req.EffectivenessRemarks.String,
		Status:               req.Status,
		CreatedAt:            req.CreatedAt,
		UpdatedAt:            req.UpdatedAt,
	}
	if req.SupplierName.Valid {
		r.SupplierName = &req.SupplierName.String
	}
	if req.AffectedProcess.Valid {
		r.AffectedProcess = &req.AffectedProcess.String
	}
	r.ValidityTill = timePtr(req.ValidityTill.Valid, req.ValidityTill.Time)

	approvedBy, approvedAt := approvalFromSteps(steps)

	return entity.DeviationDetail{
		ApprovedBy:    approvedBy,
		ApprovedAt:    approvedAt,
		QAManager:     qaManagerFromSteps(steps),
		Request:       r,
		InitiatorUUID: req.CreatorUUID.String,
		InitiatorName: joinPersonName(req.CreatorFirstName, req.CreatorLastName),
		CurrentStep:   currentStep,
		Steps:         steps,
		CftMembers:    members,
		ActionPlans:   plans,
		Attachments:   allAttachments,
	}
}

// approvalFromSteps derives approved-by and approved-at from the approval step (ASSUMED, OQ 10; no new
// columns). Both are set only when the step is COMPLETED: approved-by is the name of its first COMPLETED
// step-user, approved-at is the step's completed_at. Otherwise they are empty.
func approvalFromSteps(steps []entity.DeviationWorkflowStepView) (string, *time.Time) {
	for _, s := range steps {
		if s.StepName != commonConstants.STEP_NAME_DEVIATION_APPROVAL || s.Status != commonConstants.STEP_STATUS_COMPLETED {
			continue
		}
		by := ""
		for _, u := range s.Users {
			if u.Status == commonConstants.STEP_USER_STATUS_COMPLETED {
				by = u.Name
				break
			}
		}
		return by, s.CompletedAt
	}
	return "", nil
}

// qaManagerFromSteps returns the name of the first step-user of the CAPA implementation step, empty when
// that step does not exist yet or has no user.
func qaManagerFromSteps(steps []entity.DeviationWorkflowStepView) string {
	for _, s := range steps {
		if s.StepName == commonConstants.STEP_NAME_CAPA_IMPLEMENTATION && len(s.Users) > 0 {
			return s.Users[0].Name
		}
	}
	return ""
}

func timePtr(valid bool, t time.Time) *time.Time {
	if !valid {
		return nil
	}
	return &t
}

func clearAttachmentCreator(a entity.DeviationAttachmentView) entity.DeviationAttachmentView {
	a.CreatedBy = 0
	return a
}

// stepUserStatus returns the status of the step-user row of the CFT assessment step for the user UUID.
func stepUserStatus(steps []entity.DeviationWorkflowStepView, userUUID string) string {
	if userUUID == "" {
		return ""
	}
	for _, s := range steps {
		if s.StepName != commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT {
			continue
		}
		for _, u := range s.Users {
			if u.UserUUID == userUUID {
				return u.Status
			}
		}
	}
	return ""
}
