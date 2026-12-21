package repo

import (
	"context"
	"fmt"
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

type PpapMasterRepoImpl struct {
	db *sqlx.DB
}

func NewPpapMasterRepoImpl(db *sqlx.DB) (*PpapMasterRepoImpl, error) {
	return &PpapMasterRepoImpl{
		db: db,
	}, nil
}

func (r *PpapMasterRepoImpl) CreatePpapMaster(ctx context.Context, ppapMaster entity.PpapMaster) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapMaster: CreatePpapMaster started", reqID)

	query := "INSERT INTO ppap_master (uuid, ppap_number, ppap_purpose, description, ppap_level_id, ppap_status, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, ppapMaster.UUID, ppapMaster.PpapNumber, ppapMaster.PpapPurpose, ppapMaster.Description, ppapMaster.PpapLevelID, ppapMaster.PpapStatus, ppapMaster.Status, ppapMaster.CreatedBy, ppapMaster.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("PPAP number '%s' already exists.", ppapMaster.PpapNumber))
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapMasterID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>ppapMaster: CreatePpapMaster completed & ppap master id is "+strconv.Itoa(int(ppapMasterID)), reqID)
	return int(ppapMasterID), nil
}

func (r *PpapMasterRepoImpl) PartialUpdatePpapMaster(ctx context.Context, ppapMaster entity.PpapMaster) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapMaster:  PartialUpdatePpapMaster started for ppap master id "+strconv.Itoa(ppapMaster.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if ppapMaster.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, ppapMaster.CreatedBy)
	}

	if ppapMaster.Description != "" {
		columns = append(columns, "description=?")
		args = append(args, ppapMaster.Description)
	}

	if ppapMaster.PpapLevelID != "" {
		columns = append(columns, "ppap_level_id=?")
		args = append(args, ppapMaster.PpapLevelID)
	}

	if ppapMaster.PpapNumber != "" {
		columns = append(columns, "ppap_number=?")
		args = append(args, ppapMaster.PpapNumber)
	}

	if ppapMaster.PpapPurpose != "" {
		columns = append(columns, "ppap_purpose=?")
		args = append(args, ppapMaster.PpapPurpose)
	}

	if ppapMaster.PpapStatus != "" {
		columns = append(columns, "ppap_status=?")
		args = append(args, ppapMaster.PpapStatus)
	}

	if ppapMaster.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, ppapMaster.Status)
	}

	if ppapMaster.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, ppapMaster.UpdatedBy)
	}

	args = append(args, ppapMaster.UUID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE ppap_master SET " + columnStr + " WHERE  uuid=?  AND ppap_master.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>ppapMaster: PartialUpdatePpapMaster completed for ppap master id "+strconv.Itoa(ppapMaster.ID), reqID)
	return nil
}

func (r *PpapMasterRepoImpl) DeletePpapMaster(ctx context.Context, ppapMasterID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapMaster: DeletePpapMaster started for ppap master id "+ppapMasterID, reqID)

	query := "UPDATE ppap_master SET deleted_at = ? WHERE uuid = ?"

	_, err := r.db.Exec(query, time.Now(), ppapMasterID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>ppapMaster: DeletePpapMaster completed for ppap master id "+ppapMasterID, reqID)
	return nil
}

func (r *PpapMasterRepoImpl) GetPpapMasterbyID(ctx context.Context, ppapMasterID string) (entity.PpapMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapMaster: GetPpapMasterbyID started for ppap master id "+ppapMasterID, reqID)

	query := "SELECT * FROM ppap_master WHERE ppap_master.uuid=? AND ppap_master.deleted_at IS NULL"

	ppapMasterModel := model.PpapMaster{}
	ppapMasterEntity := entity.PpapMaster{}

	err := r.db.Get(&ppapMasterModel, query, ppapMasterID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return ppapMasterEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	ppapMasterEntity = converter.PpapMasterModelToPpapMasterEntity(ppapMasterModel)

	log.Info("core>repo>ppapMaster: GetPpapMasterbyID completed for ppap master id "+ppapMasterID, reqID)
	return ppapMasterEntity, nil
}

func (r *PpapMasterRepoImpl) ListPpapMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.PpapMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapMaster: ListPpapMaster started", reqID)

	queryStatement := "SELECT * FROM ppap_master "

	modelmap := model.PpapMasterModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND ppap_master.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  ppap_master.deleted_at IS NULL "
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

	ppapMastersModel := []model.PpapMaster{}

	err = r.db.Select(&ppapMastersModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapMasterEntities := []entity.PpapMaster{}

	for _, ppapMasterModel := range ppapMastersModel {
		ppapMasterEntity := converter.PpapMasterModelToPpapMasterEntity(ppapMasterModel)
		ppapMasterEntities = append(ppapMasterEntities, ppapMasterEntity)
	}

	log.Info("core>repo>ppapMaster: ListPpapMaster completed", reqID)
	return count, ppapMasterEntities, nil
}

func (r *PpapMasterRepoImpl) GetPpapMasterDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.PpapMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapMaster: GetPpapMasterDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	ppapMasterModel := model.PpapMaster{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&ppapMasterModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapMasterEntity := converter.PpapMasterModelToPpapMasterEntity(ppapMasterModel)

	log.Info("core>repo>ppapMaster: GetPpapMasterDetails completed", reqID)
	return &ppapMasterEntity, nil
}
