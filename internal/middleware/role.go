package middleware

import (
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/response"
	"github.com/gin-gonic/gin"
)

// RequireRole lets a request through only when the token carries the given role.
func RequireRole(want model.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			logger.Log.Info("Role not found in context")
			response.Unauthorized(c)
			c.Abort()
			return
		}

		role, ok := role.(string)
		if !ok {
			logger.Log.Error("Role context is not a string")
			response.InternalError(c, "Invalid role format in token")
			c.Abort()
			return
		}

		if role != string(want) {
			logger.Log.Info("Access denied: role is not " + string(want))
			response.Forbidden(c)
			c.Abort()
			return
		}

		logger.Log.Debug("Role access granted")
		c.Next()
	}
}
