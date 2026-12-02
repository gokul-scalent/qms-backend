package service

import (
	"context"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

type LoginRepo interface {
	GetUserDetailsForLogin(ctx context.Context, email string) (string, errors.Response)
}

type HomeRepo interface {
	Home(ctx context.Context) errors.Response
}
type UserRepo interface {
		CreateUser(ctx context.Context, user entity.User) (int, errors.Response)
		PartialUpdateUser(ctx context.Context, user entity.User) errors.Response
		GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
		ListUser(ctx context.Context,  filter *filters.ListFilter) (int, []entity.User, errors.Response)
		GetUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.User, errors.Response)
}

type RolesRepo interface {
	GetAllRoles(ctx context.Context) ([]entity.Role, errors.Response)
}


//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
