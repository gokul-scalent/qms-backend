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

type DeviationCftMemberRepoImpl struct {
	db *sqlx.DB
}

func NewDeviationCftMemberRepoImpl(db *sqlx.DB) (*DeviationCftMemberRepoImpl, error) {
	return &DeviationCftMemberRepoImpl{
		db: db,
	}, nil
}

func (r *DeviationCftMemberRepoImpl) CreateDeviationCftMember(ctx context.Context, deviationCftMember entity.DeviationCftMember) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationCftMember: CreateDeviationCftMember started", reqID)

	query := "INSERT INTO deviation_cft_members (deviation_request_id, department_id, user_id, is_request_feasible, feasibility_remark, risk_status, is_validation_required, validation_remark) VALUES(?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, deviationCftMember.DeviationRequest.ID, deviationCftMember.Department.ID, deviationCftMember.User.ID, deviationCftMember.IsRequestFeasible, deviationCftMember.FeasibilityRemark, deviationCftMember.RiskStatus, deviationCftMember.IsValIDationRequired, deviationCftMember.ValIDationRemark)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationCftMemberID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>deviationCftMember: CreateDeviationCftMember completed & deviation cft member id is "+strconv.Itoa(int(deviationCftMemberID)), reqID)
	return int(deviationCftMemberID), nil
}

func (r *DeviationCftMemberRepoImpl) GetDeviationCftMemberbyID(ctx context.Context, deviationCftMemberID int) (entity.DeviationCftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationCftMember: GetDeviationCftMemberbyID started for deviation cft member id "+strconv.Itoa(deviationCftMemberID), reqID)

	query := "SELECT * FROM deviation_cft_members WHERE deviation_cft_members.id=? AND deviation_cft_members.deleted_at IS NULL"

	deviationCftMemberModel := model.DeviationCftMember{}
	deviationCftMemberEntity := entity.DeviationCftMember{}

	err := r.db.Get(&deviationCftMemberModel, query, deviationCftMemberID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return deviationCftMemberEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	deviationCftMemberEntity = converter.DeviationCftMemberModelToDeviationCftMemberEntity(deviationCftMemberModel)

	log.Info("core>repo>deviationCftMember: GetDeviationCftMemberbyID completed for deviation cft member id "+strconv.Itoa(deviationCftMemberID), reqID)
	return deviationCftMemberEntity, nil
}

func (r *DeviationCftMemberRepoImpl) GetDeviationCftMemberDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationCftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>deviationCftMember: GetDeviationCftMemberDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	deviationCftMemberModel := model.DeviationCftMember{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&deviationCftMemberModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	deviationCftMemberEntity := converter.DeviationCftMemberModelToDeviationCftMemberEntity(deviationCftMemberModel)

	log.Info("core>repo>deviationCftMember: GetDeviationCftMemberDetails completed", reqID)
	return &deviationCftMemberEntity, nil
}
