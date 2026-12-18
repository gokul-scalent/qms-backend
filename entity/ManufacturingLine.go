package entity

import "time"

type ManufacturingLine struct {
	ID        int
	Name      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
