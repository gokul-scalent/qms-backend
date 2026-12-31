package repo

import (
	"context"
	"strings"

	"github.com/scalent.io/qms-backend/entity"

	"github.com/jmoiron/sqlx"

	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	tmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type CountryRepoImpl struct {
	db *sqlx.DB
}

func NewCountryRepoImpl(db *sqlx.DB) (*CountryRepoImpl, error) {
	return &CountryRepoImpl{
		db: db,
	}, nil
}

func (r *CountryRepoImpl) ListCountry(ctx context.Context, filter *filters.ListFilter) (int, []entity.Country, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>country: ListCountry started", reqID)

	queryStatement := "SELECT * FROM countries "

	modelmap := model.CountryModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND countries.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  countries.deleted_at IS NULL "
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

	countrysModel := []model.Country{}

	err = r.db.Select(&countrysModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	countryEntities := []entity.Country{}

	for _, countryModel := range countrysModel {
		countryEntity := converter.CountryModelToCountryEntity(countryModel)
		countryEntities = append(countryEntities, countryEntity)
	}

	log.Info("core>repo>country: ListCountry completed", reqID)
	return count, countryEntities, nil
}

func (r *CountryRepoImpl) GetCountryDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Country, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>country: GetCountryDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	countryModel := model.Country{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&countryModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	countryEntity := converter.CountryModelToCountryEntity(countryModel)

	log.Info("core>repo>country: GetCountryDetails completed", reqID)
	return &countryEntity, nil
}
