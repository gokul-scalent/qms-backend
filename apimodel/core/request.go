package apimodel

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type User struct {
	FirstName        string    `json:"firstName" binding:"required"`
	LastName         string    `json:"lastName" binding:"omitempty"`
	Mobile           string    `json:"mobile" binding:"omitempty"`
	Email            string    `json:"email" binding:"omitempty"`
	Password         string    `json:"password" binding:"omitempty"`
	IsPasswordSet    string    `json:"isPasswordSet" binding:"required"`
	ProfileImagePath string    `json:"profileImagePath" binding:"omitempty"`
	Gender           string    `json:"gender" binding:"omitempty"`
	Status           string    `json:"status" binding:"omitempty"`
	RoleID           int       `json:"roleID" binding:"omitempty"`
	RoleIDs          []int64   `json:"roleIds" binding:"omitempty,dive,gt=0"`
	LastLoginAt      time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken     string    `json:"sessionToken" binding:"omitempty"`
	CreatedByID      int       `json:"createdByID" binding:"omitempty"`
}

type UpdateUserRequest struct {
	FirstName        string    `json:"firstName" binding:"omitempty"`
	LastName         string    `json:"lastName" binding:"omitempty"`
	Mobile           string    `json:"mobile" binding:"omitempty"`
	Email            string    `json:"email" binding:"omitempty"`
	Password         string    `json:"password" binding:"omitempty"`
	IsPasswordSet    string    `json:"isPasswordSet" binding:"omitempty"`
	ProfileImagePath string    `json:"profileImagePath" binding:"omitempty"`
	Gender           string    `json:"gender" binding:"omitempty"`
	Status           string    `json:"status" binding:"omitempty"`
	RoleID           int       `json:"roleID" binding:"omitempty"`
	RoleIDs          []int64   `json:"roleIds" binding:"omitempty,dive,gt=0"`
	LastLoginAt      time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken     string    `json:"sessionToken" binding:"omitempty"`
	CreatedByID      int       `json:"createdByID" binding:"omitempty"`
}

type Role struct {
	Name   string `json:"name" binding:"required"`
	Code   string `json:"code" binding:"required"`
	Status string `json:"status" binding:"omitempty"`
}

type UpdateRoleRequest struct {
	Name   string `json:"name" binding:"omitempty"`
	Code   string `json:"code" binding:"omitempty"`
	Status string `json:"status" binding:"omitempty"`
}

// PlantRequest is the body for creating or updating a plant.
type PlantRequest struct {
	PlantName    string `json:"plantName" binding:"required,max=150"`
	AddressLine1 string `json:"addressLine1" binding:"omitempty,max=255"`
	AddressLine2 string `json:"addressLine2" binding:"omitempty,max=255"`
	CountryID    int64  `json:"countryId" binding:"required,gt=0"`
	StateID      int64  `json:"stateId" binding:"required,gt=0"`
	CityID       int64  `json:"cityId" binding:"required,gt=0"`
	Pincode      string `json:"pincode" binding:"omitempty,max=6"`
	Status       string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type CreateBURequest struct {
	PlantUUID string `json:"plantUUID" binding:"required,uuid"`
	Code      string `json:"code" binding:"required,max=50"`
	Name      string `json:"name" binding:"required,max=150"`
	Status    string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type UpdateBURequest struct {
	PlantUUID string `json:"plantUUID" binding:"omitempty,uuid"`
	Code      string `json:"code" binding:"omitempty,max=50"`
	Name      string `json:"name" binding:"omitempty,max=150"`
	Status    string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type Department struct {
	DepartmentName string `json:"departmentName" binding:"required,max=150"`
	Status         string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateDepartmentRequest struct {
	DepartmentName string `json:"departmentName" binding:"omitempty,max=150"`
	Status         string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type DocumentCategoryMaster struct {
	Level        string `json:"level" binding:"required,oneof=LEVEL_1 LEVEL_2 LEVEL_3 LEVEL_4"`
	CategoryName string `json:"categoryName" binding:"required,max=150"`
	Status       string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateDocumentCategoryMasterRequest struct {
	Level        string `json:"level" binding:"omitempty"`
	CategoryName string `json:"categoryName" binding:"omitempty,max=150"`
	Status       string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type ManufacturingLine struct {
	PlantUUID string `json:"plantUUID" binding:"required,uuid"`
	BuUUID    string `json:"buUUID" binding:"required,uuid"`
	Name      string `json:"name" binding:"required,max=50"`
	Status    string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateManufacturingLineRequest struct {
	PlantUUID string `json:"plantUUID" binding:"omitempty,uuid"`
	BuUUID    string `json:"buUUID" binding:"omitempty,uuid"`
	Name      string `json:"name" binding:"omitempty,max=50"`
	Status    string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type Product struct {
	PlantUUID          string `json:"plantUUID" binding:"required,uuid"`
	BuUUID             string `json:"buUUID" binding:"required,uuid"`
	ProductName        string `json:"productName" binding:"required,max=150"`
	ProductSerialNo    string `json:"productSerialNo" binding:"omitempty,max=100"`
	PartNo             string `json:"partNo" binding:"omitempty,max=100"`
	ProductDescription string `json:"productDescription" binding:"omitempty,max=500"`
	BatchNo            string `json:"batchNo" binding:"omitempty,max=100"`
	Status             string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateProductRequest struct {
	PlantUUID          string  `json:"plantUUID" binding:"omitempty,uuid"`
	BuUUID             string  `json:"buUUID" binding:"omitempty,uuid"`
	ProductName        string  `json:"productName" binding:"omitempty,max=150"`
	ProductSerialNo    string  `json:"productSerialNo" binding:"omitempty,max=100"`
	PartNo             *string `json:"partNo" binding:"omitempty,max=100"`
	ProductDescription string  `json:"productDescription" binding:"omitempty,max=500"`
	BatchNo            *string `json:"batchNo" binding:"omitempty,max=100"`
	Status             string  `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type PpapLevelDocument struct {
	DocumentName string `json:"documentName" binding:"required,max=150"`
	Level        string `json:"level" binding:"required,oneof=Level_1 Level_2 Level_3 Level_4 Level_5"`
	IsMandatory  *bool  `json:"isMandatory"`
	Status       string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdatePpapLevelDocumentRequest struct {
	DocumentName string `json:"documentName" binding:"omitempty,max=150"`
	Level        string `json:"level" binding:"omitempty,oneof=Level_1 Level_2 Level_3 Level_4 Level_5"`
	IsMandatory  *bool  `json:"isMandatory"`
	Status       string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type GaugeMaster struct {
	//UUID string `json:"uUID" binding:"required"`
	GaugeID                    string                 `json:"gaugeID" binding:"omitempty"`
	GuageDesc                  string                 `json:"guageDesc" binding:"required"`
	PlantID                    int                    `json:"plantID" binding:"required"`
	BuID                       int                    `json:"buID" binding:"required"`
	GaugeType                  string                 `json:"gaugeType" binding:"required"`
	GoNogo                     string                 `json:"goNogo" binding:"required"`
	GaugeLocation              string                 `json:"gaugeLocation" binding:"required"`
	Make                       string                 `json:"make" binding:"omitempty"`
	Model                      string                 `json:"model" binding:"omitempty"`
	SrNo                       string                 `json:"srNo" binding:"omitempty"`
	Sandards                   string                 `json:"sandards" binding:"omitempty"`
	Range                      string                 `json:"range" binding:"omitempty"`
	LC                         string                 `json:"lC" binding:"omitempty"`
	DeptID                     int                    `json:"deptID" binding:"omitempty"`
	PaymentConditions          string                 `json:"paymentConditions" binding:"omitempty"`
	RegistrationDate           time.Time              `json:"registrationDate" binding:"required"`
	GaugeStatus                string                 `json:"gaugeStatus" binding:"required"`
	Remark                     string                 `json:"remark" binding:"omitempty"`
	CalibrationFrequencyMonths int                    `json:"calibrationFrequencyMonths" binding:"required"`
	LastCalibrationDate        time.Time              `json:"lastCalibrationDate" binding:"required"`
	NextCalibrationDate        time.Time              `json:"nextCalibrationDate" binding:"required"`
	MaintenanceRequired        string                 `json:"maintenanceRequired" binding:"required"`
	NewlyPurchased             string                 `json:"newlyPurchased" binding:"required"`
	PurchaseRemark             string                 `json:"purchaseRemark" binding:"omitempty"`
	GaugeMaintenancePlan       []GaugeMaintenancePlan `json:"gaugeMaintenancePlan" binding:"omitempty"`
}

type UpdateGaugeMasterRequest struct {
	GuageDesc                  string                 `json:"guageDesc" binding:"omitempty"`
	PlantID                    int                    `json:"plantID" binding:"omitempty"`
	BuID                       int                    `json:"buID" binding:"omitempty"`
	GaugeType                  string                 `json:"gaugeType" binding:"omitempty"`
	GoNogo                     string                 `json:"goNogo" binding:"omitempty"`
	GaugeLocation              string                 `json:"gaugeLocation" binding:"omitempty"`
	Make                       string                 `json:"make" binding:"omitempty"`
	Model                      string                 `json:"model" binding:"omitempty"`
	SrNo                       string                 `json:"srNo" binding:"omitempty"`
	Sandards                   string                 `json:"sandards" binding:"omitempty"`
	Range                      string                 `json:"range" binding:"omitempty"`
	LC                         string                 `json:"lC" binding:"omitempty"`
	DeptID                     int                    `json:"deptID" binding:"omitempty"`
	PaymentConditions          string                 `json:"paymentConditions" binding:"omitempty"`
	RegistrationDate           time.Time              `json:"registrationDate" binding:"omitempty"`
	GaugeStatus                string                 `json:"gaugeStatus" binding:"omitempty"`
	Remark                     string                 `json:"remark" binding:"omitempty"`
	CalibrationFrequencyMonths int                    `json:"calibrationFrequencyMonths" binding:"omitempty"`
	LastCalibrationDate        time.Time              `json:"lastCalibrationDate" binding:"omitempty"`
	NextCalibrationDate        time.Time              `json:"nextCalibrationDate" binding:"omitempty"`
	MaintenanceRequired        string                 `json:"maintenanceRequired" binding:"omitempty"`
	NewlyPurchased             string                 `json:"newlyPurchased" binding:"omitempty"`
	PurchaseRemark             string                 `json:"purchaseRemark" binding:"omitempty"`
	UpdatedBy                  int                    `json:"updatedBy" binding:"omitempty"`
	GaugeMaintenancePlan       []GaugeMaintenancePlan `json:"gaugeMaintenancePlan" binding:"omitempty"`
}

type GaugeMaintenancePlan struct {
	Frequency           string `json:"frequency" binding:"omitempty"`
	ByInternal          int    `json:"byInternal" binding:"omitempty"`
	ByExternal          int    `json:"byExternal" binding:"omitempty"`
	ChecksheetPath      string `json:"checksheetPath" binding:"omitempty"`
	Remark              string `json:"remark" binding:"omitempty"`
	LastMaintenanceDate string `json:"lastMaintenanceDate" binding:"omitempty"`
	CreatedBy           int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy           int    `json:"updatedBy" binding:"omitempty"`
}

type UpdateGaugeMaintenancePlanRequest struct {
	GaugeID             int    `json:"gaugeID" binding:"omitempty"`
	Frequency           string `json:"frequency" binding:"omitempty"`
	ByInternal          int    `json:"byInternal" binding:"omitempty"`
	ByExternal          int    `json:"byExternal" binding:"omitempty"`
	ChecksheetPath      string `json:"checksheetPath" binding:"omitempty"`
	Remark              string `json:"remark" binding:"omitempty"`
	LastMaintenanceDate string `json:"lastMaintenanceDate" binding:"omitempty"`
	CreatedBy           int    `json:"createdBy" binding:"omitempty"`
}

type Country struct {
	Name   string `json:"name" binding:"required"`
	Status string `json:"status" binding:"required"`
}

type UpdateCountryRequest struct {
	Name   string `json:"name" binding:"omitempty"`
	Status string `json:"status" binding:"omitempty"`
}

type State struct {
	CountryID int    `json:"countryID" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Status    string `json:"status" binding:"required"`
}

type UpdateStateRequest struct {
	CountryID int    `json:"countryID" binding:"omitempty"`
	Name      string `json:"name" binding:"omitempty"`
	Status    string `json:"status" binding:"omitempty"`
}

type City struct {
	StateID int    `json:"stateID" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Status  string `json:"status" binding:"required"`
}

type UpdateCityRequest struct {
	StateID int    `json:"stateID" binding:"omitempty"`
	Name    string `json:"name" binding:"omitempty"`
	Status  string `json:"status" binding:"omitempty"`
}

type DeviationRequest struct {
	Type              string     `json:"type" binding:"required,oneof=DESIGN SUPPLIER RAW_MATERIAL PROCESS OTHER"`
	Description       string     `json:"description" binding:"required"`
	Criticality       string     `json:"criticality" binding:"required,oneof=CRITICAL NON_CRITICAL"`
	PlantUUID         string     `json:"plantUuid" binding:"required,uuid"`
	BuUUID            string     `json:"buUuid" binding:"required,uuid"`
	ProductUUID       string     `json:"productUuid" binding:"required,uuid"`
	PartNo            *string    `json:"partNo" binding:"omitempty"`
	SerialNo          *string    `json:"serialNo" binding:"omitempty"`
	AffectedQuantity  string     `json:"affectedQuantity" binding:"required"`
	SupplierName      *string    `json:"supplierName" binding:"omitempty"`
	ValidityTill      *time.Time `json:"validityTill" binding:"omitempty"`
	AffectedProcess   *string    `json:"affectedProcess" binding:"omitempty"`
	RequiredCondition string     `json:"requiredCondition" binding:"required"`
	ActualDeviation   string     `json:"actualDeviation" binding:"required"`
	ReasonForRequest  string     `json:"reasonForRequest" binding:"required"`
	PotentialImpact   string     `json:"potentialImpact" binding:"required"`
	ReferenceComment  string     `json:"referenceComment" binding:"required"`
	Status            string     `json:"status" binding:"required,oneof=DRAFT SUBMITTED"`
}

// UpdateDeviationRequestRequest is the partial-update body. Every field is a pointer:
// nil means "not sent" and leaves the column unchanged. Fields that are required in the
// database use min=1 so a sent empty value is rejected instead of clearing the column.
// Plant, business unit and product are referenced by public UUID. Status accepts DRAFT or
// SUBMITTED only; SUBMITTED asks the service to submit the request after applying the patch.
type UpdateDeviationRequestRequest struct {
	Type                 *string    `json:"type" binding:"omitempty,oneof=DESIGN SUPPLIER RAW_MATERIAL PROCESS OTHER"`
	Description          *string    `json:"description" binding:"omitempty,min=1"`
	Criticality          *string    `json:"criticality" binding:"omitempty,oneof=CRITICAL NON_CRITICAL"`
	PlantUUID            *string    `json:"plantUuid" binding:"omitempty,uuid"`
	BuUUID               *string    `json:"buUuid" binding:"omitempty,uuid"`
	ProductUUID          *string    `json:"productUuid" binding:"omitempty,uuid"`
	PartNo               *string    `json:"partNo" binding:"omitempty"`
	SerialNo             *string    `json:"serialNo" binding:"omitempty"`
	AffectedQuantity     *string    `json:"affectedQuantity" binding:"omitempty,min=1"`
	SupplierName         *string    `json:"supplierName" binding:"omitempty"`
	ValidityTill         *time.Time `json:"validityTill" binding:"omitempty"`
	AffectedProcess      *string    `json:"affectedProcess" binding:"omitempty"`
	RequiredCondition    *string    `json:"requiredCondition" binding:"omitempty,min=1"`
	ActualDeviation      *string    `json:"actualDeviation" binding:"omitempty,min=1"`
	ReasonForRequest     *string    `json:"reasonForRequest" binding:"omitempty,min=1"`
	PotentialImpact      *string    `json:"potentialImpact" binding:"omitempty,min=1"`
	ReferenceComment     *string    `json:"referenceComment" binding:"omitempty,min=1"`
	IsRequestApproved    *string    `json:"isRequestApproved" binding:"omitempty"`
	ApprovalDetails      *string    `json:"approvalDetails" binding:"omitempty"`
	IsCapaEffective      *string    `json:"isCapaEffective" binding:"omitempty"`
	EffectivenessRemarks *string    `json:"effectivenessRemarks" binding:"omitempty"`
	Status               *string    `json:"status" binding:"omitempty,oneof=DRAFT SUBMITTED"`
}

type DeviationAttachment struct {
	UUID                  string `json:"uUID" binding:"required"`
	DeviationRequestID    int    `json:"deviationRequestID" binding:"required"`
	DeviationActionPlanID int    `json:"deviationActionPlanID" binding:"omitempty"`
	AttachmentType        string `json:"attachmentType" binding:"required"`
	FilePath              string `json:"filePath" binding:"required"`
	CreatedBy             int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy             int    `json:"updatedBy" binding:"omitempty"`
}

type UpdateDeviationAttachmentRequest struct {
	UUID                  string `json:"uUID" binding:"omitempty"`
	DeviationRequestID    int    `json:"deviationRequestID" binding:"omitempty"`
	DeviationActionPlanID int    `json:"deviationActionPlanID" binding:"omitempty"`
	AttachmentType        string `json:"attachmentType" binding:"omitempty"`
	FilePath              string `json:"filePath" binding:"omitempty"`
	CreatedBy             int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy             int    `json:"updatedBy" binding:"omitempty"`
}

type DeviationActionPlan struct {
	UUID               string    `json:"uUID" binding:"required"`
	DeviationRequestID int       `json:"deviationRequestID" binding:"required"`
	PlanType           string    `json:"planType" binding:"required"`
	RootCause          string    `json:"rootCause" binding:"omitempty"`
	ActionPlan         string    `json:"actionPlan" binding:"omitempty"`
	TargetDate         time.Time `json:"targetDate" binding:"omitempty"`
	ImplementationDate time.Time `json:"implementationDate" binding:"omitempty"`
	Remark             string    `json:"remark" binding:"omitempty"`
	Status             string    `json:"status" binding:"required"`
	ResponsibleUser    int       `json:"responsibleUser" binding:"required"`
	CreatedBy          int       `json:"createdBy" binding:"required"`
}

type UpdateDeviationActionPlanRequest struct {
	UUID               string    `json:"uUID" binding:"omitempty"`
	DeviationRequestID int       `json:"deviationRequestID" binding:"omitempty"`
	PlanType           string    `json:"planType" binding:"omitempty"`
	RootCause          string    `json:"rootCause" binding:"omitempty"`
	ActionPlan         string    `json:"actionPlan" binding:"omitempty"`
	TargetDate         time.Time `json:"targetDate" binding:"omitempty"`
	ImplementationDate time.Time `json:"implementationDate" binding:"omitempty"`
	Remark             string    `json:"remark" binding:"omitempty"`
	Status             string    `json:"status" binding:"omitempty"`
	ResponsibleUser    int       `json:"responsibleUser" binding:"omitempty"`
	CreatedBy          int       `json:"createdBy" binding:"omitempty"`
}

type DeviationCftMember struct {
	DeviationRequestID   int    `json:"deviationRequestID" binding:"required"`
	DepartmentID         int    `json:"departmentID" binding:"required"`
	UserID               int    `json:"userID" binding:"required"`
	IsRequestFeasible    string `json:"isRequestFeasible" binding:"omitempty"`
	FeasibilityRemark    string `json:"feasibilityRemark" binding:"omitempty"`
	RiskStatus           string `json:"riskStatus" binding:"omitempty"`
	IsValIDationRequired string `json:"isValIDationRequired" binding:"omitempty"`
	ValIDationRemark     string `json:"valIDationRemark" binding:"omitempty"`
}

type UpdateDeviationCftMemberRequest struct {
	DeviationRequestID   int    `json:"deviationRequestID" binding:"omitempty"`
	DepartmentID         int    `json:"departmentID" binding:"omitempty"`
	UserID               int    `json:"userID" binding:"omitempty"`
	IsRequestFeasible    string `json:"isRequestFeasible" binding:"omitempty"`
	FeasibilityRemark    string `json:"feasibilityRemark" binding:"omitempty"`
	RiskStatus           string `json:"riskStatus" binding:"omitempty"`
	IsValIDationRequired string `json:"isValIDationRequired" binding:"omitempty"`
	ValIDationRemark     string `json:"valIDationRemark" binding:"omitempty"`
}

type DeviationWorkflowStep struct {
	DeviationRequestID int       `json:"deviationRequestID" binding:"required"`
	StepName           string    `json:"stepName" binding:"required"`
	SequenceNo         int       `json:"sequenceNo" binding:"required"`
	Status             string    `json:"status" binding:"required"`
	StartedAt          time.Time `json:"startedAt" binding:"omitempty"`
	CompletedAt        time.Time `json:"completedAt" binding:"omitempty"`
}

type UpdateDeviationWorkflowStepRequest struct {
	DeviationRequestID int       `json:"deviationRequestID" binding:"omitempty"`
	StepName           string    `json:"stepName" binding:"omitempty"`
	SequenceNo         int       `json:"sequenceNo" binding:"omitempty"`
	Status             string    `json:"status" binding:"omitempty"`
	StartedAt          time.Time `json:"startedAt" binding:"omitempty"`
	CompletedAt        time.Time `json:"completedAt" binding:"omitempty"`
}

type DeviationWorkflowStepsUser struct {
	DeviationWorkflowStepsID int       `json:"deviationWorkflowStepsID" binding:"required"`
	AssignedUserID           int       `json:"assignedUserID" binding:"required"`
	Status                   string    `json:"status" binding:"required"`
	AssignedAt               time.Time `json:"assignedAt" binding:"required"`
	CompletedAt              time.Time `json:"completedAt" binding:"omitempty"`
}

type UpdateDeviationWorkflowStepsUserRequest struct {
	DeviationWorkflowStepsID int       `json:"deviationWorkflowStepsID" binding:"omitempty"`
	AssignedUserID           int       `json:"assignedUserID" binding:"omitempty"`
	Status                   string    `json:"status" binding:"omitempty"`
	AssignedAt               time.Time `json:"assignedAt" binding:"omitempty"`
	CompletedAt              time.Time `json:"completedAt" binding:"omitempty"`
}

type DeviationRequestsLog struct {
	DeviationRequestID       int       `json:"deviationRequestID" binding:"required"`
	DeviationWorkflowStepsID int       `json:"deviationWorkflowStepsID" binding:"omitempty"`
	DeviationRequestNo       string    `json:"deviationRequestNo" binding:"required"`
	DeviationType            string    `json:"deviationType" binding:"required"`
	DeviationDescription     string    `json:"deviationDescription" binding:"required"`
	Criticality              string    `json:"criticality" binding:"required"`
	PlantID                  int       `json:"plantID" binding:"required"`
	BuID                     int       `json:"buID" binding:"required"`
	ProductID                int       `json:"productID" binding:"required"`
	ItemCode                 string    `json:"itemCode" binding:"required"`
	BatchNo                  string    `json:"batchNo" binding:"required"`
	AffectedQuantity         string    `json:"affectedQuantity" binding:"required"`
	SupplierName             string    `json:"supplierName" binding:"omitempty"`
	ValIDityTill             time.Time `json:"valIDityTill" binding:"omitempty"`
	AffectedProcess          string    `json:"affectedProcess" binding:"omitempty"`
	RequiredCondition        string    `json:"requiredCondition" binding:"required"`
	ActualDeviation          string    `json:"actualDeviation" binding:"required"`
	ReasonForRequest         string    `json:"reasonForRequest" binding:"required"`
	PotentialImpact          string    `json:"potentialImpact" binding:"required"`
	ReferenceComment         string    `json:"referenceComment" binding:"required"`
	IsRequestFeasible        string    `json:"isRequestFeasible" binding:"omitempty"`
	FeasibilityRemark        string    `json:"feasibilityRemark" binding:"omitempty"`
	RiskStatus               string    `json:"riskStatus" binding:"omitempty"`
	InvestigationRemark      string    `json:"investigationRemark" binding:"omitempty"`
	CapaRemark               string    `json:"capaRemark" binding:"omitempty"`
	IsRequestApproved        string    `json:"isRequestApproved" binding:"omitempty"`
	ApprovalDetails          string    `json:"approvalDetails" binding:"omitempty"`
	IsCapaEffective          string    `json:"isCapaEffective" binding:"omitempty"`
	EffectivenessRemarks     string    `json:"effectivenessRemarks" binding:"omitempty"`
	Status                   string    `json:"status" binding:"required"`
	CreatedBy                int       `json:"createdBy" binding:"omitempty"`
	UpdatedBy                int       `json:"updatedBy" binding:"omitempty"`
}

type UpdateDeviationRequestsLogRequest struct {
	DeviationRequestID       int       `json:"deviationRequestID" binding:"omitempty"`
	DeviationWorkflowStepsID int       `json:"deviationWorkflowStepsID" binding:"omitempty"`
	DeviationRequestNo       string    `json:"deviationRequestNo" binding:"omitempty"`
	DeviationType            string    `json:"deviationType" binding:"omitempty"`
	DeviationDescription     string    `json:"deviationDescription" binding:"omitempty"`
	Criticality              string    `json:"criticality" binding:"omitempty"`
	PlantID                  int       `json:"plantID" binding:"omitempty"`
	BuID                     int       `json:"buID" binding:"omitempty"`
	ProductID                int       `json:"productID" binding:"omitempty"`
	ItemCode                 string    `json:"itemCode" binding:"omitempty"`
	BatchNo                  string    `json:"batchNo" binding:"omitempty"`
	AffectedQuantity         string    `json:"affectedQuantity" binding:"omitempty"`
	SupplierName             string    `json:"supplierName" binding:"omitempty"`
	ValIDityTill             time.Time `json:"valIDityTill" binding:"omitempty"`
	AffectedProcess          string    `json:"affectedProcess" binding:"omitempty"`
	RequiredCondition        string    `json:"requiredCondition" binding:"omitempty"`
	ActualDeviation          string    `json:"actualDeviation" binding:"omitempty"`
	ReasonForRequest         string    `json:"reasonForRequest" binding:"omitempty"`
	PotentialImpact          string    `json:"potentialImpact" binding:"omitempty"`
	ReferenceComment         string    `json:"referenceComment" binding:"omitempty"`
	IsRequestFeasible        string    `json:"isRequestFeasible" binding:"omitempty"`
	FeasibilityRemark        string    `json:"feasibilityRemark" binding:"omitempty"`
	RiskStatus               string    `json:"riskStatus" binding:"omitempty"`
	InvestigationRemark      string    `json:"investigationRemark" binding:"omitempty"`
	CapaRemark               string    `json:"capaRemark" binding:"omitempty"`
	IsRequestApproved        string    `json:"isRequestApproved" binding:"omitempty"`
	ApprovalDetails          string    `json:"approvalDetails" binding:"omitempty"`
	IsCapaEffective          string    `json:"isCapaEffective" binding:"omitempty"`
	EffectivenessRemarks     string    `json:"effectivenessRemarks" binding:"omitempty"`
	Status                   string    `json:"status" binding:"omitempty"`
	CreatedBy                int       `json:"createdBy" binding:"omitempty"`
	UpdatedBy                int       `json:"updatedBy" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
