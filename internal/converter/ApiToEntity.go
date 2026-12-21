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
// from every string field. ID is taken from the path by the handler, not the body.
func PlantAPIToPlantEntity(request *coreAPIModel.PlantRequest) entity.Plant {
	return entity.Plant{
		PlantName:    strings.TrimSpace(request.PlantName),
		AddressLine1: strings.TrimSpace(request.AddressLine1),
		AddressLine2: strings.TrimSpace(request.AddressLine2),
		CountryID:    request.CountryID,
		StateID:      request.StateID,
		CityID:       request.CityID,
		Pincode:      strings.TrimSpace(request.Pincode),
		Status:       strings.TrimSpace(request.Status),
	}
}

func BusinessUnitAPIToBusinessUnitEntity(request *coreAPIModel.BusinessUnit) entity.BusinessUnit {
	e := entity.BusinessUnit{

		Plant:       entity.Plant{ID: request.PlantID},
		BuCode:      request.BuCode,
		BuName:      request.BuName,
		Description: request.Description,
		Status:      request.Status,
	}

	return e
}
func UpdateBusinessUnitAPIRequestToBusinessUnitEntity(request *coreAPIModel.UpdateBusinessUnitRequest) entity.BusinessUnit {
	e := entity.BusinessUnit{

		Plant:       entity.Plant{ID: request.PlantID},
		BuCode:      request.BuCode,
		BuName:      request.BuName,
		Description: request.Description,
		Status:      request.Status,
	}

	return e
}

func DepartmentAPIToDepartmentEntity(request *coreAPIModel.Department) entity.Department {
	e := entity.Department{

		DepartmentName: request.DepartmentName,
		Status:         request.Status,
	}

	return e
}
func UpdateDepartmentAPIRequestToDepartmentEntity(request *coreAPIModel.UpdateDepartmentRequest) entity.Department {
	e := entity.Department{

		DepartmentName: request.DepartmentName,
		Status:         request.Status,
	}

	return e
}

func DocumentCategoryMasterAPIToDocumentCategoryMasterEntity(request *coreAPIModel.DocumentCategoryMaster) entity.DocumentCategoryMaster {
	e := entity.DocumentCategoryMaster{

		Level:        request.Level,
		CategoryName: request.CategoryName,
		Status:       request.Status,
	}

	return e
}
func UpdateDocumentCategoryMasterAPIRequestToDocumentCategoryMasterEntity(request *coreAPIModel.UpdateDocumentCategoryMasterRequest) entity.DocumentCategoryMaster {
	e := entity.DocumentCategoryMaster{

		Level:        request.Level,
		CategoryName: request.CategoryName,
		Status:       request.Status,
	}

	return e
}

func ManufacturingLineAPIToManufacturingLineEntity(request *coreAPIModel.ManufacturingLine) entity.ManufacturingLine {
	e := entity.ManufacturingLine{

		Name:   request.Name,
		Status: request.Status,
	}

	return e
}
func UpdateManufacturingLineAPIRequestToManufacturingLineEntity(request *coreAPIModel.UpdateManufacturingLineRequest) entity.ManufacturingLine {
	e := entity.ManufacturingLine{

		Name:   request.Name,
		Status: request.Status,
	}

	return e
}

func ProductAPIToProductEntity(request *coreAPIModel.Product) entity.Product {
	e := entity.Product{

		Plant:              entity.Plant{ID: request.PlantID},
		BuID:               request.BuID,
		ProductName:        request.ProductName,
		ProductSerialNo:    request.ProductSerialNo,
		PartNo:             request.PartNo,
		ProductDescription: request.ProductDescription,
		Status:             request.Status,
		BatchNo:            request.BatchNo,
	}

	return e
}
func UpdateProductAPIRequestToProductEntity(request *coreAPIModel.UpdateProductRequest) entity.Product {
	e := entity.Product{

		Plant:              entity.Plant{ID: request.PlantID},
		BuID:               request.BuID,
		ProductName:        request.ProductName,
		ProductSerialNo:    request.ProductSerialNo,
		PartNo:             request.PartNo,
		ProductDescription: request.ProductDescription,
		Status:             request.Status,
		BatchNo:            request.BatchNo,
	}

	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
