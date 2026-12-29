package entity

import "time"

type GaugeMaster struct {
	ID                         int
	UUID                       string
	GaugeID                    string
	GuageDesc                  string
	Plant                      Plant
	BuID                       int
	GaugeType                  string
	GoNogo                     string
	GaugeLocation              string
	Make                       string
	Model                      string
	SrNo                       string
	Sandards                   string
	Range                      string
	LC                         string
	DeptID                     int
	PaymentConditions          string
	RegistrationDate           time.Time
	GaugeStatus                string
	Remark                     string
	CalibrationFrequencyMonths int
	LastCalibrationDate        time.Time
	NextCalibrationDate        time.Time
	MaintenanceRequired        string
	NewlyPurchased             string
	PurchaseRemark             string
	CreatedBy                  int
	UpdatedBy                  int
	GaugeMaintenancePlan       []GaugeMaintenancePlan
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	DeletedAt                  time.Time
}
