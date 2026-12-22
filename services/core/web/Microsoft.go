package web

import (
	"net/http"
	"strings"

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

	loginURL, pkceCookieValue, errResp := h.Options.MicrosoftService.GenerateLoginLink(c.Request.Context())
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	// Store state + verifier in a short-lived HttpOnly cookie.
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("microsoft_pkce", pkceCookieValue, 300, "/", "", h.Options.Webconfig.CookieSecure, true)

	httpUtils.DataResponse(c, http.StatusOK, "Microsoft login link generated successfully", loginURL)
	log.Info("core>web>Microsoft: GenerateLoginLinkHandler completed", reqID)
}

func (h CoreHandlerRegistry) MicorsoftCallbackHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>Microsoft: MicorsoftCallbackHandler started", reqID)

	if microsoftError := c.Query("error"); microsoftError != "" {
		log.Error("Microsoft authentication error: "+microsoftError, reqID)
		c.SetCookie("microsoft_pkce", "", -1, "/", "", h.Options.Webconfig.CookieSecure, true)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		c.SetCookie("microsoft_pkce", "", -1, "/", "", h.Options.Webconfig.CookieSecure, true)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	// Read the state and PKCE verifier stored before redirecting to Microsoft.
	pkceCookie, err := c.Request.Cookie("microsoft_pkce")
	if err != nil {
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	// Consume the PKCE cookie so it cannot be reused.
	c.SetCookie("microsoft_pkce", "", -1, "/", "", h.Options.Webconfig.CookieSecure, true)

	expectedState, verifier, found := strings.Cut(pkceCookie.Value, ".")
	if !found || expectedState == "" || verifier == "" || state != expectedState {
		log.Error("Microsoft OAuth state validation failed", reqID)
		h.redirectWithError(c, h.Options.Webconfig.GoogleLoginRedirectLink, "Access_Denied")
		return
	}

	h.handleMicrosoftLogin(c, code, verifier, reqID)
}

func (h CoreHandlerRegistry) handleMicrosoftLogin(c *gin.Context, code string, verifier string, reqID string) {
	log.Info("core>web>Microsoft: handleMicrosoftLogin started", reqID)

	user, token, errResp := h.Options.MicrosoftService.LoginWithMicrosoft(
		c.Request.Context(),
		code,
		verifier,
	)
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

	// Existing QMS session cookie remains unchanged.
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		"token",
		token,
		commonConstants.SESSION_TTL*60,
		"/",
		"",
		h.Options.Webconfig.CookieSecure,
		true,
	)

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
