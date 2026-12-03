package converter

import (
	"strings"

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
// and mapping NULL columns to empty strings.
func PlantModelToPlantEntity(m model.Plant) entity.Plant {
	return entity.Plant{
		ID:            m.ID,
		UUID:          strings.TrimSpace(m.UUID),
		PlantCode:     strings.TrimSpace(m.PlantCode),
		PlantName:     strings.TrimSpace(m.PlantName),
		Description:   strings.TrimSpace(m.Description.String),
		Address:       strings.TrimSpace(m.Address.String),
		Country:       strings.TrimSpace(m.Country.String),
		State:         strings.TrimSpace(m.State.String),
		City:          strings.TrimSpace(m.City.String),
		Pincode:       strings.TrimSpace(m.Pincode.String),
		ContactPerson: strings.TrimSpace(m.ContactPerson.String),
		ContactEmail:  strings.TrimSpace(m.ContactEmail.String),
		ContactNumber: strings.TrimSpace(m.ContactNumber.String),
		Status:        strings.TrimSpace(m.Status),
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

// BUModelToBUEntity maps a business_units row (joined with plants) to a
// BusinessUnit entity, trimming strings and unwrapping NULL columns.
func BUModelToBUEntity(m model.BusinessUnit) entity.BusinessUnit {
	return entity.BusinessUnit{
		ID:          m.ID,
		UUID:        strings.TrimSpace(m.UUID),
		PlantID:     m.PlantID,
		PlantUUID:   strings.TrimSpace(m.PlantUUID),
		PlantCode:   strings.TrimSpace(m.PlantCode),
		PlantName:   strings.TrimSpace(m.PlantName),
		Code:        strings.TrimSpace(m.Code),
		Name:        strings.TrimSpace(m.Name),
		Description: strings.TrimSpace(m.Description.String),
		Status:      strings.TrimSpace(m.Status),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
