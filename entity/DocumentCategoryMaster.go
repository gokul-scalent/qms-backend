package entity

import "time"

type DocumentCategoryMaster struct {
	ID           int
	Level        string
	CategoryName string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    time.Time
}
