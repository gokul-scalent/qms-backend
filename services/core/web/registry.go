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
	BusinessUnitService           coreService.BusinessUnitService
	DepartmentService             coreService.DepartmentService
	DocumentCategoryMasterService coreService.DocumentCategoryMasterService
	ManufacturingLineService      coreService.ManufacturingLineService
	ProductService                coreService.ProductService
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

	coreRouter := router.Group("/qms-core")
	coreRouter.GET("/home", h.HomeHandler)

	//coreRouter.Use(h.Options.Middleware.Access())
	coreRouter.GET("/roles", h.RolesHandler)

	userRouter := coreRouter.Group("/user")
	userRouter.POST("/", h.CreateUserHandler)
	userRouter.PATCH("/:id", h.PartialUpdateUserHandler)
	userRouter.GET("/:id", h.GetUserbyIDHandler)
	userRouter.GET("/", h.ListUserHandler)

	plantRouter := coreRouter.Group("/api/v1/plants")
	plantRouter.POST("/", h.CreatePlantHandler)
	plantRouter.GET("/", h.ListPlantHandler)
	plantRouter.GET("/:id", h.GetPlantByIDHandler)
	plantRouter.PUT("/:id", h.UpdatePlantHandler)
	plantRouter.DELETE("/:id", h.DeletePlantHandler)

	businessUnitRouter := coreRouter.Group("/business-unit")
	businessUnitRouter.POST("/", h.CreateBusinessUnitHandler)
	businessUnitRouter.PATCH("/:id", h.PartialUpdateBusinessUnitHandler)
	businessUnitRouter.DELETE("/:id", h.DeleteBusinessUnitHandler)
	businessUnitRouter.GET("/:id", h.GetBusinessUnitbyIDHandler)
	businessUnitRouter.GET("/list", h.ListBusinessUnitHandler)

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

	//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
	return router, nil
}
