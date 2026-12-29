package entity

import "time"

type ManufacturingLine struct {
	ID        int
	UUID      string
	Plant     Plant
	BuID      int
	BuUUID    string
	BuName    string
	Name      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
