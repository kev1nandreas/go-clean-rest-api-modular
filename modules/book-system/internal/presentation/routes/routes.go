package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/controllers"
	"github.com/kev1nandreas/go-rest-api-template/shared/middleware"
)

func Register(rg *gin.RouterGroup, ctrl *controllers.Controller) {
	rg.GET("/books", ctrl.List)
	rg.GET("/books/:id", middleware.APIKeyAuth(), ctrl.FindByID)
	rg.POST("/books", middleware.APIKeyAuth(), middleware.JWTAuth(), ctrl.Create)
	rg.PUT("/books/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), ctrl.Update)
	rg.DELETE("/books/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), ctrl.Delete)
}
