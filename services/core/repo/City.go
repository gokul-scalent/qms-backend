package repo

import (
	"context"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	tmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type CityRepoImpl struct {
	db *sqlx.DB
}

func NewCityRepoImpl(db *sqlx.DB) (*CityRepoImpl, error) {
	return &CityRepoImpl{
		db: db,
	}, nil
}

func (r *CityRepoImpl) GetCitybyID(ctx context.Context, cityID int) (entity.City, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>city: GetCitybyID started for city id "+strconv.Itoa(cityID), reqID)

	query := "SELECT * FROM cities WHERE cities.id=? AND cities.deleted_at IS NULL"

	cityModel := model.City{}
	cityEntity := entity.City{}

	err := r.db.Get(&cityModel, query, cityID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return cityEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	cityEntity = converter.CityModelToCityEntity(cityModel)

	log.Info("core>repo>city: GetCitybyID completed for city id "+strconv.Itoa(cityID), reqID)
	return cityEntity, nil
}

func (r *CityRepoImpl) ListCity(ctx context.Context, filter *filters.ListFilter) (int, []entity.City, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>city: ListCity started", reqID)

	type tempCityModel struct {
		CityID    int    `db:"city_id"`
		StateID   int    `db:"state_id"`
		CityName  string `db:"city_name"`
		StateName string `db:"state_name"`
	}

	tempCityModelMap := map[string]model.FieldStruct{
		"CityID":     {MySQLDatatype: "int", FieldName: "cities.id"},
		"StateID":    {MySQLDatatype: "int", FieldName: "states.id"},
		"CityName":   {MySQLDatatype: "varchar", FieldName: "cities.name"},
		"StateName":  {MySQLDatatype: "varchar", FieldName: "states.name"},
		"CityStatus": {MySQLDatatype: "varchar", FieldName: "cities.status"},
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, tempCityModelMap)
	whereString := strings.Join(whereStr, " AND ")
	whereString = "WHERE " + whereString

	nullString := " AND cities.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  cities.deleted_at IS NULL "
	}

	selectQuery := `SELECT DISTINCT
						cities.id AS city_id,
						cities.name AS city_name,
						states.id AS state_id,
						states.name AS state_name `

	fromQuery := ` FROM cities
						LEFT JOIN states ON cities.state_id = states.id `

	queryStatement := selectQuery + fromQuery + whereString + nullString

	var filterCount int
	totalFilteredRecordQueryStatement := "SELECT COUNT(DISTINCT cities.id) " + fromQuery + whereString + nullString
	err := r.db.Get(&filterCount, totalFilteredRecordQueryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	sortStr := filterPkg.CreateSortStr(filter.SortOption, tempCityModelMap)
	if sortStr == "" {
		sortStr = " ORDER BY cities.name ASC "
	}

	queryStatement += sortStr

	if filter.Page != 0 {
		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)
		queryStatement += " LIMIT ?,?"
		args = append(args, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	cityModels := []tempCityModel{}

	err = r.db.Select(&cityModels, queryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cityEntities := []entity.City{}

	for _, cityModel := range cityModels {
		cityEntity := entity.City{
			ID:   cityModel.CityID,
			Name: cityModel.CityName,
			State: entity.State{
				ID:   cityModel.StateID,
				Name: cityModel.StateName,
			},
		}
		cityEntities = append(cityEntities, cityEntity)
	}

	log.Info("core>repo>city: ListCity completed", reqID)
	return filterCount, cityEntities, nil
}

func (r *CityRepoImpl) GetCityDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.City, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>city: GetCityDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	cityModel := model.City{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&cityModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cityEntity := converter.CityModelToCityEntity(cityModel)

	log.Info("core>repo>city: GetCityDetails completed", reqID)
	return &cityEntity, nil
}

func (r *CityRepoImpl) CreateCity(ctx context.Context, city *entity.City) (int, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>city: CreateCity started", reqID)

	query := "INSERT INTO cities (name, state_id) VALUES (?, ?)"

	result, err := r.db.Exec(query, city.Name, city.State.ID)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == commonConstants.MYSQL_DUPLICATE_ENTRY_ERROR_CODE {
				return 0, errors.ResponseConflictError("City already exists.")
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cityID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>city: CreateCity completed", reqID)
	return int(cityID), nil
}
