package entity

import "time"

type Plant struct {
	ID           int
	UUID         string
	PlantName    string
	AddressLine1 string
	AddressLine2 string
	CountryID    int64
	CountryName  string
	StateID      int64
	StateName    string
	CityID       int64
	CityName     string
	Pincode      string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}
