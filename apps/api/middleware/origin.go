package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ProtectOrigin stops other websites from using a visitor's cookie. The web app
// may be on a different origin than the API, but only the configured one.
func ProtectOrigin(webOrigin string) (gin.HandlerFunc, error) {
	protection := http.NewCrossOriginProtection()
	if webOrigin != "" {
		if err := protection.AddTrustedOrigin(webOrigin); err != nil {
			return nil, err
		}
	}
	return func(c *gin.Context) {
		if webOrigin != "" {
			c.Header("Vary", "Origin")
		}
		if webOrigin != "" && c.GetHeader("Origin") == webOrigin {
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "DELETE, GET, PATCH, POST, PUT")
			c.Header("Access-Control-Allow-Origin", webOrigin)
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
		}
		if err := protection.Check(c.Request); err != nil {
			Abort(c, http.StatusForbidden, "Requests from other websites are not allowed")
		}
	}, nil
}
