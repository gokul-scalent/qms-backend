package service

import (
	"context"

	"github.com/scalent.io/qms-backend/apimodel"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

type LoginService interface {
	Login(ctx context.Context, email, password string) (string, string, errors.Response)
	LogOut(ctx context.Context) errors.Response
}

type HomeService interface {
	Home(ctx context.Context) errors.Response
}

type UserService interface {
	CreateUser(ctx context.Context, user entity.User) (int, errors.Response)
	PartialUpdateUser(ctx context.Context, user entity.User) errors.Response
	GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
	ListUser(ctx context.Context, filter *filters.ListFilter) (int, []entity.User, errors.Response)
}
type RolesService interface {
	GetAllRoles(ctx context.Context) ([]apimodel.RoleResponse, errors.Response)
}

// PlantService holds the Plant Master business rules. The public identifier is the uuid string.
type PlantService interface {
	CreatePlant(ctx context.Context, plant entity.Plant) (entity.Plant, errors.Response)
	GetPlantByUUID(ctx context.Context, uuid string) (entity.Plant, errors.Response)
	ListPlants(ctx context.Context, filter *filters.ListFilter) (int, []entity.Plant, errors.Response)
	UpdatePlant(ctx context.Context, uuid string, plant entity.Plant) (entity.Plant, errors.Response)
	DeletePlant(ctx context.Context, uuid string) errors.Response
}

// BUService holds the BU Master business rules. The public identifier is the uuid string.
type BUService interface {
	CreateBU(ctx context.Context, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response)
	ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, []entity.BusinessUnit, errors.Response)
	UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) (entity.BusinessUnit, errors.Response)
	DeleteBU(ctx context.Context, uuid string) errors.Response
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
