package apimodel

// DeviationTimestamp is an event timestamp: {"date": "26 Dec 2026", "time": "04:30 PM"}.
// Both fields are "" when the source time is NULL or zero.
type DeviationTimestamp struct {
	Date string `json:"date"`
	Time string `json:"time"`
}

// DeviationRef is a reference to a master record by UUID and name.
type DeviationRef struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// DeviationProductRef is the product reference with its part and serial number.
type DeviationProductRef struct {
	UUID     string `json:"uuid"`
	Name     string `json:"name"`
	PartNo   string `json:"partNo"`
	SerialNo string `json:"serialNo"`
}

// DeviationPersonRef is a person shown by name only.
type DeviationPersonRef struct {
	Name string `json:"name"`
}

// DeviationAttachmentItem is an attachment in the detail response. It never carries a file path,
// bucket or object key. DownloadPath is relative to the host.
type DeviationAttachmentItem struct {
	UUID         string             `json:"uuid"`
	Category     string             `json:"category"`
	UploadedBy   string             `json:"uploadedBy"`
	UploadedAt   DeviationTimestamp `json:"uploadedAt"`
	DownloadPath string             `json:"downloadPath"`
}

// DeviationDetailWorkflowStepUser is a step assignee by name and status.
type DeviationDetailWorkflowStepUser struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// DeviationDetailWorkflowStep is one workflow step.
type DeviationDetailWorkflowStep struct {
	Name        string                            `json:"name"`
	SequenceNo  int                               `json:"sequenceNo"`
	Status      string                            `json:"status"`
	StartedAt   DeviationTimestamp                `json:"startedAt"`
	CompletedAt DeviationTimestamp                `json:"completedAt"`
	Users       []DeviationDetailWorkflowStepUser `json:"users"`
}

// DeviationWorkflow is the workflow summary of a request.
type DeviationWorkflow struct {
	CurrentStep string                        `json:"currentStep"`
	Steps       []DeviationDetailWorkflowStep `json:"steps"`
}

// DeviationDetails is the request body content shown in step 1.
type DeviationDetails struct {
	Type              string `json:"type"`
	Description       string `json:"description"`
	Criticality       string `json:"criticality"`
	AffectedQuantity  string `json:"affectedQuantity"`
	SupplierName      string `json:"supplierName"`
	ValidityTill      string `json:"validityTill"`
	AffectedProcess   string `json:"affectedProcess"`
	RequiredCondition string `json:"requiredCondition"`
	ActualDeviation   string `json:"actualDeviation"`
	ReasonForRequest  string `json:"reasonForRequest"`
	PotentialImpact   string `json:"potentialImpact"`
	ReferenceComment  string `json:"referenceComment"`
}

// DeviationCftMemberRef is a CFT member with department, shown in step 1.
type DeviationCftMemberRef struct {
	Name       string       `json:"name"`
	Department DeviationRef `json:"department"`
}

// DeviationStep1 is the initiation step.
type DeviationStep1 struct {
	Details      DeviationDetails          `json:"details"`
	Plant        DeviationRef              `json:"plant"`
	BusinessUnit DeviationRef              `json:"businessUnit"`
	Product      DeviationProductRef       `json:"product"`
	Initiator    DeviationPersonRef        `json:"initiator"`
	Attachments  []DeviationAttachmentItem `json:"attachments"`
	CftMembers   []DeviationCftMemberRef   `json:"cftMembers"`
}

// DeviationAssessment is one CFT member's assessment.
type DeviationAssessment struct {
	IsRequestFeasible    string `json:"isRequestFeasible"`
	FeasibilityRemark    string `json:"feasibilityRemark"`
	RiskStatus           string `json:"riskStatus"`
	IsValidationRequired string `json:"isValidationRequired"`
	ValidationRemark     string `json:"validationRemark"`
}

// DeviationPlanItem is an action plan in the detail response.
type DeviationPlanItem struct {
	UUID               string `json:"uuid"`
	RootCause          string `json:"rootCause"`
	ActionPlan         string `json:"actionPlan"`
	ResponsibleUser    string `json:"responsibleUser"`
	TargetDate         string `json:"targetDate"`
	ImplementationDate string `json:"implementationDate"`
	Status             string `json:"status"`
	Remark             string `json:"remark"`
}

// DeviationStep2Member is one CFT member's assessment block.
type DeviationStep2Member struct {
	Name                   string                    `json:"name"`
	Department             string                    `json:"department"`
	Status                 string                    `json:"status"`
	Assessment             DeviationAssessment       `json:"assessment"`
	FeasibilityAttachments []DeviationAttachmentItem `json:"feasibilityAttachments"`
	ValidationAttachments  []DeviationAttachmentItem `json:"validationAttachments"`
	MitigationPlans        []DeviationPlanItem       `json:"mitigationPlans"`
	Investigations         []DeviationPlanItem       `json:"investigations"`
	CapaPlans              []DeviationPlanItem       `json:"capaPlans"`
}

// DeviationStep2 is the CFT assessment step.
type DeviationStep2 struct {
	Members []DeviationStep2Member `json:"members"`
}

// DeviationStep3 is the approval step.
type DeviationStep3 struct {
	Status            string                    `json:"status"`
	IsRequestApproved string                    `json:"isRequestApproved"`
	Remark            string                    `json:"remark"`
	ApprovedBy        string                    `json:"approvedBy"`
	ApprovedAt        DeviationTimestamp        `json:"approvedAt"`
	Attachments       []DeviationAttachmentItem `json:"attachments"`
}

// DeviationStep4 is the CAPA implementation and effectiveness step.
type DeviationStep4 struct {
	Status              string                    `json:"status"`
	Plans               []DeviationPlanItem       `json:"plans"`
	ImplementationPlans []DeviationPlanItem       `json:"implementationPlans"`
	IsCapaEffective     string                    `json:"isCapaEffective"`
	Remark              string                    `json:"remark"`
	QAManager           string                    `json:"qaManager"`
	Attachments         []DeviationAttachmentItem `json:"attachments"`
}

// DeviationDetailResponse is the step-wise detail of a deviation request.
// Step3 and Step4 hold a *DeviationStep3 / *DeviationStep4 value once the step exists,
// otherwise an empty object (struct{}{}), never null.
type DeviationDetailResponse struct {
	UUID               string            `json:"uuid"`
	DeviationRequestNo string            `json:"deviationRequestNo"`
	Status             string            `json:"status"`
	Workflow           DeviationWorkflow `json:"workflow"`
	Step1              DeviationStep1    `json:"step1"`
	Step2              DeviationStep2    `json:"step2"`
	Step3              any               `json:"step3"`
	Step4              any               `json:"step4"`
}

// DeviationListResponse is the paginated deviation list.
type DeviationListResponse struct {
	TotalRecords       int                         `json:"totalRecords"`
	NoOfRecordsPerPage int                         `json:"noOfRecordsPerPage"`
	DeviationRequests  []DeviationListItemResponse `json:"deviationRequest"`
}

// DeviationListItemResponse is one row of the deviation list.
type DeviationListItemResponse struct {
	UUID               string             `json:"uuid"`
	DeviationRequestNo string             `json:"deviationRequestNo"`
	Type               string             `json:"type"`
	Criticality        string             `json:"criticality"`
	Status             string             `json:"status"`
	CurrentStep        string             `json:"currentStep"`
	Plant              DeviationRef       `json:"plant"`
	BusinessUnit       DeviationRef       `json:"businessUnit"`
	Product            DeviationRef       `json:"product"`
	Initiator          DeviationRef       `json:"initiator"`
	Approver           DeviationRef       `json:"approver"`
	ApprovedAt         DeviationTimestamp `json:"approvedAt"`
	CreatedAt          DeviationTimestamp `json:"createdAt"`
	UpdatedAt          DeviationTimestamp `json:"updatedAt"`
}
