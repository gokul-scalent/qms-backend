package entity

import "time"

type DeviationCftMember struct {
	ID                   int
	DeviationRequest     DeviationRequest
	Department           Department
	User                 User
	IsRequestFeasible    string
	FeasibilityRemark    string
	RiskStatus           string
	IsValIDationRequired string
	ValIDationRemark     string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            time.Time
}
