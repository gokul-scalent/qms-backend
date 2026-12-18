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

// BUResponse exposes the business unit's public uuid plus its plant's
// uuid, code and name; numeric ids are not exposed.
type BUResponse struct {
	UUID        string    `json:"uuid"`
	PlantUUID   string    `json:"plantUuid"`
	PlantCode   string    `json:"plantCode"`
	PlantName   string    `json:"plantName"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type BUListResponse struct {
	TotalRecords       int          `json:"totalRecords"`
	NoOfRecordsPerPage int          `json:"noOfRecordsPerPage"`
	BusinessUnits      []BUResponse `json:"businessUnits"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
