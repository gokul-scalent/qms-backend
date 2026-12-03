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
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

// plantColumns is the explicit column list used by every plant read.
// The generated column active_plant_code is never selected or written.
const plantColumns = "id, uuid, plant_code, plant_name, description, address, country, state, city, pincode, contact_person, contact_email, contact_number, status, created_at, updated_at, deleted_at"

// mysqlDuplicateEntry is the MySQL error number for a unique key violation.
const mysqlDuplicateEntry = 1062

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

// CreatePlant inserts a plant and returns its uuid. A duplicate plant_code
// returns 409. The generated column active_plant_code is never written.
func (r *PlantRepoImpl) CreatePlant(ctx context.Context, plant entity.Plant) (string, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: CreatePlant started", reqID)

	_, err := r.db.ExecContext(ctx,
		"INSERT INTO plants (uuid, plant_code, plant_name, description, address, country, state, city, pincode, contact_person, contact_email, contact_number, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		plant.UUID, plant.PlantCode, plant.PlantName,
		plantNullString(plant.Description), plantNullString(plant.Address), plantNullString(plant.Country),
		plantNullString(plant.State), plantNullString(plant.City), plantNullString(plant.Pincode),
		plantNullString(plant.ContactPerson), plantNullString(plant.ContactEmail), plantNullString(plant.ContactNumber),
		plantStatusOrDefault(plant.Status))
	if err != nil {
		log.Error("core>repo>plant: CreatePlant failed: "+err.Error(), reqID)
		return "", plantMapWriteError(err)
	}

	log.Info("core>repo>plant: CreatePlant completed", reqID)
	return plant.UUID, nil
}

// GetPlantByUUID returns a non-deleted plant by its public uuid.
func (r *PlantRepoImpl) GetPlantByUUID(ctx context.Context, uuid string) (entity.Plant, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: GetPlantByUUID started", reqID)

	var m model.Plant
	err := r.db.GetContext(ctx, &m, "SELECT "+plantColumns+" FROM plants WHERE uuid = ? AND deleted_at IS NULL", uuid)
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

// plantLikeEscaper escapes LIKE wildcards so a search term matches literally.
var plantLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListPlants returns one page of non-deleted plants and the total count that
// matches the filters and search. Filters and sort fields come only from
// model.PlantModelMap; all values are bound as parameters.
func (r *PlantRepoImpl) ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: ListPlants started", reqID)

	conditions := []string{"deleted_at IS NULL"}
	args := []interface{}{}

	filterClauses, filterArgs := filterPkg.CreateFilterStr(filter.Filters, model.PlantModelMap)
	// CreateFilterStr can return an empty clause (no values, wrong btw count) with no args.
	for _, clause := range filterClauses {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}
	args = append(args, filterArgs...)

	if search := strings.TrimSpace(filter.SearchString); search != "" {
		like := "%" + plantLikeEscaper.Replace(search) + "%"
		conditions = append(conditions, "(plant_code LIKE ? OR plant_name LIKE ?)")
		args = append(args, like, like)
	}

	where := " WHERE " + strings.Join(conditions, " AND ")

	var count int
	if err := r.db.GetContext(ctx, &count, "SELECT COUNT(*) FROM plants"+where, args...); err != nil {
		log.Error("core>repo>plant: ListPlants count failed: "+err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	orderBy := filterPkg.CreateSortStr(filter.SortOption, model.PlantModelMap)
	if orderBy == "" {
		orderBy = " ORDER BY id ASC"
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (page - 1)
	listArgs := append(append([]interface{}{}, args...), offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

	rows := []model.Plant{}
	query := "SELECT " + plantColumns + " FROM plants" + where + orderBy + " LIMIT ?,?"
	if err := r.db.SelectContext(ctx, &rows, query, listArgs...); err != nil {
		log.Error("core>repo>plant: ListPlants select failed: "+err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	plants := make([]entity.Plant, 0, len(rows))
	for _, row := range rows {
		plants = append(plants, converter.PlantModelToPlantEntity(row))
	}

	log.Info("core>repo>plant: ListPlants completed", reqID)
	return count, plants, nil
}

// UpdatePlant replaces the editable fields of a non-deleted plant. MySQL
// reports 0 affected rows for unchanged values, so a missing row is confirmed
// with an existence check before returning 404.
func (r *PlantRepoImpl) UpdatePlant(ctx context.Context, uuid string, plant entity.Plant) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: UpdatePlant started", reqID)

	res, err := r.db.ExecContext(ctx,
		"UPDATE plants SET plant_code = ?, plant_name = ?, description = ?, address = ?, country = ?, state = ?, city = ?, pincode = ?, contact_person = ?, contact_email = ?, contact_number = ?, status = ? WHERE uuid = ? AND deleted_at IS NULL",
		plant.PlantCode, plant.PlantName,
		plantNullString(plant.Description), plantNullString(plant.Address), plantNullString(plant.Country),
		plantNullString(plant.State), plantNullString(plant.City), plantNullString(plant.Pincode),
		plantNullString(plant.ContactPerson), plantNullString(plant.ContactEmail), plantNullString(plant.ContactNumber),
		plantStatusOrDefault(plant.Status), uuid)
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
		err := r.db.GetContext(ctx, &one, "SELECT 1 FROM plants WHERE uuid = ? AND deleted_at IS NULL", uuid)
		if err != nil {
			log.Error("core>repo>plant: UpdatePlant existence check failed: "+err.Error(), reqID)
			if stdErrors.Is(err, sql.ErrNoRows) {
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>plant: UpdatePlant completed", reqID)
	return nil
}

// DeletePlant soft deletes a plant by setting deleted_at. Returns 404 when no
// non-deleted row matches.
func (r *PlantRepoImpl) DeletePlant(ctx context.Context, uuid string) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>plant: DeletePlant started", reqID)

	res, err := r.db.ExecContext(ctx, "UPDATE plants SET deleted_at = CURRENT_TIMESTAMP WHERE uuid = ? AND deleted_at IS NULL", uuid)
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
		log.Error("core>repo>plant: DeletePlant no matching row", reqID)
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

// plantMapWriteError maps MySQL duplicate key (1062) to 409 and everything
// else to a generic 500. The caller has already logged the real error.
func plantMapWriteError(err error) errors.Response {
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) && myErr.Number == mysqlDuplicateEntry {
		return errors.ResponseConflictError("plant code already exists")
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}

// plantNotImplemented logs and returns a generic 500 for methods still stubbed.
func plantNotImplemented(ctx context.Context, method string) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Error("core>repo>plant: "+method+" not implemented", reqID)
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}
