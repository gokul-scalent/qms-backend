package apimodel

type Response struct {
	StatusCode int         `json:"code"`
	Status     string      `json:"status"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
}

type InvalidValidationError struct {
	Field string `json:"Field"`
	Msg   string `json:"Msg"`
}

type ValidationErrorResponse struct {
	StatusCode int                      `json:"code"`
	Status     string                   `json:"status"`
	Message    []InvalidValidationError `json:"message"`
	Data       interface{}              `json:"data,omitempty"`
}

// RoleResponse is the API representation of a role.
type RoleResponse struct {
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
