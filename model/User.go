package model

import (
	"database/sql"
)

type User struct {
	ID               int            `db:"id"`
	UUID             sql.NullString `db:"uuid"`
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

	DepartmentID     sql.NullInt64 `db:"department_id"`
	DepartmentUUID   string        `db:"department_uuid"`
	DepartmentName   string        `db:"department_name"`
	DepartmentStatus string        `db:"department_status"`
}

var UserModelMap = map[string]FieldStruct{
	"ID":               {MySQLDatatype: "int", FieldName: "users.id"},
	"UUID":             {MySQLDatatype: "char", FieldName: "users.uuid"},
	"FirstName":        {MySQLDatatype: "varchar", FieldName: "users.first_name"},
	"LastName":         {MySQLDatatype: "varchar", FieldName: "users.last_name"},
	"FullName":         {MySQLDatatype: "varchar", FieldName: "CONCAT_WS(' ', users.first_name, users.last_name)"},
	"Mobile":           {MySQLDatatype: "varchar", FieldName: "users.mobile"},
	"Email":            {MySQLDatatype: "varchar", FieldName: "users.email"},
	"Password":         {MySQLDatatype: "varchar", FieldName: "users.password"},
	"IsPasswordSet":    {MySQLDatatype: "enum", FieldName: "users.is_password_set"},
	"ProfileImagePath": {MySQLDatatype: "varchar", FieldName: "users.profile_image_path"},
	"Gender":           {MySQLDatatype: "enum", FieldName: "users.gender"},
	"Status":           {MySQLDatatype: "enum", FieldName: "users.status"},
	"LastLoginAt":      {MySQLDatatype: "datetime", FieldName: "users.last_login_at"},
	"SessionToken":     {MySQLDatatype: "varchar", FieldName: "users.session_token"},
	"CreatedByID":      {MySQLDatatype: "int", FieldName: "users.created_by_id"},
	"CreatedBy":        {MySQLDatatype: "varchar", FieldName: "CONCAT_WS(' ', creator.first_name, creator.last_name)"},
	"CreatedAt":        {MySQLDatatype: "datetime", FieldName: "users.created_at"},
	"UpdatedAt":        {MySQLDatatype: "datetime", FieldName: "users.updated_at"},
	"DeletedAt":        {MySQLDatatype: "datetime", FieldName: "users.deleted_at"},
	"RoleID":           {MySQLDatatype: "int", FieldName: "r.id"},
	"DepartmentName":   {MySQLDatatype: "varchar", FieldName: "departments.department_name"},
}
