package tasksHandlers

import (
	"log"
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

	userID, _ := ctx.Get("user_id")
	role, _ := ctx.Get("role")
	userRole := role.(string)
	//if user creates tasks
	if userRole == "user" {
		response := models.ErrorResponse{
			Code:    403,
			Message: "only admin can create tasks",
		}
		ctx.JSON(403, response)
		return

	}

	//insert task into db
	dbTask, err := services.InsertTask(ctx.Request.Context(), *conn.Queries, &tasks, userID, role)
	log.Println(err)
	if err != nil {
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error",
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
			"userId":      dbTask.UserID,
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
