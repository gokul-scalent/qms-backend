package model

import (
	"database/sql"
	"time"
)

// GaugeMaster is a row of gauge_master joined with the plant, business unit,
// department and user names used by the detail view.
type GaugeMaster struct {
	ID                         int64          `db:"id"`
	UUID                       string         `db:"uuid"`
	GaugeID                    string         `db:"gauge_id"`
	GaugeDesc                  string         `db:"gauge_desc"`
	PlantID                    int64          `db:"plant_id"`
	PlantName                  string         `db:"plant_name"`
	BuID                       int64          `db:"bu_id"`
	BuCode                     string         `db:"bu_code"`
	BuName                     string         `db:"bu_name"`
	GaugeType                  string         `db:"gauge_type"`
	GoNogo                     string         `db:"go_nogo"`
	GaugeLocation              string         `db:"gauge_location"`
	Make                       sql.NullString `db:"make"`
	Model                      sql.NullString `db:"model"`
	SrNo                       sql.NullString `db:"sr_no"`
	Standards                  sql.NullString `db:"standards"`
	Range                      sql.NullString `db:"range"`
	LC                         sql.NullString `db:"l_c"`
	DeptID                     sql.NullInt64  `db:"dept_id"`
	DepartmentName             sql.NullString `db:"department_name"`
	PaymentConditions          sql.NullString `db:"payment_conditions"`
	RegistrationDate           time.Time      `db:"registration_date"`
	GaugeStatus                string         `db:"gauge_status"`
	Remark                     sql.NullString `db:"remark"`
	CalibrationFrequencyMonths int            `db:"calibration_frequency_months"`
	LastCalibrationDate        time.Time      `db:"last_calibration_date"`
	NextCalibrationDate        time.Time      `db:"next_calibration_date"`
	MaintenanceRequired        string         `db:"maintenance_required"`
	NewlyPurchased             string         `db:"newly_purchased"`
	PurchaseRemark             sql.NullString `db:"purchase_remark"`
	CreatedBy                  int64          `db:"created_by"`
	UpdatedBy                  int64          `db:"updated_by"`
	CreatedByName              string         `db:"created_by_name"`
	UpdatedByName              string         `db:"updated_by_name"`
	CreatedAt                  time.Time      `db:"created_at"`
	UpdatedAt                  sql.NullTime   `db:"updated_at"`
	DeletedAt                  sql.NullTime   `db:"deleted_at"`
}

// GaugeMasterListRow is one row of the gauge list query.
type GaugeMasterListRow struct {
	UUID          string    `db:"uuid"`
	GaugeID       string    `db:"gauge_id"`
	GaugeDesc     string    `db:"gauge_desc"`
	GaugeType     string    `db:"gauge_type"`
	PlantName     string    `db:"plant_name"`
	BuName        string    `db:"bu_name"`
	CreatedAt     time.Time `db:"created_at"`
	CreatedByName string    `db:"created_by_name"`
	GaugeStatus   string    `db:"gauge_status"`
}

// GaugeMasterDropdownRow is one row of the gauge dropdown query (no joins).
type GaugeMasterDropdownRow struct {
	ID        int64  `db:"id"`
	UUID      string `db:"uuid"`
	GaugeDesc string `db:"gauge_desc"`
	GaugeID   string `db:"gauge_id"`
}

// GaugeMasterModelMap is the whitelist of fields clients may filter and sort on.
// Field names are qualified with the gauge_master alias (g). The handler
// narrows filters and sorts further (requirement 5.4 and 5.5); NextCalibrationDate
// is listed here so a due-date filter can be enabled later without a model change.
var GaugeMasterModelMap = map[string]FieldStruct{
	"GaugeID":             {MySQLDatatype: "varchar", FieldName: "g.gauge_id"},
	"GaugeDesc":           {MySQLDatatype: "varchar", FieldName: "g.gauge_desc"},
	"PlantID":             {MySQLDatatype: "int", FieldName: "g.plant_id"},
	"BuID":                {MySQLDatatype: "int", FieldName: "g.bu_id"},
	"GaugeType":           {MySQLDatatype: "enum", FieldName: "g.gauge_type"},
	"GaugeStatus":         {MySQLDatatype: "enum", FieldName: "g.gauge_status"},
	"GaugeLocation":       {MySQLDatatype: "enum", FieldName: "g.gauge_location"},
	"NextCalibrationDate": {MySQLDatatype: "datetime", FieldName: "g.next_calibration_date"},
	"CreatedAt":           {MySQLDatatype: "datetime", FieldName: "g.created_at"},
}
