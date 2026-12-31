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
	DeviationRequestService       coreService.DeviationRequestService
	// DeviationWorkflowService serves the CFT assessment and action plan handlers.
	// Routes are registered in registerRoutes under /deviation-request.
	DeviationWorkflowService coreService.DeviationWorkflowService
	// DeviationAttachmentLimits is provided by app.NewDeviationAttachmentLimits (Wire, task 8.1).
	// The multipart body limit is derived from it, see maxDeviationRequestBodyBytes.
	DeviationAttachmentLimits coreService.DeviationAttachmentLimits
	PpapLevelDocumentService      coreService.PpapLevelDocumentService
	CountryService                coreService.CountryService
	StateService                  coreService.StateService
	CityService                   coreService.CityService

	Webconfig        *Webconfig
	MicrosoftService coreService.MicrosoftService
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

	deviationRequestRouter := coreRouter.Group("/deviation-request")
	deviationRequestRouter.POST("/", h.CreateDeviationRequestHandler)
	deviationRequestRouter.PATCH("/:id", h.PartialUpdateDeviationRequestHandler)
	deviationRequestRouter.DELETE("/:id", h.DeleteDeviationRequestHandler)
	deviationRequestRouter.GET("/:id", h.GetDeviationRequestbyIDHandler)
	deviationRequestRouter.GET("/", h.ListDeviationRequestHandler)
	deviationRequestRouter.GET("/:id/attachments/:attachmentId", h.DownloadDeviationAttachmentHandler)
	deviationRequestRouter.PATCH("/:id/feasibility-risk-assessment", h.SaveFeasibilityRiskAssessmentHandler)
	deviationRequestRouter.POST("/:id/action-plans", h.AddActionPlanHandler)
	deviationRequestRouter.PATCH("/:id/action-plans/:planId", h.UpdateActionPlanHandler)
	deviationRequestRouter.DELETE("/:id/action-plans/:planId", h.DeleteActionPlanHandler)
	deviationRequestRouter.PATCH("/:id/approval", h.DecideApprovalHandler)
	deviationRequestRouter.PATCH("/:id/capa-implementation", h.SaveCapaImplementationHandler)
	deviationRequestRouter.PATCH("/:id/capa-effectiveness", h.DecideEffectivenessHandler)
	ppapLevelDocumentRouter := coreRouter.Group("/ppap-level-document")
	ppapLevelDocumentRouter.POST("/", h.CreatePpapLevelDocumentHandler)
	ppapLevelDocumentRouter.GET("/list", h.ListPpapLevelDocumentHandler)
	ppapLevelDocumentRouter.GET("/:id", h.GetPpapLevelDocumentbyIDHandler)
	ppapLevelDocumentRouter.PATCH("/:id", h.PartialUpdatePpapLevelDocumentHandler)
	ppapLevelDocumentRouter.PUT("/:id", h.UpdatePpapLevelDocumentHandler)
	ppapLevelDocumentRouter.DELETE("/:id", h.DeletePpapLevelDocumentHandler)

	countryRouter := coreRouter.Group("/country")
	countryRouter.GET("/list", h.ListCountryHandler)

	stateRouter := coreRouter.Group("/state")
	stateRouter.GET("/:id", h.GetStatebyIDHandler)
	stateRouter.GET("/list", h.ListStateHandler)

	cityRouter := coreRouter.Group("/city")
	cityRouter.POST("/", h.CreateCityHandler)
	cityRouter.GET("/:id", h.GetCitybyIDHandler)
	cityRouter.GET("/list", h.ListCityHandler)

	//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
	return router, nil
}
