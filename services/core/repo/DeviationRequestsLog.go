package repo

import (
	"context"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type DeviationRequestsLogRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationRequestsLogRepoImpl(db *sqlx.DB) (*DeviationRequestsLogRepoImpl, error) {
	return &DeviationRequestsLogRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationRequestsLogRepoImpl) CreateDeviationRequestsLog(ctx context.Context, deviationRequestsLog entity.DeviationRequestsLog) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequestsLog: CreateDeviationRequestsLog started", reqID)

	query := "INSERT INTO deviation_requests_logs (deviation_request_id, deviation_workflow_steps_id, deviation_request_no, deviation_type, deviation_description, criticality, plant_id, bu_id, product_id, item_code, batch_no, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, is_request_feasible, feasibility_remark, risk_status, investigation_remark, capa_remark, is_request_approved, approval_details, is_capa_effective, effectiveness_remarks, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationRequestsLog.DeviationRequest.ID, deviationRequestsLog.DeviationWorkflowSteps.ID, deviationRequestsLog.DeviationRequestNo, deviationRequestsLog.DeviationType, deviationRequestsLog.DeviationDescription, deviationRequestsLog.Criticality, deviationRequestsLog.Plant.ID, deviationRequestsLog.BuID, deviationRequestsLog.Product.ID, deviationRequestsLog.ItemCode, deviationRequestsLog.BatchNo, deviationRequestsLog.AffectedQuantity, deviationRequestsLog.SupplierName, deviationRequestsLog.ValIDityTill, deviationRequestsLog.AffectedProcess, deviationRequestsLog.RequiredCondition, deviationRequestsLog.ActualDeviation, deviationRequestsLog.ReasonForRequest, deviationRequestsLog.PotentialImpact, deviationRequestsLog.ReferenceComment, deviationRequestsLog.IsRequestFeasible, deviationRequestsLog.FeasibilityRemark, deviationRequestsLog.RiskStatus, deviationRequestsLog.InvestigationRemark, deviationRequestsLog.CapaRemark, deviationRequestsLog.IsRequestApproved, deviationRequestsLog.ApprovalDetails, deviationRequestsLog.IsCapaEffective, deviationRequestsLog.EffectivenessRemarks, deviationRequestsLog.Status, deviationRequestsLog.CreatedBy, deviationRequestsLog.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationRequestsLogID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequestsLog: CreateDeviationRequestsLog completed & deviation requests log id is "+strconv.Itoa(int(deviationRequestsLogID)), reqID)
	return int(deviationRequestsLogID), nil
}

func (r *DeviationRequestsLogRepoImpl) GetDeviationRequestsLogbyID(ctx context.Context, deviationRequestsLogID int) (entity.DeviationRequestsLog, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequestsLog: GetDeviationRequestsLogbyID started for deviation requests log id "+strconv.Itoa(deviationRequestsLogID), reqID)

	query := "SELECT * FROM deviation_requests_logs WHERE deviation_requests_logs.id=? "

	deviationRequestsLogModel := model.DeviationRequestsLog{}
	deviationRequestsLogEntity := entity.DeviationRequestsLog{}

	err := r.db.Get(&deviationRequestsLogModel, query, deviationRequestsLogID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return deviationRequestsLogEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	deviationRequestsLogEntity = converter.DeviationRequestsLogModelToDeviationRequestsLogEntity(deviationRequestsLogModel)

	log.Info("core>repo>deviationRequestsLog: GetDeviationRequestsLogbyID completed for deviation requests log id "+strconv.Itoa(deviationRequestsLogID), reqID)
	return deviationRequestsLogEntity, nil
}

func (r *DeviationRequestsLogRepoImpl) GetDeviationRequestsLogDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationRequestsLog, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequestsLog: GetDeviationRequestsLogDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationRequestsLogModel := model.DeviationRequestsLog{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationRequestsLogModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationRequestsLogEntity := converter.DeviationRequestsLogModelToDeviationRequestsLogEntity(deviationRequestsLogModel)

	log.Info("core>repo>deviationRequestsLog: GetDeviationRequestsLogDetails completed", reqID)
	return &deviationRequestsLogEntity, nil
}
