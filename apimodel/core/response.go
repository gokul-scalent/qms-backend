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

// PlantResponse exposes the plant's public uuid; the numeric id is not exposed.
type PlantResponse struct {
	UUID          string    `json:"uuid"`
	PlantCode     string    `json:"plantCode"`
	PlantName     string    `json:"plantName"`
	Description   string    `json:"description"`
	Address       string    `json:"address"`
	Country       string    `json:"country"`
	State         string    `json:"state"`
	City          string    `json:"city"`
	Pincode       string    `json:"pincode"`
	ContactPerson string    `json:"contactPerson"`
	ContactEmail  string    `json:"contactEmail"`
	ContactNumber string    `json:"contactNumber"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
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

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
