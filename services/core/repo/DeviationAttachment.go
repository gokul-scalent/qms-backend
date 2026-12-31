package repo

import (
	"context"
	stdErrors "errors"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type DeviationAttachmentRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationAttachmentRepoImpl(db *sqlx.DB) (*DeviationAttachmentRepoImpl, error) {
	return &DeviationAttachmentRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationAttachmentRepoImpl) CreateDeviationAttachment(ctx context.Context, deviationAttachment entity.DeviationAttachment) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationAttachment: CreateDeviationAttachment started", reqID)

	query := "INSERT INTO deviation_attachments (uuid, deviation_request_id, deviation_action_plan_id, attachment_type, file_path, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationAttachment.UUID, deviationAttachment.DeviationRequest.ID, deviationAttachment.DeviationActionPlan.ID, deviationAttachment.AttachmentType, deviationAttachment.FilePath, deviationAttachment.CreatedBy, deviationAttachment.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationAttachmentID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationAttachment: CreateDeviationAttachment completed & deviation attachment id is "+strconv.Itoa(int(deviationAttachmentID)), reqID)
	return int(deviationAttachmentID), nil
}

func (r *DeviationAttachmentRepoImpl) GetDeviationAttachmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationAttachment, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationAttachment: GetDeviationAttachmentDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationAttachmentModel := model.DeviationAttachment{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationAttachmentModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationAttachmentEntity := converter.DeviationAttachmentModelToDeviationAttachmentEntity(deviationAttachmentModel)

	log.Info("core>repo>deviationAttachment: GetDeviationAttachmentDetails completed", reqID)
	return &deviationAttachmentEntity, nil
}

// MySQL error numbers handled when writing attachment rows.
const (
	mysqlAttachmentDuplicateEntry uint16 = 1062
	mysqlAttachmentFKViolation    uint16 = 1452
	mysqlAttachmentDataTruncated  uint16 = 1265
	mysqlAttachmentIncorrectValue uint16 = 1366
	mysqlAttachmentOutOfRange     uint16 = 1292
)

// deviationAttachmentListLimit is the upper bound of attachment rows returned for one deviation request (assumed default).
const deviationAttachmentListLimit = 100

// ListActiveByDeviationRequestID returns the non-deleted attachment records of a deviation request, oldest first.
func (r *DeviationAttachmentRepoImpl) ListActiveByDeviationRequestID(ctx context.Context, deviationRequestID int) ([]entity.DeviationAttachment, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationAttachment: ListActiveByDeviationRequestID started", reqID)

	const query = "SELECT id, uuid, deviation_request_id, deviation_action_plan_id, attachment_type, file_path, created_by, updated_by, created_at, updated_at, deleted_at " +
		"FROM deviation_attachments WHERE deviation_request_id = ? AND deleted_at IS NULL ORDER BY id ASC LIMIT ?"

	var rows []model.DeviationAttachment
	if err := r.db.SelectContext(ctx, &rows, query, deviationRequestID, deviationAttachmentListLimit); err != nil {
		log.Error("core>repo>deviationAttachment: ListActiveByDeviationRequestID failed: "+err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	attachments := make([]entity.DeviationAttachment, 0, len(rows))
	for _, row := range rows {
		attachments = append(attachments, converter.DeviationAttachmentModelToDeviationAttachmentEntity(row))
	}

	log.Info("core>repo>deviationAttachment: ListActiveByDeviationRequestID completed", reqID)
	return attachments, nil
}

// ListActiveByRequestForDetail returns all active attachments of a request in one query, oldest first,
// joined with the uploader name and the linked action plan UUID. No file content is read.
// FilePath is for internal use only and must not be returned to the API.
func (r *DeviationAttachmentRepoImpl) ListActiveByRequestForDetail(ctx context.Context, deviationRequestID int) ([]entity.DeviationAttachmentView, errors.Response) {
	return listActiveByRequestForDetail(ctx, r.db, deviationRequestID)
}

// listActiveByRequestForDetail is the shared query of ListActiveByRequestForDetail. It accepts a
// *sqlx.DB or a *sqlx.Tx so the request detail can read every part from one snapshot.
func listActiveByRequestForDetail(ctx context.Context, q sqlx.QueryerContext, deviationRequestID int) ([]entity.DeviationAttachmentView, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationAttachment: ListActiveByRequestForDetail started", reqID)

	const query = "SELECT a.uuid, a.attachment_type, a.file_path, a.created_at, a.created_by, " +
		"COALESCE(CONCAT_WS(' ', u.first_name, u.last_name), '') AS uploader_name, " +
		"ap.uuid AS action_plan_uuid " +
		"FROM deviation_attachments a " +
		"LEFT JOIN users u ON u.id = a.created_by " +
		"LEFT JOIN deviation_action_plan ap ON ap.id = a.deviation_action_plan_id " +
		"WHERE a.deviation_request_id = ? AND a.deleted_at IS NULL ORDER BY a.id ASC LIMIT ?"

	var rows []model.DeviationAttachmentDetailRow
	if err := sqlx.SelectContext(ctx, q, &rows, query, deviationRequestID, deviationAttachmentListLimit); err != nil {
		log.Error("core>repo>deviationAttachment: ListActiveByRequestForDetail failed: "+err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	views := make([]entity.DeviationAttachmentView, 0, len(rows))
	for _, row := range rows {
		views = append(views, converter.DeviationAttachmentDetailRowToDeviationAttachmentView(row))
	}

	log.Info("core>repo>deviationAttachment: ListActiveByRequestForDetail completed", reqID)
	return views, nil
}

// insertDeviationAttachmentTx inserts one attachment row inside the caller's transaction.
// A zero action plan ID or zero CreatedBy is stored as NULL. A UUID is generated when none is set.
func insertDeviationAttachmentTx(ctx context.Context, tx *sqlx.Tx, deviationRequestID int, attachment entity.DeviationAttachment) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)

	attachmentUUID := attachment.UUID
	if attachmentUUID == "" {
		attachmentUUID = uuid.NewString()
	}

	var actionPlanID interface{}
	if attachment.DeviationActionPlan.ID > 0 {
		actionPlanID = attachment.DeviationActionPlan.ID
	}
	var createdBy interface{}
	if attachment.CreatedBy > 0 {
		createdBy = attachment.CreatedBy
	}

	const query = "INSERT INTO deviation_attachments (uuid, deviation_request_id, deviation_action_plan_id, attachment_type, file_path, created_by) VALUES (?, ?, ?, ?, ?, ?)"
	result, err := tx.ExecContext(ctx, query, attachmentUUID, deviationRequestID, actionPlanID, attachment.AttachmentType, attachment.FilePath, createdBy)
	if err != nil {
		log.Error("core>repo>deviationAttachment: insertDeviationAttachmentTx failed: "+err.Error(), reqID)
		return 0, deviationAttachmentMapWriteError(err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Error("core>repo>deviationAttachment: insertDeviationAttachmentTx last insert id failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	return int(id), nil
}

// deviationAttachmentMapWriteError maps MySQL errors to client-safe responses. The caller has already logged the real error.
func deviationAttachmentMapWriteError(err error) errors.Response {
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) {
		switch myErr.Number {
		case mysqlAttachmentDuplicateEntry:
			return errors.ResponseConflictError("attachment already exists")
		case mysqlAttachmentFKViolation:
			return errors.ResponseBadRequestError("deviation request or action plan does not exist")
		case mysqlAttachmentDataTruncated, mysqlAttachmentIncorrectValue, mysqlAttachmentOutOfRange:
			return errors.ResponseBadRequestError("invalid attachment type")
		}
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}

// softDeleteDeviationAttachmentsTx soft-deletes active attachments of one deviation request by UUID inside the caller's transaction.
// Every UUID must belong to the request and be active; otherwise nothing is deleted and a 400 is returned.
// Only deleted_at is set. The stored object is kept for traceability.
func softDeleteDeviationAttachmentsTx(ctx context.Context, tx *sqlx.Tx, deviationRequestID int, attachmentUUIDs []string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx started", reqID)

	unique := make([]string, 0, len(attachmentUUIDs))
	seen := make(map[string]struct{}, len(attachmentUUIDs))
	for _, u := range attachmentUUIDs {
		u = strings.TrimSpace(u)
		if u == "" {
			return errors.ResponseBadRequestError("invalid attachment uuid")
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		unique = append(unique, u)
	}
	if len(unique) == 0 {
		return nil
	}

	// Lock the matching active rows so the check and the update see the same state.
	selectQuery, args, err := sqlx.In("SELECT id FROM deviation_attachments WHERE deviation_request_id = ? AND deleted_at IS NULL AND uuid IN (?) FOR UPDATE", deviationRequestID, unique)
	if err != nil {
		log.Error("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx build query failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	var ids []int
	if err := tx.SelectContext(ctx, &ids, tx.Rebind(selectQuery), args...); err != nil {
		log.Error("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx select failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if len(ids) != len(unique) {
		log.Error("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx rejected: attachment uuid not found for request", reqID)
		return errors.ResponseBadRequestError("one or more attachments do not belong to this deviation request")
	}

	updateQuery, args, err := sqlx.In("UPDATE deviation_attachments SET deleted_at = NOW() WHERE id IN (?) AND deleted_at IS NULL", ids)
	if err != nil {
		log.Error("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx build update failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if _, err := tx.ExecContext(ctx, tx.Rebind(updateQuery), args...); err != nil {
		log.Error("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx update failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationAttachment: softDeleteDeviationAttachmentsTx completed", reqID)
	return nil
}
