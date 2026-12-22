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
		Plant:              entity.Plant{ID: m.PlantID},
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
	}
	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// GaugeMasterModelToGaugeMasterEntity maps a gauge row (with joined names) to an entity.
// NULL columns become empty strings, a nil DeptID or a nil UpdatedAt.
func GaugeMasterModelToGaugeMasterEntity(m model.GaugeMaster) entity.GaugeMaster {
	var deptID *int64
	if m.DeptID.Valid {
		v := m.DeptID.Int64
		deptID = &v
	}
	var updatedAt *time.Time
	if m.UpdatedAt.Valid {
		v := m.UpdatedAt.Time
		updatedAt = &v
	}
	lastCalibration := m.LastCalibrationDate
	return entity.GaugeMaster{
		ID:                         m.ID,
		UUID:                       m.UUID,
		GaugeID:                    m.GaugeID,
		GaugeDesc:                  m.GaugeDesc,
		PlantID:                    m.PlantID,
		PlantName:                  m.PlantName,
		BuID:                       m.BuID,
		BuCode:                     m.BuCode,
		BuName:                     m.BuName,
		GaugeType:                  m.GaugeType,
		GoNogo:                     m.GoNogo,
		GaugeLocation:              m.GaugeLocation,
		Make:                       m.Make.String,
		Model:                      m.Model.String,
		SrNo:                       m.SrNo.String,
		Standards:                  m.Standards.String,
		Range:                      m.Range.String,
		LC:                         m.LC.String,
		DeptID:                     deptID,
		DepartmentName:             m.DepartmentName.String,
		PaymentConditions:          m.PaymentConditions.String,
		RegistrationDate:           m.RegistrationDate,
		GaugeStatus:                m.GaugeStatus,
		Remark:                     m.Remark.String,
		CalibrationFrequencyMonths: m.CalibrationFrequencyMonths,
		LastCalibrationDate:        &lastCalibration,
		NextCalibrationDate:        m.NextCalibrationDate,
		MaintenanceRequired:        m.MaintenanceRequired,
		NewlyPurchased:             m.NewlyPurchased,
		PurchaseRemark:             m.PurchaseRemark.String,
		CreatedByName:              m.CreatedByName,
		UpdatedByName:              m.UpdatedByName,
		CreatedAt:                  m.CreatedAt,
		UpdatedAt:                  updatedAt,
	}
}

// GaugeMasterListRowModelToGaugeMasterListItemEntity maps one list row.
func GaugeMasterListRowModelToGaugeMasterListItemEntity(m model.GaugeMasterListRow) entity.GaugeMasterListItem {
	return entity.GaugeMasterListItem{
		UUID:          m.UUID,
		GaugeID:       m.GaugeID,
		GaugeDesc:     m.GaugeDesc,
		GaugeType:     m.GaugeType,
		PlantName:     m.PlantName,
		BuName:        m.BuName,
		CreatedAt:     m.CreatedAt,
		CreatedByName: m.CreatedByName,
		GaugeStatus:   m.GaugeStatus,
	}
}

// GaugeMasterDropdownRowModelToGaugeMasterDropdownItemEntity maps one dropdown row.
func GaugeMasterDropdownRowModelToGaugeMasterDropdownItemEntity(m model.GaugeMasterDropdownRow) entity.GaugeMasterDropdownItem {
	return entity.GaugeMasterDropdownItem{ID: m.ID, UUID: m.UUID, GaugeDesc: m.GaugeDesc, GaugeID: m.GaugeID}
}
