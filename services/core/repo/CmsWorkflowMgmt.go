package repo

import (
	"context"
	"database/sql"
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

type CmsWorkflowMgmtRepoImpl struct {
	db *sqlx.DB
}

func NewCmsWorkflowMgmtRepoImpl(db *sqlx.DB) (*CmsWorkflowMgmtRepoImpl, error) {
	return &CmsWorkflowMgmtRepoImpl{
		db: db,
	}, nil
}

func (r *CmsWorkflowMgmtRepoImpl) CreateCmsWorkflowMgmt(ctx context.Context, cmsWorkflowMgmt entity.CmsWorkflowMgmt) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: CreateCmsWorkflowMgmt started", reqID)

	// Resolve the internal IDs from the UUIDs received in the request.
	// A subquery yields NULL when no active row matches.
	idsQuery := "SELECT " +
		"(SELECT id FROM business_units WHERE uuid = ? AND deleted_at IS NULL) AS bu_id, " +
		"(SELECT id FROM roles WHERE uuid = ? AND deleted_at IS NULL) AS role_id, " +
		"(SELECT id FROM users WHERE uuid = ? AND deleted_at IS NULL) AS user_id"

	var ids struct {
		BuID   sql.NullInt64 `db:"bu_id"`
		RoleID sql.NullInt64 `db:"role_id"`
		UserID sql.NullInt64 `db:"user_id"`
	}
	err := r.db.GetContext(ctx, &ids, idsQuery, cmsWorkflowMgmt.Bu.UUID, cmsWorkflowMgmt.Role.UUID, cmsWorkflowMgmt.User.UUID)
	if err != nil {
		log.Error("core>repo>cmsWorkflowMgmt: CreateCmsWorkflowMgmt id lookup failed: "+err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if !ids.BuID.Valid {
		return 0, errors.ResponseBadRequestError("business unit not found")
	}
	if !ids.RoleID.Valid {
		return 0, errors.ResponseBadRequestError("role not found")
	}
	if !ids.UserID.Valid {
		return 0, errors.ResponseBadRequestError("user not found")
	}

	query := "INSERT INTO cms_workflow_mgmt (uuid, bu_id, role_id, user_id, status,module, created_by, updated_by) VALUES(?, ?, ?, ?, ?,?, ?, ?)"

	result, err := r.db.ExecContext(ctx, query, cmsWorkflowMgmt.UUID, ids.BuID.Int64, ids.RoleID.Int64, ids.UserID.Int64, cmsWorkflowMgmt.Status, cmsWorkflowMgmt.ModuleName, cmsWorkflowMgmt.CreatedBy, cmsWorkflowMgmt.UpdatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cmsWorkflowMgmtID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>cmsWorkflowMgmt: CreateCmsWorkflowMgmt completed & cms workflow mgmt id is "+strconv.Itoa(int(cmsWorkflowMgmtID)), reqID)
	return int(cmsWorkflowMgmtID), nil
}

func (r *CmsWorkflowMgmtRepoImpl) PartialUpdateCmsWorkflowMgmt(ctx context.Context, cmsWorkflowMgmt entity.CmsWorkflowMgmt) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: PartialUpdateCmsWorkflowMgmt started", reqID)

	// Resolve internal IDs from the UUIDs received in the request.
	idsQuery := "SELECT " +
		"(SELECT id FROM business_units WHERE uuid = ? AND deleted_at IS NULL) AS bu_id, " +
		"(SELECT id FROM roles WHERE uuid = ? AND deleted_at IS NULL) AS role_id, " +
		"(SELECT id FROM users WHERE uuid = ? AND deleted_at IS NULL) AS user_id"

	var ids struct {
		BuID   sql.NullInt64 `db:"bu_id"`
		RoleID sql.NullInt64 `db:"role_id"`
		UserID sql.NullInt64 `db:"user_id"`
	}

	err := r.db.GetContext(ctx, &ids, idsQuery,
		cmsWorkflowMgmt.Bu.UUID,
		cmsWorkflowMgmt.Role.UUID,
		cmsWorkflowMgmt.User.UUID,
	)
	if err != nil {
		log.Error("core>repo>cmsWorkflowMgmt: ID lookup failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	columns := []string{}
	args := []interface{}{}

	if cmsWorkflowMgmt.Bu.UUID != "" {
		if !ids.BuID.Valid {
			return errors.ResponseBadRequestError("business unit not found")
		}
		columns = append(columns, "bu_id=?")
		args = append(args, ids.BuID.Int64)
	}

	if cmsWorkflowMgmt.Role.UUID != "" {
		if !ids.RoleID.Valid {
			return errors.ResponseBadRequestError("role not found")
		}
		columns = append(columns, "role_id=?")
		args = append(args, ids.RoleID.Int64)
	}

	if cmsWorkflowMgmt.User.UUID != "" {
		if !ids.UserID.Valid {
			return errors.ResponseBadRequestError("user not found")
		}
		columns = append(columns, "user_id=?")
		args = append(args, ids.UserID.Int64)
	}

	if cmsWorkflowMgmt.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, cmsWorkflowMgmt.Status)
	}

	if cmsWorkflowMgmt.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, cmsWorkflowMgmt.UpdatedBy)
	}

	if len(columns) == 0 {
		return errors.ResponseBadRequestError("no fields provided for update")
	}

	args = append(args, cmsWorkflowMgmt.UUID)

	query := "UPDATE cms_workflow_mgmt SET " +
		strings.Join(columns, ", ") +
		" WHERE uuid = ? AND deleted_at IS NULL"

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error("core>repo>cmsWorkflowMgmt: update failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if rowsAffected == 0 {
		return errors.ResponseBadRequestError("cms workflow management record not found or no changes made")
	}

	log.Info("core>repo>cmsWorkflowMgmt: PartialUpdateCmsWorkflowMgmt completed successfully", reqID)
	return nil
}

func (r *CmsWorkflowMgmtRepoImpl) GetCmsWorkflowMgmtbyUUID(ctx context.Context, uuid string) (entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: GetCmsWorkflowMgmtbyUUID started", reqID)

	query := `
		SELECT
			cms_workflow_mgmt.*,
			business_units.name AS bu_name,
			CONCAT_WS(' ', users.first_name, users.last_name) AS user_name,
			roles.name AS role_name
		FROM cms_workflow_mgmt
		LEFT JOIN business_units
			ON business_units.id = cms_workflow_mgmt.bu_id
			AND business_units.deleted_at IS NULL
		LEFT JOIN users
			ON users.id = cms_workflow_mgmt.user_id
		LEFT JOIN roles
			ON roles.id = cms_workflow_mgmt.role_id
			AND roles.deleted_at IS NULL
		WHERE cms_workflow_mgmt.uuid = ?
			AND cms_workflow_mgmt.deleted_at IS NULL
	`

	var result struct {
		model.CmsWorkflowMgmt
		BuName   sql.NullString `db:"bu_name"`
		UserName sql.NullString `db:"user_name"`
		RoleName sql.NullString `db:"role_name"`
	}

	err := r.db.GetContext(ctx, &result, query, uuid)
	if err != nil {
		log.Error(err.Error(), reqID)

		if err == sql.ErrNoRows {
			return entity.CmsWorkflowMgmt{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}

		return entity.CmsWorkflowMgmt{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cmsWorkflowMgmtEntity := entity.CmsWorkflowMgmt{
		ID:        result.CmsWorkflowMgmt.ID,
		UUID:      result.CmsWorkflowMgmt.UUID.String,
		Bu:        entity.BusinessUnit{Name: result.BuName.String},
		Role:      entity.Role{Name: result.RoleName.String},
		User:      entity.User{FullName: result.UserName.String},
		Status:    result.CmsWorkflowMgmt.Status,
		CreatedBy: int(result.CmsWorkflowMgmt.CreatedBy.Int64),
		UpdatedBy: int(result.CmsWorkflowMgmt.UpdatedBy.Int64),
		CreatedAt: result.CmsWorkflowMgmt.CreatedAt,
		UpdatedAt: result.CmsWorkflowMgmt.UpdatedAt.Time,
	}

	log.Info("core>repo>cmsWorkflowMgmt: GetCmsWorkflowMgmtbyUUID completed", reqID)

	return cmsWorkflowMgmtEntity, nil
}

func (r *CmsWorkflowMgmtRepoImpl) ListCmsWorkflowMgmt(ctx context.Context, filter *filters.ListFilter, module string) (int, []entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: ListCmsWorkflowMgmt started for module "+module, reqID)

	if strings.TrimSpace(module) == "" {
		return 0, nil, errors.ResponseBadRequestError("module is required")
	}

	queryStatement := `
		SELECT
			cms_workflow_mgmt.*,
			business_units.name AS bu_name,
			CONCAT_WS(' ', users.first_name, users.last_name) AS user_name,
			roles.name AS role_name
		FROM cms_workflow_mgmt
		LEFT JOIN business_units
			ON business_units.id = cms_workflow_mgmt.bu_id
			AND business_units.deleted_at IS NULL
		LEFT JOIN users
			ON users.id = cms_workflow_mgmt.user_id
		LEFT JOIN roles
			ON roles.id = cms_workflow_mgmt.role_id
			AND roles.deleted_at IS NULL
	`

	modelmap := model.CmsWorkflowMgmtModelMap

	whereStr, filterArgs := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	whereConditions := []string{
		"cms_workflow_mgmt.module = ?",
		"cms_workflow_mgmt.deleted_at IS NULL",
	}

	args := []interface{}{module}

	if len(whereStr) > 0 {
		whereConditions = append(whereConditions, whereStr...)
		args = append(args, filterArgs...)
	}

	queryStatement += " WHERE " + strings.Join(whereConditions, " AND ")

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)
	queryStatement += sortStr

	// Get total records.
	totalRecordQueryStatement := "SELECT COUNT(*) FROM (" + queryStatement + ") AS result"

	var count int
	err := r.db.GetContext(ctx, &count, totalRecordQueryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// Apply pagination.
	if filter.Page <= 0 {
		filter.Page = 1
	}

	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)

	limitQueryStmt := queryStatement + " LIMIT ?,?"

	paginationArgs := append([]interface{}{}, args...)
	paginationArgs = append(paginationArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

	var results []struct {
		model.CmsWorkflowMgmt
		BuName   sql.NullString `db:"bu_name"`
		UserName sql.NullString `db:"user_name"`
		RoleName sql.NullString `db:"role_name"`
	}

	err = r.db.SelectContext(ctx, &results, limitQueryStmt, paginationArgs...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cmsWorkflowMgmtEntities := make([]entity.CmsWorkflowMgmt, 0, len(results))

	for _, result := range results {
		cmsWorkflowMgmtEntity := entity.CmsWorkflowMgmt{
			ID:        result.CmsWorkflowMgmt.ID,
			UUID:      result.CmsWorkflowMgmt.UUID.String,
			Bu:        entity.BusinessUnit{Name: result.BuName.String},
			Role:      entity.Role{Name: result.RoleName.String},
			User:      entity.User{FullName: result.UserName.String},
			Status:    result.CmsWorkflowMgmt.Status,
			CreatedBy: int(result.CmsWorkflowMgmt.CreatedBy.Int64),
			UpdatedBy: int(result.CmsWorkflowMgmt.UpdatedBy.Int64),
			CreatedAt: result.CmsWorkflowMgmt.CreatedAt,
			UpdatedAt: result.CmsWorkflowMgmt.UpdatedAt.Time,
		}

		cmsWorkflowMgmtEntities = append(cmsWorkflowMgmtEntities, cmsWorkflowMgmtEntity)
	}

	log.Info("core>repo>cmsWorkflowMgmt: ListCmsWorkflowMgmt completed for module "+module, reqID)
	return count, cmsWorkflowMgmtEntities, nil
}

func (r *CmsWorkflowMgmtRepoImpl) GetCmsWorkflowMgmtDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: GetCmsWorkflowMgmtDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	cmsWorkflowMgmtModel := model.CmsWorkflowMgmt{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&cmsWorkflowMgmtModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cmsWorkflowMgmtEntity := converter.CmsWorkflowMgmtModelToCmsWorkflowMgmtEntity(cmsWorkflowMgmtModel)

	log.Info("core>repo>cmsWorkflowMgmt: GetCmsWorkflowMgmtDetails completed", reqID)
	return &cmsWorkflowMgmtEntity, nil
}
