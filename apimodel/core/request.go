package apimodel

import "time"


type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type User struct {
	UUID string `json:"uUID" binding:"required"`
	Email string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	IsPasswordSet string `json:"isPasswordSet" binding:"required"`
	FirstName string `json:"firstName" binding:"omitempty"`
	LastName string `json:"lastName" binding:"omitempty"`
	Status string `json:"status" binding:"required"`
	LastLoginAt time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken string `json:"sessionToken" binding:"omitempty"`
	RegisteredFromUrl string `json:"registeredFromUrl" binding:"omitempty"`
}

type UpdateUserRequest struct {
	UUID string `json:"uUID" binding:"omitempty"`
	Email string `json:"email" binding:"omitempty"`
	Password string `json:"password" binding:"omitempty"`
	IsPasswordSet string `json:"isPasswordSet" binding:"omitempty"`
	FirstName string `json:"firstName" binding:"omitempty"`
	LastName string `json:"lastName" binding:"omitempty"`
	Status string `json:"status" binding:"omitempty"`
	LastLoginAt time.Time `json:"lastLoginAt" binding:"omitempty"`
	SessionToken string `json:"sessionToken" binding:"omitempty"`
	RegisteredFromUrl string `json:"registeredFromUrl" binding:"omitempty"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
