package repo

import (
	"context"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type ModuleRepoImpl struct {
	db *sqlx.DB
}

func NewModuleRepoImpl(db *sqlx.DB) (*ModuleRepoImpl, error) {
	return &ModuleRepoImpl{
		db: db,
	}, nil
}

func (r *ModuleRepoImpl) CreateModule(ctx context.Context, module entity.Module) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>module: CreateModule started", reqID)

	query := "INSERT INTO modules (uuid, module_name, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, module.UUID, module.ModuleName, module.Status, module.CreatedBy, module.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	moduleID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>module: CreateModule completed & module id is "+strconv.Itoa(int(moduleID)), reqID)
	return int(moduleID), nil
}

func (r *ModuleRepoImpl) PartialUpdateModule(ctx context.Context, module entity.Module) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>module:  PartialUpdateModule started for module id "+strconv.Itoa(module.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if module.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, module.CreatedBy)
	}

	if module.ModuleName != "" {
		columns = append(columns, "module_name=?")
		args = append(args, module.ModuleName)
	}

	if module.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, module.Status)
	}

	if module.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, module.UpdatedBy)
	}

	args = append(args, module.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE modules SET " + columnStr + " WHERE  id=?  "

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>module: PartialUpdateModule completed for module id "+strconv.Itoa(module.ID), reqID)
	return nil
}

func (r *ModuleRepoImpl) GetModulebyID(ctx context.Context, moduleID int) (entity.Module, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>module: GetModulebyID started for module id "+strconv.Itoa(moduleID), reqID)

	query := "SELECT * FROM modules WHERE modules.id=? "

	moduleModel := model.Module{}
	moduleEntity := entity.Module{}

	err := r.db.Get(&moduleModel, query, moduleID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return moduleEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	moduleEntity = converter.ModuleModelToModuleEntity(moduleModel)

	log.Info("core>repo>module: GetModulebyID completed for module id "+strconv.Itoa(moduleID), reqID)
	return moduleEntity, nil
}

func (r *ModuleRepoImpl) ListModule(ctx context.Context, filter *filters.ListFilter) (int, []entity.Module, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>module: ListModule started", reqID)

	queryStatement := "SELECT * FROM modules "

	modelmap := model.ModuleModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND modules.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  modules.deleted_at IS NULL "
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

	modulesModel := []model.Module{}

	err = r.db.Select(&modulesModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	moduleEntities := []entity.Module{}

	for _, moduleModel := range modulesModel {
		moduleEntity := converter.ModuleModelToModuleEntity(moduleModel)
		moduleEntities = append(moduleEntities, moduleEntity)
	}

	log.Info("core>repo>module: ListModule completed", reqID)
	return count, moduleEntities, nil
}

func (r *ModuleRepoImpl) GetModuleDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Module, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>module: GetModuleDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	moduleModel := model.Module{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&moduleModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	moduleEntity := converter.ModuleModelToModuleEntity(moduleModel)

	log.Info("core>repo>module: GetModuleDetails completed", reqID)
	return &moduleEntity, nil
}
