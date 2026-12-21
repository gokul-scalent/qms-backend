package converter

import (
	"strings"
	"time"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

func UserModelToUserEntity(m model.User) entity.User {
	e := entity.User{

		ID:                m.ID.String,
		UUID:              m.UUID.String,
		Email:             m.Email,
		Password:          m.Password,
		IsPasswordSet:     m.IsPasswordSet,
		FirstName:         m.FirstName.String,
		LastName:          m.LastName.String,
		Status:            m.Status,
		LastLoginAt:       m.LastLoginAt.Time,
		SessionToken:      m.SessionToken.String,
		RegisteredFromUrl: m.RegisteredFromUrl.String,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt.Time,
		DeletedAt:         m.DeletedAt.Time,
	}
	return e
}

// PlantModelToPlantEntity maps a plants row to a Plant entity, trimming strings
// and mapping NULL columns to empty strings (a NULL updated_at stays nil).
func PlantModelToPlantEntity(m model.Plant) entity.Plant {
	var updatedAt *time.Time
	if m.UpdatedAt.Valid {
		t := m.UpdatedAt.Time
		updatedAt = &t
	}
	return entity.Plant{
		ID:           m.ID,
		PlantName:    strings.TrimSpace(m.PlantName),
		AddressLine1: strings.TrimSpace(m.AddressLine1.String),
		AddressLine2: strings.TrimSpace(m.AddressLine2.String),
		CountryID:    m.CountryID,
		CountryName:  strings.TrimSpace(m.CountryName),
		StateID:      m.StateID,
		StateName:    strings.TrimSpace(m.StateName),
		CityID:       m.CityID,
		CityName:     strings.TrimSpace(m.CityName),
		Pincode:      strings.TrimSpace(m.Pincode.String),
		Status:       strings.TrimSpace(m.Status),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    updatedAt,
	}
}

func BusinessUnitModelToBusinessUnitEntity(m model.BusinessUnit) entity.BusinessUnit {
	e := entity.BusinessUnit{

		ID:          m.ID,
		Plant:       entity.Plant{ID: m.PlantID},
		BuCode:      m.BuCode,
		BuName:      m.BuName,
		Description: m.Description.String,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt.Time,
		DeletedAt:   m.DeletedAt.Time,
	}
	return e
}

func DepartmentModelToDepartmentEntity(m model.Department) entity.Department {
	e := entity.Department{

		ID:             m.ID,
		DepartmentName: m.DepartmentName,
		Status:         m.Status,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt.Time,
		DeletedAt:      m.DeletedAt.Time,
	}
	return e
}

func DocumentCategoryMasterModelToDocumentCategoryMasterEntity(m model.DocumentCategoryMaster) entity.DocumentCategoryMaster {
	e := entity.DocumentCategoryMaster{

		ID:           m.ID,
		Level:        m.Level,
		CategoryName: m.CategoryName,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt.Time,
		DeletedAt:    m.DeletedAt.Time,
	}
	return e
}

func ManufacturingLineModelToManufacturingLineEntity(m model.ManufacturingLine) entity.ManufacturingLine {
	e := entity.ManufacturingLine{

		ID:        m.ID,
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func ProductModelToProductEntity(m model.Product) entity.Product {
	e := entity.Product{

		ID:                 m.ID,
		Plant:              entity.Plant{ID: m.PlantID},
		BuID:               m.BuID,
		ProductName:        m.ProductName,
		ProductSerialNo:    m.ProductSerialNo,
		PartNo:             m.PartNo.String,
		ProductDescription: m.ProductDescription.String,
		Status:             m.Status,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt.Time,
		DeletedAt:          m.DeletedAt.Time,
		BatchNo:            m.BatchNo.String,
	}
	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
