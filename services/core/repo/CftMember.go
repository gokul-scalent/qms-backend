package repo

import (
	"context"
	"database/sql"
	stdErrors "errors"
	"strconv"
	"strings"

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

// cftMemberSelectColumns lists the columns of model.CftMember (db tags) for reads.
const cftMemberSelectColumns = "id, uuid, plant_id, bu_id, user_id, department_id, module, deviation_type, status, created_by, updated_by, created_at, updated_at, deleted_at"

type CftMemberRepoImpl struct {
	db *sqlx.DB
}

func NewCftMemberRepoImpl(db *sqlx.DB) (*CftMemberRepoImpl, error) {
	return &CftMemberRepoImpl{
		db: db,
	}, nil
}

// cftMemberReferences holds the internal ids resolved from request UUIDs.
// A value is not Valid when the UUID matched no active row.
type cftMemberReferences struct {
	BuID         sql.NullInt64 `db:"bu_id"`
	PlantID      sql.NullInt64 `db:"plant_id"`
	UserID       sql.NullInt64 `db:"user_id"`
	DepartmentID sql.NullInt64 `db:"department_id"`
}

// resolveCftMemberReferences resolves business unit, user and department UUIDs
// to ids with one parameterized lookup. plant_id comes from the business unit.
// Empty UUIDs are skipped; the first non-empty UUID that does not resolve
// returns a 400 error.
func (r *CftMemberRepoImpl) resolveCftMemberReferences(ctx context.Context, buUUID, userUUID, departmentUUID string) (cftMemberReferences, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)

	query := "SELECT " +
		"(SELECT id FROM business_units WHERE uuid = ? AND deleted_at IS NULL) AS bu_id, " +
		"(SELECT plant_id FROM business_units WHERE uuid = ? AND deleted_at IS NULL) AS plant_id, " +
		"(SELECT id FROM users WHERE uuid = ? AND deleted_at IS NULL) AS user_id, " +
		"(SELECT id FROM departments WHERE uuid = ? AND deleted_at IS NULL) AS department_id"

	var refs cftMemberReferences
	err := r.db.GetContext(ctx, &refs, query, buUUID, buUUID, userUUID, departmentUUID)
	if err != nil {
		log.Error("core>repo>cftMember: reference lookup failed: "+err.Error(), reqID)
		return cftMemberReferences{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if buUUID != "" && !refs.BuID.Valid {
		return cftMemberReferences{}, errors.ResponseBadRequestError("business unit not found")
	}
	if userUUID != "" && !refs.UserID.Valid {
		return cftMemberReferences{}, errors.ResponseBadRequestError("user not found")
	}
	if departmentUUID != "" && !refs.DepartmentID.Valid {
		return cftMemberReferences{}, errors.ResponseBadRequestError("department not found")
	}

	return refs, nil
}

func (r *CftMemberRepoImpl) CreateCftMember(ctx context.Context, cftMember entity.CftMember, createdBy int, cftUUID string) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: CreateCftMember started", reqID)

	refs, errResp := r.resolveCftMemberReferences(ctx, cftMember.Bu.UUID, cftMember.User.UUID, cftMember.Department.UUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	// deviation_type nullability is not verifiable from the repo (no schema
	// or migration for cft_members), so the value is passed as before.
	query := `
		INSERT INTO cft_members (
			uuid,
			plant_id,
			bu_id,
			user_id,
			department_id,
			module,
			deviation_type,
			created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		cftUUID,
		refs.PlantID,
		refs.BuID,
		refs.UserID,
		refs.DepartmentID,
		cftMember.Module,
		cftMember.DeviationType,
		createdBy,
	)
	if err != nil {
		log.Error("core>repo>cftMember: CreateCftMember failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>cftMember: CreateCftMember completed, id="+strconv.FormatInt(cftMemberID, 10), reqID)
	return int(cftMemberID), nil
}

func (r *CftMemberRepoImpl) PartialUpdateCftMember(ctx context.Context, cftMember entity.CftMember) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: PartialUpdateCftMember started for uuid "+cftMember.UUID, reqID)

	refs, errResp := r.resolveCftMemberReferences(ctx, cftMember.Bu.UUID, cftMember.User.UUID, cftMember.Department.UUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	columns := []string{}
	args := []interface{}{}

	if cftMember.Bu.UUID != "" {
		columns = append(columns, "bu_id = ?", "plant_id = ?")
		args = append(args, refs.BuID, refs.PlantID)
	}
	if cftMember.User.UUID != "" {
		columns = append(columns, "user_id = ?")
		args = append(args, refs.UserID)
	}
	if cftMember.Department.UUID != "" {
		columns = append(columns, "department_id = ?")
		args = append(args, refs.DepartmentID)
	}
	if cftMember.Module != "" {
		columns = append(columns, "module = ?")
		args = append(args, cftMember.Module)
	}
	if cftMember.DeviationType != "" {
		columns = append(columns, "deviation_type = ?")
		args = append(args, cftMember.DeviationType)
	}
	if cftMember.Status != "" {
		columns = append(columns, "status = ?")
		args = append(args, cftMember.Status)
	}

	if len(columns) == 0 {
		return errors.ResponseBadRequestError("no fields provided for update")
	}

	columns = append(columns, "updated_by = ?")
	args = append(args, cftMember.UpdatedBy)
	args = append(args, cftMember.UUID)

	query := "UPDATE cft_members SET " + strings.Join(columns, ", ") + " WHERE uuid = ? AND deleted_at IS NULL"

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error("core>repo>cftMember: PartialUpdateCftMember failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		log.Error("core>repo>cftMember: PartialUpdateCftMember rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if affected == 0 {
		// MySQL reports 0 for identical values, so check the row exists.
		var exists int
		err = r.db.GetContext(ctx, &exists, "SELECT 1 FROM cft_members WHERE uuid = ? AND deleted_at IS NULL", cftMember.UUID)
		if err != nil {
			if stdErrors.Is(err, sql.ErrNoRows) {
				log.Error("core>repo>cftMember: PartialUpdateCftMember target not found", reqID)
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}
			log.Error("core>repo>cftMember: PartialUpdateCftMember existence check failed: "+err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>cftMember: PartialUpdateCftMember completed for uuid "+cftMember.UUID, reqID)
	return nil
}

func (r *CftMemberRepoImpl) GetCftMemberbyID(ctx context.Context, cftMemberID int) (entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: GetCftMemberbyID started for cft member id "+strconv.Itoa(cftMemberID), reqID)

	query := "SELECT " + cftMemberSelectColumns + " FROM cft_members WHERE cft_members.id=? AND cft_members.deleted_at IS NULL"

	cftMemberModel := model.CftMember{}
	cftMemberEntity := entity.CftMember{}

	err := r.db.GetContext(ctx, &cftMemberModel, query, cftMemberID)
	if err != nil {
		log.Error("core>repo>cftMember: GetCftMemberbyID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return cftMemberEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return cftMemberEntity, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberEntity = converter.CftMemberModelToCftMemberEntity(cftMemberModel)

	log.Info("core>repo>cftMember: GetCftMemberbyID completed for cft member id "+strconv.Itoa(cftMemberID), reqID)
	return cftMemberEntity, nil
}

func (r *CftMemberRepoImpl) ListCftMember(ctx context.Context, filter *filters.ListFilter) (int, []entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: ListCftMember started", reqID)

	queryStatement := "SELECT " + cftMemberSelectColumns + " FROM cft_members "

	modelmap := model.CftMemberModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND cft_members.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  cft_members.deleted_at IS NULL "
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

	cftMembersModel := []model.CftMember{}

	err = r.db.SelectContext(ctx, &cftMembersModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberEntities := []entity.CftMember{}

	for _, cftMemberModel := range cftMembersModel {
		cftMemberEntity := converter.CftMemberModelToCftMemberEntity(cftMemberModel)
		cftMemberEntities = append(cftMemberEntities, cftMemberEntity)
	}

	log.Info("core>repo>cftMember: ListCftMember completed", reqID)
	return count, cftMemberEntities, nil
}

func (r *CftMemberRepoImpl) GetCftMemberDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cftMember: GetCftMemberDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	cftMemberModel := model.CftMember{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&cftMemberModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cftMemberEntity := converter.CftMemberModelToCftMemberEntity(cftMemberModel)

	log.Info("core>repo>cftMember: GetCftMemberDetails completed", reqID)
	return &cftMemberEntity, nil
}
