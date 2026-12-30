package repo

import (
	"context"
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
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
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
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: CreatePpapLevelDocument started", reqID)

	query := ` INSERT INTO ppap_level_documents (document_name, level, is_mandatory, status) VALUES (?, ?, ?, ?) `

	result, err := r.readDB.ExecContext(ctx, query, ppapLevelDocument.DocumentName, ppapLevelDocument.Level, ppapLevelDocument.IsMandatory, ppapLevelDocument.Status)
	if err != nil {
		log.Error(err.Error(), reqID)

		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError("A PPAP level document with this name and level already exists")
			}
		}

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
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: PartialUpdatePpapLevelDocument started for uuid "+ppapLevelDocument.UUID, reqID)

	columns := []string{}
	args := []interface{}{}

	if ppapLevelDocument.DocumentName != "" {
		columns = append(columns, "document_name=?")
		args = append(args, ppapLevelDocument.DocumentName)
	}

	if ppapLevelDocument.Level != "" {
		columns = append(columns, "level=?")
		args = append(args, ppapLevelDocument.Level)
	}

	if ppapLevelDocument.IsMandatorySet {
		columns = append(columns, "is_mandatory=?")
		args = append(args, ppapLevelDocument.IsMandatory)
	}

	if ppapLevelDocument.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, ppapLevelDocument.Status)
	}

	if len(columns) == 0 {
		return errors.ResponseBadRequestError("No fields provided for update")
	}

	args = append(args, ppapLevelDocument.UUID)

	query := "UPDATE ppap_level_documents SET " + strings.Join(columns, ", ") + " WHERE uuid=? AND deleted_at IS NULL"

	result, err := r.readDB.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)

		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return errors.ResponseBadRequestError("A PPAP level document with this name and level already exists")
			}
		}

		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if rowsAffected == 0 {
		var exists bool

		checkQuery := ` SELECT EXISTS( SELECT 1 FROM ppap_level_documents WHERE uuid=? AND deleted_at IS NULL ) `

		err := r.readDB.GetContext(ctx, &exists, checkQuery, ppapLevelDocument.UUID)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}

		if !exists {
			return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
	}

	log.Info("core>repo>ppapLevelDocument: PartialUpdatePpapLevelDocument completed for uuid "+ppapLevelDocument.UUID, reqID)
	return nil
}

func (r *PpapLevelDocumentRepoImpl) UpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: UpdatePpapLevelDocument started for uuid "+ppapLevelDocument.UUID, reqID)

	query := `
		UPDATE ppap_level_documents
		SET document_name=?, level=?, is_mandatory=?, status=?
		WHERE uuid=? AND deleted_at IS NULL
	`

	result, err := r.readDB.ExecContext(
		ctx,
		query,
		ppapLevelDocument.DocumentName,
		ppapLevelDocument.Level,
		ppapLevelDocument.IsMandatory,
		ppapLevelDocument.Status,
		ppapLevelDocument.UUID,
	)

	if err != nil {
		log.Error(err.Error(), reqID)

		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return errors.ResponseBadRequestError("A PPAP level document with this name and level already exists")
			}
		}

		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if rowsAffected == 0 {
		var exists bool

		checkQuery := `
			SELECT EXISTS(
				SELECT 1
				FROM ppap_level_documents
				WHERE uuid=? AND deleted_at IS NULL
			)
		`

		err := r.readDB.GetContext(ctx, &exists, checkQuery, ppapLevelDocument.UUID)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}

		if !exists {
			return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
	}

	log.Info("core>repo>ppapLevelDocument: UpdatePpapLevelDocument completed for uuid "+ppapLevelDocument.UUID, reqID)
	return nil
}

func (r *PpapLevelDocumentRepoImpl) DeletePpapLevelDocument(ctx context.Context, ppapLevelDocumentID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: DeletePpapLevelDocument started for uuid "+ppapLevelDocumentID, reqID)

	query := "UPDATE ppap_level_documents SET deleted_at=? WHERE uuid=? AND deleted_at IS NULL"

	_, err := r.readDB.ExecContext(ctx, query, time.Now(), ppapLevelDocumentID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>ppapLevelDocument: DeletePpapLevelDocument completed for uuid "+ppapLevelDocumentID, reqID)
	return nil
}

func (r *PpapLevelDocumentRepoImpl) GetPpapLevelDocumentbyID(ctx context.Context, ppapLevelDocumentID string) (entity.PpapLevelDocument, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentbyID started for uuid "+ppapLevelDocumentID, reqID)

	query := "SELECT * FROM ppap_level_documents WHERE uuid=? AND deleted_at IS NULL"

	ppapLevelDocumentModel := model.PpapLevelDocument{}

	err := r.readDB.GetContext(ctx, &ppapLevelDocumentModel, query, ppapLevelDocumentID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return entity.PpapLevelDocument{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	ppapLevelDocumentEntity := converter.PpapLevelDocumentModelToPpapLevelDocumentEntity(ppapLevelDocumentModel)

	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentbyID completed for uuid "+ppapLevelDocumentID, reqID)
	return ppapLevelDocumentEntity, nil
}

func (r *PpapLevelDocumentRepoImpl) ListPpapLevelDocument(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.PpapLevelDocument, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: ListPpapLevelDocument started", reqID)

	baseQuery := " FROM ppap_level_documents "

	modelmap := model.PpapLevelDocumentModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	conditions := []string{"ppap_level_documents.deleted_at IS NULL"}

	for _, clause := range whereStr {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}

	whereString := " WHERE " + strings.Join(conditions, " AND ")

	var totalRecords int

	err := r.readDB.GetContext(
		ctx,
		&totalRecords,
		"SELECT COUNT(id) FROM ppap_level_documents WHERE deleted_at IS NULL",
	)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	var totalFilteredRecords int

	err = r.readDB.GetContext(
		ctx,
		&totalFilteredRecords,
		"SELECT COUNT(ppap_level_documents.id)"+baseQuery+whereString,
		args...,
	)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	queryStatement := "SELECT ppap_level_documents.*" + baseQuery + whereString +
		filterPkg.CreateSortStr(filter.SortOption, modelmap)

	queryArgs := append([]interface{}{}, args...)

	if filter.Page != 0 || len(filter.Filters) > 0 || filter.SortOption != (filters.SortOption{}) {
		page := filter.Page
		if page < 1 {
			page = 1
		}

		queryStatement += " LIMIT ?,?"
		queryArgs = append(
			queryArgs,
			commonConstants.NO_OF_RECORDS_PER_PAGE*(page-1),
			commonConstants.NO_OF_RECORDS_PER_PAGE,
		)
	}

	ppapLevelDocumentsModel := []model.PpapLevelDocument{}

	err = r.readDB.SelectContext(ctx, &ppapLevelDocumentsModel, queryStatement, queryArgs...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapLevelDocumentEntities := make([]entity.PpapLevelDocument, 0, len(ppapLevelDocumentsModel))

	for _, ppapLevelDocumentModel := range ppapLevelDocumentsModel {
		ppapLevelDocumentEntity := converter.PpapLevelDocumentModelToPpapLevelDocumentEntity(ppapLevelDocumentModel)
		ppapLevelDocumentEntities = append(ppapLevelDocumentEntities, ppapLevelDocumentEntity)
	}

	log.Info("core>repo>ppapLevelDocument: ListPpapLevelDocument completed", reqID)
	return totalRecords, totalFilteredRecords, ppapLevelDocumentEntities, nil
}

func (r *PpapLevelDocumentRepoImpl) GetPpapLevelDocumentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.PpapLevelDocument, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	ppapLevelDocumentModel := model.PpapLevelDocument{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr

	err := r.readDB.GetContext(ctx, &ppapLevelDocumentModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	ppapLevelDocumentEntity := converter.PpapLevelDocumentModelToPpapLevelDocumentEntity(ppapLevelDocumentModel)

	log.Info("core>repo>ppapLevelDocument: GetPpapLevelDocumentDetails completed", reqID)
	return &ppapLevelDocumentEntity, nil
}
