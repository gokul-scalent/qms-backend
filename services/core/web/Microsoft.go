package web

import (
	"encoding/base64"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
)

func (h CoreHandlerRegistry) GenerateLoginLinkHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>Microsoft: GenerateLoginLinkHandler started", reqID)

	loginURL, errResp := h.Options.MicrosoftService.GenerateLoginLink(c.Request.Context())
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	httpUtils.DataResponse(c, http.StatusOK, "Microsoft login link generated successfully", loginURL)
	log.Info("core>web>Microsoft: GenerateLoginLinkHandler completed", reqID)
}

func (h CoreHandlerRegistry) MicorsoftCallbackHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>Microsoft: MicorsoftCallbackHandler started", reqID)

	if microsoftError := c.Query("error"); microsoftError != "" {
		log.Error("Microsoft authentication error: "+microsoftError, reqID)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	stateBytes, err := base64.URLEncoding.DecodeString(state)
	if err != nil {
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	values, err := url.ParseQuery(string(stateBytes))
	if err != nil || values.Get("auth_type") != "login" {
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	h.handleMicrosoftLogin(c, code, string(stateBytes), reqID)
}

func (h CoreHandlerRegistry) handleMicrosoftLogin(c *gin.Context, code string, state string, reqID string) {
	log.Info("core>web>Microsoft: handleMicrosoftLogin started", reqID)

	user, token, errResp := h.Options.MicrosoftService.LoginWithMicrosoft(c.Request.Context(), code, state)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	if user == nil || token == "" || len(user.Role) == 0 {
		log.Error("invalid Microsoft login response", reqID)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	// Store QMS Redis session token in HttpOnly cookie. for local
	// c.SetSameSite(http.SameSiteLaxMode)
	// c.SetCookie("token", token, commonConstants.SESSION_TTL*60, "/", "", h.Options.Webconfig.CookieSecure, true)

	// Store QMS Redis session token in HttpOnly cookie. for prod / staging
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie("token", token, commonConstants.SESSION_TTL*60, "/", "", true, true)

	// Redirect to frontend without exposing token.
	c.Redirect(http.StatusFound, h.Options.Webconfig.DashboardRedirectLink)
	log.Info("core>web>Microsoft: handleMicrosoftLogin completed", reqID)
}

func (h CoreHandlerRegistry) GetCurrentUserHandler(c *gin.Context) {
	sessionData := c.Request.Context().Value(qmsContext.ContextKey(qmsContext.SESSION_DATA))
	if sessionData == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Session not found"})
		return
	}

	session, ok := sessionData.(*entity.Session)
	if !ok || session == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid session"})
		return
	}

	roles := session.Roles

	// Backward compatibility for sessions created before Roles was added.
	if len(roles) == 0 && session.Role != "" {
		roles = []string{session.Role}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User details fetched successfully",
		"data": gin.H{
			"userID":    session.UserID,
			"firstName": session.FirstName,
			"lastName":  session.LastName,
			"role":      session.Role,
			"roles":     roles,
		},
	})
}
