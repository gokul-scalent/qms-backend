package model

import (
	"database/sql"
	"time"
)

// Plant is a row of the plants table.
type Plant struct {
	ID            int64          `db:"id"`
	UUID          string         `db:"uuid"`
	PlantCode     string         `db:"plant_code"`
	PlantName     string         `db:"plant_name"`
	Description   sql.NullString `db:"description"`
	Address       sql.NullString `db:"address"`
	Country       sql.NullString `db:"country"`
	State         sql.NullString `db:"state"`
	City          sql.NullString `db:"city"`
	Pincode       sql.NullString `db:"pincode"`
	ContactPerson sql.NullString `db:"contact_person"`
	ContactEmail  sql.NullString `db:"contact_email"`
	ContactNumber sql.NullString `db:"contact_number"`
	Status        string         `db:"status"`
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at"`
	DeletedAt     sql.NullTime   `db:"deleted_at"`
}

// PlantModelMap is the whitelist of fields clients may filter and sort on.
var PlantModelMap = map[string]FieldStruct{
	"PlantCode": {MySQLDatatype: "varchar", FieldName: "plant_code"},
	"PlantName": {MySQLDatatype: "varchar", FieldName: "plant_name"},
	"Status":    {MySQLDatatype: "varchar", FieldName: "status"},
	"CreatedAt": {MySQLDatatype: "timestamp", FieldName: "created_at"},
}
