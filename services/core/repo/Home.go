package repo

import (
	"context"

	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type HomeRepoImpl struct{}

func NewHomeRepoImpl() (*HomeRepoImpl, error) {
	return &HomeRepoImpl{}, nil
}

func (r *HomeRepoImpl) Home(ctx context.Context) errors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>login: GetUserDetailsForLogin started", reqID)

	log.Info("core>repo>login: GetUserDetailsForLogin completed", reqID)
	return nil
}
