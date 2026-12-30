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
