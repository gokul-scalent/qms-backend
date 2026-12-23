package entity

import "time"

// Plant is the domain representation of a plant. ID is the public identifier.
// The country, state and city names are filled when a plant is read.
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
