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
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type ProductRepoImpl struct {
	db *sqlx.DB
}

func NewProductRepoImpl(db *sqlx.DB) (*ProductRepoImpl, error) {
	return &ProductRepoImpl{
		db: db,
	}, nil
}

func (r *ProductRepoImpl) CreateProduct(ctx context.Context, product entity.Product) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: CreateProduct started", reqID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	query := `INSERT INTO products (plant_id, bu_id, product_name, product_serial_no, part_no, product_description, status, batch_no, created_by_id)
		VALUES ((SELECT id FROM plants WHERE uuid = ?), (SELECT id FROM business_units WHERE uuid = ?), ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query, product.Plant.UUID, product.BuUUID, product.ProductName, product.ProductSerialNo, product.PartNo, product.ProductDescription, product.Status, product.BatchNo, product.CreatedByID)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("Product with name '%s' already exists", product.ProductName))
			}
			if mysqlErr.Number == 1048 {
				return 0, errors.ResponseBadRequestError("invalid plant or business unit")
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	productID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>product: CreateProduct completed & product id is "+strconv.Itoa(int(productID)), reqID)
	return int(productID), nil
}

func (r *ProductRepoImpl) PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: PartialUpdateProduct started for product id "+strconv.Itoa(product.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if product.BuUUID != "" {
		columns = append(columns, "bu_id=(SELECT id FROM business_units WHERE uuid=?)")
		args = append(args, product.BuUUID)
	}

	if product.BatchNo != nil {
		columns = append(columns, "batch_no=?")
		args = append(args, *product.BatchNo)
	}

	if product.PartNo != nil {
		columns = append(columns, "part_no=?")
		args = append(args, *product.PartNo)
	}

	if product.Plant.UUID != "" {
		columns = append(columns, "plant_id=(SELECT id FROM plants WHERE uuid=?)")
		args = append(args, product.Plant.UUID)
	}

	if product.ProductDescription != "" {
		columns = append(columns, "product_description=?")
		args = append(args, product.ProductDescription)
	}

	if product.ProductName != "" {
		columns = append(columns, "product_name=?")
		args = append(args, product.ProductName)
	}

	if product.ProductSerialNo != "" {
		columns = append(columns, "product_serial_no=?")
		args = append(args, product.ProductSerialNo)
	}

	if product.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, product.Status)
	}

	if product.CreatedByID > 0 {
		columns = append(columns, "created_by_id=?")
		args = append(args, product.CreatedByID)
	}

	args = append(args, product.UUID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE products SET " + columnStr + " WHERE uuid=? AND deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			if mysqlErr, ok := err.(*mysql.MySQLError); ok {
				if mysqlErr.Number == 1062 {
					return errors.ResponseBadRequestError(
						fmt.Sprintf("Product with name '%s' already exists", product.ProductName),
					)
				}
				if mysqlErr.Number == 1048 {
					return errors.ResponseBadRequestError("invalid plant or business unit")
				}
			}
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>product: PartialUpdateProduct completed for product id "+strconv.Itoa(product.ID), reqID)
	return nil
}

func (r *ProductRepoImpl) DeleteProduct(ctx context.Context, productID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: DeleteProduct started for product id "+productID, reqID)

	query := "UPDATE products SET deleted_at = ? WHERE uuid = ?"

	_, err := r.db.Exec(query, time.Now(), productID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>product: DeleteProduct completed for product id "+productID, reqID)
	return nil
}

func (r *ProductRepoImpl) GetProductbyID(ctx context.Context, productID string) (entity.Product, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: GetProductbyID started for product id "+productID, reqID)

	query := `
		SELECT
			products.*,
			COALESCE(plants.plant_name, '') AS plant_name,
			COALESCE(business_units.name, '') AS bu_name,
			COALESCE(plants.uuid, '') AS plant_uuid,
			COALESCE(business_units.uuid, '') AS bu_uuid,
			COALESCE(CONCAT_WS(' ', creator.first_name, creator.last_name), '') AS created_by_name
		FROM products
		LEFT JOIN plants ON plants.id = products.plant_id
		LEFT JOIN business_units ON business_units.id = products.bu_id
		LEFT JOIN users creator ON creator.id = products.created_by_id
		WHERE products.uuid = ? AND products.deleted_at IS NULL
	`

	productModel := model.Product{}

	err := r.db.GetContext(ctx, &productModel, query, productID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return entity.Product{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>product: GetProductbyID completed for product id "+productID, reqID)
	return converter.ProductModelToProductEntity(productModel), nil
}

func (r *ProductRepoImpl) ListProduct(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Product, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: ListProduct started", reqID)

	baseQuery := `
		FROM products
		LEFT JOIN plants ON plants.id = products.plant_id
		LEFT JOIN business_units ON business_units.id = products.bu_id
		LEFT JOIN users creator ON creator.id = products.created_by_id
	`

	modelmap := make(map[string]model.FieldStruct, len(model.ProductModelMap))

	for key, field := range model.ProductModelMap {
		if key != "CreatedByName" {
			field.FieldName = "products." + field.FieldName
		}

		modelmap[key] = field
	}
	var totalRecords int

	err := r.db.GetContext(ctx, &totalRecords, "SELECT COUNT(id) FROM products WHERE deleted_at IS NULL")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	conditions := []string{"products.deleted_at IS NULL"}

	for _, clause := range whereStr {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}

	whereString := " WHERE " + strings.Join(conditions, " AND ")

	var totalFilteredRecords int

	err = r.db.GetContext(ctx, &totalFilteredRecords, "SELECT COUNT(products.id) "+baseQuery+whereString, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	queryStatement := `
		SELECT
			products.*,
			COALESCE(plants.plant_name, '') AS plant_name,
			COALESCE(business_units.name, '') AS bu_name,
			COALESCE(plants.uuid, '') AS plant_uuid,
			COALESCE(business_units.uuid, '') AS bu_uuid,
			COALESCE(CONCAT_WS(' ', creator.first_name, creator.last_name), '') AS created_by_name
	` + baseQuery + whereString + filterPkg.CreateSortStr(filter.SortOption, modelmap)

	queryArgs := append([]interface{}{}, args...)

	if filter.Page != 0 || len(filter.Filters) > 0 || filter.SortOption != (filters.SortOption{}) {
		page := filter.Page
		if page < 1 {
			page = 1
		}

		queryStatement += " LIMIT ?,?"
		queryArgs = append(queryArgs, commonConstants.NO_OF_RECORDS_PER_PAGE*(page-1), commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	productsModel := []model.Product{}

	err = r.db.SelectContext(ctx, &productsModel, queryStatement, queryArgs...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	productEntities := make([]entity.Product, 0, len(productsModel))

	for _, productModel := range productsModel {
		productEntities = append(productEntities, converter.ProductModelToProductEntity(productModel))
	}

	log.Info("core>repo>product: ListProduct completed", reqID)
	return totalRecords, totalFilteredRecords, productEntities, nil
}

func (r *ProductRepoImpl) GetProductDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Product, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: GetProductDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	productModel := model.Product{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&productModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	productEntity := converter.ProductModelToProductEntity(productModel)

	log.Info("core>repo>product: GetProductDetails completed", reqID)
	return &productEntity, nil
}
