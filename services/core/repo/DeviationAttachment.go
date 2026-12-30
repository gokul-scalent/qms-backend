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
