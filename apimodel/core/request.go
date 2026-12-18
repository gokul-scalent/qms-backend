package apimodel

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type User struct {
	UUID              string    `json:"uUID" binding:"required"`
	Email             string    `json:"email" binding:"required"`
	Password          string    `json:"password" binding:"required"`
	IsPasswordSet     string    `json:"isPasswordSet" binding:"required"`
	FirstName         string    `json:"firstName" binding:"omitempty"`
	LastName          string    `json:"lastName" binding:"omitempty"`
	Status            string    `json:"status" binding:"required"`
	LastLoginAt       time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken      string    `json:"sessionToken" binding:"omitempty"`
	RegisteredFromUrl string    `json:"registeredFromUrl" binding:"omitempty"`
}

type UpdateUserRequest struct {
	UUID              string    `json:"uUID" binding:"omitempty"`
	Email             string    `json:"email" binding:"omitempty"`
	Password          string    `json:"password" binding:"omitempty"`
	IsPasswordSet     string    `json:"isPasswordSet" binding:"omitempty"`
	FirstName         string    `json:"firstName" binding:"omitempty"`
	LastName          string    `json:"lastName" binding:"omitempty"`
	Status            string    `json:"status" binding:"omitempty"`
	LastLoginAt       time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken      string    `json:"sessionToken" binding:"omitempty"`
	RegisteredFromUrl string    `json:"registeredFromUrl" binding:"omitempty"`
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

type BusinessUnit struct {
	PlantID     int64  `json:"plantID" binding:"required"`
	BuCode      string `json:"buCode" binding:"omitempty"`
	BuName      string `json:"buName" binding:"required"`
	Description string `json:"description" binding:"omitempty"`
	Status      string `json:"status" binding:"required"`
}

type UpdateBusinessUnitRequest struct {
	PlantID     int64  `json:"plantID" binding:"omitempty"`
	BuCode      string `json:"buCode" binding:"omitempty"`
	BuName      string `json:"buName" binding:"omitempty"`
	Description string `json:"description" binding:"omitempty"`
	Status      string `json:"status" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
