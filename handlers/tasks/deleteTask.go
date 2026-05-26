package tasksHandlers

import (
	"log"
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"
	"taskmanager/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func DeleteTask(ctx *gin.Context) {
	taskId := ctx.Param("id")
	userRole := ctx.GetString("role")

	//bad request
	if _, err := utils.StringToInt16(taskId); err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid request body",
		}
		ctx.JSON(400, response)
		return
	}

	//checks role , users cannot able to delete tasks
	if userRole == "user" {
		response := models.ErrorResponse{
			Code:    403,
			Message: "forbidden users cannot be able to delete data",
		}
		ctx.JSON(403, response)
		return
	}
	id, err := utils.StringToInt16(taskId)
	if err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid taskId",
		}
		ctx.JSON(400, response)
		return
	}
	//check tasks is in db
	_, checkError := services.FetchTask(ctx.Request.Context(), conn.Queries, id)
	if checkError == pgx.ErrNoRows {
		response := models.ErrorResponse{
			Code:    404,
			Message: "task is not exists in the table for operation",
		}
		ctx.JSON(404, response)
		return
	}
	

	//softdelete task in db
	dbTask, err := services.DeleteTask(ctx.Request.Context(), conn.Queries, id)
	if err != nil {
		log.Println(err)
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server  error",
		}
		ctx.JSON(500, response)
		return
	}

	//success response
	response := models.SucessResponse{
		Code:    200,
		Message: "task deleted successfully",
		Data:    dbTask,
	}
	ctx.JSON(200, response)
}
