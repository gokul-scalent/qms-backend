package entity

import "time"

type CftMember struct {
	ID            int
	UUID          string
	Plant         Plant
	Bu            BusinessUnit
	User          User
	Department    Department
	Module        string
	DeviationType string
	Status        string
	CreatedBy     int
	UpdatedBy     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     time.Time
}
