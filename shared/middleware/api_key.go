package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/env"
)

func APIKeyAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		incoming := ctx.GetHeader("X-API-Key")
		if incoming == "" || incoming != env.GetEnvString("API_SECRET_KEY", "") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid api key"})
			return
		}
		ctx.Next()
	}
}
