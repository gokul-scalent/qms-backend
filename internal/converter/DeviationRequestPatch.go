package converter

import (
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
)

// UpdateDeviationRequestAPIRequestToDeviationRequestPatch copies the sent (non-nil)
// fields of a PATCH body. Status is not copied: the handler turns status SUBMITTED into the submit flag.
// Plant, BU and product are carried as UUIDs; the repo resolves them to IDs.
func UpdateDeviationRequestAPIRequestToDeviationRequestPatch(request *coreAPIModel.UpdateDeviationRequestRequest) entity.DeviationRequestPatch {
	return entity.DeviationRequestPatch{
		Type:                 request.Type,
		Description:          request.Description,
		Criticality:          request.Criticality,
		PlantUUID:            request.PlantUUID,
		BuUUID:               request.BuUUID,
		ProductUUID:          request.ProductUUID,
		PartNo:               request.PartNo,
		SerialNo:             request.SerialNo,
		AffectedQuantity:     request.AffectedQuantity,
		SupplierName:         request.SupplierName,
		ValidityTill:         request.ValidityTill,
		AffectedProcess:      request.AffectedProcess,
		RequiredCondition:    request.RequiredCondition,
		ActualDeviation:      request.ActualDeviation,
		ReasonForRequest:     request.ReasonForRequest,
		PotentialImpact:      request.PotentialImpact,
		ReferenceComment:     request.ReferenceComment,
		IsRequestApproved:    request.IsRequestApproved,
		ApprovalDetails:      request.ApprovalDetails,
		IsCapaEffective:      request.IsCapaEffective,
		EffectivenessRemarks: request.EffectivenessRemarks,
	}
}
