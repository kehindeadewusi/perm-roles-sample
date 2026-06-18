package middleware

import (
	"net/http"
	"permissiont/permissions" // Update with your actual module path

	"github.com/gin-gonic/gin"
)

func RequirePermission(required permissions.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctxGroups, exists := c.Get("user_groups")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userGroups, ok := ctxGroups.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Context serialization mismatch"})
			return
		}

		allowedPermIDs := make(map[permissions.Permission]bool)
		for _, gid := range userGroups {
			if roleObj, found := permissions.RolesRegistry[gid]; found {
				for _, perm := range roleObj.Permissions {
					allowedPermIDs[perm] = true
				}
			}
		}

		if allowedPermIDs[required] {
			c.Next()
			return
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Access denied: missing required capability"})
	}
}
