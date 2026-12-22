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

// BURequest is the body for creating or updating a business unit.
type BURequest struct {
	PlantUUID   string `json:"plantUuid" binding:"required,uuid"`
	Code        string `json:"code" binding:"required,max=50"`
	Name        string `json:"name" binding:"required,max=150"`
	Description string `json:"description" binding:"omitempty"`
	Status      string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type Department struct {
	DepartmentName string `json:"departmentName" binding:"required"`
	Status         string `json:"status" binding:"required"`
}

type UpdateDepartmentRequest struct {
	DepartmentName string `json:"departmentName" binding:"omitempty"`
	Status         string `json:"status" binding:"omitempty"`
}

type DocumentCategoryMaster struct {
	Level        string `json:"level" binding:"required"`
	CategoryName string `json:"categoryName" binding:"required"`
	Status       string `json:"status" binding:"required"`
}

type UpdateDocumentCategoryMasterRequest struct {
	Level        string `json:"level" binding:"omitempty"`
	CategoryName string `json:"categoryName" binding:"omitempty"`
	Status       string `json:"status" binding:"omitempty"`
}

type ManufacturingLine struct {
	Name   string `json:"name" binding:"required"`
	Status string `json:"status" binding:"required"`
}

type UpdateManufacturingLineRequest struct {
	Name   string `json:"name" binding:"omitempty"`
	Status string `json:"status" binding:"omitempty"`
}

type Product struct {
	PlantID            int    `json:"plantID" binding:"required"`
	BuID               int    `json:"buID" binding:"required"`
	ProductName        string `json:"productName" binding:"required"`
	ProductSerialNo    string `json:"productSerialNo" binding:"omitempty"`
	PartNo             string `json:"partNo" binding:"omitempty"`
	ProductDescription string `json:"productDescription" binding:"omitempty"`
	Status             string `json:"status" binding:"required"`
	BatchNo            string `json:"batchNo" binding:"omitempty"`
}

type UpdateProductRequest struct {
	PlantID            int    `json:"plantID" binding:"omitempty"`
	BuID               int    `json:"buID" binding:"omitempty"`
	ProductName        string `json:"productName" binding:"omitempty"`
	ProductSerialNo    string `json:"productSerialNo" binding:"omitempty"`
	PartNo             string `json:"partNo" binding:"omitempty"`
	ProductDescription string `json:"productDescription" binding:"omitempty"`
	Status             string `json:"status" binding:"omitempty"`
	BatchNo            string `json:"batchNo" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// GaugeMasterRequest is the body for creating or updating a gauge. Server-owned
// values (id, uuid, gaugeId, nextCalibrationDate, createdBy, updatedBy,
// createdAt, updatedAt) are deliberately absent, so a client cannot set them.
// Dates are YYYY-MM-DD strings, parsed and checked by the handler.
// LastCalibrationDate is optional on create and required on update; the
// handler enforces that.
type GaugeMasterRequest struct {
	GaugeDesc                  string `json:"gaugeDesc" binding:"required,max=200"`
	PlantID                    int64  `json:"plantId" binding:"required,gt=0"`
	BuID                       int64  `json:"buId" binding:"required,gt=0"`
	GaugeType                  string `json:"gaugeType" binding:"required,oneof=VARIABLE ATTRIBUTE"`
	GoNogo                     string `json:"goNogo" binding:"required,oneof=YES NO"`
	GaugeLocation              string `json:"gaugeLocation" binding:"required,oneof=Incoming In-process Supplier Production"`
	Make                       string `json:"make" binding:"omitempty,max=200"`
	Model                      string `json:"model" binding:"omitempty,max=200"`
	SrNo                       string `json:"srNo" binding:"omitempty,max=200"`
	Standards                  string `json:"standards" binding:"omitempty,max=200"`
	Range                      string `json:"range" binding:"omitempty,max=200"`
	LC                         string `json:"lc" binding:"omitempty,max=200"`
	DeptID                     *int64 `json:"deptId" binding:"omitempty,gt=0"`
	PaymentConditions          string `json:"paymentConditions" binding:"omitempty,oneof='Advanced Payment (2 Months)' 'Advanced Payment (1 Month)' 'Post Calibration Payment'"`
	RegistrationDate           string `json:"registrationDate" binding:"required"`
	GaugeStatus                string `json:"gaugeStatus" binding:"required,oneof=IN_USE NOT_IN_USE IN_STOCK UNDER_CALIBRATION UNDER_MAINTENANCE"`
	Remark                     string `json:"remark" binding:"omitempty,max=200"`
	CalibrationFrequencyMonths int    `json:"calibrationFrequencyMonths" binding:"required,oneof=3 6 12 18 24"`
	LastCalibrationDate        string `json:"lastCalibrationDate" binding:"omitempty"`
	MaintenanceRequired        string `json:"maintenanceRequired" binding:"required,oneof=YES NO"`
	NewlyPurchased             string `json:"newlyPurchased" binding:"required,oneof=YES NO"`
	PurchaseRemark             string `json:"purchaseRemark" binding:"omitempty,max=500"`
}
