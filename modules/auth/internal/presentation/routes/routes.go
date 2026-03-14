package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/presentation/controllers"
	"github.com/kev1nandreas/go-rest-api-template/shared/middleware"
)

func Register(rg *gin.RouterGroup, ctrl *controllers.Controller) {
	rg.POST("/register", middleware.APIKeyAuth(), ctrl.Register)
	rg.POST("/login", ctrl.Login)
}
