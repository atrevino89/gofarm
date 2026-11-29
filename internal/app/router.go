package app

import (
	"github.com/atrevino89/gofarm/internal/handler"
	"github.com/gin-gonic/gin"
)

func UserRouter(userHandler *handler.UserHandler) *gin.Engine {
	router := gin.Default()

	users := router.Group("/users")
	{
		users.GET("", userHandler.GetUsers)
		users.POST("", userHandler.CreateUser)
		users.GET("/:id", userHandler.GetUserByID)
		users.PUT("/:id", userHandler.UpdateUser)
		users.DELETE("/:id", userHandler.DeleteUser)
	}

	return router
}
