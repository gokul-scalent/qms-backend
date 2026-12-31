package entity

import "time"

type DeviationRequest struct {
	ID                   int
	UUID                 string
	DeviationRequestNo   string
	Type                 string
	Description          string
	Criticality          string
	Plant                Plant
	BuID                 int
	Product              Product
	AffectedQuantity     string
	SupplierName         string
	ValidityTill         time.Time
	AffectedProcess      string
	RequiredCondition    string
	ActualDeviation      string
	ReasonForRequest     string
	PotentialImpact      string
	ReferenceComment     string
	IsRequestFeasible    string
	FeasibilityRemark    string
	RiskStatus           string
	InvestigationRemark  string
	CapaRemark           string
	IsRequestApproved    string
	ApprovalDetails      string
	IsCapaEffective      string
	EffectivenessRemarks string
	Status               string
	CreatedBy            int
	UpdatedBy            int
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            time.Time
	Attachments          []DeviationAttachment
}
