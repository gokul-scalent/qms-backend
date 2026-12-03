package model

import (
	"database/sql"
	"time"
)

// BusinessUnit is a row of the business_units table, joined with plants
// for the public plant identifiers (plant_uuid, plant_code, plant_name).
type BusinessUnit struct {
	ID          int64          `db:"id"`
	UUID        string         `db:"uuid"`
	PlantID     int64          `db:"plant_id"`
	Code        string         `db:"code"`
	Name        string         `db:"name"`
	Description sql.NullString `db:"description"`
	Status      string         `db:"status"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
	DeletedAt   sql.NullTime   `db:"deleted_at"`
	PlantUUID   string         `db:"plant_uuid"`
	PlantCode   string         `db:"plant_code"`
	PlantName   string         `db:"plant_name"`
}

// BUModelMap is the whitelist of fields clients may filter and sort on.
// FieldName values are column-qualified because every list query joins plants.
var BUModelMap = map[string]FieldStruct{
	"Code":      {MySQLDatatype: "varchar", FieldName: "bu.code"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "bu.name"},
	"Status":    {MySQLDatatype: "varchar", FieldName: "bu.status"},
	"CreatedAt": {MySQLDatatype: "timestamp", FieldName: "bu.created_at"},
}
