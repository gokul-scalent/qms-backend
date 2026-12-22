package web

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

func (h CoreHandlerRegistry) redirectWithError(c *gin.Context, base, msg string) {
	c.Redirect(http.StatusFound, base+"?error="+url.QueryEscape(msg))
}
