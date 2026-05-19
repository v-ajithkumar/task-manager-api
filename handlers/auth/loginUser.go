package authHandlers

import (
	"log"
	"taskmanager/conn"
	"taskmanager/models"
	"taskmanager/services"

	"github.com/gin-gonic/gin"
)

func LoginUser(ctx *gin.Context) {
	var login models.Login
	//client error or binding error
	if err := ctx.ShouldBindJSON(&login); err != nil {
		response := models.ErrorResponse{
			Code:    400,
			Message: "invalid request body",
		}
		ctx.JSON(400, response)
		return
	}

	//check user password with dbPassword
	success, err := services.CheckPasswordInDb(ctx.Request.Context(), conn.Queries, &login)

	if err != nil {
		response := models.ErrorResponse{
			Code:    401,
			Message: "invalid email or password",
		}
		ctx.JSON(401, response)
	}

	//sucesss response
	if success {
		userDetails, err := services.GetUserDetails(ctx.Request.Context(), conn.Queries, &login)
		if err != nil {
			response := models.ErrorResponse{
				Code:    500,
				Message: "internal server error",
			}
			ctx.JSON(500, response)
			return
		}

		jwtToken, err := services.GetJwtToken(ctx.Request.Context(), userDetails)
		log.Println(jwtToken)
		response := models.SucessResponse{
			Code:    200,
			Message: "login successful",
			Data: gin.H{
				"token": jwtToken,
				"users": gin.H{
					"userId":      userDetails.UserID,
					"name":        userDetails.Name,
					"email":       userDetails.Email,
					"phoneNumber": userDetails.PhoneNumber,
					"dateOfBirth": userDetails.DateOfBirth,
					"role": gin.H{
						"roleId":   userDetails.RoleID,
						"roleName": userDetails.RoleName,
					},
				},
			},
		}
		ctx.JSON(200, response)
	}
}
