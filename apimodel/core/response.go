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

// PlantResponse is the API representation of a plant. UpdatedAt is null until the plant is updated.
type PlantResponse struct {
	ID           int        `json:"id"`
	PlantName    string     `json:"plantName"`
	AddressLine1 string     `json:"addressLine1"`
	AddressLine2 string     `json:"addressLine2"`
	CountryID    int64      `json:"countryId"`
	CountryName  string     `json:"countryName"`
	StateID      int64      `json:"stateId"`
	StateName    string     `json:"stateName"`
	CityID       int64      `json:"cityId"`
	CityName     string     `json:"cityName"`
	Pincode      string     `json:"pincode"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    *time.Time `json:"updatedAt"`
}

type PlantListResponse struct {
	TotalRecords       int             `json:"totalRecords"`
	NoOfRecordsPerPage int             `json:"noOfRecordsPerPage"`
	Plants             []PlantResponse `json:"plants"`
}

// BUResponse exposes the business unit's public uuid plus its plant's
// uuid, code and name; numeric ids are not exposed.
type BUResponse struct {
	UUID        string    `json:"uuid"`
	PlantUUID   string    `json:"plantUuid"`
	PlantCode   string    `json:"plantCode"`
	PlantName   string    `json:"plantName"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type BUListResponse struct {
	TotalRecords       int          `json:"totalRecords"`
	NoOfRecordsPerPage int          `json:"noOfRecordsPerPage"`
	BusinessUnits      []BUResponse `json:"businessUnits"`
}

type DepartmentResponse struct {
	ID             int    `json:"-"`
	UUID           string `json:"uUID"`
	DepartmentName string `json:"departmentName"`
	Status         string `json:"status"`
}

type DepartmentListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	Department         []DepartmentResponse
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
	NoOfRecordsPerPage     int `json:"noOfRecordsPerPage"`
	DocumentCategoryMaster []DocumentCategoryMasterResponse
}

type ManufacturingLineResponse struct {
	ID     int    `json:"-"`
	UUID   string `json:"uUID"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type ManufacturingLineListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	ManufacturingLine  []ManufacturingLineResponse
}

type ProductResponse struct {
	ID                 int    `json:"-"`
	UUID               string `json:"uUID"`
	PlantID            int    `json:"plantID"`
	BuID               int    `json:"buID"`
	ProductName        string `json:"productName"`
	ProductSerialNo    string `json:"productSerialNo"`
	PartNo             string `json:"partNo"`
	ProductDescription string `json:"productDescription"`
	Status             string `json:"status"`
	BatchNo            string `json:"batchNo"`
}

type ProductListResponse struct {
	TotalRecords       int `json:"totalRecords"`
	NoOfRecordsPerPage int `json:"noOfRecordsPerPage"`
	Product            []ProductResponse
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

// GaugeMasterResponse is the API representation of one gauge. Plant and business
// unit numeric ids are included because the form needs them to pre-fill the
// dependent dropdowns. The gauge's own id and user ids are never exposed.
// UpdatedAt is null until the gauge is updated.
type GaugeMasterResponse struct {
	UUID                       string     `json:"uuid"`
	GaugeID                    string     `json:"gaugeId"`
	GaugeDesc                  string     `json:"gaugeDesc"`
	PlantID                    int64      `json:"plantId"`
	PlantName                  string     `json:"plantName"`
	BuID                       int64      `json:"buId"`
	BuCode                     string     `json:"buCode"`
	BuName                     string     `json:"buName"`
	GaugeType                  string     `json:"gaugeType"`
	GoNogo                     string     `json:"goNogo"`
	GaugeLocation              string     `json:"gaugeLocation"`
	Make                       string     `json:"make"`
	Model                      string     `json:"model"`
	SrNo                       string     `json:"srNo"`
	Standards                  string     `json:"standards"`
	Range                      string     `json:"range"`
	LC                         string     `json:"lc"`
	DeptID                     *int64     `json:"deptId"`
	DepartmentName             string     `json:"departmentName"`
	PaymentConditions          string     `json:"paymentConditions"`
	RegistrationDate           string     `json:"registrationDate"`
	GaugeStatus                string     `json:"gaugeStatus"`
	Remark                     string     `json:"remark"`
	CalibrationFrequencyMonths int        `json:"calibrationFrequencyMonths"`
	LastCalibrationDate        string     `json:"lastCalibrationDate"`
	NextCalibrationDate        string     `json:"nextCalibrationDate"`
	MaintenanceRequired        string     `json:"maintenanceRequired"`
	NewlyPurchased             string     `json:"newlyPurchased"`
	PurchaseRemark             string     `json:"purchaseRemark"`
	CreatedByName              string     `json:"createdByName"`
	UpdatedByName              string     `json:"updatedByName"`
	CreatedAt                  time.Time  `json:"createdAt"`
	UpdatedAt                  *time.Time `json:"updatedAt"`
}

// GaugeMasterListItem is one row of the gauge list.
type GaugeMasterListItem struct {
	UUID          string    `json:"uuid"`
	GaugeID       string    `json:"gaugeId"`
	GaugeDesc     string    `json:"gaugeDesc"`
	GaugeType     string    `json:"gaugeType"`
	PlantName     string    `json:"plantName"`
	BuName        string    `json:"buName"`
	CreatedAt     time.Time `json:"createdAt"`
	CreatedByName string    `json:"createdByName"`
	GaugeStatus   string    `json:"gaugeStatus"`
}

// GaugeMasterListResponse is the paginated gauge list.
type GaugeMasterListResponse struct {
	TotalRecords       int                   `json:"totalRecords"`
	NoOfRecordsPerPage int                   `json:"noOfRecordsPerPage"`
	GaugeMasters       []GaugeMasterListItem `json:"gauges"`
}

// GaugeMasterDropdownItem is the light gauge shape for dropdowns: exactly these four keys.
type GaugeMasterDropdownItem struct {
	ID        int64  `json:"id"`
	UUID      string `json:"uuid"`
	GaugeDesc string `json:"gaugeDesc"`
	GaugeID   string `json:"gaugeId"`
}
