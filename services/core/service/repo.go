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
	UpdateUser(ctx context.Context, user entity.User) errors.Response
	DeleteUser(ctx context.Context, userID int) errors.Response
	GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
	ListUser(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.User, errors.Response)
	GetUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.User, errors.Response)
	IsEmailExists(ctx context.Context, email string) (bool, errors.Response)
	GetUserDetailsForLogin(ctx context.Context, email string) (*entity.User, errors.Response)

	ImportUsers(ctx context.Context, users []entity.User, loggedInUserID int) (int, errors.Response)
}

type RolesRepo interface {
	CreateRole(ctx context.Context, role entity.Role) (int, errors.Response)
	PartialUpdateRole(ctx context.Context, role entity.Role) errors.Response
	DeleteRole(ctx context.Context, roleID int) errors.Response
	GetRolebyID(ctx context.Context, roleID int) (entity.Role, errors.Response)
	ListRole(ctx context.Context, filter *filters.ListFilter) (int, []entity.Role, errors.Response)
	GetRoleDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Role, errors.Response)
}

// PlantRepo is the persistence contract for the plants table. The public
// identifier is the uuid string; the numeric id stays internal.
type PlantRepo interface {
	// CreatePlant inserts the plant and returns its new id.
	CreatePlant(ctx context.Context, plant entity.Plant) (int64, errors.Response)
	GetPlantByID(ctx context.Context, id int64) (entity.Plant, errors.Response)
	GetPlantByUUID(ctx context.Context, plantUUID string) (entity.Plant, errors.Response)
	// PlantLocationExists reports whether the country, state and city exist and belong
	// together (the state is in the country and the city is in the state).
	PlantLocationExists(ctx context.Context, countryID, stateID, cityID int64) (bool, errors.Response)
	// ListPlants returns the total matching count and one page of plants.
	// filter carries Page, Filters, SortOption and SearchString.
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response
	PartialUpdatePlant(ctx context.Context, plantUUID string, plant entity.Plant) errors.Response
	DeletePlant(ctx context.Context, plantUUID string) errors.Response
}

// BURepo is the persistence contract for the business_units table. The public
// identifier is the uuid string; plantUUID on ListBUs scopes rows to a plant.
type BURepo interface {
	// CreateBU inserts the business unit (entity.UUID must be set) and returns its uuid.
	CreateBU(ctx context.Context, bu entity.BusinessUnit) (string, errors.Response)
	GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response)
	// ListBUs returns the total matching count and one page of business units.
	// plantUUID is optional; when set, only rows of that plant are returned.
	ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, int, []entity.BusinessUnit, errors.Response)
	UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) errors.Response
	DeleteBU(ctx context.Context, uuid string) errors.Response
}

type DepartmentRepo interface {
	CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response)
	PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response
	DeleteDepartment(ctx context.Context, departmentID string) errors.Response
	GetDepartmentbyID(ctx context.Context, departmentID string) (entity.Department, errors.Response)
	ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Department, errors.Response)
	GetDepartmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Department, errors.Response)
}

type DocumentCategoryMasterRepo interface {
	CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response)
	PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response
	DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID string) errors.Response
	GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID string) (entity.DocumentCategoryMaster, errors.Response)
	ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.DocumentCategoryMaster, errors.Response)
	GetDocumentCategoryMasterDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DocumentCategoryMaster, errors.Response)
}

type ManufacturingLineRepo interface {
	CreateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) (int, errors.Response)
	PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response
	DeleteManufacturingLine(ctx context.Context, manufacturingLineID string) errors.Response
	GetManufacturingLinebyID(ctx context.Context, manufacturingLineID string) (entity.ManufacturingLine, errors.Response)
	ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.ManufacturingLine, errors.Response)
	GetManufacturingLineDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.ManufacturingLine, errors.Response)
}

type ProductRepo interface {
	CreateProduct(ctx context.Context, product entity.Product) (int, errors.Response)
	PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response
	DeleteProduct(ctx context.Context, productID string) errors.Response
	GetProductbyID(ctx context.Context, productID string) (entity.Product, errors.Response)
	ListProduct(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Product, errors.Response)
	GetProductDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Product, errors.Response)
}

type CommonFunctionRepo interface {
	GenerateUUID(ctx context.Context, tableName string) (string, error)
}

type GaugeMasterRepo interface {
	CreateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) (int, errors.Response)
	PartialUpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response
	DeleteGaugeMaster(ctx context.Context, gaugeMasterUUID string) errors.Response
	GetGaugeMasterbyUUID(ctx context.Context, gaugeMasterUUID string) (entity.GaugeMaster, errors.Response)
	ListGaugeMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaster, errors.Response)
	GetGaugeMasterDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.GaugeMaster, errors.Response)
}

type GaugeMaintenancePlanRepo interface {
	CreateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) (int, errors.Response)
	PartialUpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response
	UpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response
	DeleteGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlanID int) errors.Response
	GetGaugeMaintenancePlanbyID(ctx context.Context, gaugeMaintenancePlanID int) (entity.GaugeMaintenancePlan, errors.Response)
	ListGaugeMaintenancePlan(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaintenancePlan, errors.Response)
	GetGaugeMaintenancePlanDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.GaugeMaintenancePlan, errors.Response)
}

type DeviationRequestRepo interface {
	CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) (int, errors.Response)
	// CreateDeviationRequestWithAttachments inserts the request and its attachment rows in one transaction.
	CreateDeviationRequestWithAttachments(ctx context.Context, deviationRequest entity.DeviationRequest, attachments []entity.DeviationAttachment) (int, errors.Response)
	PartialUpdateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) errors.Response
	DeleteDeviationRequest(ctx context.Context, deviationRequestID int) errors.Response
	GetDeviationRequestbyID(ctx context.Context, deviationRequestID int) (entity.DeviationRequest, errors.Response)
	ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationRequest, errors.Response)
	GetDeviationRequestDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationRequest, errors.Response)
}

type DeviationAttachmentRepo interface {
	CreateDeviationAttachment(ctx context.Context, deviationAttachment entity.DeviationAttachment) (int, errors.Response)
	GetDeviationAttachmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationAttachment, errors.Response)
	// ListActiveByDeviationRequestID returns the non-deleted attachment records of one deviation request.
	ListActiveByDeviationRequestID(ctx context.Context, deviationRequestID int) ([]entity.DeviationAttachment, errors.Response)
}

type DeviationActionPlanRepo interface {
	CreateDeviationActionPlan(ctx context.Context, deviationActionPlan entity.DeviationActionPlan) (int, errors.Response)
	PartialUpdateDeviationActionPlan(ctx context.Context, deviationActionPlan entity.DeviationActionPlan) errors.Response
	DeleteDeviationActionPlan(ctx context.Context, deviationActionPlanID int) errors.Response
	GetDeviationActionPlanbyID(ctx context.Context, deviationActionPlanID int) (entity.DeviationActionPlan, errors.Response)
	ListDeviationActionPlan(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationActionPlan, errors.Response)
	GetDeviationActionPlanDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationActionPlan, errors.Response)
}

type DeviationCftMemberRepo interface {
	CreateDeviationCftMember(ctx context.Context, deviationCftMember entity.DeviationCftMember) (int, errors.Response)
	GetDeviationCftMemberbyID(ctx context.Context, deviationCftMemberID int) (entity.DeviationCftMember, errors.Response)
	GetDeviationCftMemberDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationCftMember, errors.Response)
}

type DeviationWorkflowStepRepo interface {
	CreateDeviationWorkflowStep(ctx context.Context, deviationWorkflowStep entity.DeviationWorkflowStep) (int, errors.Response)
	GetDeviationWorkflowStepbyID(ctx context.Context, deviationWorkflowStepID int) (entity.DeviationWorkflowStep, errors.Response)
	GetDeviationWorkflowStepDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationWorkflowStep, errors.Response)
}

type DeviationWorkflowStepsUserRepo interface {
	CreateDeviationWorkflowStepsUser(ctx context.Context, deviationWorkflowStepsUser entity.DeviationWorkflowStepsUser) (int, errors.Response)
	GetDeviationWorkflowStepsUserbyID(ctx context.Context, deviationWorkflowStepsUserID int) (entity.DeviationWorkflowStepsUser, errors.Response)
	GetDeviationWorkflowStepsUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationWorkflowStepsUser, errors.Response)
}

type DeviationRequestsLogRepo interface {
	CreateDeviationRequestsLog(ctx context.Context, deviationRequestsLog entity.DeviationRequestsLog) (int, errors.Response)
	GetDeviationRequestsLogbyID(ctx context.Context, deviationRequestsLogID int) (entity.DeviationRequestsLog, errors.Response)
	GetDeviationRequestsLogDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationRequestsLog, errors.Response)
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
