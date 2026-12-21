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
