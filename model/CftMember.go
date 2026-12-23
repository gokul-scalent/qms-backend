package model

import (
	"database/sql"
	"time"
)

type CftMember struct {
	ID            int            `db:"id"`
	UUID          string         `db:"uuid"`
	PlantID       int            `db:"plant_id"`
	BuID          int            `db:"bu_id"`
	UserID        int            `db:"user_id"`
	DepartmentID  int            `db:"department_id"`
	Module        string         `db:"module"`
	DeviationType sql.NullString `db:"deviation_type"`
	Status        string         `db:"status"`
	CreatedBy     sql.NullInt64  `db:"created_by"`
	UpdatedBy     sql.NullInt64  `db:"updated_by"`
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at"`
	DeletedAt     sql.NullTime   `db:"deleted_at"`
}

var CftMemberModelMap = map[string]FieldStruct{
	"ID":            {MySQLDatatype: "int", FieldName: "id"},
	"UUID":          {MySQLDatatype: "char", FieldName: "uuid"},
	"PlantID":       {MySQLDatatype: "int", FieldName: "plant_id"},
	"BuID":          {MySQLDatatype: "int", FieldName: "bu_id"},
	"UserID":        {MySQLDatatype: "int", FieldName: "user_id"},
	"DepartmentID":  {MySQLDatatype: "int", FieldName: "department_id"},
	"Module":        {MySQLDatatype: "enum", FieldName: "module"},
	"DeviationType": {MySQLDatatype: "enum", FieldName: "deviation_type"},
	"Status":        {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedBy":     {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":     {MySQLDatatype: "int", FieldName: "updated_by"},
	"CreatedAt":     {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":     {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":     {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
