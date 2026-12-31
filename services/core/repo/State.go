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
	tmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type StateRepoImpl struct {
	db *sqlx.DB
}

func NewStateRepoImpl(db *sqlx.DB) (*StateRepoImpl, error) {
	return &StateRepoImpl{
		db: db,
	}, nil
}

func (r *StateRepoImpl) GetStatebyID(ctx context.Context, stateID int) (entity.State, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>state: GetStatebyID started for state id "+strconv.Itoa(stateID), reqID)

	query := "SELECT * FROM states WHERE states.id=? AND states.deleted_at IS NULL"

	stateModel := model.State{}
	stateEntity := entity.State{}

	err := r.db.Get(&stateModel, query, stateID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return stateEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	stateEntity = converter.StateModelToStateEntity(stateModel)

	log.Info("core>repo>state: GetStatebyID completed for state id "+strconv.Itoa(stateID), reqID)
	return stateEntity, nil
}

func (r *StateRepoImpl) ListState(ctx context.Context, filter *filters.ListFilter) (int, []entity.State, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>state: ListState started", reqID)

	type tempStateModel struct {
		StateID     int    `db:"state_id"`
		StateName   string `db:"state_name"`
		CountryID   string `db:"country_id"`
		CountryName string `db:"country_name"`
	}

	tempStateModelMap := map[string]model.FieldStruct{
		"StateID":     {MySQLDatatype: "int", FieldName: "states.id"},
		"CountryID":   {MySQLDatatype: "int", FieldName: "countries.id"},
		"StateName":   {MySQLDatatype: "varchar", FieldName: "states.name"},
		"CountryName": {MySQLDatatype: "varchar", FieldName: "countries.name"},
		"StateStatus": {MySQLDatatype: "varchar", FieldName: "states.status"},
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, tempStateModelMap)
	whereString := strings.Join(whereStr, " AND ")
	whereString = "WHERE " + whereString

	nullString := " AND states.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  states.deleted_at IS NULL "
	}

	selectQuery := ` SELECT DISTINCT 
						states.id AS state_id,
						states.name AS state_name,
						countries.id AS country_id,
						countries.name AS country_name 
					`

	fromQuery := ` FROM states
						LEFT JOIN countries ON states.country_id = countries.id `

	queryStatement := selectQuery + fromQuery + whereString + nullString

	var filterCount int
	totalFilteredRecordQueryStatement := "SELECT COUNT(DISTINCT states.id) " + fromQuery + whereString + nullString
	err := r.db.Get(&filterCount, totalFilteredRecordQueryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	sortStr := filterPkg.CreateSortStr(filter.SortOption, tempStateModelMap)
	if sortStr == "" {
		sortStr = " ORDER BY states.name ASC "
	}

	queryStatement += sortStr

	if filter.Page != 0 {
		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)
		queryStatement += " LIMIT ?,?"
		args = append(args, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	stateModels := []tempStateModel{}

	err = r.db.Select(&stateModels, queryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	stateEntities := []entity.State{}

	for _, stateModel := range stateModels {
		stateEntity := entity.State{
			ID:   stateModel.StateID,
			Name: stateModel.StateName,
			Country: entity.Country{
				Name: stateModel.CountryName,
			},
		}
		stateEntities = append(stateEntities, stateEntity)
	}

	log.Info("core>repo>state: ListState completed", reqID)
	return filterCount, stateEntities, nil
}

func (r *StateRepoImpl) GetStateDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.State, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>state: GetStateDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	stateModel := model.State{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&stateModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	stateEntity := converter.StateModelToStateEntity(stateModel)

	log.Info("core>repo>state: GetStateDetails completed", reqID)
	return &stateEntity, nil
}
