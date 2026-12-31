package repo

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type DeviationRequestRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationRequestRepoImpl(db *sqlx.DB) (*DeviationRequestRepoImpl, error) {
	return &DeviationRequestRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationRequestRepoImpl) CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: CreateDeviationRequest started", reqID)

	query := "INSERT INTO deviation_requests (uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, is_request_feasible, feasibility_remark, risk_status, investigation_remark, capa_remark, is_request_approved, approval_details, is_capa_effective, effectiveness_remarks, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationRequest.UUID, deviationRequest.DeviationRequestNo, deviationRequest.Type, deviationRequest.Description, deviationRequest.Criticality, deviationRequest.Plant.ID, deviationRequest.BuID, deviationRequest.Product.ID, deviationRequest.AffectedQuantity, deviationRequest.SupplierName, deviationRequest.ValidityTill, deviationRequest.AffectedProcess, deviationRequest.RequiredCondition, deviationRequest.ActualDeviation, deviationRequest.ReasonForRequest, deviationRequest.PotentialImpact, deviationRequest.ReferenceComment, deviationRequest.IsRequestFeasible, deviationRequest.FeasibilityRemark, deviationRequest.RiskStatus, deviationRequest.InvestigationRemark, deviationRequest.CapaRemark, deviationRequest.IsRequestApproved, deviationRequest.ApprovalDetails, deviationRequest.IsCapaEffective, deviationRequest.EffectivenessRemarks, deviationRequest.Status, deviationRequest.CreatedBy, deviationRequest.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationRequestID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: CreateDeviationRequest completed & deviation request id is "+strconv.Itoa(int(deviationRequestID)), reqID)
	return int(deviationRequestID), nil
}

// CreateDeviationRequestWithAttachments inserts a deviation request and its attachment rows in one transaction.
// Any failure rolls back everything and returns a client-safe error.
func (r *DeviationRequestRepoImpl) CreateDeviationRequestWithAttachments(ctx context.Context, deviationRequest entity.DeviationRequest, attachments []entity.DeviationAttachment) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: CreateDeviationRequestWithAttachments started", reqID)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDeviationRequestWithAttachments begin failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback() // no-op after a successful Commit

	const query = "INSERT INTO deviation_requests (uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, is_request_feasible, feasibility_remark, risk_status, investigation_remark, capa_remark, is_request_approved, approval_details, is_capa_effective, effectiveness_remarks, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := tx.ExecContext(ctx, query, deviationRequest.UUID, deviationRequest.DeviationRequestNo, deviationRequest.Type, deviationRequest.Description, deviationRequest.Criticality, deviationRequest.Plant.ID, deviationRequest.BuID, deviationRequest.Product.ID, deviationRequest.AffectedQuantity, deviationRequest.SupplierName, deviationRequest.ValidityTill, deviationRequest.AffectedProcess, deviationRequest.RequiredCondition, deviationRequest.ActualDeviation, deviationRequest.ReasonForRequest, deviationRequest.PotentialImpact, deviationRequest.ReferenceComment, deviationRequest.IsRequestFeasible, deviationRequest.FeasibilityRemark, deviationRequest.RiskStatus, deviationRequest.InvestigationRemark, deviationRequest.CapaRemark, deviationRequest.IsRequestApproved, deviationRequest.ApprovalDetails, deviationRequest.IsCapaEffective, deviationRequest.EffectivenessRemarks, deviationRequest.Status, deviationRequest.CreatedBy, deviationRequest.UpdatedBy)
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDeviationRequestWithAttachments insert failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDeviationRequestWithAttachments last insert id failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	deviationRequestID := int(lastID)

	for _, attachment := range attachments {
		if _, errResp := insertDeviationAttachmentTx(ctx, tx, deviationRequestID, attachment); errResp != nil {
			return 0, errResp
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>deviationRequest: CreateDeviationRequestWithAttachments commit failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: CreateDeviationRequestWithAttachments completed & deviation request id is "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequestID, nil
}

func (r *DeviationRequestRepoImpl) PartialUpdateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest:  PartialUpdateDeviationRequest started for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if deviationRequest.ActualDeviation != "" {
		columns = append(columns, "actual_deviation=?")
		args = append(args, deviationRequest.ActualDeviation)
	}

	if deviationRequest.AffectedProcess != "" {
		columns = append(columns, "affected_process=?")
		args = append(args, deviationRequest.AffectedProcess)
	}

	if deviationRequest.AffectedQuantity != "" {
		columns = append(columns, "affected_quantity=?")
		args = append(args, deviationRequest.AffectedQuantity)
	}

	if deviationRequest.ApprovalDetails != "" {
		columns = append(columns, "approval_details=?")
		args = append(args, deviationRequest.ApprovalDetails)
	}

	if deviationRequest.BuID != 0 {
		columns = append(columns, "bu_id=?")
		args = append(args, deviationRequest.BuID)
	}

	if deviationRequest.CapaRemark != "" {
		columns = append(columns, "capa_remark=?")
		args = append(args, deviationRequest.CapaRemark)
	}

	if deviationRequest.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, deviationRequest.CreatedBy)
	}

	if deviationRequest.Criticality != "" {
		columns = append(columns, "criticality=?")
		args = append(args, deviationRequest.Criticality)
	}

	if deviationRequest.Description != "" {
		columns = append(columns, "description=?")
		args = append(args, deviationRequest.Description)
	}

	if deviationRequest.DeviationRequestNo != "" {
		columns = append(columns, "deviation_request_no=?")
		args = append(args, deviationRequest.DeviationRequestNo)
	}

	if deviationRequest.EffectivenessRemarks != "" {
		columns = append(columns, "effectiveness_remarks=?")
		args = append(args, deviationRequest.EffectivenessRemarks)
	}

	if deviationRequest.FeasibilityRemark != "" {
		columns = append(columns, "feasibility_remark=?")
		args = append(args, deviationRequest.FeasibilityRemark)
	}

	if deviationRequest.InvestigationRemark != "" {
		columns = append(columns, "investigation_remark=?")
		args = append(args, deviationRequest.InvestigationRemark)
	}

	if deviationRequest.IsCapaEffective != "" {
		columns = append(columns, "is_capa_effective=?")
		args = append(args, deviationRequest.IsCapaEffective)
	}

	if deviationRequest.IsRequestApproved != "" {
		columns = append(columns, "is_request_approved=?")
		args = append(args, deviationRequest.IsRequestApproved)
	}

	if deviationRequest.IsRequestFeasible != "" {
		columns = append(columns, "is_request_feasible=?")
		args = append(args, deviationRequest.IsRequestFeasible)
	}

	if deviationRequest.Plant.ID != 0 {
		columns = append(columns, "plant_id=?")
		args = append(args, deviationRequest.Plant.ID)
	}

	if deviationRequest.PotentialImpact != "" {
		columns = append(columns, "potential_impact=?")
		args = append(args, deviationRequest.PotentialImpact)
	}

	if deviationRequest.Product.ID != 0 {
		columns = append(columns, "product_id=?")
		args = append(args, deviationRequest.Product.ID)
	}

	if deviationRequest.ReasonForRequest != "" {
		columns = append(columns, "reason_for_request=?")
		args = append(args, deviationRequest.ReasonForRequest)
	}

	if deviationRequest.ReferenceComment != "" {
		columns = append(columns, "reference_comment=?")
		args = append(args, deviationRequest.ReferenceComment)
	}

	if deviationRequest.RequiredCondition != "" {
		columns = append(columns, "required_condition=?")
		args = append(args, deviationRequest.RequiredCondition)
	}

	if deviationRequest.RiskStatus != "" {
		columns = append(columns, "risk_status=?")
		args = append(args, deviationRequest.RiskStatus)
	}

	if deviationRequest.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, deviationRequest.Status)
	}

	if deviationRequest.SupplierName != "" {
		columns = append(columns, "supplier_name=?")
		args = append(args, deviationRequest.SupplierName)
	}

	if deviationRequest.Type != "" {
		columns = append(columns, "type=?")
		args = append(args, deviationRequest.Type)
	}

	if deviationRequest.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, deviationRequest.UpdatedBy)
	}

	if !deviationRequest.ValidityTill.IsZero() {
		columns = append(columns, "validity_till=?")
		args = append(args, deviationRequest.ValidityTill)
	}

	args = append(args, deviationRequest.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE deviation_requests SET " + columnStr + " WHERE  id=?  AND deviation_requests.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>deviationRequest: PartialUpdateDeviationRequest completed for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)
	return nil
}

func (r *DeviationRequestRepoImpl) DeleteDeviationRequest(ctx context.Context, deviationRequestID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: DeleteDeviationRequest started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	query := "UPDATE deviation_requests SET deleted_at = ? WHERE id = ?"

	_, err := r.db.Exec(query, time.Now(), deviationRequestID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: DeleteDeviationRequest completed for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	return nil
}

func (r *DeviationRequestRepoImpl) GetDeviationRequestbyID(ctx context.Context, deviationRequestID int) (entity.DeviationRequest, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: GetDeviationRequestbyID started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	query := "SELECT * FROM deviation_requests WHERE deviation_requests.id=? AND deviation_requests.deleted_at IS NULL"

	deviationRequestModel := model.DeviationRequest{}
	deviationRequestEntity := entity.DeviationRequest{}

	err := r.db.Get(&deviationRequestModel, query, deviationRequestID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return deviationRequestEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	deviationRequestEntity = converter.DeviationRequestModelToDeviationRequestEntity(deviationRequestModel)

	log.Info("core>repo>deviationRequest: GetDeviationRequestbyID completed for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequestEntity, nil
}

func (r *DeviationRequestRepoImpl) ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationRequest, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: ListDeviationRequest started", reqID)

	queryStatement := "SELECT * FROM deviation_requests "

	modelmap := model.DeviationRequestModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND deviation_requests.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  deviation_requests.deleted_at IS NULL "
	}

	whereString := strings.Join(whereStr, " AND ")
	whereString = "WHERE " + whereString

	queryStatement = queryStatement + whereString + nullString

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)
	queryStatement = queryStatement + sortStr

	var limitQueryStmt string

	emptySortOption := filters.SortOption{}

	totalRecordQueryStatement := "SELECT COUNT(id) as totalRecords FROM (" + queryStatement + ") as result  "
	var count int
	err := r.db.Get(&count, totalRecordQueryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if filter.Page == 0 && len(filter.Filters) == 0 && filter.SortOption == emptySortOption {
		limitQueryStmt = queryStatement

	} else if filter.Page == 0 || filter.Page != 0 || len(filter.Filters) > 0 || filter.SortOption != emptySortOption {
		if filter.Page == 0 {
			filter.Page = 1
		}

		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)
		limitQueryStmt = queryStatement + " LIMIT ?,?"
		args = append(args, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	deviationRequestsModel := []model.DeviationRequest{}

	err = r.db.Select(&deviationRequestsModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationRequestEntities := []entity.DeviationRequest{}

	for _, deviationRequestModel := range deviationRequestsModel {
		deviationRequestEntity := converter.DeviationRequestModelToDeviationRequestEntity(deviationRequestModel)
		deviationRequestEntities = append(deviationRequestEntities, deviationRequestEntity)
	}

	log.Info("core>repo>deviationRequest: ListDeviationRequest completed", reqID)
	return count, deviationRequestEntities, nil
}

func (r *DeviationRequestRepoImpl) GetDeviationRequestDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationRequest, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: GetDeviationRequestDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationRequestModel := model.DeviationRequest{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationRequestModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationRequestEntity := converter.DeviationRequestModelToDeviationRequestEntity(deviationRequestModel)

	log.Info("core>repo>deviationRequest: GetDeviationRequestDetails completed", reqID)
	return &deviationRequestEntity, nil
}
