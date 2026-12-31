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

type FunctionalityRepoImpl struct {
	db *sqlx.DB
}

func NewFunctionalityRepoImpl(db *sqlx.DB) (*FunctionalityRepoImpl, error) {
	return &FunctionalityRepoImpl{
		db: db,
	}, nil
}

func (r *FunctionalityRepoImpl) CreateFunctionality(ctx context.Context, functionality entity.Functionality) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>functionality: CreateFunctionality started", reqID)

	query := "INSERT INTO functionalities (uuid, functionality_name, module_id, api_endpoint, api_method, status, created_by, updated_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, functionality.UUID, functionality.FunctionalityName, functionality.Module.ID, functionality.ApiEndpoint, functionality.ApiMethod, functionality.Status, functionality.CreatedBy, functionality.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	functionalityID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>functionality: CreateFunctionality completed & functionality id is "+strconv.Itoa(int(functionalityID)), reqID)
	return int(functionalityID), nil
}

func (r *FunctionalityRepoImpl) PartialUpdateFunctionality(ctx context.Context, functionality entity.Functionality) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>functionality:  PartialUpdateFunctionality started for functionality id "+strconv.Itoa(functionality.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if functionality.ApiEndpoint != "" {
		columns = append(columns, "api_endpoint=?")
		args = append(args, functionality.ApiEndpoint)
	}

	if functionality.ApiMethod != "" {
		columns = append(columns, "api_method=?")
		args = append(args, functionality.ApiMethod)
	}

	if functionality.FunctionalityName != "" {
		columns = append(columns, "functionality_name=?")
		args = append(args, functionality.FunctionalityName)
	}

	if functionality.Module.ID != 0 {
		columns = append(columns, "module_id=?")
		args = append(args, functionality.Module.ID)
	}

	if functionality.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, functionality.Status)
	}

	if functionality.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, functionality.UpdatedBy)
	}

	args = append(args, functionality.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE functionalities SET " + columnStr + " WHERE  id=?  "

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>functionality: PartialUpdateFunctionality completed for functionality id "+strconv.Itoa(functionality.ID), reqID)
	return nil
}

func (r *FunctionalityRepoImpl) GetFunctionalitybyID(ctx context.Context, functionalityID int) (entity.Functionality, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>functionality: GetFunctionalitybyID started for functionality id "+strconv.Itoa(functionalityID), reqID)

	query := "SELECT * FROM functionalities WHERE functionalities.id=? "

	functionalityModel := model.Functionality{}
	functionalityEntity := entity.Functionality{}

	err := r.db.Get(&functionalityModel, query, functionalityID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return functionalityEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	functionalityEntity = converter.FunctionalityModelToFunctionalityEntity(functionalityModel)

	log.Info("core>repo>functionality: GetFunctionalitybyID completed for functionality id "+strconv.Itoa(functionalityID), reqID)
	return functionalityEntity, nil
}

func (r *FunctionalityRepoImpl) ListFunctionality(ctx context.Context, filter *filters.ListFilter) (int, []entity.Functionality, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>functionality: ListFunctionality started", reqID)

	queryStatement := "SELECT * FROM functionalities "

	modelmap := model.FunctionalityModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND functionalities.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  functionalities.deleted_at IS NULL "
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

	functionalitysModel := []model.Functionality{}

	err = r.db.Select(&functionalitysModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	functionalityEntities := []entity.Functionality{}

	for _, functionalityModel := range functionalitysModel {
		functionalityEntity := converter.FunctionalityModelToFunctionalityEntity(functionalityModel)
		functionalityEntities = append(functionalityEntities, functionalityEntity)
	}

	log.Info("core>repo>functionality: ListFunctionality completed", reqID)
	return count, functionalityEntities, nil
}

func (r *FunctionalityRepoImpl) GetFunctionalityDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Functionality, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>functionality: GetFunctionalityDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	functionalityModel := model.Functionality{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&functionalityModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	functionalityEntity := converter.FunctionalityModelToFunctionalityEntity(functionalityModel)

	log.Info("core>repo>functionality: GetFunctionalityDetails completed", reqID)
	return &functionalityEntity, nil
}
