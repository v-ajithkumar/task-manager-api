package authHandlers

import (
	"log"
	"net/http"
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"

	"github.com/gin-gonic/gin"
)

func RegisterUser(ctx *gin.Context) {
	var user models.User
	//client side error or binding error
	err := ctx.ShouldBindJSON(&user)
	if err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid request body",
		}
		ctx.JSON(400, response)
		return
	}

	//check email is valid
	res := services.IsValidEmail(&user)
	if res != nil {
		response := models.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "invalid format",
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	//check user is exists
	userExists, err := services.UserExits(&user, conn.Queries, ctx.Request.Context())
	if err != nil {
		log.Println(err)
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error",
		}
		ctx.JSON(500, response)
		return
	}
	if userExists {
		response := models.ErrorResponse{
			Code:    409,
			Message: "user already exists",
		}
		ctx.JSON(409, response)
		return
	}

	//stores user in db
	dbUser, err := services.InsertUser(ctx.Request.Context(), conn.Queries, &user)
	log.Println(err)
	if err.Error() == "invalid role" {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid role",
		}
		ctx.JSON(400, response)
		return
	}
	if err != nil {
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error",
		}
		ctx.JSON(500, response)
		return
	}

	response := models.SucessResponse{
		Code:    201,
		Message: "user succesfully created......",
		Data: gin.H{
			"user": dbUser,
		},
	}
	ctx.JSON(201, response)

}
