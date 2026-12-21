package apimodel

import "time"

type LoginResponse struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Token string `json:"token"`
}
type UserResponse struct {
	ID                string    `json:"ID"`
	UUID              string    `json:"uUID"`
	Email             string    `json:"email"`
	Password          string    `json:"password"`
	IsPasswordSet     string    `json:"isPasswordSet"`
	FirstName         string    `json:"firstName"`
	LastName          string    `json:"lastName"`
	Status            string    `json:"status"`
	LastLoginAt       time.Time `json:"lastLoginAt"`
	SessionToken      string    `json:"sessionToken"`
	RegisteredFromUrl string    `json:"registeredFromUrl"`
}

type UserListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	User               []UserResponse
}

// PlantResponse is the API representation of a plant. UpdatedAt is null until the plant is updated.
type PlantResponse struct {
	ID           int64      `json:"id"`
	PlantName    string     `json:"plantName"`
	AddressLine1 string     `json:"addressLine1"`
	AddressLine2 string     `json:"addressLine2"`
	CountryID    int64      `json:"countryId"`
	CountryName  string     `json:"countryName"`
	StateID      int64      `json:"stateId"`
	StateName    string     `json:"stateName"`
	CityID       int64      `json:"cityId"`
	CityName     string     `json:"cityName"`
	Pincode      string     `json:"pincode"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    *time.Time `json:"updatedAt"`
}

type PlantListResponse struct {
	TotalRecords       int             `json:"totalRecords"`
	NoOfRecordsPerPage int             `json:"noOfRecordsPerPage"`
	Plants             []PlantResponse `json:"plants"`
}

type BusinessUnitResponse struct {
	ID          int64  `json:"ID"`
	PlantID     int64  `json:"plantID"`
	BuCode      string `json:"buCode"`
	BuName      string `json:"buName"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type BusinessUnitListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	BusinessUnit       []BusinessUnitResponse
}

type DepartmentResponse struct {
	ID             int    `json:"ID"`
	DepartmentName string `json:"departmentName"`
	Status         string `json:"status"`
}

type DepartmentListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	Department         []DepartmentResponse
}

type DocumentCategoryMasterResponse struct {
	ID           int    `json:"ID"`
	Level        string `json:"level"`
	CategoryName string `json:"categoryName"`
	Status       string `json:"status"`
}

type DocumentCategoryMasterListResponse struct {
	TotalRecords           int `json:"totalRecords"`
	NoOfRecordsPerPage     int `json:"noOfRecordsPerPage"`
	DocumentCategoryMaster []DocumentCategoryMasterResponse
}

type ManufacturingLineResponse struct {
	ID     int    `json:"ID"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type ManufacturingLineListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	ManufacturingLine  []ManufacturingLineResponse
}

type ProductResponse struct {
	ID                 int    `json:"ID"`
	PlantID            int64  `json:"plantID"`
	BuID               int    `json:"buID"`
	ProductName        string `json:"productName"`
	ProductSerialNo    string `json:"productSerialNo"`
	PartNo             string `json:"partNo"`
	ProductDescription string `json:"productDescription"`
	Status             string `json:"status"`
	BatchNo            string `json:"batchNo"`
}

type ProductListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	Product            []ProductResponse
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
