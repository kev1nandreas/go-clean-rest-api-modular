package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/app/services"
	"github.com/kev1nandreas/go-rest-api-template/modules/auth/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/shared/response"
)

type Controller struct {
	service services.Service
}

func New(service services.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Register(ctx *gin.Context) {
	var req entities.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.NewErrorResponse(http.StatusBadRequest, "bad request", err.Error()).Send(ctx)
		return
	}

	if err := c.service.Register(ctx, req); err != nil {
		response.NewErrorResponse(http.StatusBadRequest, "register failed", err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("registered", nil).Send(ctx)
}

func (c *Controller) Login(ctx *gin.Context) {
	var req entities.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.NewErrorResponse(http.StatusBadRequest, "bad request", err.Error()).Send(ctx)
		return
	}

	token, err := c.service.Login(ctx, req)
	if err != nil {
		response.NewErrorResponse(http.StatusUnauthorized, "login failed", err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("success", gin.H{"token": token}).Send(ctx)
}
