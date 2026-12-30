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

type DeviationWorkflowStepRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationWorkflowStepRepoImpl(db *sqlx.DB) (*DeviationWorkflowStepRepoImpl, error) {
	return &DeviationWorkflowStepRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationWorkflowStepRepoImpl) CreateDeviationWorkflowStep(ctx context.Context, deviationWorkflowStep entity.DeviationWorkflowStep) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflowStep: CreateDeviationWorkflowStep started", reqID)

	query := "INSERT INTO deviation_workflow_steps (deviation_request_id, step_name, sequence_no, status, started_at, completed_at) VALUES(?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationWorkflowStep.DeviationRequest.ID, deviationWorkflowStep.StepName, deviationWorkflowStep.SequenceNo, deviationWorkflowStep.Status, deviationWorkflowStep.StartedAt, deviationWorkflowStep.CompletedAt)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationWorkflowStepID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationWorkflowStep: CreateDeviationWorkflowStep completed & deviation workflow step id is "+strconv.Itoa(int(deviationWorkflowStepID)), reqID)
	return int(deviationWorkflowStepID), nil
}

func (r *DeviationWorkflowStepRepoImpl) GetDeviationWorkflowStepbyID(ctx context.Context, deviationWorkflowStepID int) (entity.DeviationWorkflowStep, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflowStep: GetDeviationWorkflowStepbyID started for deviation workflow step id "+strconv.Itoa(deviationWorkflowStepID), reqID)

	query := "SELECT * FROM deviation_workflow_steps WHERE deviation_workflow_steps.id=? "

	deviationWorkflowStepModel := model.DeviationWorkflowStep{}
	deviationWorkflowStepEntity := entity.DeviationWorkflowStep{}

	err := r.db.Get(&deviationWorkflowStepModel, query, deviationWorkflowStepID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return deviationWorkflowStepEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	deviationWorkflowStepEntity = converter.DeviationWorkflowStepModelToDeviationWorkflowStepEntity(deviationWorkflowStepModel)

	log.Info("core>repo>deviationWorkflowStep: GetDeviationWorkflowStepbyID completed for deviation workflow step id "+strconv.Itoa(deviationWorkflowStepID), reqID)
	return deviationWorkflowStepEntity, nil
}

func (r *DeviationWorkflowStepRepoImpl) GetDeviationWorkflowStepDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationWorkflowStep, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationWorkflowStep: GetDeviationWorkflowStepDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationWorkflowStepModel := model.DeviationWorkflowStep{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationWorkflowStepModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationWorkflowStepEntity := converter.DeviationWorkflowStepModelToDeviationWorkflowStepEntity(deviationWorkflowStepModel)

	log.Info("core>repo>deviationWorkflowStep: GetDeviationWorkflowStepDetails completed", reqID)
	return &deviationWorkflowStepEntity, nil
}
