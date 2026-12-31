
package entity

import "time"

type Functionality struct {
	ID int 
	UUID string 
	FunctionalityName string 
	Module Module 
	ApiEndpoint string 
	ApiMethod string 
	Status string 
	CreatedAt time.Time 
	UpdatedAt time.Time 
	CreatedBy int 
	UpdatedBy int 
}
