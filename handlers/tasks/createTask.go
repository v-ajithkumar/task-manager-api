package tasksHandlers

import (
	"net/http"
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"

	"github.com/gin-gonic/gin"
)

func CreateTask(ctx *gin.Context) {
	var tasks models.Tasks
	//binding or client error
	if err := ctx.ShouldBindJSON(&tasks); err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid request body",
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	userRole := ctx.GetString("role")
	//if user creates tasks
	if userRole == "user" {
		response := models.ErrorResponse{
			Code:    403,
			Message: "only admin can create tasks",
		}
		ctx.JSON(403, response)
		return
	}

	userID := ctx.GetInt16("user_id")
	// log.Println("user id :",userID)
	//insert task into db
	dbTask, err := services.InsertTask(ctx.Request.Context(), *conn.Queries, &tasks, userID, userRole)
	// log.Println(err)
	if err != nil {
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error1",
		}
		ctx.JSON(500, response)
		return
	}

	//succcess response
	response := models.SucessResponse{
		Code:    201,
		Message: "task created successfully",
		Data: gin.H{
			"taskId":      dbTask.TaskID,
			"title":       dbTask.Title,
			"description": dbTask.Description,
			"status":      dbTask.Status,
			"priority":    dbTask.Priority,
			"dueDate":     dbTask.DueDate,
			"createdAt":   dbTask.CreatedAt,
		},
	}
	ctx.JSON(201, response)
}
