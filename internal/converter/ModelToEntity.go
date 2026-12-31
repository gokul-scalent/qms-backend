package converter

import (
	"database/sql"
	"strings"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

func nullStringToPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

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

func PlantModelToPlantEntity(m model.Plant) entity.Plant {

	return entity.Plant{
		ID:           m.ID,
		UUID:         m.UUID.String,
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
		UpdatedAt:    m.UpdatedAt.Time,
	}
}

func BUModelToBUEntity(m model.BusinessUnit) entity.BusinessUnit {
	return entity.BusinessUnit{
		ID:        m.ID,
		UUID:      strings.TrimSpace(m.UUID),
		PlantID:   m.PlantID,
		PlantUUID: strings.TrimSpace(m.PlantUUID),
		PlantName: strings.TrimSpace(m.PlantName),
		Code:      strings.TrimSpace(m.Code),
		Name:      strings.TrimSpace(m.Name),
		Status:    strings.TrimSpace(m.Status),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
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
	return entity.ManufacturingLine{
		ID:        m.ID,
		UUID:      m.UUID.String,
		Plant:     entity.Plant{ID: m.PlantID, UUID: m.PlantUUID, PlantName: m.PlantName},
		BuID:      m.BuID,
		BuUUID:    m.BuUUID,
		BuName:    m.BuName,
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
}

func ProductModelToProductEntity(m model.Product) entity.Product {
	return entity.Product{
		ID:                 m.ID,
		UUID:               m.UUID.String,
		Plant:              entity.Plant{ID: m.PlantID, UUID: m.PlantUUID, PlantName: m.PlantName},
		BuID:               m.BuID,
		BuUUID:             m.BuUUID,
		BuName:             m.BuName,
		ProductName:        m.ProductName,
		ProductSerialNo:    m.ProductSerialNo.String,
		PartNo:             nullStringToPointer(m.PartNo),
		ProductDescription: m.ProductDescription.String,
		Status:             m.Status,
		CreatedByName:      m.CreatedByName,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt.Time,
		DeletedAt:          m.DeletedAt.Time,
		BatchNo:            nullStringToPointer(m.BatchNo),
	}
}

func PpapLevelDocumentModelToPpapLevelDocumentEntity(m model.PpapLevelDocument) entity.PpapLevelDocument {
	return entity.PpapLevelDocument{
		ID:           m.ID,
		UUID:         m.UUID.String,
		DocumentName: m.DocumentName,
		Level:        m.Level,
		IsMandatory:  m.IsMandatory,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt.Time,
		DeletedAt:    m.DeletedAt.Time,
	}
}

func GaugeMasterModelToGaugeMasterEntity(m model.GaugeMaster) entity.GaugeMaster {
	e := entity.GaugeMaster{

		ID:                         m.ID,
		UUID:                       m.UUID.String,
		GaugeID:                    m.GaugeID,
		GuageDesc:                  m.GuageDesc,
		Plant:                      entity.Plant{ID: m.PlantID},
		BuID:                       m.BuID,
		GaugeType:                  m.GaugeType,
		GoNogo:                     m.GoNogo,
		GaugeLocation:              m.GaugeLocation,
		Make:                       m.Make.String,
		Model:                      m.Model.String,
		SrNo:                       m.SrNo.String,
		Sandards:                   m.Sandards.String,
		Range:                      m.Range.String,
		LC:                         m.LC.String,
		DeptID:                     int(m.DeptID.Int64),
		PaymentConditions:          m.PaymentConditions.String,
		RegistrationDate:           m.RegistrationDate,
		GaugeStatus:                m.GaugeStatus,
		Remark:                     m.Remark.String,
		CalibrationFrequencyMonths: m.CalibrationFrequencyMonths,
		LastCalibrationDate:        m.LastCalibrationDate,
		NextCalibrationDate:        m.NextCalibrationDate,
		MaintenanceRequired:        m.MaintenanceRequired,
		NewlyPurchased:             m.NewlyPurchased,
		PurchaseRemark:             m.PurchaseRemark.String,
		CreatedBy:                  m.CreatedBy,
		UpdatedBy:                  m.UpdatedBy,
		CreatedAt:                  m.CreatedAt,
		UpdatedAt:                  m.UpdatedAt.Time,
		DeletedAt:                  m.DeletedAt.Time,
	}
	return e
}

func GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(m model.GaugeMaintenancePlan) entity.GaugeMaintenancePlan {
	e := entity.GaugeMaintenancePlan{

		ID:                  m.ID,
		UUID:                m.UUID.String,
		GaugeID:             m.GaugeID,
		Frequency:           m.Frequency,
		ByInternal:          m.ByInternal,
		ByExternal:          m.ByExternal,
		ChecksheetPath:      m.ChecksheetPath.String,
		Remark:              m.Remark.String,
		LastMaintenanceDate: m.LastMaintenanceDate.String,
		CreatedBy:           int(m.CreatedBy.Int64),
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt.Time,
		DeletedAt:           m.DeletedAt.Time,
	}
	return e
}

func CountryModelToCountryEntity(m model.Country) entity.Country {
	e := entity.Country{

		ID:        m.ID,
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func StateModelToStateEntity(m model.State) entity.State {
	e := entity.State{

		ID:        m.ID,
		Country:   entity.Country{ID: m.CountryID},
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func CityModelToCityEntity(m model.City) entity.City {
	e := entity.City{
		ID:        m.ID,
		State:     entity.State{ID: m.StateID},
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
