package web

import (
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
	"github.com/scalent.io/qms-backend/pkg/validation"
)

// parseUUIDParam reads a path parameter and returns it in canonical form.
// It writes a 400 and returns false when the value is not a UUID.
func parseUUIDParam(c *gin.Context, param, label, reqID string) (string, bool) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param(param)))
	if err != nil {
		log.Error("invalid "+label, reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid "+label), nil)
		return "", false
	}
	return id.String(), true
}

// readWorkflowBody decodes a JSON body, or a multipart body when allowFiles is true, into dst.
// Multipart carries the JSON in "data" plus "attachments" and "attachmentTypes".
// It writes the error response and returns false on failure.
func (h CoreHandlerRegistry) readWorkflowBody(c *gin.Context, dst interface{}, allowFiles bool, reqID string) ([]entity.AttachmentInput, bool) {
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	switch {
	case allowFiles && mediaType == "multipart/form-data":
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxDeviationRequestBodyBytes())
		files, errResp := parseDataMultipart(c, dst)
		if errResp != nil {
			log.Error(errResp.Error(), reqID)
			respondDeviationBodyError(c, errResp)
			return nil, false
		}
		return files, true
	case mediaType == "application/json" || mediaType == "":
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, bodyOverheadBytes)
		validationErrors, err := validation.DecodeAndValidate(c.Request.Body, dst, c)
		if err != nil {
			log.Error(err.Error(), reqID)
			httpUtils.ValidationErrorResponse(c, validationErrors, nil)
			return nil, false
		}
		return nil, true
	default:
		log.Error("unsupported content type for deviation workflow request", reqID)
		msg := "content type must be application/json"
		if allowFiles {
			msg = "content type must be application/json or multipart/form-data"
		}
		httpUtils.ErrorResponse(c, errors.NewResponseError(http.StatusUnsupportedMediaType, msg), nil)
		return nil, false
	}
}

// SaveFeasibilityRiskAssessmentHandler saves or submits the session user's CFT assessment
// (PATCH /:id/feasibility-risk-assessment). The body is JSON, or multipart with "data",
// "attachments" and "attachmentTypes". "submit" in the body selects save or final submit.
func (h CoreHandlerRegistry) SaveFeasibilityRiskAssessmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: save assessment started", reqID)

	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	req := &coreAPIModel.CftAssessmentRequest{}
	files, ok := h.readWorkflowBody(c, req, true, reqID)
	if !ok {
		return
	}

	errResp := h.Options.DeviationWorkflowService.SaveAssessment(c.Request.Context(), reqUUID,
		converter.CftAssessmentAPIToCftAssessmentEntity(req), files, req.Submit)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	msg := "assessment saved successfully"
	if req.Submit {
		msg = "assessment submitted successfully"
	}
	log.Info("core>web>deviationWorkflow: save assessment completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, msg, nil)
}

// AddActionPlanHandler adds an action plan to a deviation request (POST /:id/action-plans).
// The body is JSON, or multipart with "data", "attachments" and "attachmentTypes".
func (h CoreHandlerRegistry) AddActionPlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: add action plan started", reqID)

	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	req := &coreAPIModel.ActionPlanRequest{}
	files, ok := h.readWorkflowBody(c, req, true, reqID)
	if !ok {
		return
	}
	plan, err := converter.ActionPlanAPIToActionPlanInputEntity(req)
	if err != nil {
		log.Error("invalid action plan date", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("dates must use the format YYYY-MM-DD"), nil)
		return
	}

	planUUID, errResp := h.Options.DeviationWorkflowService.AddActionPlan(c.Request.Context(), reqUUID, plan, files)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationWorkflow: add action plan completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "action plan added successfully", gin.H{"uuid": planUUID})
}

// UpdateActionPlanHandler applies a partial update to an action plan (PATCH /:id/action-plans/:planId).
func (h CoreHandlerRegistry) UpdateActionPlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: update action plan started", reqID)

	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	planUUID, ok := parseUUIDParam(c, "planId", "action plan id", reqID)
	if !ok {
		return
	}
	req := &coreAPIModel.ActionPlanPatchRequest{}
	if _, ok = h.readWorkflowBody(c, req, false, reqID); !ok {
		return
	}
	patch, err := converter.ActionPlanPatchAPIToActionPlanPatchEntity(req)
	if err != nil {
		log.Error("invalid action plan date", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("dates must use the format YYYY-MM-DD"), nil)
		return
	}

	if errResp := h.Options.DeviationWorkflowService.UpdateActionPlan(c.Request.Context(), reqUUID, planUUID, patch); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationWorkflow: update action plan completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "action plan updated successfully", nil)
}

// DeleteActionPlanHandler deletes an action plan (DELETE /:id/action-plans/:planId).
func (h CoreHandlerRegistry) DeleteActionPlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: delete action plan started", reqID)

	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	planUUID, ok := parseUUIDParam(c, "planId", "action plan id", reqID)
	if !ok {
		return
	}

	if errResp := h.Options.DeviationWorkflowService.DeleteActionPlan(c.Request.Context(), reqUUID, planUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationWorkflow: delete action plan completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "action plan deleted successfully", nil)
}

// DecideApprovalHandler records the assigned PQ Head's approval decision (PATCH /:id/approval).
// The body is JSON, or multipart with "data", "attachments" and "attachmentTypes".
// The deciding user comes from the session in the service and repo, never from the body.
func (h CoreHandlerRegistry) DecideApprovalHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: decide approval started", reqID)

	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	req := &coreAPIModel.ApprovalRequest{}
	files, ok := h.readWorkflowBody(c, req, true, reqID)
	if !ok {
		return
	}

	errResp := h.Options.DeviationWorkflowService.DecideApproval(c.Request.Context(), reqUUID,
		converter.ApprovalAPIToApprovalDecisionEntity(req), files)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationWorkflow: decide approval completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "approval decision recorded successfully", nil)
}

// SaveCapaImplementationHandler saves the QA Manager's CAPA implementation data
// (PATCH /:id/capa-implementation). The body is JSON, or multipart with "data", "attachments"
// and "attachmentTypes". The acting user comes from the session, never from the body.
func (h CoreHandlerRegistry) SaveCapaImplementationHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: save capa implementation started", reqID)
	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	req := &coreAPIModel.CapaImplementationRequest{}
	files, ok := h.readWorkflowBody(c, req, true, reqID)
	if !ok {
		return
	}
	in, err := converter.CapaImplementationAPIToCapaImplementationEntity(req)
	if err != nil {
		log.Error("invalid capa implementation date", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("dates must use the format YYYY-MM-DD"), nil)
		return
	}
	// Binding validates UUID format in JSON bodies; re-check here so multipart "data" is covered
	// and so values are canonical.
	for i := range in.PlanUpdates {
		id, perr := uuid.Parse(in.PlanUpdates[i].PlanUUID)
		if perr != nil {
			log.Error("invalid plan uuid", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid action plan id"), nil)
			return
		}
		in.PlanUpdates[i].PlanUUID = id.String()
	}
	deleteUUIDs := make([]string, 0, len(req.DeleteAttachmentUUIDs))
	for _, raw := range req.DeleteAttachmentUUIDs {
		id, perr := uuid.Parse(strings.TrimSpace(raw))
		if perr != nil {
			log.Error("invalid attachment uuid", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid attachment id"), nil)
			return
		}
		deleteUUIDs = append(deleteUUIDs, id.String())
	}
	if errResp := h.Options.DeviationWorkflowService.SaveCapaImplementation(c.Request.Context(), reqUUID, in, files, deleteUUIDs); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}
	log.Info("core>web>deviationWorkflow: save capa implementation completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "capa implementation saved successfully", nil)
}

// DecideEffectivenessHandler records the QA Manager's CAPA effectiveness decision
// (PATCH /:id/effectiveness). The body is JSON, or multipart with "data", "attachments" and
// "attachmentTypes". The acting user comes from the session, never from the body.
func (h CoreHandlerRegistry) DecideEffectivenessHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationWorkflow: decide effectiveness started", reqID)
	reqUUID, ok := parseUUIDParam(c, "id", "deviationRequest id", reqID)
	if !ok {
		return
	}
	req := &coreAPIModel.EffectivenessRequest{}
	files, ok := h.readWorkflowBody(c, req, true, reqID)
	if !ok {
		return
	}
	errResp := h.Options.DeviationWorkflowService.DecideEffectiveness(c.Request.Context(), reqUUID,
		converter.EffectivenessAPIToEffectivenessDecisionEntity(req), files)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}
	log.Info("core>web>deviationWorkflow: decide effectiveness completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "effectiveness decision recorded successfully", nil)
}
