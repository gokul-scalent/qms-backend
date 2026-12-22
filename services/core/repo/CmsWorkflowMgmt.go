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
	err := r.db.GetContext(ctx, &ids, idsQuery, cmsWorkflowMgmt.BuUUID, cmsWorkflowMgmt.Role.UUID, cmsWorkflowMgmt.User.UUID)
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
	log.Info("core>repo>cmsWorkflowMgmt:  PartialUpdateCmsWorkflowMgmt started for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmt.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	// if cmsWorkflowMgmt.BuID != 0 {
	// 	columns = append(columns, "bu_id=?")
	// 	args = append(args, cmsWorkflowMgmt.BuID)
	// }

	if cmsWorkflowMgmt.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, cmsWorkflowMgmt.CreatedBy)
	}

	if cmsWorkflowMgmt.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, cmsWorkflowMgmt.Status)
	}

	if cmsWorkflowMgmt.UUID != "" {
		columns = append(columns, "uuid=?")
		args = append(args, cmsWorkflowMgmt.UUID)
	}

	if cmsWorkflowMgmt.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, cmsWorkflowMgmt.UpdatedBy)
	}

	args = append(args, cmsWorkflowMgmt.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE cms_workflow_mgmt SET " + columnStr + " WHERE  id=?  "

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>cmsWorkflowMgmt: PartialUpdateCmsWorkflowMgmt completed for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmt.ID), reqID)
	return nil
}

func (r *CmsWorkflowMgmtRepoImpl) GetCmsWorkflowMgmtbyID(ctx context.Context, cmsWorkflowMgmtID int) (entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: GetCmsWorkflowMgmtbyID started for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmtID), reqID)

	query := "SELECT * FROM cms_workflow_mgmt WHERE cms_workflow_mgmt.id=? "

	cmsWorkflowMgmtModel := model.CmsWorkflowMgmt{}
	cmsWorkflowMgmtEntity := entity.CmsWorkflowMgmt{}

	err := r.db.Get(&cmsWorkflowMgmtModel, query, cmsWorkflowMgmtID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return cmsWorkflowMgmtEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	cmsWorkflowMgmtEntity = converter.CmsWorkflowMgmtModelToCmsWorkflowMgmtEntity(cmsWorkflowMgmtModel)

	log.Info("core>repo>cmsWorkflowMgmt: GetCmsWorkflowMgmtbyID completed for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmtID), reqID)
	return cmsWorkflowMgmtEntity, nil
}

func (r *CmsWorkflowMgmtRepoImpl) ListCmsWorkflowMgmt(ctx context.Context, filter *filters.ListFilter) (int, []entity.CmsWorkflowMgmt, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>cmsWorkflowMgmt: ListCmsWorkflowMgmt started", reqID)

	queryStatement := "SELECT * FROM cms_workflow_mgmt "

	modelmap := model.CmsWorkflowMgmtModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND cms_workflow_mgmt.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  cms_workflow_mgmt.deleted_at IS NULL "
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

	cmsWorkflowMgmtsModel := []model.CmsWorkflowMgmt{}

	err = r.db.Select(&cmsWorkflowMgmtsModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	cmsWorkflowMgmtEntities := []entity.CmsWorkflowMgmt{}

	for _, cmsWorkflowMgmtModel := range cmsWorkflowMgmtsModel {
		cmsWorkflowMgmtEntity := converter.CmsWorkflowMgmtModelToCmsWorkflowMgmtEntity(cmsWorkflowMgmtModel)
		cmsWorkflowMgmtEntities = append(cmsWorkflowMgmtEntities, cmsWorkflowMgmtEntity)
	}

	log.Info("core>repo>cmsWorkflowMgmt: ListCmsWorkflowMgmt completed", reqID)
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
