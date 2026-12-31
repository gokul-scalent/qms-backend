package apimodel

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

type BUDPlantResponse struct {
	UUID      string `json:"uuid"`
	PlantName string `json:"plantName"`
	Address   string `json:"address"`
	Status    string `json:"status"`
}

type BUDBusinessUnitResponse struct {
	UUID   string `json:"uuid"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type BUDDepartmentResponse struct {
	UUID           string `json:"uUID"`
	DepartmentName string `json:"departmentName"`
	Status         string `json:"status"`
}

type BusinessUnitDepartmentResponse struct {
	UUID       string                  `json:"uUID"`
	Plant      BUDPlantResponse        `json:"plant"`
	Bu         BUDBusinessUnitResponse `json:"bu"`
	Department BUDDepartmentResponse   `json:"department"`
}

type BusinessUnitDepartmentListResponse struct {
	TotalRecords           int                              `json:"totalRecords"`
	TotalFilteredRecords   int                              `json:"totalFilteredRecords"`
	NoOfRecordsPerPage     int                              `json:"noOfRecordsPerPage"`
	BusinessUnitDepartment []BusinessUnitDepartmentResponse `json:"businessUnitDepartments"`
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
