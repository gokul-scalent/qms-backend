package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

type LoginService interface {
	Login(ctx context.Context, email, password string) (string, string, errors.Response)
	LogOut(ctx context.Context) errors.Response
}

type HomeService interface {
	Home(ctx context.Context) errors.Response
}

type UserService interface {
	CreateUser(ctx context.Context, user entity.User) (int, errors.Response)
	PartialUpdateUser(ctx context.Context, user entity.User) errors.Response
	UpdateUser(ctx context.Context, user entity.User) errors.Response
	DeleteUser(ctx context.Context, userID int) errors.Response
	GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
	ListUser(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.User, errors.Response)

	ImportUsers(ctx context.Context, users []entity.User) (int, errors.Response)
}

type RolesService interface {
	CreateRole(ctx context.Context, role entity.Role) (int, errors.Response)
	PartialUpdateRole(ctx context.Context, role entity.Role) errors.Response
	DeleteRole(ctx context.Context, roleID int) errors.Response
	GetRolebyID(ctx context.Context, roleID int) (entity.Role, errors.Response)
	ListRole(ctx context.Context, filter *filters.ListFilter) (int, []entity.Role, errors.Response)
}

// PlantService holds the Plant Master business rules. The public identifier is the numeric id.
type PlantService interface {
	CreatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response)
	GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response)
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, id int64, plant entity.Plant) (entity.Plant, errors.Response)
	DeletePlant(ctx context.Context, id int64) errors.Response
}

// BUService holds the BU Master business rules. The public identifier is the uuid string.
type BUService interface {
	CreateBU(ctx context.Context, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response)
	ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, []entity.BusinessUnit, errors.Response)
	UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	DeleteBU(ctx context.Context, uuid string) errors.Response
}

type DepartmentService interface {
	CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response)

	PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response

	DeleteDepartment(ctx context.Context, departmentID int) errors.Response

	GetDepartmentbyID(ctx context.Context, departmentID int) (entity.Department, errors.Response)

	ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, []entity.Department, errors.Response)
}

type DocumentCategoryMasterService interface {
	CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response)

	PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response

	DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID int) errors.Response

	GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID int) (entity.DocumentCategoryMaster, errors.Response)

	ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.DocumentCategoryMaster, errors.Response)
}

type ManufacturingLineService interface {
	CreateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) (int, errors.Response)

	PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response

	DeleteManufacturingLine(ctx context.Context, manufacturingLineID int) errors.Response

	GetManufacturingLinebyID(ctx context.Context, manufacturingLineID int) (entity.ManufacturingLine, errors.Response)

	ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, []entity.ManufacturingLine, errors.Response)
}

type ProductService interface {
	CreateProduct(ctx context.Context, product entity.Product) (int, errors.Response)

	PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response

	DeleteProduct(ctx context.Context, productID int) errors.Response

	GetProductbyID(ctx context.Context, productID int) (entity.Product, errors.Response)

	ListProduct(ctx context.Context, filter *filters.ListFilter) (int, []entity.Product, errors.Response)
}

// GaugeMasterService holds the GaugeMaster Master business rules. The public identifier is the uuid string.
type GaugeMasterService interface {
	CreateGaugeMaster(ctx context.Context, gauge entity.GaugeMaster) (entity.GaugeMaster, errors.Response)
	GetGaugeMasterByUUID(ctx context.Context, uuid string) (entity.GaugeMaster, errors.Response)
	ListGaugeMasters(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response)
	ListGaugeMasterDropdown(ctx context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response)
	UpdateGaugeMaster(ctx context.Context, uuid string, gauge entity.GaugeMaster) (entity.GaugeMaster, errors.Response)
	DeleteGaugeMaster(ctx context.Context, uuid string) errors.Response
}

// GaugeMasterReferenceChecker is the plug-in point for the gauge delete rule. Calibration,
// Maintenance and Requisition each provide one and register it in wire.go.
type GaugeMasterReferenceChecker interface {
	// IsGaugeMasterReferenced reports whether an open record of the module uses the gauge.
	IsGaugeMasterReferenced(ctx context.Context, gaugeID int64) (bool, errors.Response)
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
