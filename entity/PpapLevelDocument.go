package entity

import "time"

type PpapLevelDocument struct {
	ID           int
	UUID         string
	DocumentName string
	Level        string
	IsMandatory  string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    time.Time
}
