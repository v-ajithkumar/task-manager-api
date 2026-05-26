package tasksHandlers

import (
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"
	"taskmanager/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func FetchTaskById(ctx *gin.Context) {
	Id := ctx.Param("id")
	taskId, err := utils.StringToInt16(Id)

	//bad request
	if err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid request from client",
		}
		ctx.JSON(400, response)
		return
	}

	dbTask, err := services.FetchTask(ctx.Request.Context(), conn.Queries, taskId)
	//resorce not found in db
	if err == pgx.ErrNoRows {
		response := models.ErrorResponse{
			Code:    404,
			Message: "task not found",
		}
		ctx.JSON(404, response)
		return
	}
	//db error
	if err != nil {
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error",
		}
		ctx.JSON(500, response)
		return
	}
	//sucess response
	response := models.SucessResponse{
		Code:    200,
		Message: "task fetched successfully",
		Data:    dbTask,
	}
	ctx.JSON(200, response)

}
