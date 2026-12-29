package entity

import "time"

type BusinessUnit struct {
	ID        int64
	UUID      string
	PlantID   int
	PlantUUID string
	PlantName string
	Code      string
	Name      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
