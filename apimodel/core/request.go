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
	Name   string `json:"name" binding:"required,max=150"`
	Status string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateManufacturingLineRequest struct {
	Name   string `json:"name" binding:"omitempty,max=150"`
	Status string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type Product struct {
	PlantID            int    `json:"plantID" binding:"required"`
	BuID               int    `json:"buID" binding:"required"`
	ProductName        string `json:"productName" binding:"required,max=150"`
	ProductSerialNo    string `json:"productSerialNo" binding:"omitempty,max=100"`
	PartNo             string `json:"partNo" binding:"omitempty,max=100"`
	ProductDescription string `json:"productDescription" binding:"omitempty,max=500"`
	BatchNo            string `json:"batchNo" binding:"omitempty,max=100"`
	Status             string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateProductRequest struct {
	PlantID            int    `json:"plantID" binding:"omitempty"`
	BuID               int    `json:"buID" binding:"omitempty"`
	ProductName        string `json:"productName" binding:"omitempty,max=150"`
	ProductSerialNo    string `json:"productSerialNo" binding:"omitempty,max=100"`
	PartNo             string `json:"partNo" binding:"omitempty,max=100"`
	ProductDescription string `json:"productDescription" binding:"omitempty,max=500"`
	BatchNo            string `json:"batchNo" binding:"omitempty,max=100"`
	Status             string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type CftMember struct {
	PlantID       int    `json:"plantID" binding:"required"`
	BuID          int    `json:"buID" binding:"required"`
	UserID        int    `json:"userID" binding:"required"`
	DepartmentID  int    `json:"departmentID" binding:"required"`
	Module        string `json:"module" binding:"required"`
	DeviationType string `json:"deviationType" binding:"omitempty"`
	Status        string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

type UpdateCftMemberRequest struct {
	PlantID       int    `json:"plantID" binding:"omitempty"`
	BuID          int    `json:"buID" binding:"omitempty"`
	UserID        int    `json:"userID" binding:"omitempty"`
	DepartmentID  int    `json:"departmentID" binding:"omitempty"`
	Module        string `json:"module" binding:"omitempty"`
	DeviationType string `json:"deviationType" binding:"omitempty"`
	Status        string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type PpapMaster struct {
	PpapNumber  string `json:"ppapNumber" binding:"required,max=100"`
	PpapPurpose string `json:"ppapPurpose" binding:"required,max=100"`
	Description string `json:"description" binding:"omitempty"`
	PpapLevelID string `json:"ppapLevelID" binding:"required,oneof=LEVEL_1 LEVEL_2 LEVEL_3 LEVEL_4 LEVEL_5"`
	PpapStatus  string `json:"ppapStatus" binding:"required,oneof=OK NOT_OK"`
	Status      string `json:"status" binding:"required,oneof=DRAFT SUBMITTED"`
}

type UpdatePpapMasterRequest struct {
	PpapNumber  string `json:"ppapNumber" binding:"omitempty,max=100"`
	PpapPurpose string `json:"ppapPurpose" binding:"omitempty"`
	Description string `json:"description" binding:"omitempty"`
	PpapLevelID string `json:"ppapLevelID" binding:"omitempty,oneof=LEVEL_1 LEVEL_2 LEVEL_3 LEVEL_4 LEVEL_5"`
	PpapStatus  string `json:"ppapStatus" binding:"omitempty,oneof=OK NOT_OK"`
	Status      string `json:"status" binding:"omitempty,oneof=DRAFT SUBMITTED"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
