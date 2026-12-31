package commonConstants

const (
	NO_OF_RECORDS_PER_PAGE           = 10
	SESSION_TTL                      = 43200 // time to live for session in minutes (30 days)
	MYSQL_DUPLICATE_ENTRY_ERROR_CODE = 1062
)

const (
	YES                                   = "YES"
	NO                                    = "NO"
	DEVIATION_REQUEST_REVIEW_NOTIFICATION = "DEVIATION_REQUEST_REVIEW"
)

// Notification purposes sent when a workflow transition assigns a new step (R19.4).
// No template exists for them yet (task 12.3, OQ 17), so nothing is delivered for them.
const (
	DEVIATION_PQ_HEAD_APPROVAL_NOTIFICATION = "DEVIATION_PQ_HEAD_APPROVAL"
	DEVIATION_QA_MANAGER_CAPA_NOTIFICATION  = "DEVIATION_QA_MANAGER_CAPA"
)

const (
	ROLE_CODE_CFT        = "CFT"
	ROLE_CODE_INITIATOR  = "INITIATOR"
	ROLE_CODE_QA_MANAGER = "QA_MANAGER"
	// ROLE_CODE_PQ_HEAD is an ASSUMED code (design OQ4), pending business confirmation.
	ROLE_CODE_PQ_HEAD = "PLANT_QUALITY_HEAD"
)

// Deviation request statuses (deviation_requests.status).
const (
	DEVIATION_REQUEST_STATUS_DRAFT     = "DRAFT"
	DEVIATION_REQUEST_STATUS_SUBMITTED = "SUBMITTED"
	DEVIATION_REQUEST_STATUS_ACCEPTED  = "ACCEPTED"
	DEVIATION_REQUEST_STATUS_REJECTED  = "REJECTED"
)

// DEVIATION_REQUEST_NO_DRAFT_PREFIX starts the placeholder stored in deviation_requests.deviation_request_no
// for a draft (`DRAFT/<uuid>`). ASSUMED fallback for migration M3 (nullable column, design OQ 16).
// The API shows such a number as "". This is the only place that defines the placeholder.
const DEVIATION_REQUEST_NO_DRAFT_PREFIX = "DRAFT/"

// Workflow step and step-user statuses.
const (
	STEP_STATUS_PENDING     = "PENDING"
	STEP_STATUS_IN_PROGRESS = "IN_PROGRESS"
	STEP_STATUS_COMPLETED   = "COMPLETED"
	STEP_STATUS_REJECTED    = "REJECTED"

	STEP_USER_STATUS_PENDING     = "PENDING"
	STEP_USER_STATUS_IN_PROGRESS = "IN_PROGRESS"
	STEP_USER_STATUS_COMPLETED   = "COMPLETED"
	STEP_USER_STATUS_REJECTED    = "REJECTED"
)

// Deviation workflow step names (deviation_workflow_steps.step_name).
const (
	STEP_NAME_DEVIATION_REQUEST           = "DEVIATION_REQUEST"
	STEP_NAME_FEASIBILITY_RISK_ASSESSMENT = "FEASIBILITY_RISK_ASSESSMENT"
	STEP_NAME_DEVIATION_APPROVAL          = "DEVIATION_APPROVAL"
	STEP_NAME_CAPA_IMPLEMENTATION         = "CAPA_IMPLEMENTATION"
)

// Action plan types (deviation_action_plan.plan_type).
const (
	PLAN_TYPE_MITIGATION_PLAN     = "MITIGATION_PLAN"
	PLAN_TYPE_PREPARE_CAPA_PLAN   = "PREPARE_CAPA_PLAN"
	PLAN_TYPE_IMPLEMENT_CAPA_PLAN = "IMPLEMENT_CAPA_PLAN"
)

// Attachment types (deviation_attachments.attachment_type). Category mapping is ASSUMED (design OQ7).
const (
	ATTACHMENT_TYPE_DRAWING          = "DRAWING"
	ATTACHMENT_TYPE_REF_DOCUMENT     = "REF_DOCUMENT"
	ATTACHMENT_TYPE_IMMEDIATE_ACTION = "IMMEDIATE_ACTION"
	ATTACHMENT_TYPE_FEASIBILITY      = "FEASIBILITY"
	ATTACHMENT_TYPE_RISK             = "RISK"
	ATTACHMENT_TYPE_APPROVAL         = "APPROVAL"
	ATTACHMENT_TYPE_CAPA             = "CAPA"
	ATTACHMENT_TYPE_EFFECTIVENESS    = "EFFECTIVENESS"
)

// Deviation types and criticality values (deviation_requests.type, deviation_requests.criticality).
const (
	DEVIATION_TYPE_DESIGN       = "DESIGN"
	DEVIATION_TYPE_SUPPLIER     = "SUPPLIER"
	DEVIATION_TYPE_RAW_MATERIAL = "RAW_MATERIAL"
	DEVIATION_TYPE_PROCESS      = "PROCESS"
	DEVIATION_TYPE_OTHER        = "OTHER"

	DEVIATION_CRITICALITY_CRITICAL     = "CRITICAL"
	DEVIATION_CRITICALITY_NON_CRITICAL = "NON_CRITICAL"
)

// Field names reported by deviation submission validation (lowerCamelCase, as in the API).
const (
	DEVIATION_FIELD_TYPE               = "type"
	DEVIATION_FIELD_DESCRIPTION        = "description"
	DEVIATION_FIELD_PLANT              = "plant"
	DEVIATION_FIELD_BUSINESS_UNIT      = "businessUnit"
	DEVIATION_FIELD_CRITICALITY        = "criticality"
	DEVIATION_FIELD_PRODUCT            = "product"
	DEVIATION_FIELD_PART_NO            = "partNo"
	DEVIATION_FIELD_SERIAL_NO          = "serialNo"
	DEVIATION_FIELD_AFFECTED_QUANTITY  = "affectedQuantity"
	DEVIATION_FIELD_REQUIRED_CONDITION = "requiredCondition"
	DEVIATION_FIELD_ACTUAL_DEVIATION   = "actualDeviation"
	DEVIATION_FIELD_REASON             = "reasonForRequest"
	DEVIATION_FIELD_POTENTIAL_IMPACT   = "potentialImpact"
	DEVIATION_FIELD_REFERENCE_COMMENT  = "referenceComment"
	DEVIATION_FIELD_DRAWING            = "drawingAttachment"
)
