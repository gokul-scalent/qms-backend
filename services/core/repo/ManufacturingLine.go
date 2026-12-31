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

const manufacturingLineSelect = `
	SELECT
		manufacturing_lines.*,
		COALESCE(plants.plant_name, '') AS plant_name,
		COALESCE(business_units.name, '') AS bu_name,
		COALESCE(plants.uuid, '') AS plant_uuid,
		COALESCE(business_units.uuid, '') AS bu_uuid
`

const manufacturingLineFrom = `
	FROM manufacturing_lines
	LEFT JOIN plants ON plants.id = manufacturing_lines.plant_id
	LEFT JOIN business_units ON business_units.id = manufacturing_lines.business_unit_id
`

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

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	query := `INSERT INTO manufacturing_lines (plant_id, business_unit_id, name, status)
		VALUES ((SELECT id FROM plants WHERE uuid = ?), (SELECT id FROM business_units WHERE uuid = ?), ?, ?)`

	result, err := tx.ExecContext(ctx, query, manufacturingLine.Plant.UUID, manufacturingLine.BuUUID, manufacturingLine.Name, manufacturingLine.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("Manufacturing line with name '%s' already exists", manufacturingLine.Name))
			}
			if mysqlErr.Number == 1048 {
				return 0, errors.ResponseBadRequestError("invalid plant or business unit")
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	manufacturingLineID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>manufacturingLine: CreateManufacturingLine completed & manufacturing line id is "+strconv.Itoa(int(manufacturingLineID)), reqID)
	return int(manufacturingLineID), nil
}

func (r *ManufacturingLineRepoImpl) PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: PartialUpdateManufacturingLine started for manufacturing line id "+strconv.Itoa(manufacturingLine.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if manufacturingLine.Plant.UUID != "" {
		columns = append(columns, "plant_id=(SELECT id FROM plants WHERE uuid=?)")
		args = append(args, manufacturingLine.Plant.UUID)
	}

	if manufacturingLine.BuUUID != "" {
		columns = append(columns, "business_unit_id=(SELECT id FROM business_units WHERE uuid=?)")
		args = append(args, manufacturingLine.BuUUID)
	}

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
		query := "UPDATE manufacturing_lines SET " + columnStr + " WHERE uuid=? AND deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			if mysqlErr, ok := err.(*mysql.MySQLError); ok {
				if mysqlErr.Number == 1062 {
					return errors.ResponseBadRequestError(
						fmt.Sprintf("Manufacturing line with name '%s' already exists", manufacturingLine.Name),
					)
				}
				if mysqlErr.Number == 1048 {
					return errors.ResponseBadRequestError("invalid plant or business unit")
				}
			}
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

	query := manufacturingLineSelect + manufacturingLineFrom +
		" WHERE manufacturing_lines.uuid = ? AND manufacturing_lines.deleted_at IS NULL"

	manufacturingLineModel := model.ManufacturingLine{}

	err := r.db.Get(&manufacturingLineModel, query, manufacturingLineID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return entity.ManufacturingLine{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>manufacturingLine: GetManufacturingLinebyID completed for manufacturing line id "+manufacturingLineID, reqID)
	return converter.ManufacturingLineModelToManufacturingLineEntity(manufacturingLineModel), nil
}

func (r *ManufacturingLineRepoImpl) ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.ManufacturingLine, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>manufacturingLine: ListManufacturingLine started", reqID)

	modelmap := make(map[string]model.FieldStruct, len(model.ManufacturingLineModelMap))

	for key, field := range model.ManufacturingLineModelMap {
		field.FieldName = "manufacturing_lines." + field.FieldName
		modelmap[key] = field
	}

	var totalRecords int

	err := r.db.GetContext(ctx, &totalRecords, "SELECT COUNT(id) FROM manufacturing_lines WHERE deleted_at IS NULL")
	if err != nil {
		log.Error("failed to fetch total manufacturing line count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	conditions := []string{"manufacturing_lines.deleted_at IS NULL"}

	for _, clause := range whereStr {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}

	whereString := " WHERE " + strings.Join(conditions, " AND ")

	var totalFilteredRecords int

	err = r.db.GetContext(ctx, &totalFilteredRecords, "SELECT COUNT(manufacturing_lines.id) "+manufacturingLineFrom+whereString, args...)
	if err != nil {
		log.Error("failed to fetch filtered manufacturing line count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	queryStatement := manufacturingLineSelect + manufacturingLineFrom + whereString +
		filterPkg.CreateSortStr(filter.SortOption, modelmap)

	queryArgs := append([]interface{}{}, args...)

	if filter.Page != 0 || len(filter.Filters) > 0 || filter.SortOption != (filters.SortOption{}) {
		if filter.Page <= 0 {
			filter.Page = 1
		}

		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)

		queryStatement += " LIMIT ?,?"
		queryArgs = append(queryArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	manufacturingLinesModel := []model.ManufacturingLine{}

	err = r.db.SelectContext(ctx, &manufacturingLinesModel, queryStatement, queryArgs...)
	if err != nil {
		log.Error("failed to fetch manufacturing lines: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	manufacturingLineEntities := make([]entity.ManufacturingLine, 0, len(manufacturingLinesModel))

	for _, manufacturingLineModel := range manufacturingLinesModel {
		manufacturingLineEntities = append(manufacturingLineEntities, converter.ManufacturingLineModelToManufacturingLineEntity(manufacturingLineModel))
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
