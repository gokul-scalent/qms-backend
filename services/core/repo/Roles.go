package repo

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/scalent.io/qms-backend/entity"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type RolesRepoImpl struct {
	DB *sqlx.DB
}

func NewRolesRepoImpl(db *sqlx.DB) (*RolesRepoImpl, error) {
	return &RolesRepoImpl{DB: db}, nil
}

func (r *RolesRepoImpl) GetAllRoles(ctx context.Context) ([]entity.Role, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>roles: GetAllRoles started", reqID)

	var roles []entity.Role
	query := `SELECT id, code, name, description, created_at, updated_at FROM roles ORDER BY id ASC`
	if err := r.DB.SelectContext(ctx, &roles, query); err != nil {
		log.Error("core>repo>roles: GetAllRoles failed: "+err.Error(), reqID)
		return nil, errors.ResponseInternalServerError("Failed to fetch roles.")
	}

	log.Info("core>repo>roles: GetAllRoles completed", reqID)
	return roles, nil
}
