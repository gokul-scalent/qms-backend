package entity

import "time"

type DeviationAttachment struct {
	ID                  int
	UUID                string
	DeviationRequest    DeviationRequest
	DeviationActionPlan DeviationActionPlan
	AttachmentType      string
	FilePath            string
	CreatedBy           int
	UpdatedBy           int
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           time.Time
}
