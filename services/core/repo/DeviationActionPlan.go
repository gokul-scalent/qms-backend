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

type DeviationActionPlanRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationActionPlanRepoImpl(db *sqlx.DB) (*DeviationActionPlanRepoImpl, error) {
	return &DeviationActionPlanRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationActionPlanRepoImpl) CreateDeviationActionPlan(ctx context.Context, deviationActionPlan entity.DeviationActionPlan) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationActionPlan: CreateDeviationActionPlan started", reqID)

	query := "INSERT INTO deviation_action_plan (uuid, deviation_request_id, plan_type, root_cause, action_plan, target_date, implementation_date, remark, status, responsible_user, created_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationActionPlan.UUID, deviationActionPlan.DeviationRequest.ID, deviationActionPlan.PlanType, deviationActionPlan.RootCause, deviationActionPlan.ActionPlan, deviationActionPlan.TargetDate, deviationActionPlan.ImplementationDate, deviationActionPlan.Remark, deviationActionPlan.Status, deviationActionPlan.ResponsibleUser, deviationActionPlan.CreatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationActionPlanID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationActionPlan: CreateDeviationActionPlan completed & deviation action plan id is "+strconv.Itoa(int(deviationActionPlanID)), reqID)
	return int(deviationActionPlanID), nil
}

func (r *DeviationActionPlanRepoImpl) PartialUpdateDeviationActionPlan(ctx context.Context, deviationActionPlan entity.DeviationActionPlan) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationActionPlan:  PartialUpdateDeviationActionPlan started for deviation action plan id "+strconv.Itoa(deviationActionPlan.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if deviationActionPlan.ActionPlan != "" {
		columns = append(columns, "action_plan=?")
		args = append(args, deviationActionPlan.ActionPlan)
	}

	if deviationActionPlan.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, deviationActionPlan.CreatedBy)
	}

	if deviationActionPlan.DeviationRequest.ID != 0 {
		columns = append(columns, "deviation_request_id=?")
		args = append(args, deviationActionPlan.DeviationRequest.ID)
	}

	if !deviationActionPlan.ImplementationDate.IsZero() {
		columns = append(columns, "implementation_date=?")
		args = append(args, deviationActionPlan.ImplementationDate)
	}

	if deviationActionPlan.PlanType != "" {
		columns = append(columns, "plan_type=?")
		args = append(args, deviationActionPlan.PlanType)
	}

	if deviationActionPlan.Remark != "" {
		columns = append(columns, "remark=?")
		args = append(args, deviationActionPlan.Remark)
	}

	if deviationActionPlan.ResponsibleUser != 0 {
		columns = append(columns, "responsible_user=?")
		args = append(args, deviationActionPlan.ResponsibleUser)
	}

	if deviationActionPlan.RootCause != "" {
		columns = append(columns, "root_cause=?")
		args = append(args, deviationActionPlan.RootCause)
	}

	if deviationActionPlan.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, deviationActionPlan.Status)
	}

	if !deviationActionPlan.TargetDate.IsZero() {
		columns = append(columns, "target_date=?")
		args = append(args, deviationActionPlan.TargetDate)
	}

	args = append(args, deviationActionPlan.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE deviation_action_plan SET " + columnStr + " WHERE  id=?  AND deviation_action_plan.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>deviationActionPlan: PartialUpdateDeviationActionPlan completed for deviation action plan id "+strconv.Itoa(deviationActionPlan.ID), reqID)
	return nil
}

func (r *DeviationActionPlanRepoImpl) DeleteDeviationActionPlan(ctx context.Context, deviationActionPlanID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationActionPlan: DeleteDeviationActionPlan started for deviation action plan id "+strconv.Itoa(deviationActionPlanID), reqID)

	query := "UPDATE deviation_action_plan SET deleted_at = ? WHERE id = ?"

	_, err := r.db.Exec(query, time.Now(), deviationActionPlanID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationActionPlan: DeleteDeviationActionPlan completed for deviation action plan id "+strconv.Itoa(deviationActionPlanID), reqID)
	return nil
}

func (r *DeviationActionPlanRepoImpl) GetDeviationActionPlanbyID(ctx context.Context, deviationActionPlanID int) (entity.DeviationActionPlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationActionPlan: GetDeviationActionPlanbyID started for deviation action plan id "+strconv.Itoa(deviationActionPlanID), reqID)

	query := "SELECT * FROM deviation_action_plan WHERE deviation_action_plan.id=? AND deviation_action_plan.deleted_at IS NULL"

	deviationActionPlanModel := model.DeviationActionPlan{}
	deviationActionPlanEntity := entity.DeviationActionPlan{}

	err := r.db.Get(&deviationActionPlanModel, query, deviationActionPlanID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return deviationActionPlanEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	deviationActionPlanEntity = converter.DeviationActionPlanModelToDeviationActionPlanEntity(deviationActionPlanModel)

	log.Info("core>repo>deviationActionPlan: GetDeviationActionPlanbyID completed for deviation action plan id "+strconv.Itoa(deviationActionPlanID), reqID)
	return deviationActionPlanEntity, nil
}

func (r *DeviationActionPlanRepoImpl) ListDeviationActionPlan(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationActionPlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationActionPlan: ListDeviationActionPlan started", reqID)

	queryStatement := "SELECT * FROM deviation_action_plan "

	modelmap := model.DeviationActionPlanModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND deviation_action_plan.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  deviation_action_plan.deleted_at IS NULL "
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

	deviationActionPlansModel := []model.DeviationActionPlan{}

	err = r.db.Select(&deviationActionPlansModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationActionPlanEntities := []entity.DeviationActionPlan{}

	for _, deviationActionPlanModel := range deviationActionPlansModel {
		deviationActionPlanEntity := converter.DeviationActionPlanModelToDeviationActionPlanEntity(deviationActionPlanModel)
		deviationActionPlanEntities = append(deviationActionPlanEntities, deviationActionPlanEntity)
	}

	log.Info("core>repo>deviationActionPlan: ListDeviationActionPlan completed", reqID)
	return count, deviationActionPlanEntities, nil
}

func (r *DeviationActionPlanRepoImpl) GetDeviationActionPlanDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationActionPlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationActionPlan: GetDeviationActionPlanDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationActionPlanModel := model.DeviationActionPlan{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationActionPlanModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationActionPlanEntity := converter.DeviationActionPlanModelToDeviationActionPlanEntity(deviationActionPlanModel)

	log.Info("core>repo>deviationActionPlan: GetDeviationActionPlanDetails completed", reqID)
	return &deviationActionPlanEntity, nil
}
