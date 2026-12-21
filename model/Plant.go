package model

import (
	"database/sql"
	"time"
)

// Plant is a row of the plants table joined with the names of its country,
// state and city.
type Plant struct {
	ID           int            `db:"id"`
	PlantName    string         `db:"plant_name"`
	AddressLine1 sql.NullString `db:"address_line_1"`
	AddressLine2 sql.NullString `db:"address_line_2"`
	CountryID    int64          `db:"country_id"`
	CountryName  string         `db:"country_name"`
	StateID      int64          `db:"state_id"`
	StateName    string         `db:"state_name"`
	CityID       int64          `db:"city_id"`
	CityName     string         `db:"city_name"`
	Pincode      sql.NullString `db:"pincode"`
	Status       string         `db:"status"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    sql.NullTime   `db:"updated_at"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

// PlantModelMap is the whitelist of fields clients may filter and sort on.
// Field names are qualified with the plants alias (p) because list queries join
// other tables that also have status and created_at columns.
var PlantModelMap = map[string]FieldStruct{
	"PlantName": {MySQLDatatype: "varchar", FieldName: "p.plant_name"},
	"Status":    {MySQLDatatype: "enum", FieldName: "p.status"},
	"CountryID": {MySQLDatatype: "int", FieldName: "p.country_id"},
	"StateID":   {MySQLDatatype: "int", FieldName: "p.state_id"},
	"CityID":    {MySQLDatatype: "int", FieldName: "p.city_id"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "p.created_at"},
}
