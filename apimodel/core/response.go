package apimodel

import "time"

type LoginResponse struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Token string `json:"token"`
}

type UserResponse struct {
	ID               int            `json:"ID"`
	FirstName        string         `json:"firstName"`
	LastName         string         `json:"lastName"`
	FullName         string         `json:"fullName,omitempty"`
	Mobile           string         `json:"mobile"`
	Email            string         `json:"email"`
	IsPasswordSet    string         `json:"isPasswordSet"`
	ProfileImagePath string         `json:"profileImagePath"`
	Gender           string         `json:"gender"`
	Status           string         `json:"status"`
	Role             []RoleResponse `json:"roles"`
	LastLoginAt      string         `json:"lastLoginAt"`
	CreatedByID      int            `json:"createdByID"`
	CreatedBy        string         `json:"createdBy"`
}

type UserListResponse struct {
	TotalRecords         int            `json:"totalRecords"`
	TotalFilteredRecords int            `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int            `json:"noOfRecordsPerPage"`
	User                 []UserResponse `json:"users"`
}

type RoleResponse struct {
	ID     int    `json:"ID"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

type RoleListResponse struct {
	TotalRecords       int            `json:"totalRecords"`
	NoOfRecordsPerPage int            `json:"noOfRecordsPerPage"`
	Role               []RoleResponse `json:"roles"`
}

type ImportUsersResponse struct {
	SuccessCount int `json:"successCount"`
	FailureCount int `json:"failureCount"`
}

type PlantResponse struct {
	ID           int    `json:"-"`
	UUID         string `json:"uuid"`
	PlantName    string `json:"plantName"`
	AddressLine1 string `json:"addressLine1"`
	AddressLine2 string `json:"addressLine2"`
	CountryID    int64  `json:"countryId"`
	CountryName  string `json:"countryName"`
	StateID      int64  `json:"stateId"`
	StateName    string `json:"stateName"`
	CityID       int64  `json:"cityId"`
	CityName     string `json:"cityName"`
	Pincode      string `json:"pincode"`
	Status       string `json:"status"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type PlantListResponse struct {
	TotalRecords         int             `json:"totalRecords"`
	TotalFilteredRecords int             `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int             `json:"noOfRecordsPerPage"`
	Plants               []PlantResponse `json:"plants"`
}

type BUResponse struct {
	UUID      string `json:"uuid"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	PlantUUID string `json:"plantUuid"`
	PlantName string `json:"plantName"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type BUListResponse struct {
	TotalRecords         int          `json:"totalRecords"`
	TotalFilteredRecords int          `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int          `json:"noOfRecordsPerPage"`
	BusinessUnits        []BUResponse `json:"businessUnits"`
}

type DepartmentResponse struct {
	ID             int    `json:"-"`
	UUID           string `json:"uUID"`
	DepartmentName string `json:"departmentName"`
	Status         string `json:"status"`
}

type DepartmentListResponse struct {
	TotalRecords         int                  `json:"totalRecords"`
	TotalFilteredRecords int                  `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int                  `json:"noOfRecordsPerPage"`
	Department           []DepartmentResponse `json:"Department"`
}

type DocumentCategoryMasterResponse struct {
	ID           int    `json:"-"`
	UUID         string `json:"uUID"`
	Level        string `json:"level"`
	CategoryName string `json:"categoryName"`
	Status       string `json:"status"`
}

type DocumentCategoryMasterListResponse struct {
	TotalRecords           int `json:"totalRecords"`
	TotalFilteredRecords   int `json:"totalFilteredRecords"`
	NoOfRecordsPerPage     int `json:"noOfRecordsPerPage"`
	DocumentCategoryMaster []DocumentCategoryMasterResponse
}

type ManufacturingLineResponse struct {
	ID        int    `json:"-"`
	UUID      string `json:"uUID"`
	PlantUUID string `json:"plantUUID"`
	PlantName string `json:"plantName"`
	BuUUID    string `json:"buUUID"`
	BuName    string `json:"buName"`
	Name      string `json:"name"`
	Status    string `json:"status"`
}

type ManufacturingLineListResponse struct {
	TotalRecords         int `json:"totalRecords"`
	TotalFilteredRecords int `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int `json:"noOfRecordsPerPage"`
	ManufacturingLine    []ManufacturingLineResponse
}

type ProductResponse struct {
	ID                 int    `json:"-"`
	UUID               string `json:"uUID"`
	PlantUUID          string `json:"plantUUID"`
	PlantName          string `json:"plantName"`
	BuUUID             string `json:"buUUID"`
	BuName             string `json:"buName"`
	ProductName        string `json:"productName"`
	ProductSerialNo    string `json:"productSerialNo"`
	PartNo             string `json:"partNo"`
	ProductDescription string `json:"productDescription"`
	Status             string `json:"status"`
	BatchNo            string `json:"batchNo"`
	CreatedByName      string `json:"createdByName"`
	CreatedAt          string `json:"createdAt"`
}

type ProductListResponse struct {
	TotalRecords         int               `json:"totalRecords"`
	TotalFilteredRecords int               `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int               `json:"noOfRecordsPerPage"`
	Product              []ProductResponse `json:"product"`
}

type GaugeMasterResponse struct {
	ID                         int                            `json:"ID"`
	UUID                       string                         `json:"uUID"`
	GaugeID                    string                         `json:"gaugeID"`
	GuageDesc                  string                         `json:"guageDesc"`
	PlantID                    int                            `json:"plantID"`
	BuID                       int                            `json:"buID"`
	GaugeType                  string                         `json:"gaugeType"`
	GoNogo                     string                         `json:"goNogo"`
	GaugeLocation              string                         `json:"gaugeLocation"`
	Make                       string                         `json:"make"`
	Model                      string                         `json:"model"`
	SrNo                       string                         `json:"srNo"`
	Sandards                   string                         `json:"sandards"`
	Range                      string                         `json:"range"`
	LC                         string                         `json:"lC"`
	DeptID                     int                            `json:"deptID"`
	PaymentConditions          string                         `json:"paymentConditions"`
	RegistrationDate           time.Time                      `json:"registrationDate"`
	GaugeStatus                string                         `json:"gaugeStatus"`
	Remark                     string                         `json:"remark"`
	CalibrationFrequencyMonths int                            `json:"calibrationFrequencyMonths"`
	LastCalibrationDate        time.Time                      `json:"lastCalibrationDate"`
	NextCalibrationDate        time.Time                      `json:"nextCalibrationDate"`
	MaintenanceRequired        string                         `json:"maintenanceRequired"`
	NewlyPurchased             string                         `json:"newlyPurchased"`
	PurchaseRemark             string                         `json:"purchaseRemark"`
	CreatedBy                  int                            `json:"createdBy"`
	UpdatedBy                  int                            `json:"updatedBy"`
	GaugeMaintenancePlan       []GaugeMaintenancePlanResponse `json:"gaugeMaintenancePlan"`
}

type GaugeMasterListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	GaugeMaster        []GaugeMasterResponse
}

type GaugeMaintenancePlanResponse struct {
	ID                  int    `json:"ID"`
	UUID                string `json:"uUID"`
	GaugeID             int    `json:"gaugeID"`
	Frequency           string `json:"frequency"`
	ByInternal          int    `json:"byInternal"`
	ByExternal          int    `json:"byExternal"`
	ChecksheetPath      string `json:"checksheetPath"`
	Remark              string `json:"remark"`
	LastMaintenanceDate string `json:"lastMaintenanceDate"`
	CreatedBy           int    `json:"createdBy"`
}

type GaugeMaintenancePlanListResponse struct {
	TotalRecords         int `json:"totalRecords"`
	NoOfRecordsPerPage   int `json:"noOfRecordsPerPage"`
	GaugeMaintenancePlan []GaugeMaintenancePlanResponse
}

type PpapLevelDocumentResponse struct {
	ID           int    `json:"-"`
	UUID         string `json:"uUID"`
	DocumentName string `json:"documentName"`
	Level        string `json:"level"`
	IsMandatory  bool   `json:"isMandatory"`
	Status       string `json:"status"`
}

type PpapLevelDocumentListResponse struct {
	TotalRecords         int                         `json:"totalRecords"`
	TotalFilteredRecords int                         `json:"totalFilteredRecords"`
	NoOfRecordsPerPage   int                         `json:"noOfRecordsPerPage"`
	PpapLevelDocument    []PpapLevelDocumentResponse `json:"ppapLevelDocument"`
}

type CountryResponse struct {
	ID     int    `json:"ID,omitempty"`
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`
}

type CountryListResponse struct {
	TotalRecords       int               `json:"totalRecords"`
	NoOfRecordsPerPage int               `json:"noOfRecordsPerPage"`
	Country            []CountryResponse `json:"country"`
}

type StateResponse struct {
	ID              int             `json:"ID"`
	CountryResponse CountryResponse `json:"country,omitempty"`
	Name            string          `json:"name"`
	Status          string          `json:"status,omitempty"`
}

type StateListResponse struct {
	FilteredRecords    int             `json:"filteredRecords"`
	NoOfRecordsPerPage int             `json:"noOfRecordsPerPage"`
	State              []StateResponse `json:"states"`
}

type CityResponse struct {
	ID            int           `json:"ID"`
	StateResponse StateResponse `json:"state"`
	Name          string        `json:"name"`
	Status        string        `json:"status,omitempty"`
}

type CityListResponse struct {
	FilteredRecords    int            `json:"filteredRecords"`
	NoOfRecordsPerPage int            `json:"noOfRecordsPerPage"`
	City               []CityResponse `json:"cities"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
