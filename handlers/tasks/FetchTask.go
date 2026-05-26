package tasksHandlers

import (
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"
	"taskmanager/utils"

	"github.com/gin-gonic/gin"
)

func FetchTask(ctx *gin.Context) {
	userId := ctx.GetInt16("user_id")
	userRole := ctx.GetString("role")
	
	p := ctx.DefaultQuery("page", "1")
	l := ctx.DefaultQuery("limit", "10")

	pageNo, _ := utils.StringToInt32(p)
	limit, _ := utils.StringToInt32(l)

	offSet := (pageNo - 1) * limit

	//fetch task as user
	if userRole == "user" {
		dbTask, err := services.FetchTaskAsUser(ctx.Request.Context(), conn.Queries, userId, limit, offSet)
		if err != nil {
			response := models.ErrorResponse{
				Code:    500,
				Message: "internal server error",
			}
			ctx.JSON(500, response)
			return
		}
		response := models.SucessResponse{
			Code:    200,
			Message: "task fetched successfully",
			Data:    dbTask,
		}
		ctx.JSON(200, response)
		return
	}

	//fetch task as admin
	if userRole == "admin" {
		dbTask, err := services.FetchTaskAsAdmin(ctx.Request.Context(), conn.Queries, limit, offSet)
		if err != nil {
			response := models.ErrorResponse{
				Code:    500,
				Message: "internal server error",
			}
			ctx.JSON(500, response)
			return
		}
		response := models.SucessResponse{
			Code:    200,
			Message: "task fetched successfully",
			Data:    dbTask,
		}
		ctx.JSON(200, response)
		return
	}

}
