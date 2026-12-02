package web

import (
	"net/http"

	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

func (h CoreHandlerRegistry) RolesHandler(c *gin.Context) {
	reqID, _ := projectContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>roles: RolesHandler started", reqID)

	roles, errResp := h.Options.RolesService.GetAllRoles(c.Request.Context())
	if errResp != nil {
		log.Error("core>web>roles: RolesHandler failed: "+errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>roles: RolesHandler completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Roles fetched successfully.", roles)
}
