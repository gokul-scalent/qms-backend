package entity

import "time"

type DeviationRequestsLog struct {
	ID                     int
	DeviationRequest       DeviationRequest
	DeviationWorkflowSteps DeviationWorkflowStep
	DeviationRequestNo     string
	DeviationType          string
	DeviationDescription   string
	Criticality            string
	Plant                  Plant
	BuID                   int
	Product                Product
	ItemCode               string
	BatchNo                string
	AffectedQuantity       string
	SupplierName           string
	ValIDityTill           time.Time
	AffectedProcess        string
	RequiredCondition      string
	ActualDeviation        string
	ReasonForRequest       string
	PotentialImpact        string
	ReferenceComment       string
	IsRequestFeasible      string
	FeasibilityRemark      string
	RiskStatus             string
	InvestigationRemark    string
	CapaRemark             string
	IsRequestApproved      string
	ApprovalDetails        string
	IsCapaEffective        string
	EffectivenessRemarks   string
	Status                 string
	CreatedBy              int
	UpdatedBy              int
	CreatedAt              time.Time
	UpdatedAt              time.Time
}
