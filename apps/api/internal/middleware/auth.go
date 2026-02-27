package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/landing-cms/api/internal/domain"
	"github.com/yourusername/landing-cms/api/internal/util"
)

const (
	ContextKeyUserID = "user_id"
	ContextKeyEmail  = "user_email"
	ContextKeyRole   = "user_role"
)

// AuthMiddleware validates JWT access tokens and sets user context.
func AuthMiddleware(jwtManager *util.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			util.RespondUnauthorized(c, "authorization header is required")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			util.RespondUnauthorized(c, "invalid authorization header format")
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := jwtManager.ValidateAccessToken(tokenStr)
		if err != nil {
			util.RespondUnauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		// Set user context
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyEmail, claims.Email)
		c.Set(ContextKeyRole, claims.Role)

		c.Next()
	}
}

// RequireRole checks that the authenticated user has one of the required roles.
func RequireRole(roles ...domain.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleStr, exists := c.Get(ContextKeyRole)
		if !exists {
			util.RespondUnauthorized(c, "not authenticated")
			c.Abort()
			return
		}

		userRole := domain.UserRole(roleStr.(string))
		for _, r := range roles {
			if userRole == r {
				c.Next()
				return
			}
		}

		util.RespondForbidden(c, "insufficient permissions")
		c.Abort()
	}
}

// GetUserID extracts the user ID from the gin context.
func GetUserID(c *gin.Context) string {
	id, _ := c.Get(ContextKeyUserID)
	if id == nil {
		return ""
	}
	return id.(string)
}

// GetUserRole extracts the user role from the gin context.
func GetUserRole(c *gin.Context) domain.UserRole {
	role, _ := c.Get(ContextKeyRole)
	if role == nil {
		return ""
	}
	return domain.UserRole(role.(string))
}
