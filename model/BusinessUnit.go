package model

import (
	"database/sql"
	"time"
)

type BusinessUnit struct {
	ID        int          `db:"id"`
	UUID      string       `db:"uuid"`
	PlantID   int          `db:"plant_id"`
	Code      string       `db:"code"`
	Name      string       `db:"name"`
	Status    string       `db:"status"`
	CreatedAt time.Time    `db:"created_at"`
	UpdatedAt time.Time    `db:"updated_at"`
	DeletedAt sql.NullTime `db:"deleted_at"`
	PlantUUID string       `db:"plant_uuid"`
	PlantName string       `db:"plant_name"`
}

var BUModelMap = map[string]FieldStruct{
	"Code":      {MySQLDatatype: "varchar", FieldName: "bu.code"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "bu.name"},
	"Status":    {MySQLDatatype: "varchar", FieldName: "bu.status"},
	"CreatedAt": {MySQLDatatype: "timestamp", FieldName: "bu.created_at"},
}
