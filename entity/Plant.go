package entity

import "time"

// Plant is the domain representation of a plant. ID is internal only;
// UUID is the public identifier used by the API.
type Plant struct {
	ID            int64
	UUID          string
	PlantCode     string
	PlantName     string
	Description   string
	Address       string
	Country       string
	State         string
	City          string
	Pincode       string
	ContactPerson string
	ContactEmail  string
	ContactNumber string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
