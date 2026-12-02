package apimodel

import "time"


type LoginResponse struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Token string `json:"token"`
}
type UserResponse struct {
	ID string `json:"ID"`
	UUID string `json:"uUID"`
	Email string `json:"email"`
	Password string `json:"password"`
	IsPasswordSet string `json:"isPasswordSet"`
	FirstName string `json:"firstName"`
	LastName string `json:"lastName"`
	Status string `json:"status"`
	LastLoginAt time.Time `json:"lastLoginAt"`
	SessionToken string `json:"sessionToken"`
	RegisteredFromUrl string `json:"registeredFromUrl"`
}

type UserListResponse struct {
	TotalRecords      	 int        	            `json:"totalRecords"`
	NoOfRecordsPerPage 	 int               	     `json:"noOfRecordsPerPage"`
	User 	[]UserResponse
}


//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
