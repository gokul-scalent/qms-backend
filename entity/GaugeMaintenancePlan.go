
package entity

import "time"

type GaugeMaintenancePlan struct {
	ID int 
	UUID string 
	GaugeID int 
	Frequency string 
	ByInternal int 
	ByExternal int 
	ChecksheetPath string 
	Remark string 
	LastMaintenanceDate string 
	CreatedBy int 
	CreatedAt time.Time 
	UpdatedAt time.Time 
	DeletedAt time.Time 
}
