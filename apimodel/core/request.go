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


type CmsWorkflowMgmt struct {
	UUID string `json:"uUID" binding:"required"`
	BuID int `json:"buID" binding:"required"`
	RoleID int `json:"roleID" binding:"required"`
	UserID int `json:"userID" binding:"required"`
	Status string `json:"status" binding:"required"`
	CreatedBy int `json:"createdBy" binding:"omitempty"`
	UpdatedBy int `json:"updatedBy" binding:"omitempty"`
}

type UpdateCmsWorkflowMgmtRequest struct {
	UUID string `json:"uUID" binding:"omitempty"`
	BuID int `json:"buID" binding:"omitempty"`
	RoleID int `json:"roleID" binding:"omitempty"`
	UserID int `json:"userID" binding:"omitempty"`
	Status string `json:"status" binding:"omitempty"`
	CreatedBy int `json:"createdBy" binding:"omitempty"`
	UpdatedBy int `json:"updatedBy" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
