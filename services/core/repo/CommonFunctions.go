package repo

import (
	"context"
	"fmt"
	"regexp"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type CommonFunctionRepoImpl struct {
	db *sqlx.DB
}

func NewCommonFunctionRepoImpl(db *sqlx.DB) (*CommonFunctionRepoImpl, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection cannot be nil")
	}

	return &CommonFunctionRepoImpl{
		db: db,
	}, nil
}

func (r *CommonFunctionRepoImpl) GenerateUUID(ctx context.Context, tableName string) (string, error) {
	if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(tableName) {
		return "", fmt.Errorf("invalid table name: %s", tableName)
	}

	query := fmt.Sprintf(
		"SELECT EXISTS (SELECT 1 FROM `%s` WHERE uuid = ?)",
		tableName,
	)

	for attempt := 1; attempt <= 3; attempt++ {
		generatedUUID := uuid.NewString()

		var exists bool
		if err := r.db.QueryRowContext(ctx, query, generatedUUID).Scan(&exists); err != nil {
			return "", fmt.Errorf("failed to check UUID existence in table %s: %w", tableName, err)
		}

		if !exists {
			return generatedUUID, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique UUID for table %s after 3 attempts", tableName)
}
