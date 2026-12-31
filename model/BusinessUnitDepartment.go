package model

import (
	"database/sql"
	"time"
)

type BusinessUnitDepartment struct {
	ID               int          `db:"id"`
	UUID             string       `db:"uuid"`
	PlantID          int          `db:"plant_id"`
	BuID             int          `db:"bu_id"`
	DepartmentID     int          `db:"department_id"`
	CreatedAt        time.Time    `db:"created_at"`
	UpdatedAt        sql.NullTime `db:"updated_at"`
	DeletedAt        sql.NullTime `db:"deleted_at"`
	PlantUUID        string       `db:"plant_uuid"`
	PlantName        string       `db:"plant_name"`
	PlantAddress     string       `db:"plant_address"`
	PlantStatus      string       `db:"plant_status"`
	BuUUID           string       `db:"bu_uuid"`
	BuCode           string       `db:"bu_code"`
	BuName           string       `db:"bu_name"`
	BuStatus         string       `db:"bu_status"`
	DepartmentUUID   string       `db:"department_uuid"`
	DepartmentName   string       `db:"department_name"`
	DepartmentStatus string       `db:"department_status"`
}

var BusinessUnitDepartmentModelMap = map[string]FieldStruct{
	"ID":             {MySQLDatatype: "int", FieldName: "business_unit_departments.id"},
	"UUID":           {MySQLDatatype: "char", FieldName: "business_unit_departments.uuid"},
	"PlantID":        {MySQLDatatype: "int", FieldName: "business_unit_departments.plant_id"},
	"BuID":           {MySQLDatatype: "int", FieldName: "business_unit_departments.bu_id"},
	"DepartmentID":   {MySQLDatatype: "int", FieldName: "business_unit_departments.department_id"},
	"PlantName":      {MySQLDatatype: "varchar", FieldName: "plants.plant_name"},
	"BuName":         {MySQLDatatype: "varchar", FieldName: "business_units.name"},
	"DepartmentName": {MySQLDatatype: "varchar", FieldName: "departments.department_name"},
	"CreatedAt":      {MySQLDatatype: "datetime", FieldName: "business_unit_departments.created_at"},
	"UpdatedAt":      {MySQLDatatype: "datetime", FieldName: "business_unit_departments.updated_at"},
}
