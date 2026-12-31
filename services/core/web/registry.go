package web

import (
	"github.com/scalent.io/qms-backend/internal/middleware"
	"github.com/scalent.io/qms-backend/pkg/log"
	"github.com/scalent.io/qms-backend/pkg/server"
	coreService "github.com/scalent.io/qms-backend/services/core/service"

	"github.com/gin-gonic/gin"
)

type CoreHandlerRegistryOptions struct {
	Config                        *server.Config
	Middleware                    middleware.Middleware
	HomeService                   coreService.HomeService
	UserService                   coreService.UserService
	RolesService                  coreService.RolesService
	PlantService                  coreService.PlantService
	BUService                     coreService.BUService
	DepartmentService             coreService.DepartmentService
	DocumentCategoryMasterService coreService.DocumentCategoryMasterService
	ManufacturingLineService      coreService.ManufacturingLineService
	ProductService                coreService.ProductService
	GaugeMasterService            coreService.GaugeMasterService
	GaugeMaintenancePlanService   coreService.GaugeMaintenancePlanService
	PpapLevelDocumentService      coreService.PpapLevelDocumentService

	Webconfig            *Webconfig
	MicrosoftService     coreService.MicrosoftService
	ModuleService        coreService.ModuleService
	FunctionalityService coreService.FunctionalityService
}

type CoreHandlerRegistry struct {
	Options CoreHandlerRegistryOptions
}

func NewCoreHandlerRegistry(options CoreHandlerRegistryOptions) *CoreHandlerRegistry {
	return &CoreHandlerRegistry{
		Options: options,
	}
}

func (h *CoreHandlerRegistry) StartServer() error {

	router, err := h.registerRoutes()
	if err != nil {
		log.Print(err)
	}

	log.Info("Server Started Successfully", "")
	router.Run(h.Options.Config.Port)
	return nil
}

func (h CoreHandlerRegistry) registerRoutes() (*gin.Engine, error) {

	router := gin.Default()
	router.Use(h.Options.Middleware.Cors())

	router.GET("/qms-core/auth/microsoft/callback", h.MicorsoftCallbackHandler) //this is callback handler for microsoft

	coreRouter := router.Group("/qms-core")

	coreRouter.GET("/home", h.HomeHandler)
	coreRouter.GET("/user/microsoft/login", h.GenerateLoginLinkHandler)

	coreRouter.Use(h.Options.Middleware.Access())

	coreRouter.GET("/auth/me", h.GetCurrentUserHandler)

	roleRouter := coreRouter.Group("/role")
	roleRouter.POST("/", h.CreateRoleHandler)
	roleRouter.PATCH("/:id", h.PartialUpdateRoleHandler)
	roleRouter.DELETE("/:id", h.DeleteRoleHandler)
	roleRouter.GET("/:id", h.GetRolebyIDHandler)
	roleRouter.GET("/list", h.ListRoleHandler)

	userRouter := coreRouter.Group("/user")
	userRouter.POST("/", h.CreateUserHandler)
	userRouter.PATCH("/:id", h.PartialUpdateUserHandler)
	userRouter.PUT("/:id", h.UpdateUserHandler)
	userRouter.DELETE("/:id", h.DeleteUserHandler)
	userRouter.GET("/:id", h.GetUserbyIDHandler)
	userRouter.GET("/list", h.ListUserHandler)
	userRouter.POST("/import", h.ImportUsersHandler)

	plantRouter := coreRouter.Group("/plant")
	plantRouter.POST("/", h.CreatePlantHandler)
	plantRouter.GET("/list", h.ListPlantHandler)
	plantRouter.GET("/:id", h.GetPlantByIDHandler)
	plantRouter.PUT("/:id", h.UpdatePlantHandler)
	plantRouter.PATCH("/:id", h.PartialUpdatePlantHandler)
	plantRouter.DELETE("/:id", h.DeletePlantHandler)

	buRouter := coreRouter.Group("/business-unit")
	buRouter.POST("/", h.CreateBUHandler)
	buRouter.GET("/list", h.ListBUHandler)
	buRouter.GET("/:id", h.GetBUByUUIDHandler)
	buRouter.PATCH("/:id", h.UpdateBUHandler)
	buRouter.DELETE("/:id", h.DeleteBUHandler)

	departmentRouter := coreRouter.Group("/department")
	departmentRouter.POST("/", h.CreateDepartmentHandler)
	departmentRouter.PATCH("/:id", h.PartialUpdateDepartmentHandler)
	departmentRouter.DELETE("/:id", h.DeleteDepartmentHandler)
	departmentRouter.GET("/:id", h.GetDepartmentbyIDHandler)
	departmentRouter.GET("/list", h.ListDepartmentHandler)

	documentCategoryMasterRouter := coreRouter.Group("/document-category-master")
	documentCategoryMasterRouter.POST("/", h.CreateDocumentCategoryMasterHandler)
	documentCategoryMasterRouter.PATCH("/:id", h.PartialUpdateDocumentCategoryMasterHandler)
	documentCategoryMasterRouter.DELETE("/:id", h.DeleteDocumentCategoryMasterHandler)
	documentCategoryMasterRouter.GET("/:id", h.GetDocumentCategoryMasterbyIDHandler)
	documentCategoryMasterRouter.GET("/list", h.ListDocumentCategoryMasterHandler)

	manufacturingLineRouter := coreRouter.Group("/manufacturing-line")
	manufacturingLineRouter.POST("/", h.CreateManufacturingLineHandler)
	manufacturingLineRouter.PATCH("/:id", h.PartialUpdateManufacturingLineHandler)
	manufacturingLineRouter.DELETE("/:id", h.DeleteManufacturingLineHandler)
	manufacturingLineRouter.GET("/:id", h.GetManufacturingLinebyIDHandler)
	manufacturingLineRouter.GET("/list", h.ListManufacturingLineHandler)

	productRouter := coreRouter.Group("/product")
	productRouter.POST("/", h.CreateProductHandler)
	productRouter.PATCH("/:id", h.PartialUpdateProductHandler)
	productRouter.DELETE("/:id", h.DeleteProductHandler)
	productRouter.GET("/:id", h.GetProductbyIDHandler)
	productRouter.GET("/list", h.ListProductHandler)

	gaugeMasterRouter := coreRouter.Group("/gauge-master")
	gaugeMasterRouter.POST("/", h.CreateGaugeMasterHandler)
	gaugeMasterRouter.PATCH("/:uuid", h.PartialUpdateGaugeMasterHandler)
	gaugeMasterRouter.DELETE("/:uuid", h.DeleteGaugeMasterHandler)
	gaugeMasterRouter.GET("/:uuid", h.GetGaugeMasterbyUUIDHandler)
	gaugeMasterRouter.GET("/list", h.ListGaugeMasterHandler)

	// gaugeMaintenancePlanRouter := coreRouter.Group("/gauge-maintenance-plan")
	// gaugeMaintenancePlanRouter.POST("/", h.CreateGaugeMaintenancePlanHandler)
	// gaugeMaintenancePlanRouter.PATCH("/:id", h.PartialUpdateGaugeMaintenancePlanHandler)
	// gaugeMaintenancePlanRouter.PUT("/:id", h.UpdateGaugeMaintenancePlanHandler)
	// gaugeMaintenancePlanRouter.DELETE("/:id", h.DeleteGaugeMaintenancePlanHandler)
	// gaugeMaintenancePlanRouter.GET("/:id", h.GetGaugeMaintenancePlanbyIDHandler)
	// gaugeMaintenancePlanRouter.GET("/", h.ListGaugeMaintenancePlanHandler)

	ppapLevelDocumentRouter := coreRouter.Group("/ppap-level-document")
	ppapLevelDocumentRouter.POST("/", h.CreatePpapLevelDocumentHandler)
	ppapLevelDocumentRouter.GET("/list", h.ListPpapLevelDocumentHandler)
	ppapLevelDocumentRouter.GET("/:id", h.GetPpapLevelDocumentbyIDHandler)
	ppapLevelDocumentRouter.PATCH("/:id", h.PartialUpdatePpapLevelDocumentHandler)
	ppapLevelDocumentRouter.PUT("/:id", h.UpdatePpapLevelDocumentHandler)
	ppapLevelDocumentRouter.DELETE("/:id", h.DeletePpapLevelDocumentHandler)

	moduleRouter := coreRouter.Group("/module")
	moduleRouter.POST("/", h.CreateModuleHandler)
	moduleRouter.PATCH("/:id", h.PartialUpdateModuleHandler)
	moduleRouter.GET("/:id", h.GetModulebyIDHandler)
	moduleRouter.GET("/", h.ListModuleHandler)

	functionalityRouter := coreRouter.Group("/functionality")
	functionalityRouter.POST("/", h.CreateFunctionalityHandler)
	functionalityRouter.PATCH("/:id", h.PartialUpdateFunctionalityHandler)
	functionalityRouter.GET("/:id", h.GetFunctionalitybyIDHandler)
	functionalityRouter.GET("/", h.ListFunctionalityHandler)

	return router, nil
	//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

}
