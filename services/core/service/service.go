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

type MicrosoftService interface {
	GenerateLoginLink(ctx context.Context) (string, errors.Response)
	LoginWithMicrosoft(ctx context.Context, code string, oauthState string) (*entity.User, string, errors.Response)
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
	GetPlantByUUID(ctx context.Context, plantUUID string) (entity.Plant, errors.Response)
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) (entity.Plant, errors.Response)
	PartialUpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response
	DeletePlant(ctx context.Context, plantUUID string) errors.Response
}

// BUService holds the BU Master business rules. The public identifier is the uuid string.
type BUService interface {
	CreateBU(ctx context.Context, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response)
	ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, int, []entity.BusinessUnit, errors.Response)
	UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	DeleteBU(ctx context.Context, uuid string) errors.Response
}

type DepartmentService interface {
	CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response)
	PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response
	DeleteDepartment(ctx context.Context, departmentID string) errors.Response
	GetDepartmentbyID(ctx context.Context, departmentID string) (entity.Department, errors.Response)
	ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Department, errors.Response)
}

type DocumentCategoryMasterService interface {
	CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response)
	PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response
	DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID string) errors.Response
	GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID string) (entity.DocumentCategoryMaster, errors.Response)
	ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.DocumentCategoryMaster, errors.Response)
}

type ManufacturingLineService interface {
	CreateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) (int, errors.Response)
	PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response
	DeleteManufacturingLine(ctx context.Context, manufacturingLineID string) errors.Response
	GetManufacturingLinebyID(ctx context.Context, manufacturingLineID string) (entity.ManufacturingLine, errors.Response)
	ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.ManufacturingLine, errors.Response)
}

type ProductService interface {
	CreateProduct(ctx context.Context, product entity.Product) (int, errors.Response)
	PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response
	DeleteProduct(ctx context.Context, productID string) errors.Response
	GetProductbyID(ctx context.Context, productID string) (entity.Product, errors.Response)
	ListProduct(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Product, errors.Response)
}

type GaugeMasterService interface {
	CreateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) (int, errors.Response)
	PartialUpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response
	DeleteGaugeMaster(ctx context.Context, gaugeMasterUUID string) errors.Response
	GetGaugeMasterbyUUID(ctx context.Context, gaugeMasterUUID string) (entity.GaugeMaster, errors.Response)
	ListGaugeMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaster, errors.Response)
}

type GaugeMaintenancePlanService interface {
	CreateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) (int, errors.Response)
	PartialUpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response
	UpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response
	DeleteGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlanID int) errors.Response
	GetGaugeMaintenancePlanbyID(ctx context.Context, gaugeMaintenancePlanID int) (entity.GaugeMaintenancePlan, errors.Response)
	ListGaugeMaintenancePlan(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaintenancePlan, errors.Response)
}

type PpapLevelDocumentService interface {
	CreatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) (int, errors.Response)
	PartialUpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response
	UpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response
	DeletePpapLevelDocument(ctx context.Context, ppapLevelDocumentUUID string) errors.Response
	GetPpapLevelDocumentbyID(ctx context.Context, ppapLevelDocumentUUID string) (entity.PpapLevelDocument, errors.Response)
	ListPpapLevelDocument(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.PpapLevelDocument, errors.Response)
}

type ModuleService interface {
	CreateModule(ctx context.Context, module entity.Module) (int, errors.Response)
	PartialUpdateModule(ctx context.Context, module entity.Module) errors.Response
	GetModulebyID(ctx context.Context, moduleID int) (entity.Module, errors.Response)
	ListModule(ctx context.Context, filter *filters.ListFilter) (int, []entity.Module, errors.Response)
}

type FunctionalityService interface {
	CreateFunctionality(ctx context.Context, functionality entity.Functionality) (int, errors.Response)
	PartialUpdateFunctionality(ctx context.Context, functionality entity.Functionality) errors.Response
	GetFunctionalitybyID(ctx context.Context, functionalityID int) (entity.Functionality, errors.Response)
	ListFunctionality(ctx context.Context, filter *filters.ListFilter) (int, []entity.Functionality, errors.Response)
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
