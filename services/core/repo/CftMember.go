package repo

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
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

type CftMemberRepoImpl struct {
	db *sqlx.DB
}

func NewCftMemberRepoImpl(db *sqlx.DB) (*CftMemberRepoImpl, error) {
	return &CftMemberRepoImpl{
		db: db,
	}, nil
}

func (r *CftMemberRepoImpl) CreateCftMember(ctx context.Context, cftMember entity.CftMember) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: CreateCftMember started", reqID)

	query := "INSERT INTO cft_members (plant_id, bu_id, user_id, department_id, module, deviation_type, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, cftMember.Plant.ID, cftMember.BuID, cftMember.User.ID, cftMember.Department.ID, cftMember.Module, cftMember.DeviationType, cftMember.Status, cftMember.CreatedBy, cftMember.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError("This user is already assigned as a CFT member.")
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>cftMember: CreateCftMember completed & cft member id is "+strconv.Itoa(int(cftMemberID)), reqID)
	return int(cftMemberID), nil
}

func (r *CftMemberRepoImpl) PartialUpdateCftMember(ctx context.Context, cftMember entity.CftMember) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember:  PartialUpdateCftMember started for cft member id "+strconv.Itoa(cftMember.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if cftMember.BuID != 0 {
		columns = append(columns, "bu_id=?")
		args = append(args, cftMember.BuID)
	}

	if cftMember.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, cftMember.CreatedBy)
	}

	if cftMember.Department.ID != 0 {
		columns = append(columns, "department_id=?")
		args = append(args, cftMember.Department.ID)
	}

	if cftMember.DeviationType != "" {
		columns = append(columns, "deviation_type=?")
		args = append(args, cftMember.DeviationType)
	}

	if cftMember.Module != "" {
		columns = append(columns, "module=?")
		args = append(args, cftMember.Module)
	}

	if cftMember.Plant.ID != 0 {
		columns = append(columns, "plant_id=?")
		args = append(args, cftMember.Plant.ID)
	}

	if cftMember.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, cftMember.Status)
	}

	if cftMember.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, cftMember.UpdatedBy)
	}

	if cftMember.User.ID != 0 {
		columns = append(columns, "user_id=?")
		args = append(args, cftMember.User.ID)
	}

	args = append(args, cftMember.UUID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE cft_members SET " + columnStr + " WHERE  uuid=?  AND cft_members.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>cftMember: PartialUpdateCftMember completed for cft member id "+strconv.Itoa(cftMember.ID), reqID)
	return nil
}

func (r *CftMemberRepoImpl) DeleteCftMember(ctx context.Context, cftMemberID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: DeleteCftMember started for cft member id "+cftMemberID, reqID)

	query := "UPDATE cft_members SET deleted_at = ? WHERE uuid = ?"

	_, err := r.db.Exec(query, time.Now(), cftMemberID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>cftMember: DeleteCftMember completed for cft member id "+cftMemberID, reqID)
	return nil
}

func (r *CftMemberRepoImpl) GetCftMemberbyID(ctx context.Context, cftMemberID string) (entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: GetCftMemberbyID started for cft member id "+cftMemberID, reqID)

	query := "SELECT * FROM cft_members WHERE cft_members.uuid=? AND cft_members.deleted_at IS NULL"

	cftMemberModel := model.CftMember{}
	cftMemberEntity := entity.CftMember{}

	err := r.db.Get(&cftMemberModel, query, cftMemberID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return cftMemberEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	cftMemberEntity = converter.CftMemberModelToCftMemberEntity(cftMemberModel)

	log.Info("core>repo>cftMember: GetCftMemberbyID completed for cft member id "+cftMemberID, reqID)
	return cftMemberEntity, nil
}

func (r *CftMemberRepoImpl) ListCftMember(ctx context.Context, filter *filters.ListFilter) (int, []entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: ListCftMember started", reqID)

	queryStatement := "SELECT * FROM cft_members "

	modelmap := model.CftMemberModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND cft_members.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  cft_members.deleted_at IS NULL "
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

	cftMembersModel := []model.CftMember{}

	err = r.db.Select(&cftMembersModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberEntities := []entity.CftMember{}

	for _, cftMemberModel := range cftMembersModel {
		cftMemberEntity := converter.CftMemberModelToCftMemberEntity(cftMemberModel)
		cftMemberEntities = append(cftMemberEntities, cftMemberEntity)
	}

	log.Info("core>repo>cftMember: ListCftMember completed", reqID)
	return count, cftMemberEntities, nil
}

func (r *CftMemberRepoImpl) GetCftMemberDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: GetCftMemberDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	cftMemberModel := model.CftMember{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&cftMemberModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberEntity := converter.CftMemberModelToCftMemberEntity(cftMemberModel)

	log.Info("core>repo>cftMember: GetCftMemberDetails completed", reqID)
	return &cftMemberEntity, nil
}
