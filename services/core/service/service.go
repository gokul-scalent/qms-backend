package service

import (
	"context"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

type LoginService interface {
	Login(ctx context.Context, email, password string) (string, string, errors.Response)
	LogOut(ctx context.Context) errors.Response
}

type MicrosoftService interface {
	GenerateLoginLink(ctx context.Context) (string, errors.Response)
	LoginWithMicrosoft(ctx context.Context, code string, oauthState string) (*entity.User, string, errors.Response)
}

type HomeService interface {
	Home(ctx context.Context) errors.Response
}

type UserService interface {
	CreateUser(ctx context.Context, user entity.User) (int, errors.Response)
	PartialUpdateUser(ctx context.Context, user entity.User) errors.Response
	UpdateUser(ctx context.Context, user entity.User) errors.Response
	DeleteUser(ctx context.Context, userID int) errors.Response
	GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
	ListUser(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.User, errors.Response)

	ImportUsers(ctx context.Context, users []entity.User) (int, errors.Response)
}

type RolesService interface {
	CreateRole(ctx context.Context, role entity.Role) (int, errors.Response)
	PartialUpdateRole(ctx context.Context, role entity.Role) errors.Response
	DeleteRole(ctx context.Context, roleID int) errors.Response
	GetRolebyID(ctx context.Context, roleID int) (entity.Role, errors.Response)
	ListRole(ctx context.Context, filter *filters.ListFilter) (int, []entity.Role, errors.Response)
}

// PlantService holds the Plant Master business rules. The public identifier is the uuid string.
type PlantService interface {
	CreatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response)
	GetPlantByUUID(ctx context.Context, uuid string) (entity.Plant, errors.Response)
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, uuid string, plant entity.Plant) (entity.Plant, errors.Response)
	DeletePlant(ctx context.Context, uuid string) errors.Response
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
