package apimodel

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type User struct {
	FirstName        string    `json:"firstName" binding:"required"`
	LastName         string    `json:"lastName" binding:"omitempty"`
	Mobile           string    `json:"mobile" binding:"omitempty"`
	Email            string    `json:"email" binding:"omitempty"`
	Password         string    `json:"password" binding:"omitempty"`
	IsPasswordSet    string    `json:"isPasswordSet" binding:"required"`
	ProfileImagePath string    `json:"profileImagePath" binding:"omitempty"`
	Gender           string    `json:"gender" binding:"omitempty"`
	Status           string    `json:"status" binding:"omitempty"`
	RoleID           int       `json:"roleID" binding:"omitempty"`
	RoleIDs          []int64   `json:"roleIds" binding:"omitempty,dive,gt=0"`
	LastLoginAt      time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken     string    `json:"sessionToken" binding:"omitempty"`
	CreatedByID      int       `json:"createdByID" binding:"omitempty"`
}

type UpdateUserRequest struct {
	FirstName        string    `json:"firstName" binding:"omitempty"`
	LastName         string    `json:"lastName" binding:"omitempty"`
	Mobile           string    `json:"mobile" binding:"omitempty"`
	Email            string    `json:"email" binding:"omitempty"`
	Password         string    `json:"password" binding:"omitempty"`
	IsPasswordSet    string    `json:"isPasswordSet" binding:"omitempty"`
	ProfileImagePath string    `json:"profileImagePath" binding:"omitempty"`
	Gender           string    `json:"gender" binding:"omitempty"`
	Status           string    `json:"status" binding:"omitempty"`
	RoleID           int       `json:"roleID" binding:"omitempty"`
	RoleIDs          []int64   `json:"roleIds" binding:"omitempty,dive,gt=0"`
	LastLoginAt      time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken     string    `json:"sessionToken" binding:"omitempty"`
	CreatedByID      int       `json:"createdByID" binding:"omitempty"`
}

type Role struct {
	Name   string `json:"name" binding:"required"`
	Code   string `json:"code" binding:"required"`
	Status string `json:"status" binding:"omitempty"`
}

type UpdateRoleRequest struct {
	Name   string `json:"name" binding:"omitempty"`
	Code   string `json:"code" binding:"omitempty"`
	Status string `json:"status" binding:"omitempty"`
}

// PlantRequest is the body for creating or updating a plant.
type PlantRequest struct {
	PlantCode     string `json:"plantCode" binding:"required,max=50"`
	PlantName     string `json:"plantName" binding:"required,max=150"`
	Description   string `json:"description" binding:"omitempty"`
	Address       string `json:"address" binding:"omitempty,max=255"`
	Country       string `json:"country" binding:"omitempty,max=100"`
	State         string `json:"state" binding:"omitempty,max=100"`
	City          string `json:"city" binding:"omitempty,max=100"`
	Pincode       string `json:"pincode" binding:"omitempty,max=20"`
	ContactPerson string `json:"contactPerson" binding:"omitempty,max=150"`
	ContactEmail  string `json:"contactEmail" binding:"omitempty,email,max=150"`
	ContactNumber string `json:"contactNumber" binding:"omitempty,max=30"`
	Status        string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
