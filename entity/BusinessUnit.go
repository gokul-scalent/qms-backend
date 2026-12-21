package entity

import "time"

// BusinessUnit is the domain representation of a business unit. ID and PlantID
// are internal only; UUID and PlantUUID are the public identifiers used by the
// API. PlantCode and PlantName are joined on read.
type BusinessUnit struct {
	ID          int64
	UUID        string
	PlantID     int64
	PlantUUID   string
	PlantCode   string
	PlantName   string
	Code        string
	Name        string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
