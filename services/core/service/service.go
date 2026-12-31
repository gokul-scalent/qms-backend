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

type CommunicationService interface {
	SendEmail(ctx context.Context, email string, otp string, otppurpose string, otpExpiryTime int) errors.Response
	SendNotification(ctx context.Context, notificationPurpose string, user entity.User) errors.Response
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

type CountryService interface {
	ListCountry(ctx context.Context, filter *filters.ListFilter) (int, []entity.Country, errors.Response)
}

type StateService interface {
	GetStatebyID(ctx context.Context, stateID int) (entity.State, errors.Response)
	ListState(ctx context.Context, filter *filters.ListFilter) (int, []entity.State, errors.Response)
}

type CityService interface {
	CreateCity(ctx context.Context, city *entity.City) (int, errors.Response)
	GetCitybyID(ctx context.Context, cityID int) (entity.City, errors.Response)
	ListCity(ctx context.Context, filter *filters.ListFilter) (int, []entity.City, errors.Response)
}

type DeviationRequestService interface {
	// CreateDeviationRequest creates a DRAFT or SUBMITTED request for the session user. The result holds
	// the new uuid, and the request number only when submitted.
	CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest, files []entity.AttachmentInput) (entity.DeviationSubmission, errors.Response)
	PartialUpdateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) errors.Response
	// PartialUpdateDeviationRequestWithAttachments patches a DRAFT request addressed by uuid. The acting
	// user comes from the session (401 if none). With submit true the request is submitted on the same
	// transaction and the submission is returned.
	PartialUpdateDeviationRequestWithAttachments(ctx context.Context, requestUUID string, patch entity.DeviationRequestPatch, files []entity.AttachmentInput, deleteAttachmentUUIDs []string, submit bool) (entity.DeviationSubmission, errors.Response)
	// DeleteDeviationRequest soft-deletes a DRAFT request by uuid; creator only (403), 409 if not DRAFT, 404 if missing.
	DeleteDeviationRequest(ctx context.Context, requestUUID string) errors.Response
	// GetDeviationRequestbyUUID returns the step-wise detail (401 without a session, 404 if missing or not visible).
	GetDeviationRequestbyUUID(ctx context.Context, requestUUID string) (entity.DeviationDetail, errors.Response)
	// DownloadDeviationAttachment returns the content of one active attachment of a visible request
	// (401 without a session, 404 if missing or not visible). The caller must close Body.
	DownloadDeviationAttachment(ctx context.Context, requestUUID, attachmentUUID string) (entity.FileDownload, errors.Response)
	// ListDeviationRequest returns the requests visible to the session user (401 without a session).
	ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationListItem, errors.Response)
}

// FileStorage is the shared object-storage utility for file content. Services that handle files
// depend on this interface; the key is a validated object key, never a client-supplied path.
// DownloadFile returns a streaming body that the caller must close.
type FileStorage interface {
	UploadFile(ctx context.Context, bucket, key string, file entity.FileUpload) errors.Response
	DownloadFile(ctx context.Context, bucket, key string) (entity.FileDownload, errors.Response)
	DeleteFile(ctx context.Context, bucket, key string) errors.Response
}

// DeviationWorkflowService runs the CFT assessment, approval, CAPA and effectiveness steps of a
// deviation request. Request, plan and attachment references are UUIDs; the acting user comes
// from the session, never from the input.
type DeviationWorkflowService interface {
	SaveAssessment(ctx context.Context, reqUUID string, assessment entity.CftAssessment, files []entity.AttachmentInput, submit bool) errors.Response
	AddActionPlan(ctx context.Context, reqUUID string, plan entity.ActionPlanInput, files []entity.AttachmentInput) (string, errors.Response)
	UpdateActionPlan(ctx context.Context, reqUUID, planUUID string, patch entity.ActionPlanPatch) errors.Response
	DeleteActionPlan(ctx context.Context, reqUUID, planUUID string) errors.Response
	DecideApproval(ctx context.Context, reqUUID string, decision entity.ApprovalDecision, files []entity.AttachmentInput) errors.Response
	SaveCapaImplementation(ctx context.Context, reqUUID string, in entity.CapaImplementation, files []entity.AttachmentInput, deleteAttachmentUUIDs []string) errors.Response
	DecideEffectiveness(ctx context.Context, reqUUID string, decision entity.EffectivenessDecision, files []entity.AttachmentInput) errors.Response
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
