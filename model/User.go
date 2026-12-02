package model

import (
	"database/sql"
	"time"
)

type User struct {
	ID                sql.NullString `db:"id"`
	UUID              sql.NullString `db:"uuid"`
	Email             string         `db:"email"`
	Password          string         `db:"password"`
	IsPasswordSet     string         `db:"is_password_set"`
	FirstName         sql.NullString `db:"first_name"`
	LastName          sql.NullString `db:"last_name"`
	Status            string         `db:"status"`
	LastLoginAt       sql.NullTime   `db:"last_login_at"`
	SessionToken      sql.NullString `db:"session_token"`
	RegisteredFromUrl sql.NullString `db:"registered_from_url"`
	CreatedAt         time.Time      `db:"created_at"`
	UpdatedAt         sql.NullTime   `db:"updated_at"`
	DeletedAt         sql.NullTime   `db:"deleted_at"`
}

var UserModelMap = map[string]FieldStruct{
	"ID":                {MySQLDatatype: "bigint", FieldName: "id"},
	"UUID":              {MySQLDatatype: "char", FieldName: "uuid"},
	"Email":             {MySQLDatatype: "varchar", FieldName: "email"},
	"Password":          {MySQLDatatype: "varchar", FieldName: "password"},
	"IsPasswordSet":     {MySQLDatatype: "enum", FieldName: "is_password_set"},
	"FirstName":         {MySQLDatatype: "varchar", FieldName: "first_name"},
	"LastName":          {MySQLDatatype: "varchar", FieldName: "last_name"},
	"Status":            {MySQLDatatype: "enum", FieldName: "status"},
	"LastLoginAt":       {MySQLDatatype: "datetime", FieldName: "last_login_at"},
	"SessionToken":      {MySQLDatatype: "varchar", FieldName: "session_token"},
	"RegisteredFromUrl": {MySQLDatatype: "varchar", FieldName: "registered_from_url"},
	"CreatedAt":         {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":         {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":         {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
