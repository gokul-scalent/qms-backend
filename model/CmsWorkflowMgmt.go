package model

import (
	"database/sql"
	"time"
)

type CmsWorkflowMgmt struct {
	ID         int            `db:"id"`
	UUID       sql.NullString `db:"uuid"`
	BuID       int            `db:"bu_id"`
	RoleID     int            `db:"role_id"`
	UserID     int            `db:"user_id"`
	ModuleName string         `db:"module"`
	Status     string         `db:"status"`
	CreatedBy  sql.NullInt64  `db:"created_by"`
	UpdatedBy  sql.NullInt64  `db:"updated_by"`
	CreatedAt  time.Time      `db:"created_at"`
	UpdatedAt  sql.NullTime   `db:"updated_at"`
}

var CmsWorkflowMgmtModelMap = map[string]FieldStruct{
	"ID":         {MySQLDatatype: "int", FieldName: "id"},
	"UUID":       {MySQLDatatype: "char", FieldName: "uuid"},
	"BuID":       {MySQLDatatype: "int", FieldName: "bu_id"},
	"RoleID":     {MySQLDatatype: "int", FieldName: "role_id"},
	"UserID":     {MySQLDatatype: "int", FieldName: "user_id"},
	"ModuleName": {MySQLDatatype: "enum", FieldName: "module"},
	"Status":     {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedBy":  {MySQLDatatype: "int", FieldName: "created_by"},
	"UpdatedBy":  {MySQLDatatype: "int", FieldName: "updated_by"},
	"CreatedAt":  {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":  {MySQLDatatype: "datetime", FieldName: "updated_at"},
}
