package main

import (
	"net/http"
	"permissiont/middleware"
	"permissiont/permissions"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	meta := r.Group("/api/v1/meta")
	{
		// Returns individual permissions (Now automatically including descriptions inline!)
		meta.GET("/permissions", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"permissions": permissions.AllPermissions()})
		})

		// Returns roles containing the rich permission objects nested inside
		meta.GET("/roles", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"roles": permissions.AllRoles()})
		})
	}

	// Protected Endpoints Group
	api := r.Group("/api/v1")

	// Context simulation
	api.Use(func(c *gin.Context) {
		mockUserGroups := []string{"users.viewer", "users.manager", "suggestions.viewer"}
		c.Set("user_groups", mockUserGroups)
		c.Next()
	})

	api.GET("/users", middleware.RequirePermission(permissions.UsersList), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Viewing all users"})
	})

	api.POST("/suggestions", middleware.RequirePermission(permissions.SuggestionsCreate), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Can create suggestion"})
	})

	r.Run(":8080")
}
