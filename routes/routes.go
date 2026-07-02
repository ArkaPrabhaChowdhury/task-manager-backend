package routes

import (
	"task-manager-backend/controllers"
	"task-manager-backend/middleware"
	"task-manager-backend/utils"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api")
	
	// Auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/signup", controllers.Signup)
		auth.POST("/login", controllers.Login)
		auth.POST("/logout", controllers.Logout)
		
		// Protected auth routes
		protectedAuth := auth.Group("")
		protectedAuth.Use(middleware.RequireAuth)
		{
			protectedAuth.POST("/make-admin", controllers.MakeAdmin)
		}
	}

	// Task routes
	tasks := api.Group("/tasks")
	tasks.Use(middleware.RequireAuth)
	{
		tasks.POST("", controllers.CreateTask)
		tasks.GET("", controllers.GetTasks)
		tasks.GET("/:id", controllers.GetTask)
		tasks.PATCH("/:id", controllers.UpdateTask)
		tasks.DELETE("/:id", controllers.DeleteTask)
		
		tasks.POST("/:id/attachments", controllers.UploadAttachment)
		tasks.GET("/:id/activities", controllers.GetTaskActivities)
	}

	api.GET("/events", utils.Broker.ServeHTTP())
}
