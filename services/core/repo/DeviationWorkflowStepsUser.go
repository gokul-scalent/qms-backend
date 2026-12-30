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

type DeviationWorkflowStepsUserRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationWorkflowStepsUserRepoImpl(db *sqlx.DB) (*DeviationWorkflowStepsUserRepoImpl, error) {
	return &DeviationWorkflowStepsUserRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationWorkflowStepsUserRepoImpl) CreateDeviationWorkflowStepsUser(ctx context.Context, deviationWorkflowStepsUser entity.DeviationWorkflowStepsUser) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflowStepsUser: CreateDeviationWorkflowStepsUser started", reqID)

	query := "INSERT INTO deviation_workflow_steps_users (deviation_workflow_steps_id, assigned_user_id, status, assigned_at, completed_at) VALUES(?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationWorkflowStepsUser.DeviationWorkflowSteps.ID, deviationWorkflowStepsUser.AssignedUserID, deviationWorkflowStepsUser.Status, deviationWorkflowStepsUser.AssignedAt, deviationWorkflowStepsUser.CompletedAt)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationWorkflowStepsUserID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationWorkflowStepsUser: CreateDeviationWorkflowStepsUser completed & deviation workflow steps user id is "+strconv.Itoa(int(deviationWorkflowStepsUserID)), reqID)
	return int(deviationWorkflowStepsUserID), nil
}

func (r *DeviationWorkflowStepsUserRepoImpl) GetDeviationWorkflowStepsUserbyID(ctx context.Context, deviationWorkflowStepsUserID int) (entity.DeviationWorkflowStepsUser, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflowStepsUser: GetDeviationWorkflowStepsUserbyID started for deviation workflow steps user id "+strconv.Itoa(deviationWorkflowStepsUserID), reqID)

	query := "SELECT * FROM deviation_workflow_steps_users WHERE deviation_workflow_steps_users.id=? "

	deviationWorkflowStepsUserModel := model.DeviationWorkflowStepsUser{}
	deviationWorkflowStepsUserEntity := entity.DeviationWorkflowStepsUser{}

	err := r.db.Get(&deviationWorkflowStepsUserModel, query, deviationWorkflowStepsUserID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return deviationWorkflowStepsUserEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	deviationWorkflowStepsUserEntity = converter.DeviationWorkflowStepsUserModelToDeviationWorkflowStepsUserEntity(deviationWorkflowStepsUserModel)

	log.Info("core>repo>deviationWorkflowStepsUser: GetDeviationWorkflowStepsUserbyID completed for deviation workflow steps user id "+strconv.Itoa(deviationWorkflowStepsUserID), reqID)
	return deviationWorkflowStepsUserEntity, nil
}

func (r *DeviationWorkflowStepsUserRepoImpl) GetDeviationWorkflowStepsUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationWorkflowStepsUser, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflowStepsUser: GetDeviationWorkflowStepsUserDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationWorkflowStepsUserModel := model.DeviationWorkflowStepsUser{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationWorkflowStepsUserModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationWorkflowStepsUserEntity := converter.DeviationWorkflowStepsUserModelToDeviationWorkflowStepsUserEntity(deviationWorkflowStepsUserModel)

	log.Info("core>repo>deviationWorkflowStepsUser: GetDeviationWorkflowStepsUserDetails completed", reqID)
	return &deviationWorkflowStepsUserEntity, nil
}
