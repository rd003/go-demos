package routes

import (
	"example.com/gin-crud/handlers"
	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine) {
	api := r.Group("/api/v1/users")
	{
		api.GET("/", handlers.GetUsers)
		api.GET("/:id", handlers.GetUserById)
		api.POST("/", handlers.CreateUser)
		api.PUT("/:id", handlers.UpdateUser)
		api.DELETE("/:id", handlers.DeleteUser)
	}
}
