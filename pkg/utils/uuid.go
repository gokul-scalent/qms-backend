package utils

import "github.com/google/uuid"

// GenerateUUID generates a unique UUID for database records.
// Duplicate UUID errors should be handled appropriately during database insertion.
func GenerateUUID() string {
	return uuid.NewString()
}
