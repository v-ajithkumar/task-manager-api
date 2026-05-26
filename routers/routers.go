package routers

import (
	authHandlers "taskmanager/handlers/auth"
	tasksHandlers "taskmanager/handlers/tasks"
	"taskmanager/middleware"

	"github.com/gin-gonic/gin"
)

func Routers() {
	router := gin.Default()
	router.POST("/auth/signup",middleware.ValidateJWT(),authHandlers.RegisterUser)
	router.POST("/auth/login", authHandlers.LoginUser)
	router.POST("/tasks", middleware.ValidateJWT(), tasksHandlers.CreateTask)
	router.PUT("/tasks/:id", middleware.ValidateJWT(), tasksHandlers.UpdateTask)
	router.DELETE("/tasks/:id", middleware.ValidateJWT(), tasksHandlers.DeleteTask)
	router.GET("/tasks", middleware.ValidateJWT(), tasksHandlers.FetchTask)
	router.GET("/tasks/:id",middleware.ValidateJWT(),tasksHandlers.FetchTaskById)
	router.Run(":8080")
}
