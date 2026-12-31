package entity

import "time"

type Module struct {
	ID         int
	UUID       string
	ModuleName string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	CreatedBy  int
	UpdatedBy  int
}
