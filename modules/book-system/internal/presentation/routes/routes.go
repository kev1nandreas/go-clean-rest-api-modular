package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/controllers"
	bookmiddlewares "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/middlewares"
	"github.com/kev1nandreas/go-rest-api-template/shared/middleware"
)

func Register(rg *gin.RouterGroup, ctrl *controllers.Controller) {
	books := rg.Group("/books")
	books.Use(bookmiddlewares.ModuleContext())
	books.GET("", ctrl.List)
	books.GET("/:id", middleware.APIKeyAuth(), ctrl.FindByID)
	books.POST("", middleware.APIKeyAuth(), middleware.JWTAuth(), ctrl.Create)
	books.PUT("/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), ctrl.Update)
	books.DELETE("/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), ctrl.Delete)
}
