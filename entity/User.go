package entity

import "time"

type PlantRoleAssignment struct {
	PlantCode string
	RoleCode  string
	PlantID   int64
	RoleID    int64
}

type User struct {
	ID               int
	UUID             string
	FirstName        string
	LastName         string
	FullName         string
	Mobile           string
	Email            string
	Password         string
	IsPasswordSet    string
	ProfileImagePath string
	Gender           string
	Status           string
	LastLoginAt      time.Time
	SessionToken     string
	CreatedByID      int
	CreatedBy        string
	Role             []Role
	Department       Department
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        time.Time

	PlantRoles []PlantRoleAssignment
}
