package middleware

import (
	"errors"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RequireRole lets a request through only when the logged-in user has the given role right now.
// It must run after Auth. find loads the user, normally UserRepository.FindByUsername.
func RequireRole(want model.UserRole, find func(username string) (*model.User, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := find(c.GetString("username"))
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound): // the account was deleted
			response.Unauthorized(c)
			c.Abort()
		case err != nil:
			logger.Log.Error("role lookup failed", "error", err.Error())
			response.InternalError(c, "failed to check access")
			c.Abort()
		case user.Role != want:
			response.Forbidden(c)
			c.Abort()
		default:
			c.Next()
		}
	}
}
