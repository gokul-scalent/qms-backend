package entity

import "time"

type CmsWorkflowMgmt struct {
	ID        int
	UUID      string
	BuUUID    string
	Role      Role
	User      User
	Status    string
	CreatedBy int
	UpdatedBy int
	CreatedAt time.Time
	UpdatedAt time.Time
}
