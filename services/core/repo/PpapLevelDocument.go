package repo

import (
	"context"
	"strconv"
	"strings"
	"time"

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

type PpapLevelDocumentRepoImpl struct {
	readDB *sqlx.DB
}

func NewPpapLevelDocumentRepoImpl(readDB *sqlx.DB) (*PpapLevelDocumentRepoImpl, error) {
	return &PpapLevelDocumentRepoImpl{
		readDB: readDB,
	}, nil
}

func (r *PpapLevelDocumentRepoImpl) CreatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: CreatePpapLevelDocument started", reqID)

	query := "INSERT INTO ppap_level_documents (uuid, document_name, level, is_mandatory, status) VALUES(?, ?, ?, ?, ?)"

	result, err := r.readDB.Exec(query, ppapLevelDocument.UUID, ppapLevelDocument.DocumentName, ppapLevelDocument.Level, ppapLevelDocument.IsMandatory, ppapLevelDocument.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapLevelDocumentID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>ppapLevelDocument: CreatePpapLevelDocument completed & ppap level document id is "+strconv.Itoa(int(ppapLevelDocumentID)), reqID)
	return int(ppapLevelDocumentID), nil
}

func (r *PpapLevelDocumentRepoImpl) PartialUpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument:  PartialUpdatePpapLevelDocument started for ppap level document id "+strconv.Itoa(ppapLevelDocument.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if ppapLevelDocument.DocumentName != "" {
		columns = append(columns, "document_name=?")
		args = append(args, ppapLevelDocument.DocumentName)
	}

	if ppapLevelDocument.IsMandatory != "" {
		columns = append(columns, "is_mandatory=?")
		args = append(args, ppapLevelDocument.IsMandatory)
	}

	if ppapLevelDocument.Level != "" {
		columns = append(columns, "level=?")
		args = append(args, ppapLevelDocument.Level)
	}

	if ppapLevelDocument.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, ppapLevelDocument.Status)
	}

	args = append(args, ppapLevelDocument.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE ppap_level_documents SET " + columnStr + " WHERE  id=?  AND ppap_level_documents.deleted_at IS NULL"

		_, err := r.readDB.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>ppapLevelDocument: PartialUpdatePpapLevelDocument completed for ppap level document id "+strconv.Itoa(ppapLevelDocument.ID), reqID)
	return nil
}

func (r *PpapLevelDocumentRepoImpl) UpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: UpdatePpapLevelDocument started for ppap level document id "+strconv.Itoa(ppapLevelDocument.ID), reqID)

	query := "UPDATE ppap_level_documents SET uuid=?, document_name=?, level=?, is_mandatory=?, status=? WHERE id=?  	AND deleted_at IS NULL"

	_, err := r.readDB.Exec(query, ppapLevelDocument.UUID, ppapLevelDocument.DocumentName, ppapLevelDocument.Level, ppapLevelDocument.IsMandatory, ppapLevelDocument.Status, ppapLevelDocument.ID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>ppapLevelDocument: UpdatePpapLevelDocument completed for ppap level document id "+strconv.Itoa(ppapLevelDocument.ID), reqID)
	return nil
}

func (r *PpapLevelDocumentRepoImpl) DeletePpapLevelDocument(ctx context.Context, ppapLevelDocumentID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: DeletePpapLevelDocument started for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)

	query := "UPDATE ppap_level_documents SET deleted_at = ? WHERE id = ?"

	_, err := r.readDB.Exec(query, time.Now(), ppapLevelDocumentID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>ppapLevelDocument: DeletePpapLevelDocument completed for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)
	return nil
}

func (r *PpapLevelDocumentRepoImpl) GetPpapLevelDocumentbyID(ctx context.Context, ppapLevelDocumentID int) (entity.PpapLevelDocument, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentbyID started for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)

	query := "SELECT * FROM ppap_level_documents WHERE ppap_level_documents.id=? AND ppap_level_documents.deleted_at IS NULL"

	ppapLevelDocumentModel := model.PpapLevelDocument{}
	ppapLevelDocumentEntity := entity.PpapLevelDocument{}

	err := r.readDB.Get(&ppapLevelDocumentModel, query, ppapLevelDocumentID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return ppapLevelDocumentEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	ppapLevelDocumentEntity = converter.PpapLevelDocumentModelToPpapLevelDocumentEntity(ppapLevelDocumentModel)

	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentbyID completed for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)
	return ppapLevelDocumentEntity, nil
}

func (r *PpapLevelDocumentRepoImpl) ListPpapLevelDocument(ctx context.Context, filter *filters.ListFilter) (int, []entity.PpapLevelDocument, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: ListPpapLevelDocument started", reqID)

	queryStatement := "SELECT * FROM ppap_level_documents "

	modelmap := model.PpapLevelDocumentModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND ppap_level_documents.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  ppap_level_documents.deleted_at IS NULL "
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
	err := r.readDB.Get(&count, totalRecordQueryStatement, args...)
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

	ppapLevelDocumentsModel := []model.PpapLevelDocument{}

	err = r.readDB.Select(&ppapLevelDocumentsModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapLevelDocumentEntities := []entity.PpapLevelDocument{}

	for _, ppapLevelDocumentModel := range ppapLevelDocumentsModel {
		ppapLevelDocumentEntity := converter.PpapLevelDocumentModelToPpapLevelDocumentEntity(ppapLevelDocumentModel)
		ppapLevelDocumentEntities = append(ppapLevelDocumentEntities, ppapLevelDocumentEntity)
	}

	log.Info("core>repo>ppapLevelDocument: ListPpapLevelDocument completed", reqID)
	return count, ppapLevelDocumentEntities, nil
}

func (r *PpapLevelDocumentRepoImpl) GetPpapLevelDocumentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.PpapLevelDocument, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	ppapLevelDocumentModel := model.PpapLevelDocument{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.readDB.Get(&ppapLevelDocumentModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapLevelDocumentEntity := converter.PpapLevelDocumentModelToPpapLevelDocumentEntity(ppapLevelDocumentModel)

	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentDetails completed", reqID)
	return &ppapLevelDocumentEntity, nil
}
