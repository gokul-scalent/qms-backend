package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

type LoginRepo interface {
	GetUserDetailsForLogin(ctx context.Context, email string) (string, errors.Response)
}

type HomeRepo interface {
	Home(ctx context.Context) errors.Response
}
type UserRepo interface {
	CreateUser(ctx context.Context, user entity.User) (int, errors.Response)
	PartialUpdateUser(ctx context.Context, user entity.User) errors.Response
	GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
	ListUser(ctx context.Context, filter *filters.ListFilter) (int, []entity.User, errors.Response)
	GetUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.User, errors.Response)
}

type RolesRepo interface {
	GetAllRoles(ctx context.Context) ([]entity.Role, errors.Response)
}

// PlantRepo is the persistence contract for the plants table. The public
// identifier is the uuid string; the numeric id stays internal.
type PlantRepo interface {
	// CreatePlant inserts the plant and returns its new id.
	CreatePlant(ctx context.Context, plant entity.Plant) (int64, errors.Response)
	GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response)
	// PlantLocationExists reports whether the country, state and city exist and belong
	// together (the state is in the country and the city is in the state).
	PlantLocationExists(ctx context.Context, countryID, stateID, cityID int64) (bool, errors.Response)
	// ListPlants returns the total matching count and one page of plants.
	// filter carries Page, Filters, SortOption and SearchString.
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, id int64, plant entity.Plant) errors.Response
	DeletePlant(ctx context.Context, id int64) errors.Response
}

type BusinessUnitRepo interface {
	CreateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) (int, errors.Response)
	PartialUpdateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) errors.Response
	DeleteBusinessUnit(ctx context.Context, businessUnitID int) errors.Response
	GetBusinessUnitbyID(ctx context.Context, businessUnitID int) (entity.BusinessUnit, errors.Response)
	ListBusinessUnit(ctx context.Context, filter *filters.ListFilter) (int, []entity.BusinessUnit, errors.Response)
	GetBusinessUnitDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.BusinessUnit, errors.Response)
}

type DepartmentRepo interface {
	CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response)
	PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response
	DeleteDepartment(ctx context.Context, departmentID int) errors.Response
	GetDepartmentbyID(ctx context.Context, departmentID int) (entity.Department, errors.Response)
	ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, []entity.Department, errors.Response)
	GetDepartmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Department, errors.Response)
}

type DocumentCategoryMasterRepo interface {
	CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response)
	PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response
	DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID int) errors.Response
	GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID int) (entity.DocumentCategoryMaster, errors.Response)
	ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.DocumentCategoryMaster, errors.Response)
	GetDocumentCategoryMasterDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DocumentCategoryMaster, errors.Response)
}

type ManufacturingLineRepo interface {
	CreateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) (int, errors.Response)
	PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response
	DeleteManufacturingLine(ctx context.Context, manufacturingLineID int) errors.Response
	GetManufacturingLinebyID(ctx context.Context, manufacturingLineID int) (entity.ManufacturingLine, errors.Response)
	ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, []entity.ManufacturingLine, errors.Response)
	GetManufacturingLineDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.ManufacturingLine, errors.Response)
}

type ProductRepo interface {
	CreateProduct(ctx context.Context, product entity.Product) (int, errors.Response)
	PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response
	DeleteProduct(ctx context.Context, productID int) errors.Response
	GetProductbyID(ctx context.Context, productID int) (entity.Product, errors.Response)
	ListProduct(ctx context.Context, filter *filters.ListFilter) (int, []entity.Product, errors.Response)
	GetProductDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Product, errors.Response)
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
