package converter

import (
	apimodel "github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
)

func UserEntityToUserAPIModelResponse(e entity.User) coreAPIModel.UserResponse {
	list := coreAPIModel.UserResponse{

		ID:                e.ID,
		UUID:              e.UUID,
		Email:             e.Email,
		Password:          e.Password,
		IsPasswordSet:     e.IsPasswordSet,
		FirstName:         e.FirstName,
		LastName:          e.LastName,
		Status:            e.Status,
		LastLoginAt:       e.LastLoginAt,
		SessionToken:      e.SessionToken,
		RegisteredFromUrl: e.RegisteredFromUrl,
	}
	return list
}

// RoleToRoleResponse maps a Role entity to its API representation.
// A NULL description is normalized to an empty string.
func RoleToRoleResponse(r entity.Role) apimodel.RoleResponse {
	return apimodel.RoleResponse{
		ID:          r.ID,
		Code:        r.Code,
		Name:        r.Name,
		Description: r.Description.String,
	}
}

// RolesToRoleResponses maps roles preserving order. Empty input yields an empty, non-nil slice.
func RolesToRoleResponses(roles []entity.Role) []apimodel.RoleResponse {
	responses := make([]apimodel.RoleResponse, 0, len(roles))
	for _, r := range roles {
		responses = append(responses, RoleToRoleResponse(r))
	}
	return responses
}

// PlantEntityToPlantAPIModelResponse maps a Plant entity to its API representation.
// The numeric ID is not exposed; the UUID is the public identifier.
func PlantEntityToPlantAPIModelResponse(e entity.Plant) coreAPIModel.PlantResponse {
	return coreAPIModel.PlantResponse{
		UUID:          e.UUID,
		PlantCode:     e.PlantCode,
		PlantName:     e.PlantName,
		Description:   e.Description,
		Address:       e.Address,
		Country:       e.Country,
		State:         e.State,
		City:          e.City,
		Pincode:       e.Pincode,
		ContactPerson: e.ContactPerson,
		ContactEmail:  e.ContactEmail,
		ContactNumber: e.ContactNumber,
		Status:        e.Status,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}

// BUEntityToBUResponse maps a BusinessUnit entity to its API representation,
// including the joined plant identifiers.
func BUEntityToBUResponse(e entity.BusinessUnit) coreAPIModel.BUResponse {
	return coreAPIModel.BUResponse{
		UUID:        e.UUID,
		PlantUUID:   e.PlantUUID,
		PlantCode:   e.PlantCode,
		PlantName:   e.PlantName,
		Code:        e.Code,
		Name:        e.Name,
		Description: e.Description,
		Status:      e.Status,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
