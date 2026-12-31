package entity

import "time"

type BusinessUnitDepartment struct {
	ID         int
	UUID       string
	Plant      Plant
	Bu         BusinessUnit
	Department Department
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}
