package entity

import "time"

type Product struct {
	ID                 int
	UUID               string
	Plant              Plant
	BuID               int
	BuName             string
	ProductName        string
	ProductSerialNo    string
	PartNo             string
	ProductDescription string
	Status             string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          time.Time
	BatchNo            string
}
