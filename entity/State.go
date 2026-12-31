package entity

import "time"

type State struct {
	ID        int
	Country   Country
	Name      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
