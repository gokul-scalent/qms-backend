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

type BusinessUnitService interface {
	CreateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) (int, errors.Response)

	PartialUpdateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) errors.Response

	DeleteBusinessUnit(ctx context.Context, businessUnitID int) errors.Response

	GetBusinessUnitbyID(ctx context.Context, businessUnitID int) (entity.BusinessUnit, errors.Response)

	ListBusinessUnit(ctx context.Context, filter *filters.ListFilter) (int, []entity.BusinessUnit, errors.Response)
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
