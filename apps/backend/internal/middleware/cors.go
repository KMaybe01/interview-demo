package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// allowedOrigin is the exact origin permitted by CORS. An empty value means
// no cross-origin access is granted (in particular, no wildcard "*").
var allowedOrigin string

// ConfigureCORS sets the single origin allowed by the CORS middleware.
// main must call it after loading .env and before registering routes.
// Passing an empty string (or "*") leaves cross-origin access disabled.
func ConfigureCORS(origin string) {
	origin = strings.TrimSpace(origin)
	if origin == "*" {
		origin = ""
	}
	allowedOrigin = origin
}

// CORS returns a Gin middleware for cross-origin resource sharing.
// The Access-Control-Allow-Origin header is only emitted for the exact
// configured origin; otherwise it is omitted so browsers block the request.
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		if allowedOrigin != "" && c.GetHeader("Origin") == allowedOrigin {
			c.Header("Access-Control-Allow-Origin", allowedOrigin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Expose-Headers", "Content-Length")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
