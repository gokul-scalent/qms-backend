package apimodel

import "time"

type LoginResponse struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Token string `json:"token"`
}

type UserResponse struct {
	ID               int            `json:"ID"`
	FirstName        string         `json:"firstName"`
	LastName         string         `json:"lastName"`
	FullName         string         `json:"fullName,omitempty"`
	Mobile           string         `json:"mobile"`
	Email            string         `json:"email"`
	IsPasswordSet    string         `json:"isPasswordSet"`
	ProfileImagePath string         `json:"profileImagePath"`
	Gender           string         `json:"gender"`
	Status           string         `json:"status"`
	Role             []RoleResponse `json:"roles"`
	LastLoginAt      string         `json:"lastLoginAt"`
	CreatedByID      int            `json:"createdByID"`
	CreatedBy        string         `json:"createdBy"`
}

type UserListResponse struct {
	TotalRecords         int            `json:"totalRecords"`
	TotalFilteredRecords int            `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int            `json:"noOfRecordsPerPage"`
	User                 []UserResponse `json:"users"`
}

type RoleResponse struct {
	ID     int    `json:"ID"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

type RoleListResponse struct {
	TotalRecords       int            `json:"totalRecords"`
	NoOfRecordsPerPage int            `json:"noOfRecordsPerPage"`
	Role               []RoleResponse `json:"roles"`
}

type ImportUsersResponse struct {
	SuccessCount int `json:"successCount"`
	FailureCount int `json:"failureCount"`
}

type PlantResponse struct {
	ID           int    `json:"-"`
	UUID         string `json:"uuid"`
	PlantName    string `json:"plantName"`
	AddressLine1 string `json:"addressLine1"`
	AddressLine2 string `json:"addressLine2"`
	CountryID    int64  `json:"countryId"`
	CountryName  string `json:"countryName"`
	StateID      int64  `json:"stateId"`
	StateName    string `json:"stateName"`
	CityID       int64  `json:"cityId"`
	CityName     string `json:"cityName"`
	Pincode      string `json:"pincode"`
	Status       string `json:"status"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type PlantListResponse struct {
	TotalRecords         int             `json:"totalRecords"`
	TotalFilteredRecords int             `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int             `json:"noOfRecordsPerPage"`
	Plants               []PlantResponse `json:"plants"`
}

type BUResponse struct {
	UUID      string `json:"uuid"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	PlantUUID string `json:"plantUuid"`
	PlantName string `json:"plantName"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type BUListResponse struct {
	TotalRecords         int          `json:"totalRecords"`
	TotalFilteredRecords int          `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int          `json:"noOfRecordsPerPage"`
	BusinessUnits        []BUResponse `json:"businessUnits"`
}

type DepartmentResponse struct {
	ID             int    `json:"-"`
	UUID           string `json:"uUID"`
	DepartmentName string `json:"departmentName"`
	Status         string `json:"status"`
}

type DepartmentListResponse struct {
	TotalRecords         int                  `json:"totalRecords"`
	TotalFilteredRecords int                  `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int                  `json:"noOfRecordsPerPage"`
	Department           []DepartmentResponse `json:"Department"`
}

type DocumentCategoryMasterResponse struct {
	ID           int    `json:"-"`
	UUID         string `json:"uUID"`
	Level        string `json:"level"`
	CategoryName string `json:"categoryName"`
	Status       string `json:"status"`
}

type DocumentCategoryMasterListResponse struct {
	TotalRecords           int `json:"totalRecords"`
	TotalFilteredRecords   int `json:"totalFilteredRecords"`
	NoOfRecordsPerPage     int `json:"noOfRecordsPerPage"`
	DocumentCategoryMaster []DocumentCategoryMasterResponse
}

type ManufacturingLineResponse struct {
	ID        int    `json:"-"`
	UUID      string `json:"uUID"`
	PlantUUID string `json:"plantUUID"`
	PlantName string `json:"plantName"`
	BuUUID    string `json:"buUUID"`
	BuName    string `json:"buName"`
	Name      string `json:"name"`
	Status    string `json:"status"`
}

type ManufacturingLineListResponse struct {
	TotalRecords         int `json:"totalRecords"`
	TotalFilteredRecords int `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int `json:"noOfRecordsPerPage"`
	ManufacturingLine    []ManufacturingLineResponse
}

type ProductResponse struct {
	ID                 int    `json:"-"`
	UUID               string `json:"uUID"`
	PlantUUID          string `json:"plantUUID"`
	PlantName          string `json:"plantName"`
	BuUUID             string `json:"buUUID"`
	BuName             string `json:"buName"`
	ProductName        string `json:"productName"`
	ProductSerialNo    string `json:"productSerialNo"`
	PartNo             string `json:"partNo"`
	ProductDescription string `json:"productDescription"`
	Status             string `json:"status"`
	BatchNo            string `json:"batchNo"`
	CreatedByName      string `json:"createdByName"`
	CreatedAt          string `json:"createdAt"`
}

type ProductListResponse struct {
	TotalRecords         int               `json:"totalRecords"`
	TotalFilteredRecords int               `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int               `json:"noOfRecordsPerPage"`
	Product              []ProductResponse `json:"product"`
}

type GaugeMasterResponse struct {
	ID                         int                            `json:"ID"`
	UUID                       string                         `json:"uUID"`
	GaugeID                    string                         `json:"gaugeID"`
	GuageDesc                  string                         `json:"guageDesc"`
	PlantID                    int                            `json:"plantID"`
	BuID                       int                            `json:"buID"`
	GaugeType                  string                         `json:"gaugeType"`
	GoNogo                     string                         `json:"goNogo"`
	GaugeLocation              string                         `json:"gaugeLocation"`
	Make                       string                         `json:"make"`
	Model                      string                         `json:"model"`
	SrNo                       string                         `json:"srNo"`
	Sandards                   string                         `json:"sandards"`
	Range                      string                         `json:"range"`
	LC                         string                         `json:"lC"`
	DeptID                     int                            `json:"deptID"`
	PaymentConditions          string                         `json:"paymentConditions"`
	RegistrationDate           time.Time                      `json:"registrationDate"`
	GaugeStatus                string                         `json:"gaugeStatus"`
	Remark                     string                         `json:"remark"`
	CalibrationFrequencyMonths int                            `json:"calibrationFrequencyMonths"`
	LastCalibrationDate        time.Time                      `json:"lastCalibrationDate"`
	NextCalibrationDate        time.Time                      `json:"nextCalibrationDate"`
	MaintenanceRequired        string                         `json:"maintenanceRequired"`
	NewlyPurchased             string                         `json:"newlyPurchased"`
	PurchaseRemark             string                         `json:"purchaseRemark"`
	CreatedBy                  int                            `json:"createdBy"`
	UpdatedBy                  int                            `json:"updatedBy"`
	GaugeMaintenancePlan       []GaugeMaintenancePlanResponse `json:"gaugeMaintenancePlan"`
}

type GaugeMasterListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	GaugeMaster        []GaugeMasterResponse
}

type GaugeMaintenancePlanResponse struct {
	ID                  int    `json:"ID"`
	UUID                string `json:"uUID"`
	GaugeID             int    `json:"gaugeID"`
	Frequency           string `json:"frequency"`
	ByInternal          int    `json:"byInternal"`
	ByExternal          int    `json:"byExternal"`
	ChecksheetPath      string `json:"checksheetPath"`
	Remark              string `json:"remark"`
	LastMaintenanceDate string `json:"lastMaintenanceDate"`
	CreatedBy           int    `json:"createdBy"`
}

type GaugeMaintenancePlanListResponse struct {
	TotalRecords         int `json:"totalRecords"`
	NoOfRecordsPerPage   int `json:"noOfRecordsPerPage"`
	GaugeMaintenancePlan []GaugeMaintenancePlanResponse
}

type PpapLevelDocumentResponse struct {
	ID           int    `json:"-"`
	UUID         string `json:"uUID"`
	DocumentName string `json:"documentName"`
	Level        string `json:"level"`
	IsMandatory  bool   `json:"isMandatory"`
	Status       string `json:"status"`
}

type PpapLevelDocumentListResponse struct {
	TotalRecords         int                         `json:"totalRecords"`
	TotalFilteredRecords int                         `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int                         `json:"noOfRecordsPerPage"`
	PpapLevelDocument    []PpapLevelDocumentResponse `json:"ppapLevelDocument"`
}

type CountryResponse struct {
	ID     int    `json:"ID,omitempty"`
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`
}

type CountryListResponse struct {
	TotalRecords       int               `json:"totalRecords"`
	NoOfRecordsPerPage int               `json:"noOfRecordsPerPage"`
	Country            []CountryResponse `json:"country"`
}

type StateResponse struct {
	ID              int             `json:"ID"`
	CountryResponse CountryResponse `json:"country,omitempty"`
	Name            string          `json:"name"`
	Status          string          `json:"status,omitempty"`
}

type StateListResponse struct {
	FilteredRecords    int             `json:"filteredRecords"`
	NoOfRecordsPerPage int             `json:"noOfRecordsPerPage"`
	State              []StateResponse `json:"states"`
}

type CityResponse struct {
	ID            int           `json:"ID"`
	StateResponse StateResponse `json:"state"`
	Name          string        `json:"name"`
	Status        string        `json:"status,omitempty"`
}

type CityListResponse struct {
	FilteredRecords    int            `json:"filteredRecords"`
	NoOfRecordsPerPage int            `json:"noOfRecordsPerPage"`
	City               []CityResponse `json:"cities"`
}

type DeviationRequestResponse struct {
	ID                   int       `json:"-"`
	UUID                 string    `json:"uUID"`
	DeviationRequestNo   string    `json:"deviationRequestNo"`
	Type                 string    `json:"type"`
	Description          string    `json:"description"`
	Criticality          string    `json:"criticality"`
	PlantID              int       `json:"plantID"`
	BuID                 int       `json:"buID"`
	ProductID            int       `json:"productID"`
	AffectedQuantity     string    `json:"affectedQuantity"`
	SupplierName         string    `json:"supplierName"`
	ValidityTill         time.Time `json:"validityTill"`
	AffectedProcess      string    `json:"affectedProcess"`
	RequiredCondition    string    `json:"requiredCondition"`
	ActualDeviation      string    `json:"actualDeviation"`
	ReasonForRequest     string    `json:"reasonForRequest"`
	PotentialImpact      string    `json:"potentialImpact"`
	ReferenceComment     string    `json:"referenceComment"`
	IsRequestFeasible    string    `json:"isRequestFeasible"`
	FeasibilityRemark    string    `json:"feasibilityRemark"`
	RiskStatus           string    `json:"riskStatus"`
	InvestigationRemark  string    `json:"investigationRemark"`
	CapaRemark           string    `json:"capaRemark"`
	IsRequestApproved    string    `json:"isRequestApproved"`
	ApprovalDetails      string    `json:"approvalDetails"`
	IsCapaEffective      string    `json:"isCapaEffective"`
	EffectivenessRemarks string    `json:"effectivenessRemarks"`
	Status               string    `json:"status"`
	CreatedBy            int       `json:"createdBy"`
	UpdatedBy            int       `json:"updatedBy"`
	// Attachments is a pointer so nil (list output) is omitted while a pointer to an
	// empty slice (single GET with no attachments) is serialized as [].
	Attachments *[]DeviationRequestAttachmentResponse `json:"attachments,omitempty"`
}

// DeviationRequestAttachmentResponse is an attachment returned inline with a deviation request.
// It never exposes the bucket, object key or file path.
type DeviationRequestAttachmentResponse struct {
	UUID                  string `json:"uUID"`
	AttachmentType        string `json:"attachmentType"`
	DeviationActionPlanID *int   `json:"deviationActionPlanId,omitempty"`
	FileName              string `json:"fileName,omitempty"`
	ContentType           string `json:"contentType"`
	FileData              string `json:"fileData"`
}

type DeviationRequestListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	DeviationRequest   []DeviationRequestResponse
}

type DeviationAttachmentResponse struct {
	ID                    int    `json:"ID"`
	UUID                  string `json:"uUID"`
	DeviationRequestID    int    `json:"deviationRequestID"`
	DeviationActionPlanID int    `json:"deviationActionPlanID"`
	AttachmentType        string `json:"attachmentType"`
	FilePath              string `json:"filePath"`
	CreatedBy             int    `json:"createdBy"`
	UpdatedBy             int    `json:"updatedBy"`
}

type DeviationAttachmentListResponse struct {
	TotalRecords        int `json:"totalRecords"`
	NoOfRecordsPerPage  int `json:"noOfRecordsPerPage"`
	DeviationAttachment []DeviationAttachmentResponse
}

type DeviationActionPlanResponse struct {
	ID                 int       `json:"ID"`
	UUID               string    `json:"uUID"`
	DeviationRequestID int       `json:"deviationRequestID"`
	PlanType           string    `json:"planType"`
	RootCause          string    `json:"rootCause"`
	ActionPlan         string    `json:"actionPlan"`
	TargetDate         time.Time `json:"targetDate"`
	ImplementationDate time.Time `json:"implementationDate"`
	Remark             string    `json:"remark"`
	Status             string    `json:"status"`
	ResponsibleUser    int       `json:"responsibleUser"`
	CreatedBy          int       `json:"createdBy"`
}

type DeviationActionPlanListResponse struct {
	TotalRecords        int `json:"totalRecords"`
	NoOfRecordsPerPage  int `json:"noOfRecordsPerPage"`
	DeviationActionPlan []DeviationActionPlanResponse
}

type DeviationCftMemberResponse struct {
	ID                   int    `json:"ID"`
	DeviationRequestID   int    `json:"deviationRequestID"`
	DepartmentID         int    `json:"departmentID"`
	UserID               int    `json:"userID"`
	IsRequestFeasible    string `json:"isRequestFeasible"`
	FeasibilityRemark    string `json:"feasibilityRemark"`
	RiskStatus           string `json:"riskStatus"`
	IsValIDationRequired string `json:"isValIDationRequired"`
	ValIDationRemark     string `json:"valIDationRemark"`
}

type DeviationCftMemberListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	DeviationCftMember []DeviationCftMemberResponse
}

type DeviationWorkflowStepResponse struct {
	ID                 int       `json:"ID"`
	DeviationRequestID int       `json:"deviationRequestID"`
	StepName           string    `json:"stepName"`
	SequenceNo         int       `json:"sequenceNo"`
	Status             string    `json:"status"`
	StartedAt          time.Time `json:"startedAt"`
	CompletedAt        time.Time `json:"completedAt"`
}

type DeviationWorkflowStepListResponse struct {
	TotalRecords          int `json:"totalRecords"`
	NoOfRecordsPerPage    int `json:"noOfRecordsPerPage"`
	DeviationWorkflowStep []DeviationWorkflowStepResponse
}

type DeviationWorkflowStepsUserResponse struct {
	ID                       int       `json:"ID"`
	DeviationWorkflowStepsID int       `json:"deviationWorkflowStepsID"`
	AssignedUserID           int       `json:"assignedUserID"`
	Status                   string    `json:"status"`
	AssignedAt               time.Time `json:"assignedAt"`
	CompletedAt              time.Time `json:"completedAt"`
}

type DeviationWorkflowStepsUserListResponse struct {
	TotalRecords               int `json:"totalRecords"`
	NoOfRecordsPerPage         int `json:"noOfRecordsPerPage"`
	DeviationWorkflowStepsUser []DeviationWorkflowStepsUserResponse
}

type DeviationRequestsLogResponse struct {
	ID                       int       `json:"ID"`
	DeviationRequestID       int       `json:"deviationRequestID"`
	DeviationWorkflowStepsID int       `json:"deviationWorkflowStepsID"`
	DeviationRequestNo       string    `json:"deviationRequestNo"`
	DeviationType            string    `json:"deviationType"`
	DeviationDescription     string    `json:"deviationDescription"`
	Criticality              string    `json:"criticality"`
	PlantID                  int       `json:"plantID"`
	BuID                     int       `json:"buID"`
	ProductID                int       `json:"productID"`
	ItemCode                 string    `json:"itemCode"`
	BatchNo                  string    `json:"batchNo"`
	AffectedQuantity         string    `json:"affectedQuantity"`
	SupplierName             string    `json:"supplierName"`
	ValIDityTill             time.Time `json:"valIDityTill"`
	AffectedProcess          string    `json:"affectedProcess"`
	RequiredCondition        string    `json:"requiredCondition"`
	ActualDeviation          string    `json:"actualDeviation"`
	ReasonForRequest         string    `json:"reasonForRequest"`
	PotentialImpact          string    `json:"potentialImpact"`
	ReferenceComment         string    `json:"referenceComment"`
	IsRequestFeasible        string    `json:"isRequestFeasible"`
	FeasibilityRemark        string    `json:"feasibilityRemark"`
	RiskStatus               string    `json:"riskStatus"`
	InvestigationRemark      string    `json:"investigationRemark"`
	CapaRemark               string    `json:"capaRemark"`
	IsRequestApproved        string    `json:"isRequestApproved"`
	ApprovalDetails          string    `json:"approvalDetails"`
	IsCapaEffective          string    `json:"isCapaEffective"`
	EffectivenessRemarks     string    `json:"effectivenessRemarks"`
	Status                   string    `json:"status"`
	CreatedBy                int       `json:"createdBy"`
	UpdatedBy                int       `json:"updatedBy"`
}

type DeviationRequestsLogListResponse struct {
	TotalRecords         int `json:"totalRecords"`
	NoOfRecordsPerPage   int `json:"noOfRecordsPerPage"`
	DeviationRequestsLog []DeviationRequestsLogResponse
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
