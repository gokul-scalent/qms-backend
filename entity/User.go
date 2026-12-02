package entity

import "time"

type User struct {
	ID                string
	UUID              string
	Email             string
	Password          string
	IsPasswordSet     string
	FirstName         string
	LastName          string
	Status            string
	LastLoginAt       time.Time
	SessionToken      string
	RegisteredFromUrl string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         time.Time
}
