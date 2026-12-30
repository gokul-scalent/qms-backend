package model

import (
	"database/sql"
	"time"
)

type GaugeMaintenancePlan struct {
	ID                  int            `db:"id"`
	UUID                sql.NullString `db:"uuid"`
	GaugeID             int            `db:"gauge_id"`
	Frequency           string         `db:"frequency"`
	ByInternal          int            `db:"by_internal"`
	ByExternal          int            `db:"by_external"`
	ChecksheetPath      sql.NullString `db:"checksheet_path"`
	Remark              sql.NullString `db:"remark"`
	LastMaintenanceDate sql.NullString `db:"last_maintenance_date"`
	CreatedBy           sql.NullInt64  `db:"created_by"`
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           sql.NullTime   `db:"updated_at"`
	DeletedAt           sql.NullTime   `db:"deleted_at"`
}

var GaugeMaintenancePlanModelMap = map[string]FieldStruct{
	"ID":                  {MySQLDatatype: "int", FieldName: "id"},
	"UUID":                {MySQLDatatype: "char", FieldName: "uuid"},
	"GaugeID":             {MySQLDatatype: "int", FieldName: "gauge_id"},
	"Frequency":           {MySQLDatatype: "enum", FieldName: "frequency"},
	"ByInternal":          {MySQLDatatype: "int", FieldName: "by_internal"},
	"ByExternal":          {MySQLDatatype: "int", FieldName: "by_external"},
	"ChecksheetPath":      {MySQLDatatype: "text", FieldName: "checksheet_path"},
	"Remark":              {MySQLDatatype: "varchar", FieldName: "remark"},
	"LastMaintenanceDate": {MySQLDatatype: "date", FieldName: "last_maintenance_date"},
	"CreatedBy":           {MySQLDatatype: "int", FieldName: "created_by"},
	"CreatedAt":           {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":           {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":           {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
