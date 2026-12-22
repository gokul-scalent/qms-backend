package main

import "github.com/scalent.io/qms-backend/services/core/service"

// NewGaugeMasterReferenceCheckers returns the checkers that can block a gauge delete.
// It is empty until the Calibration, Maintenance and Requisition modules exist;
// each of them then appends its own checker here.
func NewGaugeMasterReferenceCheckers() []service.GaugeMasterReferenceChecker {
	return []service.GaugeMasterReferenceChecker{}
}
