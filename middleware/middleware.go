package middleware

import (
	"net/http"
	"strings"
	"taskmanager/models"
	"taskmanager/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func ValidateJWT() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		jwtToken := ctx.GetHeader("Authorization")
		//checks if client send empty token
		if jwtToken == "" {
			response := models.ErrorResponse{
				Code:    401,
				Message: "invalid token",
			}
			ctx.JSON(http.StatusUnauthorized, response)
			ctx.Abort()
			return
		}

		// checks jwt token is valid or not
		secretKey := utils.JwtSecret
		jwtToken = strings.TrimPrefix(jwtToken, "Bearer ")
		token, err := jwt.Parse(
			jwtToken,
			func(t *jwt.Token) (interface{}, error) {
				return secretKey, nil
			},
		)

		if err != nil || !token.Valid {
			response := models.ErrorResponse{
				Code:    401,
				Message: "invalid expired token",
			}
			ctx.JSON(http.StatusUnauthorized, response)
			ctx.Abort()
			return 
		}

		//to get the userId and role from jwt Token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response := models.ErrorResponse{
				Code:    401,
				Message: "invalid token claims",
			}
			ctx.JSON(401, response)
			ctx.Abort()
			return 
		}

		//set key value pair of userid and role to current request context
		userID := int16(claims["user_id"].(float64))
		ctx.Set("user_id", userID)
		ctx.Set("role", claims["role"].(string))

		role := ctx.GetString("role")

		if role != "admin" && role != "user" {
			response := models.ErrorResponse{
				Code: 403,
				Message: "unauthorized role",
			}
			ctx.JSON(http.StatusForbidden,response)
			ctx.Abort()
			return 
		}
		ctx.Next()

	}
}

