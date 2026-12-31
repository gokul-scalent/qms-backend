package entity

import "time"

type City struct {
	ID        int
	State     State
	Name      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
