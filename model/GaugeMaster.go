package model

import (
	"database/sql"
	"time"
)

type GaugeMaster struct {
	ID                         int            `db:"id"`
	UUID                       sql.NullString `db:"uuid"`
	GaugeID                    string         `db:"gauge_id"`
	GuageDesc                  string         `db:"guage_desc"`
	PlantID                    int            `db:"plant_id"`
	BuID                       int            `db:"bu_id"`
	GaugeType                  string         `db:"gauge_type"`
	GoNogo                     string         `db:"go_nogo"`
	GaugeLocation              string         `db:"gauge_location"`
	Make                       sql.NullString `db:"make"`
	Model                      sql.NullString `db:"model"`
	SrNo                       sql.NullString `db:"sr_no"`
	Sandards                   sql.NullString `db:"sandards"`
	Range                      sql.NullString `db:"range"`
	LC                         sql.NullString `db:"l_c"`
	DeptID                     sql.NullInt64  `db:"dept_id"`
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
	CreatedBy                  int            `db:"created_by"`
	UpdatedBy                  int            `db:"updated_by"`
	CreatedAt                  time.Time      `db:"created_at"`
	UpdatedAt                  sql.NullTime   `db:"updated_at"`
	DeletedAt                  sql.NullTime   `db:"deleted_at"`
}

var GaugeMasterModelMap = map[string]FieldStruct{
	"ID":                         {MySQLDatatype: "int", FieldName: "id"},
	"UUID":                       {MySQLDatatype: "char", FieldName: "uuid"},
	"GaugeID":                    {MySQLDatatype: "varchar", FieldName: "gauge_id"},
	"GuageDesc":                  {MySQLDatatype: "varchar", FieldName: "guage_desc"},
	"PlantID":                    {MySQLDatatype: "int", FieldName: "plant_id"},
	"BuID":                       {MySQLDatatype: "int", FieldName: "bu_id"},
	"GaugeType":                  {MySQLDatatype: "enum", FieldName: "gauge_type"},
	"GoNogo":                     {MySQLDatatype: "enum", FieldName: "go_nogo"},
	"GaugeLocation":              {MySQLDatatype: "enum", FieldName: "gauge_location"},
	"Make":                       {MySQLDatatype: "varchar", FieldName: "make"},
	"Model":                      {MySQLDatatype: "varchar", FieldName: "model"},
	"SrNo":                       {MySQLDatatype: "varchar", FieldName: "sr_no"},
	"Sandards":                   {MySQLDatatype: "varchar", FieldName: "sandards"},
	"Range":                      {MySQLDatatype: "varchar", FieldName: "range"},
	"LC":                         {MySQLDatatype: "varchar", FieldName: "l_c"},
	"DeptID":                     {MySQLDatatype: "int", FieldName: "dept_id"},
	"PaymentConditions":          {MySQLDatatype: "enum", FieldName: "payment_conditions"},
	"RegistrationDate":           {MySQLDatatype: "datetime", FieldName: "registration_date"},
	"GaugeStatus":                {MySQLDatatype: "enum", FieldName: "gauge_status"},
	"Remark":                     {MySQLDatatype: "varchar", FieldName: "remark"},
	"CalibrationFrequencyMonths": {MySQLDatatype: "int", FieldName: "calibration_frequency_months"},
	"LastCalibrationDate":        {MySQLDatatype: "datetime", FieldName: "last_calibration_date"},
	"NextCalibrationDate":        {MySQLDatatype: "datetime", FieldName: "next_calibration_date"},
	"MaintenanceRequired":        {MySQLDatatype: "enum", FieldName: "maintenance_required"},
	"NewlyPurchased":             {MySQLDatatype: "enum", FieldName: "newly_purchased"},
	"PurchaseRemark":             {MySQLDatatype: "varchar", FieldName: "purchase_remark"},
	"CreatedBy":                  {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":                  {MySQLDatatype: "int", FieldName: "updated_by"},
	"CreatedAt":                  {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":                  {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":                  {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
