package entity

import "time"

// GaugeMaster is the domain representation of a gauge (IMTE) record.
// ID is the internal key and is never serialized to clients except through the
// dropdown. UUID is the public identifier. IDStem is the GaugeMaster ID prefix
// (R/<plant>/<BU>/<prefix>) set by the service on create; the repo appends the serial.
// ActorID is the acting user, set by the handler, never read from a request body.
type GaugeMaster struct {
	ID                         int64
	UUID                       string
	GaugeID                    string
	IDStem                     string
	GaugeDesc                  string
	PlantID                    int64
	PlantName                  string
	BuID                       int64
	BuCode                     string
	BuName                     string
	GaugeType                  string
	GoNogo                     string
	GaugeLocation              string
	Make                       string
	Model                      string
	SrNo                       string
	Standards                  string
	Range                      string
	LC                         string
	DeptID                     *int64
	DepartmentName             string
	PaymentConditions          string
	RegistrationDate           time.Time
	GaugeStatus                string
	Remark                     string
	CalibrationFrequencyMonths int
	LastCalibrationDate        *time.Time
	NextCalibrationDate        time.Time
	MaintenanceRequired        string
	NewlyPurchased             string
	PurchaseRemark             string
	ActorID                    int64
	CreatedByName              string
	UpdatedByName              string
	CreatedAt                  time.Time
	UpdatedAt                  *time.Time
}

// GaugeMasterListItem is one row of the gauge list.
type GaugeMasterListItem struct {
	UUID          string
	GaugeID       string
	GaugeDesc     string
	GaugeType     string
	PlantName     string
	BuName        string
	CreatedAt     time.Time
	CreatedByName string
	GaugeStatus   string
}

// GaugeMasterDropdownQuery holds the optional dropdown filters. Zero values mean "not sent".
type GaugeMasterDropdownQuery struct {
	PlantID     int64
	BuID        int64
	GaugeStatus string
	Search      string
}

// GaugeMasterDropdownItem is one entry of the gauge dropdown.
type GaugeMasterDropdownItem struct {
	ID        int64
	UUID      string
	GaugeDesc string
	GaugeID   string
}
