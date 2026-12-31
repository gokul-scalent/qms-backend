package repo

import (
	"context"
	"database/sql"
	stdErrors "errors"
	"strings"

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

// plantSelect reads a plant with the names of its country, state and city.
const plantSelect = "SELECT p.id, p.uuid, p.plant_name, p.address_line_1, p.address_line_2, " +
	"p.country_id, c.name AS country_name, p.state_id, s.name AS state_name, p.city_id, ci.name AS city_name, " +
	"p.pincode, p.status, p.created_at, p.updated_at, p.deleted_at " +
	"FROM plants p " +
	"JOIN countries c ON c.id = p.country_id " +
	"JOIN states s ON s.id = p.state_id " +
	"JOIN cities ci ON ci.id = p.city_id"

// MySQL error numbers: 1452 is a foreign key violation.
const mysqlForeignKeyViolation = 1452

// PlantRepoImpl implements service.PlantRepo on MySQL.
type PlantRepoImpl struct {
	db *sqlx.DB
}

// NewPlantRepoImpl returns a PlantRepoImpl backed by db.
func NewPlantRepoImpl(db *sqlx.DB) (*PlantRepoImpl, error) {
	return &PlantRepoImpl{
		db: db,
	}, nil
}

// CreatePlant inserts a plant and returns its new id. An unknown country, state or city returns 400.
func (r *PlantRepoImpl) CreatePlant(ctx context.Context, plant entity.Plant) (int64, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: CreatePlant started", reqID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error("core>repo>plant: CreatePlant begin tx failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO plants (
			plant_name,
			address_line_1,
			address_line_2,
			country_id,
			state_id,
			city_id,
			pincode,
			status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		plant.PlantName,
		plantNullString(plant.AddressLine1),
		plantNullString(plant.AddressLine2),
		plant.CountryID,
		plant.StateID,
		plant.CityID,
		plantNullString(plant.Pincode),
		plantStatusOrDefault(plant.Status),
	)
	if err != nil {
		log.Error("core>repo>plant: CreatePlant failed: "+err.Error(), reqID)
		return 0, plantMapWriteError(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Error("core>repo>plant: CreatePlant last insert id failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>plant: CreatePlant commit failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>plant: CreatePlant completed", reqID)
	return id, nil
}

// GetPlantByID returns a non-deleted plant by id.
func (r *PlantRepoImpl) GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: GetPlantByID started", reqID)
	var m model.Plant
	err := r.db.GetContext(ctx, &m, plantSelect+" WHERE p.id = ? AND p.deleted_at IS NULL", id)
	if err != nil {
		log.Error("core>repo>plant: GetPlantByID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.Plant{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.Plant{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>plant: GetPlantByID completed", reqID)
	return converter.PlantModelToPlantEntity(m), nil
}

// GetPlantByUUID returns a non-deleted plant by uuid.
func (r *PlantRepoImpl) GetPlantByUUID(ctx context.Context, uuid string) (entity.Plant, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: GetPlantByUUID started", reqID)
	var m model.Plant
	err := r.db.GetContext(ctx, &m, plantSelect+" WHERE p.uuid = ? AND p.deleted_at IS NULL", uuid)
	if err != nil {
		log.Error("core>repo>plant: GetPlantByUUID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.Plant{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.Plant{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>plant: GetPlantByUUID completed", reqID)
	return converter.PlantModelToPlantEntity(m), nil
}

// PlantLocationExists reports whether the city is in the state, the state is in the
// country, and all three exist (a soft-deleted state does not count).
func (r *PlantRepoImpl) PlantLocationExists(ctx context.Context, countryID, stateID, cityID int64) (bool, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: PlantLocationExists started", reqID)
	var count int
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM cities ci "+
			"JOIN states s ON s.id = ci.state_id AND s.deleted_at IS NULL "+
			"JOIN countries c ON c.id = s.country_id "+
			"WHERE ci.id = ? AND s.id = ? AND c.id = ? AND ci.country_id = c.id",
		cityID, stateID, countryID)
	if err != nil {
		log.Error("core>repo>plant: PlantLocationExists failed: "+err.Error(), reqID)
		return false, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>plant: PlantLocationExists completed", reqID)
	return count > 0, nil
}

// plantLikeEscaper escapes LIKE wildcards so a search term matches literally.
var plantLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListPlants returns one page of non-deleted plants and the total count that
// matches the filters and search. Filters and sort fields come only from
// model.PlantModelMap; all values are bound as parameters.
func (r *PlantRepoImpl) ListPlants(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Plant, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: ListPlants started", reqID)

	totalRecordQuery := `
		SELECT COUNT(*)
		FROM plants p
		WHERE p.deleted_at IS NULL
	`

	var totalRecords int

	if err := r.db.GetContext(ctx, &totalRecords, totalRecordQuery); err != nil {
		log.Error("core>repo>plant: total count failed: "+err.Error(), reqID)
		return 0, 0, nil,
			errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	conditions := []string{"p.deleted_at IS NULL"}
	args := []interface{}{}

	filterClauses, filterArgs :=
		filterPkg.CreateFilterStr(filter.Filters, model.PlantModelMap)

	for _, clause := range filterClauses {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}

	args = append(args, filterArgs...)

	if search := strings.TrimSpace(filter.SearchString); search != "" {
		like := "%" + plantLikeEscaper.Replace(search) + "%"

		conditions = append(conditions, "p.plant_name LIKE ?")
		args = append(args, like)
	}

	where := " WHERE " + strings.Join(conditions, " AND ")

	filteredCountQuery := `
		SELECT COUNT(*)
		FROM plants p
	` + where

	var totalFilteredRecords int

	if err := r.db.GetContext(ctx, &totalFilteredRecords, filteredCountQuery, args...); err != nil {
		log.Error("core>repo>plant: filtered count failed: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	orderBy := filterPkg.CreateSortStr(filter.SortOption, model.PlantModelMap)

	if orderBy == "" {
		orderBy = " ORDER BY p.id ASC"
	}

	page := filter.Page

	if page < 1 {
		page = 1
	}

	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (page - 1)

	listArgs := append([]interface{}{}, args...)

	listArgs = append(listArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

	rows := []model.Plant{}

	query := plantSelect + where + orderBy + " LIMIT ?,?"

	if err := r.db.SelectContext(ctx, &rows, query, listArgs...); err != nil {
		log.Error("core>repo>plant: ListPlants select failed: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	plants := make([]entity.Plant, 0, len(rows))

	for _, row := range rows {
		plants = append(plants, converter.PlantModelToPlantEntity(row))
	}

	log.Info("core>repo>plant: ListPlants completed", reqID)
	return totalRecords, totalFilteredRecords, plants, nil
}

// UpdatePlant replaces the editable fields of a non-deleted plant. MySQL
// reports 0 affected rows for unchanged values, so a missing row is confirmed
// with an existence check before returning 404.
func (r *PlantRepoImpl) UpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: UpdatePlant started", reqID)

	res, err := r.db.ExecContext(ctx,
		`UPDATE plants
		SET plant_name = ?,
			address_line_1 = ?,
			address_line_2 = ?,
			country_id = ?,
			state_id = ?,
			city_id = ?,
			pincode = ?,
			status = ?
		WHERE uuid = ? AND deleted_at IS NULL`,
		plant.PlantName,
		plantNullString(plant.AddressLine1),
		plantNullString(plant.AddressLine2),
		plant.CountryID,
		plant.StateID,
		plant.CityID,
		plantNullString(plant.Pincode),
		plantStatusOrDefault(plant.Status),
		plantUUID,
	)

	if err != nil {
		log.Error("core>repo>plant: UpdatePlant failed: "+err.Error(), reqID)
		return plantMapWriteError(err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		log.Error("core>repo>plant: UpdatePlant rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if affected == 0 {
		var one int

		err := r.db.GetContext(ctx, &one,
			"SELECT 1 FROM plants WHERE uuid = ? AND deleted_at IS NULL",
			plantUUID,
		)

		if err != nil {
			if stdErrors.Is(err, sql.ErrNoRows) {
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}

			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>plant: UpdatePlant completed", reqID)
	return nil
}

func (r *PlantRepoImpl) PartialUpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: PartialUpdatePlant started", reqID)

	columns := []string{}
	args := []interface{}{}

	if plant.PlantName != "" {
		columns = append(columns, "plant_name=?")
		args = append(args, plant.PlantName)
	}

	if plant.AddressLine1 != "" {
		columns = append(columns, "address_line_1=?")
		args = append(args, plantNullString(plant.AddressLine1))
	}

	if plant.AddressLine2 != "" {
		columns = append(columns, "address_line_2=?")
		args = append(args, plantNullString(plant.AddressLine2))
	}

	if plant.CountryID != 0 {
		columns = append(columns, "country_id=?")
		args = append(args, plant.CountryID)
	}

	if plant.StateID != 0 {
		columns = append(columns, "state_id=?")
		args = append(args, plant.StateID)
	}

	if plant.CityID != 0 {
		columns = append(columns, "city_id=?")
		args = append(args, plant.CityID)
	}

	if plant.Pincode != "" {
		columns = append(columns, "pincode=?")
		args = append(args, plantNullString(plant.Pincode))
	}

	if plant.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, plant.Status)
	}

	// No fields supplied: check existence and return success.
	if len(columns) == 0 {
		var one int

		err := r.db.GetContext(ctx, &one, "SELECT 1 FROM plants WHERE uuid=? AND deleted_at IS NULL", plantUUID)
		if err != nil {
			if stdErrors.Is(err, sql.ErrNoRows) {
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}

			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}

		return nil
	}

	args = append(args, plantUUID)

	query := "UPDATE plants SET " + strings.Join(columns, ", ") + " WHERE uuid=? AND deleted_at IS NULL"

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return plantMapWriteError(err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if affected == 0 {
		var one int

		err := r.db.GetContext(ctx, &one, "SELECT 1 FROM plants WHERE uuid=? AND deleted_at IS NULL", plantUUID)

		if err != nil {
			if stdErrors.Is(err, sql.ErrNoRows) {
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}

			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>plant: PartialUpdatePlant completed", reqID)
	return nil
}

// DeletePlant soft deletes a plant by setting deleted_at. Returns 404 when no
// non-deleted row matches.
func (r *PlantRepoImpl) DeletePlant(ctx context.Context, plantUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: DeletePlant started", reqID)

	res, err := r.db.ExecContext(ctx,
		"UPDATE plants SET deleted_at = CURRENT_TIMESTAMP WHERE uuid = ? AND deleted_at IS NULL",
		plantUUID,
	)

	if err != nil {
		log.Error("core>repo>plant: DeletePlant failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		log.Error("core>repo>plant: DeletePlant rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if affected == 0 {
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>plant: DeletePlant completed", reqID)
	return nil
}

// plantNullString stores empty optional strings as NULL.
func plantNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// plantStatusOrDefault returns ACTIVE when no status was supplied.
func plantStatusOrDefault(s string) string {
	if s == "" {
		return "ACTIVE"
	}
	return s
}

// plantMapWriteError maps a foreign key violation (1452, unknown country, state or
// city) to 400 and everything else to a generic 500. The caller has already logged
// the real error.
func plantMapWriteError(err error) errors.Response {
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) && myErr.Number == mysqlForeignKeyViolation {
		return errors.ResponseBadRequestError("country, state or city does not exist")
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}
