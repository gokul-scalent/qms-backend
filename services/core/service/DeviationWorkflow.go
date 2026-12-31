package service

import (
	"context"
	"strings"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// CftCandidate is one candidate row for the Cross Functional Team of a deviation request.
// A user can appear more than once when they belong to several departments.
// It is an alias of entity.CftCandidate so the repo and the service share one type.
type CftCandidate = entity.CftCandidate

// FormatDeviationRequestNo builds the request number DEV/{BU}/FY{FY}/{SEQ}.
// The sequence is zero-padded to at least three digits; larger values are not truncated.
// It delegates to entity.FormatDeviationRequestNo, which the repo also uses.
func FormatDeviationRequestNo(buCode string, fy, seq int) string {
	return entity.FormatDeviationRequestNo(buCode, fy, seq)
}

// GuardStepWrite returns a 409 conflict unless the write is allowed: the request must be SUBMITTED,
// the step PENDING or IN_PROGRESS, and the step-user record neither COMPLETED nor REJECTED.
// It returns nil when the write may proceed.
func GuardStepWrite(reqStatus, stepStatus, userStatus string) errors.Response {
	if msg := entity.StepWriteConflict(reqStatus, stepStatus, userStatus); msg != "" {
		return errors.ResponseConflictError(msg)
	}
	return nil
}

// GuardPlantBU returns a 400 error when the request is past DRAFT and a supplied plant or business unit
// differs from the stored one. Omitted (nil) or equal values are accepted and are a no-op.
// It wraps entity.PlantBUChangeRejected.
func GuardPlantBU(reqStatus, storedPlantUUID, storedBUUUID string, newPlant, newBU *string) errors.Response {
	if entity.PlantBUChangeRejected(reqStatus, storedPlantUUID, storedBUUUID, newPlant, newBU) {
		return errors.ResponseBadRequestError("plant and business unit cannot be changed after submission")
	}
	return nil
}

// StepShouldClose reports whether a workflow step can close: the list is non-empty
// and every step-user status is COMPLETED.
// It delegates to entity.StepShouldClose, which the repo also uses.
func StepShouldClose(userStatuses []string) bool {
	return entity.StepShouldClose(userStatuses)
}

// DedupeCFT returns one row per distinct user. [ASSUMED, OQ 3] When a user has several rows,
// the one with the lowest DepartmentID is kept (the first seen on a tie). Users keep the order
// in which they first appear in rows. The input slice is not modified.
// It delegates to entity.DedupeCFT, which the repo also uses.
func DedupeCFT(rows []CftCandidate) []CftCandidate {
	return entity.DedupeCFT(rows)
}

// Values accepted by the workflow validators that have no shared constant.
const (
	riskStatusHigh = "HIGH"
	riskStatusLow  = "LOW"

	planStatusPending    = "PENDING"
	planStatusInProgress = "IN_PROGRESS"
	planStatusCompleted  = "COMPLETED"
)

// istZone is the zone used to decide what "today" means for target dates.
var istZone = time.FixedZone("IST", 5*3600+30*60)

func isYesNo(v string) bool {
	return v == commonConstants.YES || v == commonConstants.NO
}

func blank(s string) bool {
	return strings.TrimSpace(s) == ""
}

// ValidateAssessment checks a final CFT assessment submission: every field is required,
// enums are YES/NO and HIGH/LOW, and both remarks are non-blank. Messages name the field only.
func ValidateAssessment(a entity.CftAssessment) errors.Response {
	if a.IsRequestFeasible == nil || !isYesNo(*a.IsRequestFeasible) {
		return errors.ResponseBadRequestError("isRequestFeasible must be YES or NO")
	}
	if a.FeasibilityRemark == nil || blank(*a.FeasibilityRemark) {
		return errors.ResponseBadRequestError("feasibilityRemark is required")
	}
	if a.RiskStatus == nil || (*a.RiskStatus != riskStatusHigh && *a.RiskStatus != riskStatusLow) {
		return errors.ResponseBadRequestError("riskStatus must be HIGH or LOW")
	}
	if a.IsValidationRequired == nil || !isYesNo(*a.IsValidationRequired) {
		return errors.ResponseBadRequestError("isValidationRequired must be YES or NO")
	}
	if a.ValidationRemark == nil || blank(*a.ValidationRemark) {
		return errors.ResponseBadRequestError("validationRemark is required")
	}
	return nil
}

// ValidateApproval checks the PQ Head decision: YES or NO, with a non-blank remark for both.
func ValidateApproval(d entity.ApprovalDecision) errors.Response {
	if !isYesNo(d.IsRequestApproved) {
		return errors.ResponseBadRequestError("isRequestApproved must be YES or NO")
	}
	if blank(d.Remark) {
		return errors.ResponseBadRequestError("remark is required")
	}
	return nil
}

// ValidateEffectiveness checks the QA Manager decision: YES or NO, with a non-blank remark for both.
func ValidateEffectiveness(d entity.EffectivenessDecision) errors.Response {
	if !isYesNo(d.IsCapaEffective) {
		return errors.ResponseBadRequestError("isCapaEffective must be YES or NO")
	}
	if blank(d.Remark) {
		return errors.ResponseBadRequestError("remark is required")
	}
	return nil
}

// ValidateActionPlan checks a new action plan. [ASSUMED, R8.6] The target date must not be
// before today's date in IST. Only the three known plan types are accepted. A non-empty status
// must be PENDING, IN_PROGRESS or COMPLETED (R12.10).
func ValidateActionPlan(p entity.ActionPlanInput, today time.Time) errors.Response {
	switch p.PlanType {
	case commonConstants.PLAN_TYPE_MITIGATION_PLAN,
		commonConstants.PLAN_TYPE_PREPARE_CAPA_PLAN,
		commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN:
	default:
		return errors.ResponseBadRequestError("planType is invalid")
	}
	if blank(p.RootCause) {
		return errors.ResponseBadRequestError("rootCause is required")
	}
	if blank(p.ActionPlan) {
		return errors.ResponseBadRequestError("actionPlan is required")
	}
	if blank(p.ResponsibleUserUUID) {
		return errors.ResponseBadRequestError("responsibleUser is required")
	}
	if blank(p.ResponsibleDepartmentUUID) {
		return errors.ResponseBadRequestError("responsibleDepartment is required")
	}
	if p.TargetDate.IsZero() {
		return errors.ResponseBadRequestError("targetDate is required")
	}
	ty, tm, td := p.TargetDate.Date()
	ny, nm, nd := today.In(istZone).Date()
	target := time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC)
	now := time.Date(ny, nm, nd, 0, 0, 0, 0, time.UTC)
	if target.Before(now) {
		return errors.ResponseBadRequestError("targetDate cannot be in the past")
	}
	switch p.Status {
	case "", planStatusPending, planStatusInProgress, planStatusCompleted:
	default:
		return errors.ResponseBadRequestError("status must be PENDING, IN_PROGRESS or COMPLETED")
	}
	return nil
}

// DeviationWorkflowServiceImpl implements DeviationWorkflowService.
type DeviationWorkflowServiceImpl struct {
	config               *Config
	communicationService CommunicationService
	repo                 DeviationWorkflowRepo
	fileStorage          FileStorage
	buckets              BucketResolver
	limits               DeviationAttachmentLimits
}

// NewDeviationWorkflowServiceImpl builds the workflow service.
func NewDeviationWorkflowServiceImpl(repo DeviationWorkflowRepo, fileStorage FileStorage, buckets BucketResolver, limits DeviationAttachmentLimits, config *Config, communicationService CommunicationService) (*DeviationWorkflowServiceImpl, error) {
	return &DeviationWorkflowServiceImpl{
		repo:                 repo,
		fileStorage:          fileStorage,
		buckets:              buckets,
		limits:               limits,
		config:               config,
		communicationService: communicationService,
	}, nil
}

// validateAssessmentEnums checks only the enum fields that were sent (used when saving a draft).
func validateAssessmentEnums(a entity.CftAssessment) errors.Response {
	if a.IsRequestFeasible != nil && !isYesNo(*a.IsRequestFeasible) {
		return errors.ResponseBadRequestError("isRequestFeasible must be YES or NO")
	}
	if a.RiskStatus != nil && *a.RiskStatus != riskStatusHigh && *a.RiskStatus != riskStatusLow {
		return errors.ResponseBadRequestError("riskStatus must be HIGH or LOW")
	}
	if a.IsValidationRequired != nil && !isYesNo(*a.IsValidationRequired) {
		return errors.ResponseBadRequestError("isValidationRequired must be YES or NO")
	}
	return nil
}

// SaveAssessment saves (submit=false) or submits (submit=true) the session user's CFT assessment.
// A submit needs every field; a save checks only the enum values that were sent. Files are
// validated against the assessment allow-list, uploaded, then written by the repo in one
// transaction; uploaded objects are deleted when the repo call fails.
func (s *DeviationWorkflowServiceImpl) SaveAssessment(ctx context.Context, reqUUID string, assessment entity.CftAssessment, files []entity.AttachmentInput, submit bool) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: SaveAssessment started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: SaveAssessment without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	var errResp errors.Response
	if submit {
		errResp = ValidateAssessment(assessment)
	} else {
		errResp = validateAssessmentEnums(assessment)
	}
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		if errResp = ValidateAttachmentTypes(files, AssessmentAttachmentTypes); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		// The workflow repo exposes no read of stored attachments, so only the new files are
		// counted here; the total per request is not re-checked against rows already stored.
		validated, errResp := ValidateDeviationAttachments(files, s.limits, nil)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationWorkflow: bucket is not configured for module deviation", reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = uploadDeviationAttachments(ctx, s.fileStorage, bucket, validated, userID)
		if errResp != nil {
			return errResp
		}
	}
	assigned, errResp := s.repo.SaveAssessment(ctx, reqUUID, userID, assessment, attachments, submit)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		cleanupDeviationObjects(ctx, s.fileStorage, bucket, uploaded)
		return errResp
	}
	s.notifyAssigned(ctx, assigned)
	log.Info("core>service>deviationWorkflow: SaveAssessment completed", reqID)
	return nil
}

// AddActionPlan validates and adds an action plan for the session user, with optional attachments.
// Plan attachments use the assessment allow-list. Uploaded objects are deleted when the repo fails.
func (s *DeviationWorkflowServiceImpl) AddActionPlan(ctx context.Context, reqUUID string, plan entity.ActionPlanInput, files []entity.AttachmentInput) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: AddActionPlan started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: AddActionPlan without a session user", reqID)
		return "", errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if errResp := ValidateActionPlan(plan, time.Now()); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return "", errResp
	}
	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		if errResp := ValidateAttachmentTypes(files, AssessmentAttachmentTypes); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return "", errResp
		}
		validated, errResp := ValidateDeviationAttachments(files, s.limits, nil)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return "", errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationWorkflow: bucket is not configured for module deviation", reqID)
			return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = uploadDeviationAttachments(ctx, s.fileStorage, bucket, validated, userID)
		if errResp != nil {
			return "", errResp
		}
	}
	planUUID, errResp := s.repo.AddActionPlan(ctx, reqUUID, userID, plan, attachments)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		cleanupDeviationObjects(ctx, s.fileStorage, bucket, uploaded)
		return "", errResp
	}
	log.Info("core>service>deviationWorkflow: AddActionPlan completed", reqID)
	return planUUID, nil
}

// validateActionPlanPatch checks only the fields that were sent. The plan type cannot be
// changed because the patch does not carry it.
func validateActionPlanPatch(p entity.ActionPlanPatch, today time.Time) errors.Response {
	for _, f := range []struct {
		name string
		v    *string
	}{
		{"rootCause", p.RootCause},
		{"actionPlan", p.ActionPlan},
		{"responsibleUser", p.ResponsibleUserUUID},
		{"responsibleDepartment", p.ResponsibleDepartmentUUID},
	} {
		if f.v != nil && blank(*f.v) {
			return errors.ResponseBadRequestError(f.name + " cannot be blank")
		}
	}
	if p.TargetDate != nil {
		if p.TargetDate.IsZero() {
			return errors.ResponseBadRequestError("targetDate is required")
		}
		ty, tm, td := p.TargetDate.Date()
		ny, nm, nd := today.In(istZone).Date()
		if time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC).Before(time.Date(ny, nm, nd, 0, 0, 0, 0, time.UTC)) {
			return errors.ResponseBadRequestError("targetDate cannot be in the past")
		}
	}
	if p.Status != nil {
		switch *p.Status {
		case planStatusPending, planStatusInProgress, planStatusCompleted:
		default:
			return errors.ResponseBadRequestError("status must be PENDING, IN_PROGRESS or COMPLETED")
		}
	}
	return nil
}

// UpdateActionPlan validates the sent fields and applies them for the session user.
func (s *DeviationWorkflowServiceImpl) UpdateActionPlan(ctx context.Context, reqUUID, planUUID string, patch entity.ActionPlanPatch) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: UpdateActionPlan started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: UpdateActionPlan without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if errResp := validateActionPlanPatch(patch, time.Now()); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	if errResp := s.repo.UpdateActionPlan(ctx, reqUUID, planUUID, userID, patch); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	log.Info("core>service>deviationWorkflow: UpdateActionPlan completed", reqID)
	return nil
}

// DeleteActionPlan soft-deletes an action plan for the session user.
func (s *DeviationWorkflowServiceImpl) DeleteActionPlan(ctx context.Context, reqUUID, planUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: DeleteActionPlan started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: DeleteActionPlan without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if errResp := s.repo.DeleteActionPlan(ctx, reqUUID, planUUID, userID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	log.Info("core>service>deviationWorkflow: DeleteActionPlan completed", reqID)
	return nil
}

// DecideApproval records the session user's PQ Head decision. The remark is required for YES
// and NO. Files are validated against the approval allow-list, uploaded, then written by the
// repo in one transaction; uploaded objects are deleted when the repo call fails.
func (s *DeviationWorkflowServiceImpl) DecideApproval(ctx context.Context, reqUUID string, decision entity.ApprovalDecision, files []entity.AttachmentInput) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: DecideApproval started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: DecideApproval without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if errResp := ValidateApproval(decision); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		if errResp := ValidateAttachmentTypes(files, ApprovalAttachmentTypes); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		validated, errResp := ValidateDeviationAttachments(files, s.limits, nil)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationWorkflow: bucket is not configured for module deviation", reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = uploadDeviationAttachments(ctx, s.fileStorage, bucket, validated, userID)
		if errResp != nil {
			return errResp
		}
	}
	assigned, errResp := s.repo.DecideApproval(ctx, reqUUID, userID, decision, attachments)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		cleanupDeviationObjects(ctx, s.fileStorage, bucket, uploaded)
		return errResp
	}
	s.notifyAssigned(ctx, assigned)
	log.Info("core>service>deviationWorkflow: DecideApproval completed", reqID)
	return nil
}

// notifyAssigned tells the user who has just been assigned a new workflow step (step 3 PQ Head,
// step 4 QA Manager). It runs only after the repo transaction has committed. It does nothing for
// a zero assignment or when email sending is not enabled. Every failure is logged and ignored, so
// a notification problem never fails the request. No template exists for these purposes until
// task 12.3, so the communication service sends nothing for them yet.
func (s *DeviationWorkflowServiceImpl) notifyAssigned(ctx context.Context, a entity.StepAssignment) {
	if a.UserID <= 0 {
		return
	}
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	if s.config == nil || s.config.IsEmailSendingEnabled != commonConstants.YES || s.communicationService == nil {
		return
	}
	var purpose string
	switch a.StepName {
	case commonConstants.STEP_NAME_DEVIATION_APPROVAL:
		purpose = commonConstants.DEVIATION_PQ_HEAD_APPROVAL_NOTIFICATION
	case commonConstants.STEP_NAME_CAPA_IMPLEMENTATION:
		purpose = commonConstants.DEVIATION_QA_MANAGER_CAPA_NOTIFICATION
	default:
		log.Error("core>service>deviationWorkflow: notifyAssigned unknown step "+a.StepName, reqID)
		return
	}
	user, errResp := s.repo.GetNotifyUser(ctx, a.UserID)
	if errResp != nil {
		log.Error("core>service>deviationWorkflow: notifyAssigned could not load the assigned user: "+errResp.Error(), reqID)
		return
	}
	if errResp := s.communicationService.SendNotification(ctx, purpose, user); errResp != nil {
		log.Error("core>service>deviationWorkflow: notifyAssigned send failed: "+errResp.Error(), reqID)
	}
}

// validateCapaImplementation checks the plan updates (status values, plan UUID present) and the
// new implementation plans (type IMPLEMENT_CAPA_PLAN, ValidateActionPlan rules).
func validateCapaImplementation(in entity.CapaImplementation, today time.Time) errors.Response {
	for _, u := range in.PlanUpdates {
		if blank(u.PlanUUID) {
			return errors.ResponseBadRequestError("planUuid is required")
		}
		if u.Status != nil {
			switch *u.Status {
			case planStatusPending, planStatusInProgress, planStatusCompleted:
			default:
				return errors.ResponseBadRequestError("status must be PENDING, IN_PROGRESS or COMPLETED")
			}
		}
	}
	for _, p := range in.ImplementationPlans {
		if p.PlanType != commonConstants.PLAN_TYPE_IMPLEMENT_CAPA_PLAN {
			return errors.ResponseBadRequestError("planType must be IMPLEMENT_CAPA_PLAN")
		}
		if errResp := ValidateActionPlan(p, today); errResp != nil {
			return errResp
		}
	}
	return nil
}

// SaveCapaImplementation validates the CAPA implementation data and CAPA attachments, uploads
// the files, then saves everything through the repo in one transaction. Uploaded objects are
// deleted when the repo call fails.
func (s *DeviationWorkflowServiceImpl) SaveCapaImplementation(ctx context.Context, reqUUID string, in entity.CapaImplementation, files []entity.AttachmentInput, deleteAttachmentUUIDs []string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: SaveCapaImplementation started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: SaveCapaImplementation without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if errResp := validateCapaImplementation(in, time.Now()); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		if errResp := ValidateAttachmentTypes(files, CapaAttachmentTypes); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		validated, errResp := ValidateDeviationAttachments(files, s.limits, nil)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationWorkflow: bucket is not configured for module deviation", reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = uploadDeviationAttachments(ctx, s.fileStorage, bucket, validated, userID)
		if errResp != nil {
			return errResp
		}
	}
	if errResp := s.repo.SaveCapaImplementation(ctx, reqUUID, userID, in, attachments, deleteAttachmentUUIDs); errResp != nil {
		log.Error(errResp.Error(), reqID)
		cleanupDeviationObjects(ctx, s.fileStorage, bucket, uploaded)
		return errResp
	}
	log.Info("core>service>deviationWorkflow: SaveCapaImplementation completed", reqID)
	return nil
}

// DecideEffectiveness records the session user's CAPA effectiveness decision. The remark is
// required for YES and NO. Files are validated against the effectiveness allow-list, uploaded,
// then written by the repo in one transaction; uploaded objects are deleted when the repo call
// fails.
func (s *DeviationWorkflowServiceImpl) DecideEffectiveness(ctx context.Context, reqUUID string, decision entity.EffectivenessDecision, files []entity.AttachmentInput) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationWorkflow: DecideEffectiveness started", reqID)
	userID := sessionUserID(ctx)
	if userID <= 0 {
		log.Error("core>service>deviationWorkflow: DecideEffectiveness without a session user", reqID)
		return errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if errResp := ValidateEffectiveness(decision); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	var (
		attachments []entity.DeviationAttachment
		uploaded    []string
		bucket      string
	)
	if len(files) > 0 {
		if errResp := ValidateAttachmentTypes(files, EffectivenessAttachmentTypes); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		validated, errResp := ValidateDeviationAttachments(files, s.limits, nil)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
		var ok bool
		bucket, ok = s.buckets.DeviationBucket()
		if !ok {
			log.Error("core>service>deviationWorkflow: bucket is not configured for module deviation", reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		attachments, uploaded, errResp = uploadDeviationAttachments(ctx, s.fileStorage, bucket, validated, userID)
		if errResp != nil {
			return errResp
		}
	}
	if errResp := s.repo.DecideEffectiveness(ctx, reqUUID, userID, decision, attachments); errResp != nil {
		log.Error(errResp.Error(), reqID)
		cleanupDeviationObjects(ctx, s.fileStorage, bucket, uploaded)
		return errResp
	}
	log.Info("core>service>deviationWorkflow: DecideEffectiveness completed", reqID)
	return nil
}

var _ DeviationWorkflowService = (*DeviationWorkflowServiceImpl)(nil)
