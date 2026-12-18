package converter

import (
	"strings"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

func UserModelToUserEntity(m model.User) entity.User {
	return entity.User{
		ID:               m.ID,
		FirstName:        m.FirstName,
		LastName:         m.LastName.String,
		Mobile:           m.Mobile.String,
		Email:            m.Email.String,
		Password:         m.Password.String,
		IsPasswordSet:    m.IsPasswordSet,
		ProfileImagePath: m.ProfileImagePath.String,
		Gender:           m.Gender.String,
		Status:           m.Status.String,
		Role:             []entity.Role{},
		LastLoginAt:      m.LastLoginAt.Time,
		SessionToken:     m.SessionToken.String,
		CreatedByID:      int(m.CreatedByID.Int64),
		CreatedAt:        m.CreatedAt.Time,
		UpdatedAt:        m.UpdatedAt.Time,
		DeletedAt:        m.DeletedAt.Time,
	}
}

func RoleModelToRoleEntity(m model.Role) entity.Role {
	e := entity.Role{

		ID:        m.ID,
		Name:      m.Name,
		Code:      m.Code,
		Status:    m.Status.String,
		CreatedAt: m.CreatedAt.Time,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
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

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
