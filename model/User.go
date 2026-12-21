package model

import (
	"database/sql"
)

type User struct {
	ID               int            `db:"id"`
	FirstName        string         `db:"first_name"`
	LastName         sql.NullString `db:"last_name"`
	Mobile           sql.NullString `db:"mobile"`
	Email            sql.NullString `db:"email"`
	Password         sql.NullString `db:"password"`
	IsPasswordSet    string         `db:"is_password_set"`
	ProfileImagePath sql.NullString `db:"profile_image_path"`
	Gender           sql.NullString `db:"gender"`
	Status           sql.NullString `db:"status"`
	LastLoginAt      sql.NullTime   `db:"last_login_at"`
	SessionToken     sql.NullString `db:"session_token"`
	CreatedByID      sql.NullInt64  `db:"created_by_id"`
	CreatedBy        sql.NullString `db:"created_by"`
	CreatedAt        sql.NullTime   `db:"created_at"`
	UpdatedAt        sql.NullTime   `db:"updated_at"`
	DeletedAt        sql.NullTime   `db:"deleted_at"`

	RoleID     sql.NullInt64  `db:"role_id"`
	RoleName   sql.NullString `db:"role_name"`
	RoleCode   sql.NullString `db:"role_code"`
	RoleStatus sql.NullString `db:"role_status"`
}

var UserModelMap = map[string]FieldStruct{
	"ID":               {MySQLDatatype: "int", FieldName: "id"},
	"FirstName":        {MySQLDatatype: "varchar", FieldName: "first_name"},
	"LastName":         {MySQLDatatype: "varchar", FieldName: "last_name"},
	"FullName":         {MySQLDatatype: "varchar", FieldName: "CONCAT_WS(' ', users.first_name, users.last_name)"},
	"Mobile":           {MySQLDatatype: "varchar", FieldName: "mobile"},
	"Email":            {MySQLDatatype: "varchar", FieldName: "email"},
	"Password":         {MySQLDatatype: "varchar", FieldName: "password"},
	"IsPasswordSet":    {MySQLDatatype: "enum", FieldName: "is_password_set"},
	"ProfileImagePath": {MySQLDatatype: "varchar", FieldName: "profile_image_path"},
	"Gender":           {MySQLDatatype: "enum", FieldName: "gender"},
	"Status":           {MySQLDatatype: "enum", FieldName: "status"},
	"LastLoginAt":      {MySQLDatatype: "datetime", FieldName: "last_login_at"},
	"SessionToken":     {MySQLDatatype: "varchar", FieldName: "session_token"},
	"CreatedByID":      {MySQLDatatype: "int", FieldName: "created_by_id"},
	"CreatedBy":        {MySQLDatatype: "varchar", FieldName: "CONCAT_WS(' ', creator.first_name, creator.last_name)"},
	"CreatedAt":        {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":        {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":        {MySQLDatatype: "datetime", FieldName: "deleted_at"},
	"RoleID":           {MySQLDatatype: "int", FieldName: "r.id"}, //  use for filter of role

}
