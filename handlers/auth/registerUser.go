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

	//admin can only be able to create users
	UserRole := ctx.GetString("role")
	if UserRole == "user" {
		response := models.ErrorResponse{
			Code:    403,
			Message: "users can't be able to create another user",
		}
		ctx.JSON(403, response)
		return
	}

	//client side error or binding error
	UserErr := ctx.ShouldBindJSON(&user)
	if UserErr != nil {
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
	userExists, Existserr := services.UserExits(&user, conn.Queries, ctx.Request.Context())
	if Existserr != nil {
		log.Println(Existserr)
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error1",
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
	dbUser, UserErr := services.InsertUser(ctx.Request.Context(), conn.Queries, &user)

	if UserErr != nil {
		if UserErr.Error() == "invalid role" {
			response := models.ErrorResponse{
				Code:    400,
				Message: "invalid role",
			}
			ctx.JSON(400, response)
			return
		}
		response := models.ErrorResponse{
			Code:    500,
			Message: "internal server error2",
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
