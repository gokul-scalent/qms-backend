package repo

import (
	"context"
	"database/sql"
	stdErrors "errors"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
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
	"github.com/scalent.io/qms-backend/pkg/utils"
)

// deviationRequestColumns is the explicit column list scanned into model.DeviationRequest.
const deviationRequestColumns = "id, uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, is_request_approved, approval_details, is_capa_effective, effectiveness_remarks, status, created_by, updated_by, created_at, updated_at, deleted_at"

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

	query := "INSERT INTO deviation_requests (uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, is_request_approved, approval_details, is_capa_effective, effectiveness_remarks, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationRequest.UUID, deviationRequest.DeviationRequestNo, deviationRequest.Type, deviationRequest.Description, deviationRequest.Criticality, deviationRequest.Plant.ID, deviationRequest.BuID, deviationRequest.Product.ID, deviationRequest.AffectedQuantity, deviationRequest.SupplierName, deviationRequest.ValidityTill, deviationRequest.AffectedProcess, deviationRequest.RequiredCondition, deviationRequest.ActualDeviation, deviationRequest.ReasonForRequest, deviationRequest.PotentialImpact, deviationRequest.ReferenceComment, deviationRequest.IsRequestApproved, deviationRequest.ApprovalDetails, deviationRequest.IsCapaEffective, deviationRequest.EffectivenessRemarks, deviationRequest.Status, deviationRequest.CreatedBy, deviationRequest.UpdatedBy)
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

	const query = "INSERT INTO deviation_requests (uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, is_request_approved, approval_details, is_capa_effective, effectiveness_remarks, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := tx.ExecContext(ctx, query, deviationRequest.UUID, deviationRequest.DeviationRequestNo, deviationRequest.Type, deviationRequest.Description, deviationRequest.Criticality, deviationRequest.Plant.ID, deviationRequest.BuID, deviationRequest.Product.ID, deviationRequest.AffectedQuantity, deviationRequest.SupplierName, deviationRequest.ValidityTill, deviationRequest.AffectedProcess, deviationRequest.RequiredCondition, deviationRequest.ActualDeviation, deviationRequest.ReasonForRequest, deviationRequest.PotentialImpact, deviationRequest.ReferenceComment, deviationRequest.IsRequestApproved, deviationRequest.ApprovalDetails, deviationRequest.IsCapaEffective, deviationRequest.EffectivenessRemarks, deviationRequest.Status, deviationRequest.CreatedBy, deviationRequest.UpdatedBy)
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

// CreateDraftDeviationRequest inserts a DRAFT deviation request, its first workflow step, the Initiator
// step-user and the attachment rows in one transaction, and returns the new request uuid.
// The request number column is NOT NULL UNIQUE until migration M3 is applied, so it holds the
// placeholder DRAFT/<uuid> (ASSUMED fallback, design OQ 16). No sequence is read, no CFT row is
// written and the products row is not changed.
func (r *DeviationRequestRepoImpl) CreateDraftDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest, createdBy int, attachments []entity.DeviationAttachment) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: CreateDraftDeviationRequest started", reqID)

	if createdBy <= 0 {
		return "", errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest begin failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback() // no-op after a successful Commit

	refs, errResp := resolveDeviationRefs(ctx, tx, deviationRequest.PlantUUID, deviationRequest.BuUUID, deviationRequest.ProductUUID)
	if errResp != nil {
		return "", errResp
	}

	requestUUID := uuid.New().String()
	const insertRequest = "INSERT INTO deviation_requests (uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, status, created_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
	result, err := tx.ExecContext(ctx, insertRequest, requestUUID, commonConstants.DEVIATION_REQUEST_NO_DRAFT_PREFIX+requestUUID, deviationRequest.Type, deviationRequest.Description, deviationRequest.Criticality, refs.PlantID, refs.BuID, refs.ProductID, deviationRequest.AffectedQuantity, deviationRequest.SupplierName, deviationRequest.ValidityTill, deviationRequest.AffectedProcess, deviationRequest.RequiredCondition, deviationRequest.ActualDeviation, deviationRequest.ReasonForRequest, deviationRequest.PotentialImpact, deviationRequest.ReferenceComment, commonConstants.DEVIATION_REQUEST_STATUS_DRAFT, createdBy)
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest insert request failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	requestID, err := result.LastInsertId()
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest last insert id failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	now := time.Now()
	const insertStep = "INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status, started_at) VALUES(?, ?, ?, ?, ?)"
	result, err = tx.ExecContext(ctx, insertStep, requestID, commonConstants.STEP_NAME_DEVIATION_REQUEST, 1, commonConstants.STEP_STATUS_IN_PROGRESS, now)
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest insert step failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	stepID, err := result.LastInsertId()
	if err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest step last insert id failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	const insertStepUser = "INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES(?, ?, ?, ?)"
	if _, err := tx.ExecContext(ctx, insertStepUser, stepID, createdBy, commonConstants.STEP_USER_STATUS_IN_PROGRESS, now); err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest insert step user failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	for _, attachment := range attachments {
		if _, errResp := insertDeviationAttachmentTx(ctx, tx, int(requestID), attachment); errResp != nil {
			return "", errResp
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>deviationRequest: CreateDraftDeviationRequest commit failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: CreateDraftDeviationRequest completed", reqID)
	return requestUUID, nil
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

	if deviationRequest.AffectedProcess != nil {
		columns = append(columns, "affected_process=?")
		args = append(args, *deviationRequest.AffectedProcess)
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

	if deviationRequest.IsCapaEffective != "" {
		columns = append(columns, "is_capa_effective=?")
		args = append(args, deviationRequest.IsCapaEffective)
	}

	if deviationRequest.IsRequestApproved != "" {
		columns = append(columns, "is_request_approved=?")
		args = append(args, deviationRequest.IsRequestApproved)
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

	if deviationRequest.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, deviationRequest.Status)
	}

	if deviationRequest.SupplierName != nil {
		columns = append(columns, "supplier_name=?")
		args = append(args, *deviationRequest.SupplierName)
	}

	if deviationRequest.Type != "" {
		columns = append(columns, "type=?")
		args = append(args, deviationRequest.Type)
	}

	if deviationRequest.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, deviationRequest.UpdatedBy)
	}

	if deviationRequest.ValidityTill != nil {
		columns = append(columns, "validity_till=?")
		args = append(args, *deviationRequest.ValidityTill)
	}

	args = append(args, deviationRequest.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE deviation_requests SET " + columnStr + " WHERE  id=?  AND deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>deviationRequest: PartialUpdateDeviationRequest completed for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)
	return nil
}

// deviationLockedRow is the state read under FOR UPDATE before a partial update.
type deviationLockedRow struct {
	ID        int           `db:"id"`
	Status    string        `db:"status"`
	PlantID   int           `db:"plant_id"`
	BuID      int           `db:"bu_id"`
	ProductID int           `db:"product_id"`
	CreatedBy sql.NullInt64 `db:"created_by"`
}

// changedColumns builds the SET fragments and arguments of a partial update from the non-nil patch
// fields. It is pure (no I/O) so it can be unit-tested.
//   - A nil field is not sent and writes nothing. A non-nil optional field (supplier name, affected
//     process, validity date) is written even when empty.
//   - A sent empty required field returns 400 instead of clearing the column (R6.15).
//   - A plant or BU equal to the stored value is a no-op and is not written (R6.10).
//   - uuid, created_by, deviation_request_no and created_at are never written (R6.9); updated_by is
//     added by the caller.
func changedColumns(patch entity.DeviationRequestPatch, current deviationLockedRow) ([]string, []interface{}, errors.Response) {
	columns := []string{}
	args := []interface{}{}
	add := func(column string, value interface{}) {
		columns = append(columns, column+"=?")
		args = append(args, value)
	}
	var badField string
	required := func(column, field string, v *string) {
		if v == nil || badField != "" {
			return
		}
		if strings.TrimSpace(*v) == "" {
			badField = field
			return
		}
		add(column, *v)
	}
	requiredID := func(column, field string, v *int, stored int) {
		if v == nil || badField != "" {
			return
		}
		if *v <= 0 {
			badField = field
			return
		}
		if *v != stored {
			add(column, *v)
		}
	}
	optional := func(column string, v *string) {
		if v != nil {
			add(column, *v)
		}
	}

	required("type", commonConstants.DEVIATION_FIELD_TYPE, patch.Type)
	required("description", commonConstants.DEVIATION_FIELD_DESCRIPTION, patch.Description)
	required("criticality", commonConstants.DEVIATION_FIELD_CRITICALITY, patch.Criticality)
	requiredID("plant_id", commonConstants.DEVIATION_FIELD_PLANT, patch.PlantID, current.PlantID)
	requiredID("bu_id", commonConstants.DEVIATION_FIELD_BUSINESS_UNIT, patch.BuID, current.BuID)
	if patch.ProductID != nil && badField == "" {
		if *patch.ProductID <= 0 {
			badField = commonConstants.DEVIATION_FIELD_PRODUCT
		} else {
			add("product_id", *patch.ProductID)
		}
	}
	required("affected_quantity", commonConstants.DEVIATION_FIELD_AFFECTED_QUANTITY, patch.AffectedQuantity)
	optional("supplier_name", patch.SupplierName)
	if patch.ValidityTill != nil {
		add("validity_till", *patch.ValidityTill)
	}
	optional("affected_process", patch.AffectedProcess)
	required("required_condition", commonConstants.DEVIATION_FIELD_REQUIRED_CONDITION, patch.RequiredCondition)
	required("actual_deviation", commonConstants.DEVIATION_FIELD_ACTUAL_DEVIATION, patch.ActualDeviation)
	required("reason_for_request", commonConstants.DEVIATION_FIELD_REASON, patch.ReasonForRequest)
	required("potential_impact", commonConstants.DEVIATION_FIELD_POTENTIAL_IMPACT, patch.PotentialImpact)
	required("reference_comment", commonConstants.DEVIATION_FIELD_REFERENCE_COMMENT, patch.ReferenceComment)
	// Enum columns: an empty value is not a valid enum member, so it is rejected like a required field.
	required("is_request_approved", "isRequestApproved", patch.IsRequestApproved)
	optional("approval_details", patch.ApprovalDetails)
	required("is_capa_effective", "isCapaEffective", patch.IsCapaEffective)
	optional("effectiveness_remarks", patch.EffectivenessRemarks)

	if badField != "" {
		return nil, nil, errors.ResponseBadRequestError(badField + " must not be empty")
	}
	return columns, args, nil
}

// PartialUpdateDeviationRequestWithAttachments updates the non-nil patch fields, soft-deletes the listed
// attachments and inserts the new ones in a single transaction, addressed by request UUID. The request
// row is locked first so the checks and the writes see the same state. Order of checks after the lock:
// 404 (no row), 403 (acting user is not the creator), 400 (plant/BU change on a non-DRAFT request),
// 409 (status is not DRAFT). When submit is true the DRAFT request then continues into the submission
// sequence on the same transaction and the returned DeviationSubmission is filled; otherwise it is zero.
func (r *DeviationRequestRepoImpl) PartialUpdateDeviationRequestWithAttachments(ctx context.Context, requestUUID string, actingUserID int, patch entity.DeviationRequestPatch, newAttachments []entity.DeviationAttachment, deleteAttachmentUUIDs []string, submit bool) (entity.DeviationSubmission, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments started", reqID)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments begin failed: "+err.Error(), reqID)
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback() // no-op after a successful Commit

	var current deviationLockedRow
	const lockQuery = "SELECT id, status, plant_id, bu_id, product_id, created_by FROM deviation_requests WHERE uuid = ? AND deleted_at IS NULL FOR UPDATE"
	if err := tx.GetContext(ctx, &current, lockQuery, requestUUID); err != nil {
		log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments lock failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.DeviationSubmission{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	deviationRequestID := current.ID

	if !current.CreatedBy.Valid || int(current.CreatedBy.Int64) != actingUserID {
		log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments rejected: user is not the creator", reqID)
		return entity.DeviationSubmission{}, errors.ResponseForbiddenRequestError(errors.FORBIDDEN_ERROR)
	}

	// Resolve the UUID input to IDs under the lock; the lock rule below compares stored and resolved IDs.
	if errResp := resolvePatchRefs(ctx, tx, current, &patch); errResp != nil {
		return entity.DeviationSubmission{}, errResp
	}
	if entity.PlantBUChangeRejected(current.Status, current.PlantID, current.BuID, patch.PlantID, patch.BuID) {
		log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments rejected plant/BU change for status "+current.Status, reqID)
		return entity.DeviationSubmission{}, errors.ResponseBadRequestError("plant and business unit cannot be changed after the request is submitted")
	}
	if current.Status != commonConstants.DEVIATION_REQUEST_STATUS_DRAFT {
		log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments rejected: status is "+current.Status, reqID)
		return entity.DeviationSubmission{}, errors.ResponseConflictError("request is not open for changes")
	}

	columns, args, errResp := changedColumns(patch, current)
	if errResp != nil {
		return entity.DeviationSubmission{}, errResp
	}
	if len(columns) > 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, actingUserID, deviationRequestID)
		query := "UPDATE deviation_requests SET " + strings.Join(columns, ", ") + " WHERE id=? AND deleted_at IS NULL"
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments update failed: "+err.Error(), reqID)
			return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	if len(deleteAttachmentUUIDs) > 0 {
		if errResp := softDeleteDeviationAttachmentsTx(ctx, tx, deviationRequestID, deleteAttachmentUUIDs); errResp != nil {
			return entity.DeviationSubmission{}, errResp
		}
	}

	for _, attachment := range newAttachments {
		if _, errResp := insertDeviationAttachmentTx(ctx, tx, deviationRequestID, attachment); errResp != nil {
			return entity.DeviationSubmission{}, errResp
		}
	}

	var submission entity.DeviationSubmission
	if submit {
		submission, errResp = submitExistingInTx(ctx, tx, deviationRequestID, actingUserID, patch.PartNo, patch.SerialNo)
		if errResp != nil {
			return entity.DeviationSubmission{}, errResp
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments commit failed: "+err.Error(), reqID)
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: PartialUpdateDeviationRequestWithAttachments completed", reqID)
	return submission, nil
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

	query := "SELECT " + deviationRequestColumns + " FROM deviation_requests WHERE deviation_requests.id=? AND deleted_at IS NULL"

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

// GetDeviationRequestByUUID returns the non-deleted request with the given uuid.
// No row is a 404; any other error is logged and returned as a generic 500.
func (r *DeviationRequestRepoImpl) GetDeviationRequestByUUID(ctx context.Context, requestUUID string) (entity.DeviationRequest, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: GetDeviationRequestByUUID started", reqID)

	const query = "SELECT " + deviationRequestColumns + " FROM deviation_requests WHERE uuid = ? AND deleted_at IS NULL"

	var m model.DeviationRequest
	if err := r.db.GetContext(ctx, &m, query, requestUUID); err != nil {
		log.Error("core>repo>deviationRequest: GetDeviationRequestByUUID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.DeviationRequest{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.DeviationRequest{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: GetDeviationRequestByUUID completed", reqID)
	return converter.DeviationRequestModelToDeviationRequestEntity(m), nil
}

// SoftDeleteDeviationRequestByUUID sets deleted_at on the non-deleted request with the given uuid.
// It returns 404 when no row was affected.
func (r *DeviationRequestRepoImpl) SoftDeleteDeviationRequestByUUID(ctx context.Context, requestUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: SoftDeleteDeviationRequestByUUID started", reqID)

	const query = "UPDATE deviation_requests SET deleted_at = ? WHERE uuid = ? AND deleted_at IS NULL"
	result, err := r.db.ExecContext(ctx, query, time.Now(), requestUUID)
	if err != nil {
		log.Error("core>repo>deviationRequest: SoftDeleteDeviationRequestByUUID failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Error("core>repo>deviationRequest: SoftDeleteDeviationRequestByUUID rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if affected == 0 {
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>deviationRequest: SoftDeleteDeviationRequestByUUID completed", reqID)
	return nil
}

// deviationListSelect is the explicit column list of the joined list query. Aliases match model.DeviationListRow.
// Numeric IDs are used only in the joins and are never selected.
const deviationListSelect = "SELECT dr.uuid AS uuid, dr.deviation_request_no AS deviation_request_no, dr.type AS type, dr.criticality AS criticality, dr.status AS status, dr.created_at AS created_at, " +
	"p.uuid AS plant_uuid, p.plant_name AS plant_name, bu.uuid AS bu_uuid, bu.name AS bu_name, pr.uuid AS product_uuid, pr.product_name AS product_name, " +
	"cu.uuid AS creator_uuid, cu.first_name AS creator_first_name, cu.last_name AS creator_last_name, " +
	"cs.step_name AS current_step_name, ap.completed_at AS approved_at, au.uuid AS approver_uuid, au.first_name AS approver_first_name, au.last_name AS approver_last_name "

// deviationListFrom holds the joins shared by the list query and the count query.
const deviationListFrom = "FROM deviation_requests dr " +
	"JOIN plants p ON p.id = dr.plant_id " +
	"JOIN business_units bu ON bu.id = dr.bu_id " +
	"JOIN products pr ON pr.id = dr.product_id " +
	"LEFT JOIN users cu ON cu.id = dr.created_by " +
	"LEFT JOIN deviation_workflow_steps cs ON cs.deviation_request_id = dr.id " +
	"AND cs.sequence_no = (SELECT MAX(s.sequence_no) FROM deviation_workflow_steps s WHERE s.deviation_request_id = dr.id) " +
	"LEFT JOIN deviation_workflow_steps ap ON ap.deviation_request_id = dr.id AND ap.step_name = ? AND ap.status = ? " +
	"LEFT JOIN deviation_workflow_steps_users apu ON apu.deviation_workflow_steps_id = ap.id AND apu.status = ? " +
	"LEFT JOIN users au ON au.id = apu.assigned_user_id "

// deviationListDefaultOrder is used when the client sends no valid sort. dr.id makes paging stable.
const deviationListDefaultOrder = " ORDER BY dr.created_at DESC, dr.id DESC"

// deviationVisibilityPredicate returns the single place that decides which requests a user may see in the
// list, and its three arguments. ASSUMED default (OQ 11 is open, R14.7): a user sees a request when they
// created it, have a workflow step-user row on it, or are a CFT member of it. SUPER_ADMIN, plant and BU
// scope add nothing until OQ 11 is answered. Change visibility here only.
func deviationVisibilityPredicate(userID int) (string, []interface{}) {
	const predicate = "(dr.created_by = ? " +
		"OR EXISTS (SELECT 1 FROM deviation_workflow_steps_users su JOIN deviation_workflow_steps st ON st.id = su.deviation_workflow_steps_id WHERE st.deviation_request_id = dr.id AND su.assigned_user_id = ?) " +
		"OR EXISTS (SELECT 1 FROM deviation_cft_members m WHERE m.deviation_request_id = dr.id AND m.user_id = ?))"
	return predicate, []interface{}{userID, userID, userID}
}

// buildDeviationListQueries builds the list query, the count query and their arguments. It is pure so it
// can be unit-tested. Only whitelisted filter and sort keys reach SQL (pkg/filter + DeviationRequestModelMap);
// every value is a bound parameter. The page is always bounded by LIMIT; a page below 1 means page 1.
func buildDeviationListQueries(userID int, filter *filters.ListFilter) (listQuery string, listArgs []interface{}, countQuery string, countArgs []interface{}) {
	joinArgs := []interface{}{commonConstants.STEP_NAME_DEVIATION_APPROVAL, commonConstants.STEP_STATUS_COMPLETED, commonConstants.STEP_USER_STATUS_COMPLETED}

	filterStrs, filterArgs := filterPkg.CreateFilterStr(filter.Filters, model.DeviationRequestModelMap)
	visibility, visibilityArgs := deviationVisibilityPredicate(userID)

	where := " WHERE dr.deleted_at IS NULL AND " + visibility
	whereArgs := append([]interface{}{}, visibilityArgs...)
	for _, f := range filterStrs {
		if f == "" {
			continue
		}
		where += " AND " + f
	}
	// CreateFilterStr returns args only for the conditions it kept; skipped empty conditions have none.
	whereArgs = append(whereArgs, filterArgs...)

	order := filterPkg.CreateSortStr(filter.SortOption, model.DeviationRequestModelMap)
	if order == "" {
		order = deviationListDefaultOrder
	} else {
		order += ", dr.id DESC"
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (page - 1)

	listQuery = deviationListSelect + deviationListFrom + where + order + " LIMIT ?,?"
	listArgs = append(append(append([]interface{}{}, joinArgs...), whereArgs...), offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

	countQuery = "SELECT COUNT(DISTINCT dr.id) " + deviationListFrom + where
	countArgs = append(append([]interface{}{}, joinArgs...), whereArgs...)
	return listQuery, listArgs, countQuery, countArgs
}

// ListDeviationRequest returns one page of the deviation requests visible to userID and the total number of
// visible matches. It runs two queries (list and count) regardless of page size.
func (r *DeviationRequestRepoImpl) ListDeviationRequest(ctx context.Context, userID int, filter *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: ListDeviationRequest started", reqID)

	if userID <= 0 {
		return 0, nil, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	if filter == nil {
		filter = &filters.ListFilter{}
	}

	listQuery, listArgs, countQuery, countArgs := buildDeviationListQueries(userID, filter)

	var count int
	if err := r.db.GetContext(ctx, &count, countQuery, countArgs...); err != nil {
		log.Error("core>repo>deviationRequest: ListDeviationRequest count failed: "+err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	rows := []model.DeviationListRow{}
	if err := r.db.SelectContext(ctx, &rows, listQuery, listArgs...); err != nil {
		log.Error("core>repo>deviationRequest: ListDeviationRequest select failed: "+err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	items := make([]entity.DeviationListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, converter.DeviationListRowToDeviationListItem(row))
	}

	log.Info("core>repo>deviationRequest: ListDeviationRequest completed", reqID)
	return count, items, nil
}

// Upper bounds of the detail queries. They keep each read bounded; they are far above real volumes
// (a request has a handful of steps and CFT members).
const (
	deviationDetailStepRowLimit = 500
	deviationDetailCftRowLimit  = 500
	deviationDetailPlanRowLimit = 1000
)

const deviationDetailRequestQuery = "SELECT dr.id AS id, dr.uuid AS uuid, dr.deviation_request_no AS deviation_request_no, dr.type AS type, dr.description AS description, dr.criticality AS criticality, " +
	"dr.affected_quantity AS affected_quantity, dr.supplier_name AS supplier_name, dr.validity_till AS validity_till, dr.affected_process AS affected_process, " +
	"dr.required_condition AS required_condition, dr.actual_deviation AS actual_deviation, dr.reason_for_request AS reason_for_request, dr.potential_impact AS potential_impact, " +
	"dr.reference_comment AS reference_comment, dr.is_request_approved AS is_request_approved, dr.approval_details AS approval_details, dr.is_capa_effective AS is_capa_effective, " +
	"dr.effectiveness_remarks AS effectiveness_remarks, dr.status AS status, dr.created_at AS created_at, dr.updated_at AS updated_at, " +
	"p.uuid AS plant_uuid, p.plant_name AS plant_name, bu.uuid AS bu_uuid, bu.name AS bu_name, " +
	"pr.uuid AS product_uuid, pr.product_name AS product_name, pr.part_no AS part_no, pr.product_serial_no AS product_serial_no, " +
	"cu.uuid AS creator_uuid, cu.first_name AS creator_first_name, cu.last_name AS creator_last_name " +
	"FROM deviation_requests dr " +
	"JOIN plants p ON p.id = dr.plant_id " +
	"JOIN business_units bu ON bu.id = dr.bu_id " +
	"JOIN products pr ON pr.id = dr.product_id " +
	"LEFT JOIN users cu ON cu.id = dr.created_by "

const deviationDetailStepsQuery = "SELECT st.id AS step_id, st.step_name AS step_name, st.sequence_no AS sequence_no, st.status AS status, st.started_at AS started_at, st.completed_at AS completed_at, " +
	"su.status AS user_status, u.uuid AS user_uuid, u.first_name AS user_first_name, u.last_name AS user_last_name " +
	"FROM deviation_workflow_steps st " +
	"LEFT JOIN deviation_workflow_steps_users su ON su.deviation_workflow_steps_id = st.id " +
	"LEFT JOIN users u ON u.id = su.assigned_user_id " +
	"WHERE st.deviation_request_id = ? ORDER BY st.sequence_no ASC, su.id ASC LIMIT ?"

const deviationDetailCftQuery = "SELECT m.user_id AS user_id, u.uuid AS user_uuid, u.first_name AS user_first_name, u.last_name AS user_last_name, " +
	"d.uuid AS department_uuid, d.department_name AS department_name, " +
	"m.is_request_feasible AS is_request_feasible, m.feasibility_remark AS feasibility_remark, m.risk_status AS risk_status, " +
	"m.is_validation_required AS is_validation_required, m.validation_remark AS validation_remark " +
	"FROM deviation_cft_members m " +
	"LEFT JOIN users u ON u.id = m.user_id " +
	"LEFT JOIN departments d ON d.id = m.department_id " +
	"WHERE m.deviation_request_id = ? AND m.deleted_at IS NULL ORDER BY m.id ASC LIMIT ?"

const deviationDetailPlansQuery = "SELECT ap.uuid AS uuid, ap.plan_type AS plan_type, ap.root_cause AS root_cause, ap.action_plan AS action_plan, ap.target_date AS target_date, " +
	"ap.implementation_date AS implementation_date, ap.remark AS remark, ap.status AS status, ap.created_by AS created_by, ap.created_at AS created_at, " +
	"ru.uuid AS responsible_uuid, ru.first_name AS responsible_first_name, ru.last_name AS responsible_last_name " +
	"FROM deviation_action_plan ap " +
	"LEFT JOIN users ru ON ru.id = ap.responsible_user " +
	"WHERE ap.deviation_request_id = ? AND ap.deleted_at IS NULL ORDER BY ap.id ASC LIMIT ?"

// GetDeviationDetail returns the full state of one request for the step-wise detail response. It runs
// five queries in one read-only transaction, whatever the number of CFT members, steps, plans or
// attachments: the request with its joins, the steps with their users, the CFT members, the action
// plans and the attachments. Rows are grouped in Go by created_by and user id. A request that does not
// exist or is not visible to userID (deviationVisibilityPredicate) is a 404, so existence is not
// revealed. No attachment content is read.
func (r *DeviationRequestRepoImpl) GetDeviationDetail(ctx context.Context, userID int, requestUUID string) (entity.DeviationDetail, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: GetDeviationDetail started", reqID)

	if userID <= 0 {
		return entity.DeviationDetail{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}
	fail := func(what string, err error) (entity.DeviationDetail, errors.Response) {
		log.Error("core>repo>deviationRequest: GetDeviationDetail "+what+" failed: "+err.Error(), reqID)
		return entity.DeviationDetail{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return fail("begin", err)
	}
	defer tx.Rollback() // read-only; nothing to commit

	visibility, visibilityArgs := deviationVisibilityPredicate(userID)
	query := deviationDetailRequestQuery + "WHERE dr.uuid = ? AND dr.deleted_at IS NULL AND " + visibility
	args := append([]interface{}{requestUUID}, visibilityArgs...)

	var reqRow model.DeviationDetailRequestRow
	if err := tx.GetContext(ctx, &reqRow, query, args...); err != nil {
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.DeviationDetail{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return fail("request", err)
	}

	var stepRows []model.DeviationDetailStepRow
	if err := tx.SelectContext(ctx, &stepRows, deviationDetailStepsQuery, reqRow.ID, deviationDetailStepRowLimit); err != nil {
		return fail("steps", err)
	}
	var cftRows []model.DeviationDetailCftRow
	if err := tx.SelectContext(ctx, &cftRows, deviationDetailCftQuery, reqRow.ID, deviationDetailCftRowLimit); err != nil {
		return fail("cft members", err)
	}
	var planRows []model.DeviationDetailPlanRow
	if err := tx.SelectContext(ctx, &planRows, deviationDetailPlansQuery, reqRow.ID, deviationDetailPlanRowLimit); err != nil {
		return fail("action plans", err)
	}
	attachments, errResp := listActiveByRequestForDetail(ctx, tx, reqRow.ID)
	if errResp != nil {
		return entity.DeviationDetail{}, errResp
	}

	log.Info("core>repo>deviationRequest: GetDeviationDetail completed", reqID)
	return converter.DeviationDetailRowsToDeviationDetail(reqRow, stepRows, cftRows, planRows, attachments), nil
}

// GetActiveAttachmentForDownload returns the active (not soft-deleted) attachment attachmentUUID that
// belongs to the non-deleted request requestUUID, only when that request is visible to userID
// (deviationVisibilityPredicate, the same predicate as list and detail). Anything else is a 404, so
// existence is not revealed. FilePath is internal and must not be returned to the API.
func (r *DeviationRequestRepoImpl) GetActiveAttachmentForDownload(ctx context.Context, userID int, requestUUID, attachmentUUID string) (entity.DeviationAttachment, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: GetActiveAttachmentForDownload started", reqID)

	if userID <= 0 {
		return entity.DeviationAttachment{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	visibility, visibilityArgs := deviationVisibilityPredicate(userID)
	query := "SELECT a.uuid AS uuid, a.attachment_type AS attachment_type, a.file_path AS file_path " +
		"FROM deviation_attachments a " +
		"JOIN deviation_requests dr ON dr.id = a.deviation_request_id " +
		"WHERE dr.uuid = ? AND dr.deleted_at IS NULL AND a.uuid = ? AND a.deleted_at IS NULL AND " + visibility
	args := append([]interface{}{requestUUID, attachmentUUID}, visibilityArgs...)

	var row struct {
		UUID           string `db:"uuid"`
		AttachmentType string `db:"attachment_type"`
		FilePath       string `db:"file_path"`
	}
	if err := r.db.GetContext(ctx, &row, query, args...); err != nil {
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.DeviationAttachment{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		log.Error("core>repo>deviationRequest: GetActiveAttachmentForDownload failed: "+err.Error(), reqID)
		return entity.DeviationAttachment{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: GetActiveAttachmentForDownload completed", reqID)
	return entity.DeviationAttachment{UUID: row.UUID, AttachmentType: row.AttachmentType, FilePath: row.FilePath}, nil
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

// resolvedDeviationRefs holds the internal IDs (and the product part/serial values needed on submit)
// that a deviation request's Plant, Business Unit and Product UUIDs resolve to.
type resolvedDeviationRefs struct {
	PlantID         int
	BuID            int
	ProductID       int
	ProductPartNo   sql.NullString
	ProductSerialNo sql.NullString
}

// resolveDeviationRefs resolves the Plant, Business Unit and Product UUIDs to internal IDs and checks
// that the BU belongs to the plant and the product belongs to the plant and the BU.
// It works on a *sqlx.DB or a *sqlx.Tx and only reads. Each failure returns 400 with a generic
// field-level message that names the field and no SQL or driver text.
func resolveDeviationRefs(ctx context.Context, q sqlx.QueryerContext, plantUUID, buUUID, productUUID string) (resolvedDeviationRefs, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	var out resolvedDeviationRefs

	var plantID int
	if errResp := getRefRow(ctx, q, reqID, &plantID, "SELECT id FROM plants WHERE uuid = ? AND deleted_at IS NULL", plantUUID, commonConstants.DEVIATION_FIELD_PLANT); errResp != nil {
		return out, errResp
	}

	var bu struct {
		ID      int `db:"id"`
		PlantID int `db:"plant_id"`
	}
	if errResp := getRefRow(ctx, q, reqID, &bu, "SELECT id, plant_id FROM business_units WHERE uuid = ? AND deleted_at IS NULL", buUUID, commonConstants.DEVIATION_FIELD_BUSINESS_UNIT); errResp != nil {
		return out, errResp
	}
	if bu.PlantID != plantID {
		return out, errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_BUSINESS_UNIT + " does not belong to the selected " + commonConstants.DEVIATION_FIELD_PLANT)
	}

	var product struct {
		ID       int            `db:"id"`
		PlantID  int            `db:"plant_id"`
		BuID     int            `db:"bu_id"`
		PartNo   sql.NullString `db:"part_no"`
		SerialNo sql.NullString `db:"product_serial_no"`
	}
	if errResp := getRefRow(ctx, q, reqID, &product, "SELECT id, plant_id, bu_id, part_no, product_serial_no FROM products WHERE uuid = ? AND deleted_at IS NULL", productUUID, commonConstants.DEVIATION_FIELD_PRODUCT); errResp != nil {
		return out, errResp
	}
	if product.PlantID != plantID || product.BuID != bu.ID {
		return out, errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_PRODUCT + " does not belong to the selected " + commonConstants.DEVIATION_FIELD_PLANT + " and " + commonConstants.DEVIATION_FIELD_BUSINESS_UNIT)
	}

	out = resolvedDeviationRefs{
		PlantID:         plantID,
		BuID:            bu.ID,
		ProductID:       product.ID,
		ProductPartNo:   product.PartNo,
		ProductSerialNo: product.SerialNo,
	}
	return out, nil
}

// resolvePatchRefs resolves the plant, BU and product UUIDs of a patch to IDs (patch is updated in place)
// and checks that the effective plant, BU and product (sent value, else the stored one) are consistent:
// the BU belongs to the plant, and the product belongs to the plant and the BU. Nothing sent is a no-op.
// Unknown UUIDs and inconsistent combinations are 400 with a field-level message.
func resolvePatchRefs(ctx context.Context, q sqlx.QueryerContext, current deviationLockedRow, patch *entity.DeviationRequestPatch) errors.Response {
	if patch.PlantUUID == nil && patch.BuUUID == nil && patch.ProductUUID == nil {
		return nil
	}
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	plantID, buID, productID := current.PlantID, current.BuID, current.ProductID
	if patch.PlantUUID != nil {
		if errResp := getRefRow(ctx, q, reqID, &plantID, "SELECT id FROM plants WHERE uuid = ? AND deleted_at IS NULL", *patch.PlantUUID, commonConstants.DEVIATION_FIELD_PLANT); errResp != nil {
			return errResp
		}
		patch.PlantID = &plantID
	}
	if patch.BuUUID != nil {
		var bu struct {
			ID int `db:"id"`
		}
		if errResp := getRefRow(ctx, q, reqID, &bu, "SELECT id FROM business_units WHERE uuid = ? AND deleted_at IS NULL", *patch.BuUUID, commonConstants.DEVIATION_FIELD_BUSINESS_UNIT); errResp != nil {
			return errResp
		}
		buID = bu.ID
		patch.BuID = &buID
	}
	if patch.ProductUUID != nil {
		var product struct {
			ID int `db:"id"`
		}
		if errResp := getRefRow(ctx, q, reqID, &product, "SELECT id FROM products WHERE uuid = ? AND deleted_at IS NULL", *patch.ProductUUID, commonConstants.DEVIATION_FIELD_PRODUCT); errResp != nil {
			return errResp
		}
		productID = product.ID
		patch.ProductID = &productID
	}
	// Consistency of the effective combination, read by ID.
	var buPlant int
	if errResp := getRefRowByID(ctx, q, reqID, &buPlant, "SELECT plant_id FROM business_units WHERE id = ? AND deleted_at IS NULL", buID, commonConstants.DEVIATION_FIELD_BUSINESS_UNIT); errResp != nil {
		return errResp
	}
	if buPlant != plantID {
		return errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_BUSINESS_UNIT + " does not belong to the selected " + commonConstants.DEVIATION_FIELD_PLANT)
	}
	var product struct {
		PlantID int `db:"plant_id"`
		BuID    int `db:"bu_id"`
	}
	if errResp := getRefRowByID(ctx, q, reqID, &product, "SELECT plant_id, bu_id FROM products WHERE id = ? AND deleted_at IS NULL", productID, commonConstants.DEVIATION_FIELD_PRODUCT); errResp != nil {
		return errResp
	}
	if product.PlantID != plantID || product.BuID != buID {
		return errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_PRODUCT + " does not belong to the selected " + commonConstants.DEVIATION_FIELD_PLANT + " and " + commonConstants.DEVIATION_FIELD_BUSINESS_UNIT)
	}
	return nil
}

// getRefRowByID is getRefRow for an internal ID. No row is a 400 naming the field.
func getRefRowByID(ctx context.Context, q sqlx.QueryerContext, reqID string, dest interface{}, query string, id int, field string) errors.Response {
	if err := sqlx.GetContext(ctx, q, dest, query, id); err != nil {
		if stdErrors.Is(err, sql.ErrNoRows) {
			return errors.ResponseBadRequestError(field + " is invalid")
		}
		log.Error("core>repo>deviationRequest: resolve "+field+" failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	return nil
}

// getRefRow runs a single-row UUID lookup. No row (or an empty UUID) is a 400 naming the field;
// any other error is logged and returned as a generic 500.
func getRefRow(ctx context.Context, q sqlx.QueryerContext, reqID string, dest interface{}, query, uuid, field string) errors.Response {
	if strings.TrimSpace(uuid) == "" {
		return errors.ResponseBadRequestError(field + " is required")
	}
	if err := sqlx.GetContext(ctx, q, dest, query, uuid); err != nil {
		if stdErrors.Is(err, sql.ErrNoRows) {
			return errors.ResponseBadRequestError(field + " is invalid")
		}
		log.Error("core>repo>deviationRequest: resolve "+field+" failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	return nil
}

// submitInput is the input of submitInTx.
//   - RequestID == 0: POST path. Request holds the content (Plant/BU/Product UUIDs, PartNo, SerialNo)
//     and Attachments are inserted with the new request.
//   - RequestID > 0: DRAFT -> SUBMITTED path. The caller has already locked the request row and applied
//     its patch in the same transaction; the final row is read back. Only Request.PartNo and
//     Request.SerialNo (values supplied in the body) are used.
type submitInput struct {
	RequestID    int
	Request      entity.DeviationRequest
	UserID       int
	DrawingCount int
	Attachments  []entity.DeviationAttachment
}

// SubmitDeviationRequest inserts a SUBMITTED request with its number, attachments, CFT rows and workflow
// steps in one transaction (POST with status SUBMITTED). Drafts never use this method.
func (r *DeviationRequestRepoImpl) SubmitDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest, createdBy int, attachments []entity.DeviationAttachment) (entity.DeviationSubmission, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationRequest: SubmitDeviationRequest started", reqID)

	if createdBy <= 0 {
		return entity.DeviationSubmission{}, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_ERROR)
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("core>repo>deviationRequest: SubmitDeviationRequest begin failed: "+err.Error(), reqID)
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback() // no-op after a successful Commit

	drawings := 0
	for _, a := range attachments {
		if a.AttachmentType == commonConstants.ATTACHMENT_TYPE_DRAWING {
			drawings++
		}
	}

	result, errResp := submitInTx(ctx, tx, submitInput{Request: deviationRequest, UserID: createdBy, DrawingCount: drawings, Attachments: attachments})
	if errResp != nil {
		return entity.DeviationSubmission{}, errResp
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>deviationRequest: SubmitDeviationRequest commit failed: "+err.Error(), reqID)
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationRequest: SubmitDeviationRequest completed", reqID)
	return result, nil
}

// submitExistingInTx moves a locked DRAFT request to SUBMITTED inside the caller's transaction (PATCH path).
// The caller must have locked the request row and written its patch and attachment changes first.
// partNo and serialNo are the values supplied in the body (nil when not sent).
func submitExistingInTx(ctx context.Context, tx *sqlx.Tx, requestID, updatedBy int, partNo, serialNo *string) (entity.DeviationSubmission, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)

	var drawings int
	const countQuery = "SELECT COUNT(*) FROM deviation_attachments WHERE deviation_request_id = ? AND attachment_type = ? AND deleted_at IS NULL"
	if err := tx.GetContext(ctx, &drawings, countQuery, requestID, commonConstants.ATTACHMENT_TYPE_DRAWING); err != nil {
		log.Error("core>repo>deviationRequest: submitExistingInTx drawing count failed: "+err.Error(), reqID)
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	return submitInTx(ctx, tx, submitInput{
		RequestID:    requestID,
		Request:      entity.DeviationRequest{PartNo: partNo, SerialNo: serialNo},
		UserID:       updatedBy,
		DrawingCount: drawings,
	})
}

// submitInTx is the shared submission sequence (design "Submission sequence"):
// resolve references, fill empty product part/serial, re-run SubmissionErrors, resolve the BU code,
// lock the sequence row, build the number, write the request, attachments and workflow, and update
// the sequence last. The caller owns Begin, Commit and Rollback.
func submitInTx(ctx context.Context, tx *sqlx.Tx, in submitInput) (entity.DeviationSubmission, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	fail := func(what string, err error) (entity.DeviationSubmission, errors.Response) {
		log.Error("core>repo>deviationRequest: submitInTx "+what+" failed: "+err.Error(), reqID)
		return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// 1. Final row and resolved references.
	final := in.Request
	var refs resolvedDeviationRefs
	if in.RequestID == 0 {
		var errResp errors.Response
		refs, errResp = resolveDeviationRefs(ctx, tx, in.Request.PlantUUID, in.Request.BuUUID, in.Request.ProductUUID)
		if errResp != nil {
			return entity.DeviationSubmission{}, errResp
		}
	} else {
		var row model.DeviationRequest
		query := "SELECT " + deviationRequestColumns + " FROM deviation_requests WHERE id = ? AND deleted_at IS NULL FOR UPDATE"
		if err := tx.GetContext(ctx, &row, query, in.RequestID); err != nil {
			if stdErrors.Is(err, sql.ErrNoRows) {
				return entity.DeviationSubmission{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}
			return fail("load request", err)
		}
		final = converter.DeviationRequestModelToDeviationRequestEntity(row)
		if final.Status != commonConstants.DEVIATION_REQUEST_STATUS_DRAFT {
			return entity.DeviationSubmission{}, errors.ResponseConflictError("request is not open for changes")
		}
		final.PartNo, final.SerialNo = in.Request.PartNo, in.Request.SerialNo

		var product struct {
			PartNo   sql.NullString `db:"part_no"`
			SerialNo sql.NullString `db:"product_serial_no"`
		}
		const productQuery = "SELECT part_no, product_serial_no FROM products WHERE id = ? AND deleted_at IS NULL"
		if err := tx.GetContext(ctx, &product, productQuery, final.Product.ID); err != nil {
			if stdErrors.Is(err, sql.ErrNoRows) {
				return entity.DeviationSubmission{}, errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_PRODUCT + " is invalid")
			}
			return fail("load product", err)
		}
		refs = resolvedDeviationRefs{PlantID: final.Plant.ID, BuID: final.BuID, ProductID: final.Product.ID, ProductPartNo: product.PartNo, ProductSerialNo: product.SerialNo}
	}

	// 2. Part and serial number: the stored value wins; a supplied value fills only an empty stored one.
	partNo, fillPart := finalProductValue(refs.ProductPartNo.String, in.Request.PartNo)
	serialNo, fillSerial := finalProductValue(refs.ProductSerialNo.String, in.Request.SerialNo)
	final.Plant.ID, final.BuID = refs.PlantID, refs.BuID
	final.Product = entity.Product{ID: refs.ProductID, PartNo: &partNo, ProductSerialNo: serialNo}

	// 3. Re-run completeness on the final row.
	if errs := final.SubmissionErrors(in.DrawingCount); len(errs) > 0 {
		parts := make([]string, 0, len(errs))
		for _, e := range errs {
			parts = append(parts, e.Field+": "+e.Msg)
		}
		return entity.DeviationSubmission{}, errors.ResponseBadRequestError(strings.Join(parts, "; "))
	}

	// 4. Write the products row only for a field that was stored empty and supplied non-empty.
	if fillPart {
		if _, err := tx.ExecContext(ctx, "UPDATE products SET part_no = ? WHERE id = ? AND deleted_at IS NULL", partNo, refs.ProductID); err != nil {
			return fail("fill part number", err)
		}
	}
	if fillSerial {
		if _, err := tx.ExecContext(ctx, "UPDATE products SET product_serial_no = ? WHERE id = ? AND deleted_at IS NULL", serialNo, refs.ProductID); err != nil {
			return fail("fill serial number", err)
		}
	}

	// 5. BU code, then the sequence row under FOR UPDATE; dev+1 in Go.
	buCode, errResp := resolveBusinessUnitCode(ctx, tx, refs.BuID)
	if errResp != nil {
		return entity.DeviationSubmission{}, errResp
	}
	dev, errResp := lockDeviationSequence(ctx, tx)
	if errResp != nil {
		return entity.DeviationSubmission{}, errResp
	}
	next := dev + 1
	number := entity.FormatDeviationRequestNo(buCode, utils.FinancialYearIST(time.Now()), next)

	// 6. Insert (POST) or update (PATCH) the request with the number and status SUBMITTED.
	requestID := in.RequestID
	requestUUID := final.UUID
	if requestID == 0 {
		requestUUID = uuid.New().String()
		const insertRequest = "INSERT INTO deviation_requests (uuid, deviation_request_no, type, description, criticality, plant_id, bu_id, product_id, affected_quantity, supplier_name, validity_till, affected_process, required_condition, actual_deviation, reason_for_request, potential_impact, reference_comment, status, created_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
		result, err := tx.ExecContext(ctx, insertRequest, requestUUID, number, final.Type, final.Description, final.Criticality, refs.PlantID, refs.BuID, refs.ProductID, final.AffectedQuantity, final.SupplierName, final.ValidityTill, final.AffectedProcess, final.RequiredCondition, final.ActualDeviation, final.ReasonForRequest, final.PotentialImpact, final.ReferenceComment, commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED, in.UserID)
		if err != nil {
			return failSubmitWrite(reqID, "insert request", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return fail("last insert id", err)
		}
		requestID = int(id)
		for _, attachment := range in.Attachments {
			if _, errResp := insertDeviationAttachmentTx(ctx, tx, requestID, attachment); errResp != nil {
				return entity.DeviationSubmission{}, errResp
			}
		}
	} else {
		const updateRequest = "UPDATE deviation_requests SET deviation_request_no = ?, status = ?, updated_by = ? WHERE id = ? AND status = ? AND deleted_at IS NULL"
		result, err := tx.ExecContext(ctx, updateRequest, number, commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED, in.UserID, requestID, commonConstants.DEVIATION_REQUEST_STATUS_DRAFT)
		if err != nil {
			return failSubmitWrite(reqID, "update request", err)
		}
		if n, err := result.RowsAffected(); err != nil {
			return fail("rows affected", err)
		} else if n == 0 {
			return entity.DeviationSubmission{}, errors.ResponseConflictError("request is not open for changes")
		}
	}

	// 7. CFT rows and workflow steps (task 4.5).
	cftUserIDs, errResp := createSubmissionWorkflowTx(ctx, tx, requestID, in.UserID, final)
	if errResp != nil {
		return entity.DeviationSubmission{}, errResp
	}

	// 8. The sequence update is the last write before commit.
	if _, err := tx.ExecContext(ctx, "UPDATE module_request_sequences SET dev = ?", next); err != nil {
		return fail("update sequence", err)
	}

	return entity.DeviationSubmission{UUID: requestUUID, DeviationRequestNo: number, CftUserIDs: cftUserIDs}, nil
}

// createSubmissionWorkflowTx is the seam for task 4.5: select and dedupe the CFT, insert the
// deviation_cft_members rows, complete step 1 and its Initiator step-user, and create step 2 with one
// PENDING step-user per member. It returns the CFT user IDs. No CFT match is a 400 and rolls back.
// On the PATCH path step 1 and its step-user already exist and are updated; on the POST path they
// are inserted directly as COMPLETED. The caller owns the transaction, so any error rolls back.
func createSubmissionWorkflowTx(ctx context.Context, tx *sqlx.Tx, requestID, initiatorID int, final entity.DeviationRequest) ([]int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	fail := func(what string, err error) ([]int, errors.Response) {
		log.Error("core>repo>deviationRequest: createSubmissionWorkflowTx "+what+" failed: "+err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// 1. Select the CFT. [ASSUMED, OQ 3] a NULL deviation_type means "all types". Plant is not filtered (R5.1).
	var candidates []cftCandidateRow
	const selectCft = "SELECT cm.user_id, cm.department_id FROM cft_members cm " +
		"JOIN users u ON u.id = cm.user_id AND u.status = ? AND u.deleted_at IS NULL " +
		"WHERE cm.module = ? AND cm.bu_id = ? AND cm.status = ? AND cm.deleted_at IS NULL " +
		"AND (cm.deviation_type = ? OR cm.deviation_type IS NULL) ORDER BY cm.id"
	if err := tx.SelectContext(ctx, &candidates, selectCft, cftActiveStatus, cftModuleDeviation, final.BuID, cftActiveStatus, final.Type); err != nil {
		return fail("select cft", err)
	}
	rows := make([]entity.CftCandidate, 0, len(candidates))
	for _, c := range candidates {
		rows = append(rows, entity.CftCandidate{UserID: c.UserID, DepartmentID: c.DepartmentID})
	}
	members := entity.DedupeCFT(rows)
	if len(members) == 0 {
		return nil, errors.ResponseBadRequestError("no CFT members are configured for this business unit and deviation type")
	}

	// 2. One deviation_cft_members row per user.
	placeholders := make([]string, 0, len(members))
	args := make([]interface{}, 0, len(members)*3)
	userIDs := make([]int, 0, len(members))
	for _, m := range members {
		placeholders = append(placeholders, "(?, ?, ?)")
		args = append(args, requestID, m.DepartmentID, m.UserID)
		userIDs = append(userIDs, m.UserID)
	}
	insertCft := "INSERT INTO deviation_cft_members (deviation_request_id, department_id, user_id) VALUES " + strings.Join(placeholders, ", ")
	if _, err := tx.ExecContext(ctx, insertCft, args...); err != nil {
		return fail("insert cft members", err)
	}

	// 3. Step 1 and the Initiator step-user become COMPLETED (update on PATCH, insert on POST).
	now := time.Now()
	var step1ID int
	const findStep1 = "SELECT id FROM deviation_workflow_steps WHERE deviation_request_id = ? AND step_name = ? FOR UPDATE"
	err := tx.GetContext(ctx, &step1ID, findStep1, requestID, commonConstants.STEP_NAME_DEVIATION_REQUEST)
	switch {
	case err == nil:
		const updateStep = "UPDATE deviation_workflow_steps SET status = ?, completed_at = ? WHERE id = ?"
		if _, err := tx.ExecContext(ctx, updateStep, commonConstants.STEP_STATUS_COMPLETED, now, step1ID); err != nil {
			return fail("complete step 1", err)
		}
		const updateStepUser = "UPDATE deviation_workflow_steps_users SET status = ?, completed_at = ? WHERE deviation_workflow_steps_id = ? AND assigned_user_id = ?"
		res, err := tx.ExecContext(ctx, updateStepUser, commonConstants.STEP_USER_STATUS_COMPLETED, now, step1ID, initiatorID)
		if err != nil {
			return fail("complete initiator step user", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return fail("initiator rows affected", err)
		} else if n == 0 {
			return fail("complete initiator step user", stdErrors.New("initiator step user row not found"))
		}
	case stdErrors.Is(err, sql.ErrNoRows):
		const insertStep1 = "INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status, started_at, completed_at) VALUES(?, ?, ?, ?, ?, ?)"
		res, err := tx.ExecContext(ctx, insertStep1, requestID, commonConstants.STEP_NAME_DEVIATION_REQUEST, 1, commonConstants.STEP_STATUS_COMPLETED, now, now)
		if err != nil {
			return fail("insert step 1", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fail("step 1 last insert id", err)
		}
		const insertInitiator = "INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at, completed_at) VALUES(?, ?, ?, ?, ?)"
		if _, err := tx.ExecContext(ctx, insertInitiator, id, initiatorID, commonConstants.STEP_USER_STATUS_COMPLETED, now, now); err != nil {
			return fail("insert initiator step user", err)
		}
	default:
		return fail("find step 1", err)
	}

	// 4. Step 2 PENDING with one PENDING step-user per CFT user.
	const insertStep2 = "INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status) VALUES(?, ?, ?, ?)"
	res, err := tx.ExecContext(ctx, insertStep2, requestID, commonConstants.STEP_NAME_FEASIBILITY_RISK_ASSESSMENT, 2, commonConstants.STEP_STATUS_PENDING)
	if err != nil {
		return fail("insert step 2", err)
	}
	step2ID, err := res.LastInsertId()
	if err != nil {
		return fail("step 2 last insert id", err)
	}
	userPlaceholders := make([]string, 0, len(userIDs))
	userArgs := make([]interface{}, 0, len(userIDs)*4)
	for _, uid := range userIDs {
		userPlaceholders = append(userPlaceholders, "(?, ?, ?, ?)")
		userArgs = append(userArgs, step2ID, uid, commonConstants.STEP_USER_STATUS_PENDING, now)
	}
	insertUsers := "INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at) VALUES " + strings.Join(userPlaceholders, ", ")
	if _, err := tx.ExecContext(ctx, insertUsers, userArgs...); err != nil {
		return fail("insert step 2 users", err)
	}

	return userIDs, nil
}

// cftCandidateRow is one row selected from cft_members.
type cftCandidateRow struct {
	UserID       int `db:"user_id"`
	DepartmentID int `db:"department_id"`
}

// Values used when selecting the CFT. cft_members.module has the live value DEVIATION_MGMT.
const (
	cftModuleDeviation = "DEVIATION_MGMT"
	cftActiveStatus    = "ACTIVE"
)

// finalProductValue returns the part/serial value to use and whether it must be written to the products row.
func finalProductValue(stored string, supplied *string) (string, bool) {
	if supplied != nil && entity.ShouldFillProductField(stored, *supplied) {
		return strings.TrimSpace(*supplied), true
	}
	return stored, false
}

// resolveBusinessUnitCode returns the code used in the request number. [ASSUMED, OQ 1] the source is
// business_units.code; a NULL or blank code (for example Safety Gloves) is a 400 and no number is generated.
// It is the only place that knows where the code comes from.
func resolveBusinessUnitCode(ctx context.Context, tx *sqlx.Tx, buID int) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	var code sql.NullString
	if err := tx.GetContext(ctx, &code, "SELECT code FROM business_units WHERE id = ? AND deleted_at IS NULL", buID); err != nil {
		if stdErrors.Is(err, sql.ErrNoRows) {
			return "", errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_BUSINESS_UNIT + " is invalid")
		}
		log.Error("core>repo>deviationRequest: resolveBusinessUnitCode failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	trimmed := strings.TrimSpace(code.String)
	if !code.Valid || trimmed == "" {
		log.Error("core>repo>deviationRequest: resolveBusinessUnitCode: business unit has no code", reqID)
		return "", errors.ResponseBadRequestError(commonConstants.DEVIATION_FIELD_BUSINESS_UNIT + " has no request code configured")
	}
	return trimmed, nil
}

// lockDeviationSequence locks the single module_request_sequences row and returns the last used dev number.
// A missing row (OQ 2, migration M1 not applied) is logged and returned as a generic 500.
func lockDeviationSequence(ctx context.Context, tx *sqlx.Tx) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	var dev int
	if err := tx.GetContext(ctx, &dev, "SELECT dev FROM module_request_sequences LIMIT 1 FOR UPDATE"); err != nil {
		if stdErrors.Is(err, sql.ErrNoRows) {
			log.Error("core>repo>deviationRequest: lockDeviationSequence: sequence row does not exist", reqID)
		} else {
			log.Error("core>repo>deviationRequest: lockDeviationSequence failed: "+err.Error(), reqID)
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	return dev, nil
}

// failSubmitWrite logs a request write failure and maps a duplicate key (1062) to 409, anything else to a generic 500.
func failSubmitWrite(reqID, what string, err error) (entity.DeviationSubmission, errors.Response) {
	log.Error("core>repo>deviationRequest: submitInTx "+what+" failed: "+err.Error(), reqID)
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) && myErr.Number == mysqlAttachmentDuplicateEntry {
		return entity.DeviationSubmission{}, errors.ResponseConflictError("request already exists")
	}
	return entity.DeviationSubmission{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}
