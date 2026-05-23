package tasksHandlers

import (
	"net/http"
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"
	"taskmanager/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func UpdateTask(ctx *gin.Context) {
	var UpdateTask models.Tasks
	//binding error or client error
	if err := ctx.ShouldBindJSON(&UpdateTask); err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid request body",
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	//update task as user , user can only change status, priority but admin can update all fields
	userRole := ctx.GetString("role")
	id := ctx.Param("id")

	//if user sends other fields sends error responses
	if userRole == "user" {
		if UpdateTask.Title != "" || UpdateTask.Description != "" {
			response := models.ErrorResponse{
				Code:    403,
				Message: "Users can only update status, and priority",
			}
			ctx.JSON(403, response)
			return
		}
	}

	taskId, err := utils.StringToInt16(id)
	if err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid taskId",
		}
		ctx.JSON(400, response)
	}

	dbTask, fetchErr := services.FetchTask(ctx.Request.Context(), conn.Queries, taskId)
	if fetchErr == pgx.ErrNoRows {
		response := models.ErrorResponse{
			Code:    404,
			Message: "task not exists for update",
		}
		ctx.JSON(404, response)
		return
	}
	if fetchErr != nil {
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error",
		}
		ctx.JSON(500, response)
		return
	}

	dbTask, UpdateErr := services.UpdateTask(ctx.Request.Context(), &UpdateTask, conn.Queries, userRole, taskId)
	if UpdateErr != nil {
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error",
		}
		ctx.JSON(500, response)
		return
	}
	response := models.SucessResponse{
		Code:    200,
		Message: "task updated sucessfully",
		Data:    dbTask,
	}
	ctx.JSON(201, response)
}
