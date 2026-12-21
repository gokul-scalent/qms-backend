package entity

import "time"

type Department struct {
	ID             int
	UUID           string
	DepartmentName string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      time.Time
}
