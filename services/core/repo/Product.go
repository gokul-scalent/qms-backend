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

	query := "INSERT INTO products (uuid, plant_id, bu_id, product_name, product_serial_no, part_no, product_description, status, batch_no) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, product.UUID, product.Plant.ID, product.BuID, product.ProductName, product.ProductSerialNo, product.PartNo, product.ProductDescription, product.Status, product.BatchNo)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("Product with name '%s' already exists", product.ProductName),
				)
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	productID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>product: CreateProduct completed & product id is "+strconv.Itoa(int(productID)), reqID)
	return int(productID), nil
}

func (r *ProductRepoImpl) PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product:  PartialUpdateProduct started for product id "+strconv.Itoa(product.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if product.BatchNo != "" {
		columns = append(columns, "batch_no=?")
		args = append(args, product.BatchNo)
	}

	if product.BuID != 0 {
		columns = append(columns, "bu_id=?")
		args = append(args, product.BuID)
	}

	if product.PartNo != "" {
		columns = append(columns, "part_no=?")
		args = append(args, product.PartNo)
	}

	if product.Plant.ID != 0 {
		columns = append(columns, "plant_id=?")
		args = append(args, product.Plant.ID)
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

	args = append(args, product.UUID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE products SET " + columnStr + " WHERE  uuid=?  AND products.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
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
        plants.plant_name AS plant_name,
        business_units.name AS bu_name
    		FROM products
    	LEFT JOIN plants ON plants.id = products.plant_id
    	LEFT JOIN business_units ON business_units.id = products.bu_id
    	WHERE products.uuid = ?
    	  AND products.deleted_at IS NULL
	`

	productModel := model.Product{}
	productEntity := entity.Product{}

	err := r.db.Get(&productModel, query, productID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return productEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	productEntity = converter.ProductModelToProductEntity(productModel)

	log.Info("core>repo>product: GetProductbyID completed for product id "+productID, reqID)
	return productEntity, nil
}

func (r *ProductRepoImpl) ListProduct(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Product, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>product: ListProduct started", reqID)

	baseQuery := `
		FROM products
		LEFT JOIN plants ON plants.id = products.plant_id
		LEFT JOIN business_units ON business_units.id = products.bu_id
	`

	modelmap := make(map[string]model.FieldStruct, len(model.ProductModelMap))

	for key, field := range model.ProductModelMap {
		field.FieldName = "products." + field.FieldName
		modelmap[key] = field
	}

	var totalRecords int

	totalRecordQuery := `
		SELECT COUNT(products.id)
		FROM products
		WHERE products.deleted_at IS NULL
	`

	err := r.db.GetContext(ctx, &totalRecords, totalRecordQuery)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	conditions := []string{
		"products.deleted_at IS NULL",
	}

	for _, clause := range whereStr {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}

	whereString := " WHERE " + strings.Join(conditions, " AND ")

	filteredCountQuery := "SELECT COUNT(products.id) " + baseQuery + whereString

	var totalFilteredRecords int

	err = r.db.GetContext(ctx, &totalFilteredRecords, filteredCountQuery, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)

	emptySortOption := filters.SortOption{}

	queryStatement := `
		SELECT
			products.*,
			plants.plant_name AS plant_name,
			business_units.name AS bu_name
	` + baseQuery + whereString + sortStr

	limitQueryStmt := queryStatement

	if filter.Page != 0 ||
		len(filter.Filters) > 0 ||
		filter.SortOption != emptySortOption {

		page := filter.Page
		if page < 1 {
			page = 1
		}

		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (page - 1)

		listArgs := append([]interface{}{}, args...)
		listArgs = append(listArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

		limitQueryStmt = queryStatement + " LIMIT ?,?"

		productsModel := []model.Product{}

		err = r.db.SelectContext(ctx, &productsModel, limitQueryStmt, listArgs...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}

		productEntities := make([]entity.Product, 0, len(productsModel))

		for _, productModel := range productsModel {
			productEntity := converter.ProductModelToProductEntity(productModel)
			productEntities = append(productEntities, productEntity)
		}

		log.Info("core>repo>product: ListProduct completed", reqID)
		return totalRecords, totalFilteredRecords, productEntities, nil
	}

	productsModel := []model.Product{}

	err = r.db.SelectContext(ctx, &productsModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	productEntities := make([]entity.Product, 0, len(productsModel))

	for _, productModel := range productsModel {
		productEntity := converter.ProductModelToProductEntity(productModel)
		productEntities = append(productEntities, productEntity)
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
