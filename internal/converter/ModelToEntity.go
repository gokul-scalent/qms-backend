package converter

import (
	"strings"
	"time"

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

func DepartmentModelToDepartmentEntity(m model.Department) entity.Department {
	e := entity.Department{

		ID:             m.ID,
		UUID:           m.UUID.String,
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
		UUID:         m.UUID.String,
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
		UUID:      m.UUID.String,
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
		UUID:               m.UUID.String,
		Plant:              entity.Plant{ID: m.PlantID, PlantName: m.PlantName},
		BuID:               m.BuID,
		ProductName:        m.ProductName,
		ProductSerialNo:    m.ProductSerialNo.String,
		PartNo:             m.PartNo.String,
		ProductDescription: m.ProductDescription.String,
		Status:             m.Status,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt.Time,
		DeletedAt:          m.DeletedAt.Time,
		BatchNo:            m.BatchNo.String,
		BuName:             m.BuName,
	}
	return e
}

func DeviationRequestModelToDeviationRequestEntity(m model.DeviationRequest) entity.DeviationRequest {
	e := entity.DeviationRequest{

		ID:                   m.ID,
		UUID:                 m.UUID.String,
		DeviationRequestNo:   m.DeviationRequestNo,
		Type:                 m.Type,
		Description:          m.Description,
		Criticality:          m.Criticality,
		Plant:                entity.Plant{ID: m.PlantID},
		BuID:                 m.BuID,
		Product:              entity.Product{ID: m.ProductID},
		AffectedQuantity:     m.AffectedQuantity,
		SupplierName:         m.SupplierName.String,
		ValidityTill:         m.ValidityTill.Time,
		AffectedProcess:      m.AffectedProcess.String,
		RequiredCondition:    m.RequiredCondition.String,
		ActualDeviation:      m.ActualDeviation.String,
		ReasonForRequest:     m.ReasonForRequest.String,
		PotentialImpact:      m.PotentialImpact.String,
		ReferenceComment:     m.ReferenceComment.String,
		IsRequestFeasible:    m.IsRequestFeasible.String,
		FeasibilityRemark:    m.FeasibilityRemark.String,
		RiskStatus:           m.RiskStatus.String,
		InvestigationRemark:  m.InvestigationRemark.String,
		CapaRemark:           m.CapaRemark.String,
		IsRequestApproved:    m.IsRequestApproved.String,
		ApprovalDetails:      m.ApprovalDetails.String,
		IsCapaEffective:      m.IsCapaEffective.String,
		EffectivenessRemarks: m.EffectivenessRemarks.String,
		Status:               m.Status,
		CreatedBy:            int(m.CreatedBy.Int64),
		UpdatedBy:            int(m.UpdatedBy.Int64),
		CreatedAt:            m.CreatedAt,
		UpdatedAt:            m.UpdatedAt,
		DeletedAt:            m.DeletedAt.Time,
	}
	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
