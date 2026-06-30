package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Role returns a middleware that enforces the given role. It must run after
// the Auth middleware (which populates ContextUserRole).
func Role(required string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextUserRole)
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Unauthorized."})
			return
		}
		if role != required {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Forbidden. You do not have the required role."})
			return
		}
		c.Next()
	}
}
