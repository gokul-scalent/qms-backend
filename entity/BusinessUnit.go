package entity

import "time"

type BusinessUnit struct {
	ID          int64
	Plant       Plant
	BuCode      string
	BuName      string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}
