package converter

import (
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

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
