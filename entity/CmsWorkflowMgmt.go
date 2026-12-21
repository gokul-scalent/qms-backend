
package entity

import "time"

type CmsWorkflowMgmt struct {
	ID int 
	UUID string 
	BuID int 
	Role Role 
	User User 
	Status string 
	CreatedBy int 
	UpdatedBy int 
	CreatedAt time.Time 
	UpdatedAt time.Time 
}
