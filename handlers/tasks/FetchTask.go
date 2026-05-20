package tasksHandlers

import (
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"

	"github.com/gin-gonic/gin"
)

func FetchTask(ctx *gin.Context) {
	userId, _ := ctx.Get("user_id")
	userRole, _ := ctx.Get("role")
	role := userRole.(string)

	//fetch task as user
	if role == "user" {
		dbTask, err := services.FetchTaskAsUser(ctx.Request.Context(), conn.Queries, userId)
		if err != nil {
			response := models.ErrorResponse{
				Code:    500,
				Message: "internal server error",
			}
			ctx.JSON(500, response)
		}
		response := models.SucessResponse{
			Code:    200,
			Message: "task fetched successfully",
			Data:    dbTask,
		}
		ctx.JSON(200, response)
	}

	//fetch task as admin
	if role == "admin" {
		dbTask, err := services.FetchTaskAsAdmin(ctx.Request.Context(), conn.Queries)
		if err != nil {
			response := models.ErrorResponse{
				Code:    500,
				Message: "internal server error",
			}
			ctx.JSON(500, response)
		}
		response := models.SucessResponse{
			Code:    200,
			Message: "task fetched successfully",
			Data:    dbTask,
		}
		ctx.JSON(200, response)
	}

}
