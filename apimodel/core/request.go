package apimodel

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type User struct {
	UUID              string    `json:"uUID" binding:"required"`
	Email             string    `json:"email" binding:"required"`
	Password          string    `json:"password" binding:"required"`
	IsPasswordSet     string    `json:"isPasswordSet" binding:"required"`
	FirstName         string    `json:"firstName" binding:"omitempty"`
	LastName          string    `json:"lastName" binding:"omitempty"`
	Status            string    `json:"status" binding:"required"`
	LastLoginAt       time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken      string    `json:"sessionToken" binding:"omitempty"`
	RegisteredFromUrl string    `json:"registeredFromUrl" binding:"omitempty"`
}

type UpdateUserRequest struct {
	UUID              string    `json:"uUID" binding:"omitempty"`
	Email             string    `json:"email" binding:"omitempty"`
	Password          string    `json:"password" binding:"omitempty"`
	IsPasswordSet     string    `json:"isPasswordSet" binding:"omitempty"`
	FirstName         string    `json:"firstName" binding:"omitempty"`
	LastName          string    `json:"lastName" binding:"omitempty"`
	Status            string    `json:"status" binding:"omitempty"`
	LastLoginAt       time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken      string    `json:"sessionToken" binding:"omitempty"`
	RegisteredFromUrl string    `json:"registeredFromUrl" binding:"omitempty"`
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

type BusinessUnit struct {
	PlantID     int64  `json:"plantID" binding:"required"`
	BuCode      string `json:"buCode" binding:"omitempty"`
	BuName      string `json:"buName" binding:"required"`
	Description string `json:"description" binding:"omitempty"`
	Status      string `json:"status" binding:"required"`
}

type UpdateBusinessUnitRequest struct {
	PlantID     int64  `json:"plantID" binding:"omitempty"`
	BuCode      string `json:"buCode" binding:"omitempty"`
	BuName      string `json:"buName" binding:"omitempty"`
	Description string `json:"description" binding:"omitempty"`
	Status      string `json:"status" binding:"omitempty"`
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
	PlantID            int64  `json:"plantID" binding:"required"`
	BuID               int    `json:"buID" binding:"required"`
	ProductName        string `json:"productName" binding:"required"`
	ProductSerialNo    string `json:"productSerialNo" binding:"required"`
	PartNo             string `json:"partNo" binding:"omitempty"`
	ProductDescription string `json:"productDescription" binding:"omitempty"`
	Status             string `json:"status" binding:"required"`
	BatchNo            string `json:"batchNo" binding:"omitempty"`
}

type UpdateProductRequest struct {
	PlantID            int64  `json:"plantID" binding:"omitempty"`
	BuID               int    `json:"buID" binding:"omitempty"`
	ProductName        string `json:"productName" binding:"omitempty"`
	ProductSerialNo    string `json:"productSerialNo" binding:"omitempty"`
	PartNo             string `json:"partNo" binding:"omitempty"`
	ProductDescription string `json:"productDescription" binding:"omitempty"`
	Status             string `json:"status" binding:"omitempty"`
	BatchNo            string `json:"batchNo" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
