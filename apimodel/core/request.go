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

type Module struct {
	UUID       string `json:"uUID" binding:"required"`
	ModuleName string `json:"moduleName" binding:"required"`
	Status     string `json:"status" binding:"required"`
	CreatedBy  int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy  int    `json:"updatedBy" binding:"omitempty"`
}

type UpdateModuleRequest struct {
	UUID       string `json:"uUID" binding:"omitempty"`
	ModuleName string `json:"moduleName" binding:"omitempty"`
	Status     string `json:"status" binding:"omitempty"`
	CreatedBy  int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy  int    `json:"updatedBy" binding:"omitempty"`
}

type Functionality struct {
	UUID              string `json:"uUID" binding:"required"`
	FunctionalityName string `json:"functionalityName" binding:"required"`
	ModuleID          int    `json:"moduleID" binding:"required"`
	ApiEndpoint       string `json:"apiEndpoint" binding:"required"`
	ApiMethod         string `json:"apiMethod" binding:"required"`
	Status            string `json:"status" binding:"required"`
	CreatedBy         int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy         int    `json:"updatedBy" binding:"omitempty"`
}

type UpdateFunctionalityRequest struct {
	UUID              string `json:"uUID" binding:"omitempty"`
	FunctionalityName string `json:"functionalityName" binding:"omitempty"`
	ModuleID          int    `json:"moduleID" binding:"omitempty"`
	ApiEndpoint       string `json:"apiEndpoint" binding:"omitempty"`
	ApiMethod         string `json:"apiMethod" binding:"omitempty"`
	Status            string `json:"status" binding:"omitempty"`
	CreatedBy         int    `json:"createdBy" binding:"omitempty"`
	UpdatedBy         int    `json:"updatedBy" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
