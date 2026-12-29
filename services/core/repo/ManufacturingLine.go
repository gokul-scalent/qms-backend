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

type ManufacturingLineRepoImpl struct {
	db *sqlx.DB
}

func NewManufacturingLineRepoImpl(db *sqlx.DB) (*ManufacturingLineRepoImpl, error) {
	return &ManufacturingLineRepoImpl{
		db: db,
	}, nil
}

func (r *ManufacturingLineRepoImpl) CreateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: CreateManufacturingLine started", reqID)

	query := "INSERT INTO manufacturing_lines (uuid, name, status) VALUES(?, ?, ?)"

	result, err := r.db.Exec(query, manufacturingLine.UUID, manufacturingLine.Name, manufacturingLine.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("Manufacturing line with name '%s' already exists", manufacturingLine.Name),
				)
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	manufacturingLineID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>manufacturingLine: CreateManufacturingLine completed & manufacturing line id is "+strconv.Itoa(int(manufacturingLineID)), reqID)
	return int(manufacturingLineID), nil
}

func (r *ManufacturingLineRepoImpl) PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine:  PartialUpdateManufacturingLine started for manufacturing line id "+strconv.Itoa(manufacturingLine.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if manufacturingLine.Name != "" {
		columns = append(columns, "name=?")
		args = append(args, manufacturingLine.Name)
	}

	if manufacturingLine.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, manufacturingLine.Status)
	}

	args = append(args, manufacturingLine.UUID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE manufacturing_lines SET " + columnStr + " WHERE  uuid=?  AND manufacturing_lines.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>manufacturingLine: PartialUpdateManufacturingLine completed for manufacturing line id "+strconv.Itoa(manufacturingLine.ID), reqID)
	return nil
}

func (r *ManufacturingLineRepoImpl) DeleteManufacturingLine(ctx context.Context, manufacturingLineID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: DeleteManufacturingLine started for manufacturing line id "+manufacturingLineID, reqID)

	query := "UPDATE manufacturing_lines SET deleted_at = ? WHERE uuid = ?"

	_, err := r.db.Exec(query, time.Now(), manufacturingLineID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>manufacturingLine: DeleteManufacturingLine completed for manufacturing line id "+manufacturingLineID, reqID)
	return nil
}

func (r *ManufacturingLineRepoImpl) GetManufacturingLinebyID(ctx context.Context, manufacturingLineID string) (entity.ManufacturingLine, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: GetManufacturingLinebyID started for manufacturing line id "+manufacturingLineID, reqID)

	query := "SELECT * FROM manufacturing_lines WHERE manufacturing_lines.uuid=? AND manufacturing_lines.deleted_at IS NULL"

	manufacturingLineModel := model.ManufacturingLine{}
	manufacturingLineEntity := entity.ManufacturingLine{}

	err := r.db.Get(&manufacturingLineModel, query, manufacturingLineID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return manufacturingLineEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	manufacturingLineEntity = converter.ManufacturingLineModelToManufacturingLineEntity(manufacturingLineModel)

	log.Info("core>repo>manufacturingLine: GetManufacturingLinebyID completed for manufacturing line id "+manufacturingLineID, reqID)
	return manufacturingLineEntity, nil
}

func (r *ManufacturingLineRepoImpl) ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.ManufacturingLine, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: ListManufacturingLine started", reqID)

	modelmap := model.ManufacturingLineModelMap

	totalRecordQueryStatement := `
		SELECT COUNT(id)
		FROM manufacturing_lines
		WHERE deleted_at IS NULL
	`

	var totalRecords int

	err := r.db.GetContext(ctx, &totalRecords, totalRecordQueryStatement)
	if err != nil {
		log.Error("failed to fetch total manufacturing line count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	whereString := "manufacturing_lines.deleted_at IS NULL"

	if len(whereStr) > 0 {
		whereString += " AND " + strings.Join(whereStr, " AND ")
	}

	filteredCountQueryStatement := `
		SELECT COUNT(id)
		FROM manufacturing_lines
		WHERE ` + whereString

	var totalFilteredRecords int

	err = r.db.GetContext(ctx, &totalFilteredRecords, filteredCountQueryStatement, args...)

	if err != nil {
		log.Error("failed to fetch filtered manufacturing line count: "+err.Error(), reqID)
		return 0, 0, nil,
			errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	queryStatement := `
		SELECT *
		FROM manufacturing_lines
		WHERE ` + whereString

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)
	queryStatement += sortStr

	emptySortOption := filters.SortOption{}

	applyPagination := filter.Page != 0 ||
		len(filter.Filters) > 0 ||
		filter.SortOption != emptySortOption

	limitQueryStmt := queryStatement

	var offset int

	if applyPagination {
		if filter.Page <= 0 {
			filter.Page = 1
		}

		offset = commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)

		limitQueryStmt += " LIMIT ?,?"
	}

	queryArgs := append([]interface{}{}, args...)

	if applyPagination {
		queryArgs = append(queryArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	manufacturingLinesModel := []model.ManufacturingLine{}

	err = r.db.SelectContext(ctx, &manufacturingLinesModel, limitQueryStmt, queryArgs...)

	if err != nil {
		log.Error("failed to fetch manufacturing lines: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	manufacturingLineEntities := []entity.ManufacturingLine{}

	for _, manufacturingLineModel := range manufacturingLinesModel {
		manufacturingLineEntity := converter.ManufacturingLineModelToManufacturingLineEntity(manufacturingLineModel)
		manufacturingLineEntities = append(manufacturingLineEntities, manufacturingLineEntity)
	}

	log.Info("core>repo>manufacturingLine: ListManufacturingLine completed", reqID)
	return totalRecords, totalFilteredRecords, manufacturingLineEntities, nil
}

func (r *ManufacturingLineRepoImpl) GetManufacturingLineDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.ManufacturingLine, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: GetManufacturingLineDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	manufacturingLineModel := model.ManufacturingLine{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&manufacturingLineModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	manufacturingLineEntity := converter.ManufacturingLineModelToManufacturingLineEntity(manufacturingLineModel)

	log.Info("core>repo>manufacturingLine: GetManufacturingLineDetails completed", reqID)
	return &manufacturingLineEntity, nil
}
