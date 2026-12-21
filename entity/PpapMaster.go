package entity

import "time"

type PpapMaster struct {
	ID          int
	UUID        string
	PpapNumber  string
	PpapPurpose string
	Description string
	PpapLevelID string
	PpapStatus  string
	Status      string
	CreatedBy   int
	UpdatedBy   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}
