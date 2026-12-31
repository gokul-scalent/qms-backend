package entity

import (
	"io"
	"time"
)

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

	// Transient fields filled from S3 on single-record retrieval. Not stored in the database.
	FileName    string
	ContentType string
	Data        []byte
}

// DeviationAttachmentView is one attachment of the deviation detail read.
// FilePath is internal (used to fetch the object) and must never be returned to the API.
type DeviationAttachmentView struct {
	UUID           string
	AttachmentType string
	FilePath       string
	CreatedAt      time.Time
	// CreatedBy is the uploader's internal user ID, used only to attribute the file to a CFT member. Zero when unknown.
	CreatedBy      int
	UploaderName   string
	ActionPlanUUID string
}

// AttachmentInput is one uploaded file of a create request, before it is stored.
type AttachmentInput struct {
	Body           io.Reader
	Size           int64
	FileName       string
	DeclaredType   string
	AttachmentType string
	ActionPlanUUID string
}
