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

type PpapLevelDocumentRepo interface {
	CreatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) (int, errors.Response)
	PartialUpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response
	UpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response
	DeletePpapLevelDocument(ctx context.Context, ppapLevelDocumentID string) errors.Response
	GetPpapLevelDocumentbyID(ctx context.Context, ppapLevelDocumentID string) (entity.PpapLevelDocument, errors.Response)
	ListPpapLevelDocument(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.PpapLevelDocument, errors.Response)
	GetPpapLevelDocumentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.PpapLevelDocument, errors.Response)
}

type CountryRepo interface {
	ListCountry(ctx context.Context, filter *filters.ListFilter) (int, []entity.Country, errors.Response)
	GetCountryDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Country, errors.Response)
}

type StateRepo interface {
	GetStatebyID(ctx context.Context, stateID int) (entity.State, errors.Response)
	ListState(ctx context.Context, filter *filters.ListFilter) (int, []entity.State, errors.Response)
	GetStateDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.State, errors.Response)
}

type CityRepo interface {
	CreateCity(ctx context.Context, city *entity.City) (int, errors.Response)
	GetCitybyID(ctx context.Context, cityID int) (entity.City, errors.Response)
	ListCity(ctx context.Context, filter *filters.ListFilter) (int, []entity.City, errors.Response)
	GetCityDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.City, errors.Response)
}

type DeviationRequestRepo interface {
	CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) (int, errors.Response)
	// CreateDeviationRequestWithAttachments inserts the request and its attachment rows in one transaction.
	CreateDeviationRequestWithAttachments(ctx context.Context, deviationRequest entity.DeviationRequest, attachments []entity.DeviationAttachment) (int, errors.Response)
	// CreateDraftDeviationRequest resolves the Plant, BU and Product UUIDs and, in one transaction, inserts a
	// DRAFT request created by createdBy, step 1 (DEVIATION_REQUEST) IN_PROGRESS, the Initiator step-user
	// IN_PROGRESS and the attachment rows. It reads no sequence, writes no CFT rows and does not touch products.
	// It returns the new request uuid.
	CreateDraftDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest, createdBy int, attachments []entity.DeviationAttachment) (string, errors.Response)
	// SubmitDeviationRequest inserts a SUBMITTED request with its number, attachments, CFT rows and workflow
	// steps in one transaction.
	SubmitDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest, createdBy int, attachments []entity.DeviationAttachment) (entity.DeviationSubmission, errors.Response)
	PartialUpdateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) errors.Response
	// PartialUpdateDeviationRequestWithAttachments applies the non-nil patch fields, soft-deletes the given
	// attachment UUIDs and inserts the new attachment rows in one transaction, under a row lock.
	// Only the creator may edit (403) and only a DRAFT request (409). With submit true the request moves
	// to SUBMITTED on the same transaction and the submission is returned.
	// Plant and business unit cannot change once the request has left DRAFT.
	PartialUpdateDeviationRequestWithAttachments(ctx context.Context, requestUUID string, actingUserID int, patch entity.DeviationRequestPatch, newAttachments []entity.DeviationAttachment, deleteAttachmentUUIDs []string, submit bool) (entity.DeviationSubmission, errors.Response)
	DeleteDeviationRequest(ctx context.Context, deviationRequestID int) errors.Response
	GetDeviationRequestbyID(ctx context.Context, deviationRequestID int) (entity.DeviationRequest, errors.Response)
	ListDeviationRequest(ctx context.Context, userID int, filter *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response)
	// GetDeviationDetail returns the full request state for the detail response in a fixed number of queries.
	// A missing request or one not visible to userID is a 404.
	GetDeviationDetail(ctx context.Context, userID int, requestUUID string) (entity.DeviationDetail, errors.Response)
	// GetActiveAttachmentForDownload returns the active attachment (with its internal FilePath) of a request
	// visible to userID. Missing, soft-deleted, other-request or not-visible is a 404.
	GetActiveAttachmentForDownload(ctx context.Context, userID int, requestUUID, attachmentUUID string) (entity.DeviationAttachment, errors.Response)
	GetDeviationRequestDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationRequest, errors.Response)
	// GetDeviationRequestByUUID returns the non-deleted request with the given uuid (404 if none).
	GetDeviationRequestByUUID(ctx context.Context, requestUUID string) (entity.DeviationRequest, errors.Response)
	// SoftDeleteDeviationRequestByUUID sets deleted_at on the non-deleted request with the given uuid (404 if none).
	SoftDeleteDeviationRequestByUUID(ctx context.Context, requestUUID string) errors.Response
}

type DeviationAttachmentRepo interface {
	CreateDeviationAttachment(ctx context.Context, deviationAttachment entity.DeviationAttachment) (int, errors.Response)
	GetDeviationAttachmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.DeviationAttachment, errors.Response)
	// ListActiveByDeviationRequestID returns the non-deleted attachment records of one deviation request.
	ListActiveByDeviationRequestID(ctx context.Context, deviationRequestID int) ([]entity.DeviationAttachment, errors.Response)
	// ListActiveByRequestForDetail returns active attachments with uploader name and action plan UUID in one query.
	ListActiveByRequestForDetail(ctx context.Context, deviationRequestID int) ([]entity.DeviationAttachmentView, errors.Response)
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

// DeviationWorkflowRepo persists the deviation workflow use cases. Each method opens and commits
// its own transaction. Input is already validated and files are already uploaded (attachments
// carry the stored object path); actingUserID comes from the session.
type DeviationWorkflowRepo interface {
	// SaveAssessment returns the step assignment created by a closing submit (step 3, PQ Head);
	// the zero value means no new step was assigned.
	SaveAssessment(ctx context.Context, reqUUID string, actingUserID int, assessment entity.CftAssessment, attachments []entity.DeviationAttachment, submit bool) (entity.StepAssignment, errors.Response)
	AddActionPlan(ctx context.Context, reqUUID string, actingUserID int, plan entity.ActionPlanInput, attachments []entity.DeviationAttachment) (string, errors.Response)
	UpdateActionPlan(ctx context.Context, reqUUID, planUUID string, actingUserID int, patch entity.ActionPlanPatch) errors.Response
	DeleteActionPlan(ctx context.Context, reqUUID, planUUID string, actingUserID int) errors.Response
	// DecideApproval returns the step assignment created by a YES decision (step 4, QA Manager);
	// the zero value means no new step was assigned.
	DecideApproval(ctx context.Context, reqUUID string, actingUserID int, decision entity.ApprovalDecision, attachments []entity.DeviationAttachment) (entity.StepAssignment, errors.Response)
	SaveCapaImplementation(ctx context.Context, reqUUID string, actingUserID int, in entity.CapaImplementation, attachments []entity.DeviationAttachment, deleteAttachmentUUIDs []string) errors.Response
	DecideEffectiveness(ctx context.Context, reqUUID string, actingUserID int, decision entity.EffectivenessDecision, attachments []entity.DeviationAttachment) errors.Response
	// ResolveRoleUser returns the id of the active user holding roleCode for the given plant and
	// business unit. Placeholder rule until open question 4 is answered.
	ResolveRoleUser(ctx context.Context, roleCode string, plantID, buID int) (int, errors.Response)
	// GetNotifyUser returns the name and email of an active user, for notifications only.
	// Password and session fields are never loaded.
	GetNotifyUser(ctx context.Context, userID int) (entity.User, errors.Response)
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
