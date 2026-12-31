//go:build wireinject
// +build wireinject

package main

import (
	"github.com/scalent.io/qms-backend/internal/auth"
	awss3 "github.com/scalent.io/qms-backend/internal/aws/s3"
	microsoauth "github.com/scalent.io/qms-backend/internal/microsoftOauth"
	"github.com/scalent.io/qms-backend/internal/middleware"
	"github.com/scalent.io/qms-backend/pkg/casbin"
	"github.com/scalent.io/qms-backend/pkg/db/cache"
	"github.com/scalent.io/qms-backend/pkg/db/sqlx"
	"github.com/scalent.io/qms-backend/services/core/repo"
	"github.com/scalent.io/qms-backend/services/core/service"
	"github.com/scalent.io/qms-backend/services/core/web"

	"github.com/google/wire"
)

var CoreModuleSet = wire.NewSet(
	wire.FieldsOf(new(*CoreConfig), "server", "db"),
	NewCacheConfig,
	cache.NewRedisInstance,
	casbin.InitCasbin,
	sqlx.NewDBConn,
	NewServiceConfig,

	wire.Struct(new(web.CoreHandlerRegistryOptions), "*"),
	web.NewCoreHandlerRegistry,

	auth.NewAuthImpl,

	middleware.NewMiddlewareImpl,
	wire.Bind(new(middleware.Middleware), new(*middleware.MiddlewareImpl)),

	repo.NewHomeRepoImpl,
	wire.Bind(new(service.HomeRepo), new(*repo.HomeRepoImpl)),

	service.NewHomeServiceImpl,
	wire.Bind(new(service.HomeService), new(*service.HomeServiceImpl)),

	repo.NewUserRepoImpl,
	wire.Bind(new(service.UserRepo), new(*repo.UserRepoImpl)),

	service.NewUserServiceImpl,
	wire.Bind(new(service.UserService), new(*service.UserServiceImpl)),

	repo.NewRolesRepoImpl,
	wire.Bind(new(service.RolesRepo), new(*repo.RolesRepoImpl)),

	service.NewRolesServiceImpl,
	wire.Bind(new(service.RolesService), new(*service.RolesServiceImpl)),

	repo.NewPlantRepoImpl,
	wire.Bind(new(service.PlantRepo), new(*repo.PlantRepoImpl)),

	service.NewPlantServiceImpl,
	wire.Bind(new(service.PlantService), new(*service.PlantServiceImpl)),

	NewWebConfig,

	NewMicrosoftOAuthConfig,
	microsoauth.NewMicrosoftOAuth,
	service.NewMicrosoftServiceImpl,
	wire.Bind(new(service.MicrosoftService), new(*service.MicrosoftServiceImpl)),

	repo.NewBURepoImpl,
	wire.Bind(new(service.BURepo), new(*repo.BURepoImpl)),

	service.NewBUServiceImpl,
	wire.Bind(new(service.BUService), new(*service.BUServiceImpl)),

	repo.NewDepartmentRepoImpl,
	wire.Bind(new(service.DepartmentRepo), new(*repo.DepartmentRepoImpl)),

	service.NewDepartmentServiceImpl,
	wire.Bind(new(service.DepartmentService), new(*service.DepartmentServiceImpl)),

	repo.NewDocumentCategoryMasterRepoImpl,
	wire.Bind(new(service.DocumentCategoryMasterRepo), new(*repo.DocumentCategoryMasterRepoImpl)),

	service.NewDocumentCategoryMasterServiceImpl,
	wire.Bind(new(service.DocumentCategoryMasterService), new(*service.DocumentCategoryMasterServiceImpl)),

	repo.NewManufacturingLineRepoImpl,
	wire.Bind(new(service.ManufacturingLineRepo), new(*repo.ManufacturingLineRepoImpl)),

	service.NewManufacturingLineServiceImpl,
	wire.Bind(new(service.ManufacturingLineService), new(*service.ManufacturingLineServiceImpl)),

	repo.NewProductRepoImpl,
	wire.Bind(new(service.ProductRepo), new(*repo.ProductRepoImpl)),

	service.NewProductServiceImpl,
	wire.Bind(new(service.ProductService), new(*service.ProductServiceImpl)),

	repo.NewCommonFunctionRepoImpl,
	wire.Bind(new(service.CommonFunctionRepo), new(*repo.CommonFunctionRepoImpl)),

	repo.NewGaugeMasterRepoImpl,
	wire.Bind(new(service.GaugeMasterRepo), new(*repo.GaugeMasterRepoImpl)),

	service.NewGaugeMasterServiceImpl,
	wire.Bind(new(service.GaugeMasterService), new(*service.GaugeMasterServiceImpl)),

	repo.NewGaugeMaintenancePlanRepoImpl,
	wire.Bind(new(service.GaugeMaintenancePlanRepo), new(*repo.GaugeMaintenancePlanRepoImpl)),

	service.NewGaugeMaintenancePlanServiceImpl,
	wire.Bind(new(service.GaugeMaintenancePlanService), new(*service.GaugeMaintenancePlanServiceImpl)),

	repo.NewPpapLevelDocumentRepoImpl,
	wire.Bind(new(service.PpapLevelDocumentRepo), new(*repo.PpapLevelDocumentRepoImpl)),

	service.NewPpapLevelDocumentServiceImpl,
	wire.Bind(new(service.PpapLevelDocumentService), new(*service.PpapLevelDocumentServiceImpl)),

	repo.NewCountryRepoImpl,
	wire.Bind(new(service.CountryRepo), new(*repo.CountryRepoImpl)),

	service.NewCountryServiceImpl,
	wire.Bind(new(service.CountryService), new(*service.CountryServiceImpl)),

	repo.NewStateRepoImpl,
	wire.Bind(new(service.StateRepo), new(*repo.StateRepoImpl)),

	service.NewStateServiceImpl,
	wire.Bind(new(service.StateService), new(*service.StateServiceImpl)),

	repo.NewCityRepoImpl,
	wire.Bind(new(service.CityRepo), new(*repo.CityRepoImpl)),

	service.NewCityServiceImpl,
	wire.Bind(new(service.CityService), new(*service.CityServiceImpl)),

		repo.NewDeviationRequestRepoImpl,
	wire.Bind(new(service.DeviationRequestRepo), new(*repo.DeviationRequestRepoImpl)),

	service.NewDeviationRequestServiceImpl,
	wire.Bind(new(service.DeviationRequestService), new(*service.DeviationRequestServiceImpl)),

	repo.NewDeviationAttachmentRepoImpl,
	wire.Bind(new(service.DeviationAttachmentRepo), new(*repo.DeviationAttachmentRepoImpl)),

	repo.NewDeviationActionPlanRepoImpl,
	wire.Bind(new(service.DeviationActionPlanRepo), new(*repo.DeviationActionPlanRepoImpl)),

	repo.NewDeviationCftMemberRepoImpl,
	wire.Bind(new(service.DeviationCftMemberRepo), new(*repo.DeviationCftMemberRepoImpl)),

	repo.NewDeviationWorkflowStepRepoImpl,
	wire.Bind(new(service.DeviationWorkflowStepRepo), new(*repo.DeviationWorkflowStepRepoImpl)),

	repo.NewDeviationWorkflowStepsUserRepoImpl,
	wire.Bind(new(service.DeviationWorkflowStepsUserRepo), new(*repo.DeviationWorkflowStepsUserRepoImpl)),

	repo.NewDeviationRequestsLogRepoImpl,
	wire.Bind(new(service.DeviationRequestsLogRepo), new(*repo.DeviationRequestsLogRepoImpl)),

	repo.NewDeviationWorkflowRepoImpl,
	wire.Bind(new(service.DeviationWorkflowRepo), new(*repo.DeviationWorkflowRepoImpl)),

	service.NewDeviationWorkflowServiceImpl,
	wire.Bind(new(service.DeviationWorkflowService), new(*service.DeviationWorkflowServiceImpl)),

	NewS3Config,
	NewDeviationBucketResolver,
	NewDeviationAttachmentLimits,
	awss3.NewClient,
	wire.Bind(new(service.FileStorage), new(*awss3.Client)),

	service.NewCommunicationServiceImpl,
	wire.Bind(new(service.CommunicationService), new(*service.CommunicationServiceImpl)),

// -----==-----==DO NOT ADD CODE BELOW THIS LINE------
)

func initServer(config *CoreConfig) (*web.CoreHandlerRegistry, error) {
	panic(wire.Build(CoreModuleSet))
}
