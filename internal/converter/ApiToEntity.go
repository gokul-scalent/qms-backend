package converter

import (
	"strings"

	"github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
)

func FilterAPIRequestToFilterEntity(request apimodel.ListFiltersRequest) filters.ListFilter {

	tempFilters := []filters.Filter{}
	for _, v := range request.Filters {
		tempFilter := filters.Filter{
			Field:     v.Field,
			Condition: v.Condition,
		}

		var tempFilterValues []string
		for _, filterValue := range v.FilterValues {
			tempFilterValue := strings.TrimSpace(filterValue)
			tempFilterValues = append(tempFilterValues, tempFilterValue)

		}

		tempFilter.FilterValues = tempFilterValues
		tempFilters = append(tempFilters, tempFilter)
	}

	tempSorter := filters.SortOption{
		SortBy:   request.SortOption.SortBy,
		SortType: request.SortOption.SortType,
	}

	filter := filters.ListFilter{
		Page:         request.Page,
		Filters:      tempFilters,
		SortOption:   tempSorter,
		SearchString: strings.TrimSpace(request.SearchString),
	}

	return filter
}

func UserAPIToUserEntity(request *coreAPIModel.User) entity.User {
	e := entity.User{

		UUID:              request.UUID,
		Email:             request.Email,
		Password:          request.Password,
		IsPasswordSet:     request.IsPasswordSet,
		FirstName:         request.FirstName,
		LastName:          request.LastName,
		Status:            request.Status,
		LastLoginAt:       request.LastLoginAt,
		SessionToken:      request.SessionToken,
		RegisteredFromUrl: request.RegisteredFromUrl,
	}

	return e
}
func UpdateUserAPIRequestToUserEntity(request *coreAPIModel.UpdateUserRequest) entity.User {
	e := entity.User{

		UUID:              request.UUID,
		Email:             request.Email,
		Password:          request.Password,
		IsPasswordSet:     request.IsPasswordSet,
		FirstName:         request.FirstName,
		LastName:          request.LastName,
		Status:            request.Status,
		LastLoginAt:       request.LastLoginAt,
		SessionToken:      request.SessionToken,
		RegisteredFromUrl: request.RegisteredFromUrl,
	}

	return e
}

// PlantAPIToPlantEntity maps a plant request to a Plant entity, trimming whitespace
// from every string field. ID and UUID are set by the service, not the client.
func PlantAPIToPlantEntity(request *coreAPIModel.PlantRequest) entity.Plant {
	return entity.Plant{
		PlantCode:     strings.TrimSpace(request.PlantCode),
		PlantName:     strings.TrimSpace(request.PlantName),
		Description:   strings.TrimSpace(request.Description),
		Address:       strings.TrimSpace(request.Address),
		Country:       strings.TrimSpace(request.Country),
		State:         strings.TrimSpace(request.State),
		City:          strings.TrimSpace(request.City),
		Pincode:       strings.TrimSpace(request.Pincode),
		ContactPerson: strings.TrimSpace(request.ContactPerson),
		ContactEmail:  strings.TrimSpace(request.ContactEmail),
		ContactNumber: strings.TrimSpace(request.ContactNumber),
		Status:        strings.TrimSpace(request.Status),
	}
}

// BUAPIToBUEntity maps a BU request to a BusinessUnit entity, trimming
// whitespace from the string fields. ID, UUID and PlantID are set by the
// service, not the client.
func BUAPIToBUEntity(request *coreAPIModel.BURequest) entity.BusinessUnit {
	return entity.BusinessUnit{
		PlantUUID:   strings.TrimSpace(request.PlantUUID),
		Code:        strings.TrimSpace(request.Code),
		Name:        strings.TrimSpace(request.Name),
		Description: strings.TrimSpace(request.Description),
		Status:      strings.TrimSpace(request.Status),
	}
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
