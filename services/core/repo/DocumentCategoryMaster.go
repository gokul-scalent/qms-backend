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
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type DocumentCategoryMasterRepoImpl struct {
	db *sqlx.DB
}

func NewDocumentCategoryMasterRepoImpl(db *sqlx.DB) (*DocumentCategoryMasterRepoImpl, error) {
	return &DocumentCategoryMasterRepoImpl{
		db: db,
	}, nil
}

func (r *DocumentCategoryMasterRepoImpl) CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>documentCategoryMaster: CreateDocumentCategoryMaster started", reqID)

	query := "INSERT INTO document_category_master (uuid, level, category_name, status) VALUES(?, ?, ?, ?)"

	result, err := r.db.Exec(query, documentCategoryMaster.UUID, documentCategoryMaster.Level, documentCategoryMaster.CategoryName, documentCategoryMaster.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("Document category with name '%s' already exists", documentCategoryMaster.CategoryName),
				)
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	documentCategoryMasterID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>documentCategoryMaster: CreateDocumentCategoryMaster completed & document category master id is "+strconv.Itoa(int(documentCategoryMasterID)), reqID)
	return int(documentCategoryMasterID), nil
}

func (r *DocumentCategoryMasterRepoImpl) PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>documentCategoryMaster:  PartialUpdateDocumentCategoryMaster started for document category master id "+strconv.Itoa(documentCategoryMaster.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if documentCategoryMaster.CategoryName != "" {
		columns = append(columns, "category_name=?")
		args = append(args, documentCategoryMaster.CategoryName)
	}

	if documentCategoryMaster.Level != "" {
		columns = append(columns, "level=?")
		args = append(args, documentCategoryMaster.Level)
	}

	if documentCategoryMaster.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, documentCategoryMaster.Status)
	}

	if documentCategoryMaster.UUID != "" {
		columns = append(columns, "uuid=?")
		args = append(args, documentCategoryMaster.UUID)
	}

	args = append(args, documentCategoryMaster.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE document_category_master SET " + columnStr + " WHERE  id=?  AND document_category_master.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>documentCategoryMaster: PartialUpdateDocumentCategoryMaster completed for document category master id "+strconv.Itoa(documentCategoryMaster.ID), reqID)
	return nil
}

func (r *DocumentCategoryMasterRepoImpl) DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>documentCategoryMaster: DeleteDocumentCategoryMaster started for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)

	query := "UPDATE document_category_master SET deleted_at = ? WHERE id = ?"

	_, err := r.db.Exec(query, time.Now(), documentCategoryMasterID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>documentCategoryMaster: DeleteDocumentCategoryMaster completed for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)
	return nil
}

func (r *DocumentCategoryMasterRepoImpl) GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID int) (entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>documentCategoryMaster: GetDocumentCategoryMasterbyID started for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)

	query := "SELECT * FROM document_category_master WHERE document_category_master.id=? AND document_category_master.deleted_at IS NULL"

	documentCategoryMasterModel := model.DocumentCategoryMaster{}
	documentCategoryMasterEntity := entity.DocumentCategoryMaster{}

	err := r.db.Get(&documentCategoryMasterModel, query, documentCategoryMasterID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return documentCategoryMasterEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	documentCategoryMasterEntity = converter.DocumentCategoryMasterModelToDocumentCategoryMasterEntity(documentCategoryMasterModel)

	log.Info("core>repo>documentCategoryMaster: GetDocumentCategoryMasterbyID completed for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)
	return documentCategoryMasterEntity, nil
}

func (r *DocumentCategoryMasterRepoImpl) ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>documentCategoryMaster: ListDocumentCategoryMaster started", reqID)

	queryStatement := "SELECT * FROM document_category_master "

	modelmap := model.DocumentCategoryMasterModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND document_category_master.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  document_category_master.deleted_at IS NULL "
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

	documentCategoryMastersModel := []model.DocumentCategoryMaster{}

	err = r.db.Select(&documentCategoryMastersModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	documentCategoryMasterEntities := []entity.DocumentCategoryMaster{}

	for _, documentCategoryMasterModel := range documentCategoryMastersModel {
		documentCategoryMasterEntity := converter.DocumentCategoryMasterModelToDocumentCategoryMasterEntity(documentCategoryMasterModel)
		documentCategoryMasterEntities = append(documentCategoryMasterEntities, documentCategoryMasterEntity)
	}

	log.Info("core>repo>documentCategoryMaster: ListDocumentCategoryMaster completed", reqID)
	return count, documentCategoryMasterEntities, nil
}

func (r *DocumentCategoryMasterRepoImpl) GetDocumentCategoryMasterDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>documentCategoryMaster: GetDocumentCategoryMasterDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	documentCategoryMasterModel := model.DocumentCategoryMaster{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&documentCategoryMasterModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	documentCategoryMasterEntity := converter.DocumentCategoryMasterModelToDocumentCategoryMasterEntity(documentCategoryMasterModel)

	log.Info("core>repo>documentCategoryMaster: GetDocumentCategoryMasterDetails completed", reqID)
	return &documentCategoryMasterEntity, nil
}
