package model

import (
	"database/sql"
	"time"
)

type Product struct {
	ID                 int            `db:"id"`
	UUID               sql.NullString `db:"uuid"`
	PlantID            int            `db:"plant_id"`
	BuID               int            `db:"bu_id"`
	ProductName        string         `db:"product_name"`
	ProductSerialNo    sql.NullString `db:"product_serial_no"`
	PartNo             sql.NullString `db:"part_no"`
	ProductDescription sql.NullString `db:"product_description"`
	Status             string         `db:"status"`
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          sql.NullTime   `db:"updated_at"`
	DeletedAt          sql.NullTime   `db:"deleted_at"`
	BatchNo            sql.NullString `db:"batch_no"`
	CreatedByID        sql.NullInt64  `db:"created_by_id"`
	CreatedByName      string         `db:"created_by_name"`
	PlantName          string         `db:"plant_name"`
	BuName             string         `db:"bu_name"`
	PlantUUID          string         `db:"plant_uuid"`
	BuUUID             string         `db:"bu_uuid"`
}

var ProductModelMap = map[string]FieldStruct{
	"ID":                 {MySQLDatatype: "int", FieldName: "id"},
	"UUID":               {MySQLDatatype: "char", FieldName: "uuid"},
	"PlantID":            {MySQLDatatype: "int", FieldName: "plant_id"},
	"BuID":               {MySQLDatatype: "int", FieldName: "bu_id"},
	"ProductName":        {MySQLDatatype: "varchar", FieldName: "product_name"},
	"ProductSerialNo":    {MySQLDatatype: "varchar", FieldName: "product_serial_no"},
	"PartNo":             {MySQLDatatype: "varchar", FieldName: "part_no"},
	"ProductDescription": {MySQLDatatype: "text", FieldName: "product_description"},
	"Status":             {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":          {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":          {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":          {MySQLDatatype: "datetime", FieldName: "deleted_at"},
	"BatchNo":            {MySQLDatatype: "varchar", FieldName: "batch_no"},
	"CreatedByName":      {MySQLDatatype: "varchar", FieldName: "CONCAT_WS(' ', creator.first_name, creator.last_name)"},
}
