package middleware

import (
	"net/http"

	"HomeTestBackendDev_Sagara/pkg/utils"
	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/repositories"

	"github.com/gin-gonic/gin"
)

// AdminMiddleware validates admin role access
func AdminMiddleware(roleRepo repositories.RoleRepository, userRepo repositories.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			utils.UnauthorizedResponse(c, "User not authenticated")
			c.Abort()
			return
		}

		user, err := userRepo.FindByID(userID.(uint))
		if err != nil {
			utils.UnauthorizedResponse(c, "User not found")
			c.Abort()
			return
		}

		role, err := roleRepo.FindByID(user.RoleID)
		if err != nil {
			utils.ErrorResponse(c, http.StatusForbidden, "Role not found", err)
			c.Abort()
			return
		}

		// Validate admin role
		if role.Name != models.RoleAdmin {
			utils.ErrorResponse(c, http.StatusForbidden, "Access denied: admin role required", nil)
			c.Abort()
			return
		}

		c.Set("role", role.Name)
		c.Next()
	}
}

// RoleMiddleware checks if the user has any of the allowed roles
func RoleMiddleware(roleRepo repositories.RoleRepository, userRepo repositories.UserRepository, allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			utils.UnauthorizedResponse(c, "User not authenticated")
			c.Abort()
			return
		}

		// Get user with role
		user, err := userRepo.FindByID(userID.(uint))
		if err != nil {
			utils.UnauthorizedResponse(c, "User not found")
			c.Abort()
			return
		}

		// Get user's role
		role, err := roleRepo.FindByID(user.RoleID)
		if err != nil {
			utils.ErrorResponse(c, http.StatusForbidden, "Role not found", err)
			c.Abort()
			return
		}

		// Check if user has any of the allowed roles
		hasPermission := false
		for _, allowedRole := range allowedRoles {
			if role.Name == allowedRole {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			utils.ErrorResponse(c, http.StatusForbidden, "Access denied: insufficient permissions", nil)
			c.Abort()
			return
		}

		c.Set("role", role.Name)
		c.Next()
	}
}
