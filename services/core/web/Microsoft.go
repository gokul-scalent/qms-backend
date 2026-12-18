package web

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
)

func (h CoreHandlerRegistry) GenerateLoginLinkHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>Microsoft: GenerateLoginLinkHandler started", reqID)

	loginURL, errResp := h.Options.MicrosoftService.GenerateLoginLink(c.Request.Context())
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>Microsoft: GenerateLoginLinkHandler completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Microsoft login link generated successfully", loginURL)
}

func (h CoreHandlerRegistry) MicorsoftCallbackHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>Microsoft: MicorsoftCallbackHandler started", reqID)

	code := c.Query("code")
	oauthStateBytes, _ := base64.URLEncoding.DecodeString(c.Query("state"))
	oauthState := string(oauthStateBytes)

	values, _ := url.ParseQuery(oauthState)
	authType := values.Get("auth_type")

	switch authType {
	case "login":
		h.handleMicrosoftLogin(c, code, oauthState, reqID)

	default:
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
	}

	log.Info("core>web>Microsoft: MicorsoftCallbackHandler completed", reqID)
}

// func (h CoreHandlerRegistry) handleMicrosoftLogin(c *gin.Context, code, state, reqID string) {
// 	log.Info("core>web>Microsoft: handleMicrosoftLogin started", reqID)

// 	user, token, errResp := h.Options.MicrosoftService.LoginWithMicrosoft(c.Request.Context(), code, state)
// 	if errResp != nil {
// 		log.Error(errResp.Error(), reqID)
// 		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
// 		return
// 	}

// 	response := coreAPIModel.LoginResponse{
// 		Name:  strings.TrimSpace(user.FirstName + " " + user.LastName),
// 		Role:  user.Role.Code,
// 		Token: token,
// 	}

// 	redirectURL := fmt.Sprintf("%s?name=%s&role=%s&token=%s",
// 		h.Options.Webconfig.DashboardRedirectLink,
// 		url.QueryEscape(response.Name),
// 		url.QueryEscape(response.Role),
// 		url.QueryEscape(response.Token))

// 	c.Redirect(http.StatusFound, redirectURL)
// 	log.Info("core>web>Microsoft: handleMicrosoftLogin completed", reqID)
// }

func (h CoreHandlerRegistry) handleMicrosoftLogin(c *gin.Context, code, state, reqID string) {
	log.Info("core>web>Microsoft: handleMicrosoftLogin started", reqID)

	user, token, errResp := h.Options.MicrosoftService.LoginWithMicrosoft(c.Request.Context(), code, state)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	if len(user.Role) == 0 {
		log.Error("no active role assigned to user", reqID)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	// Use the first assigned role for the existing frontend contract.
	primaryRole := user.Role[0].Code

	response := coreAPIModel.LoginResponse{
		Name:  strings.TrimSpace(user.FirstName + " " + user.LastName),
		Role:  primaryRole,
		Token: token,
	}

	redirectURL := fmt.Sprintf(
		"%s?name=%s&role=%s&token=%s",
		h.Options.Webconfig.DashboardRedirectLink,
		url.QueryEscape(response.Name),
		url.QueryEscape(response.Role),
		url.QueryEscape(response.Token),
	)

	c.Redirect(http.StatusFound, redirectURL)
	log.Info("core>web>Microsoft: handleMicrosoftLogin completed", reqID)
}
