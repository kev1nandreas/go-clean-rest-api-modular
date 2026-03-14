package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/services"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/shared/pagination"
	"github.com/kev1nandreas/go-rest-api-template/shared/response"
)

type Controller struct {
	service services.Service
}

func New(service services.Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) List(ctx *gin.Context) {
	params := pagination.ParseParams(ctx)

	books, total, err := c.service.FindBooks(ctx, params.GetOffset(), params.PageSize)
	if err != nil {
		response.NewErrorResponse(http.StatusInternalServerError, "failed to list books", err.Error()).Send(ctx)
		return
	}

	meta := params.BuildMeta(total)
	response.NewPaginatedResponse("ok", books, meta).Send(ctx)
}

func (c *Controller) FindByID(ctx *gin.Context) {
	book, err := c.service.FindBook(ctx, ctx.Param("id"))
	if err != nil {
		response.NewErrorResponse(http.StatusNotFound, "book not found", err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("ok", book).Send(ctx)
}

func (c *Controller) Create(ctx *gin.Context) {
	var req entities.CreateBookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.NewErrorResponse(http.StatusBadRequest, "bad request", err.Error()).Send(ctx)
		return
	}

	book, err := c.service.CreateBook(ctx, req)
	if err != nil {
		response.NewErrorResponse(http.StatusInternalServerError, "failed to create book", err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("created", book).Send(ctx)
}

func (c *Controller) Update(ctx *gin.Context) {
	var req entities.UpdateBookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.NewErrorResponse(http.StatusBadRequest, "bad request", err.Error()).Send(ctx)
		return
	}

	book, err := c.service.UpdateBook(ctx, ctx.Param("id"), req)
	if err != nil {
		response.NewErrorResponse(http.StatusInternalServerError, "failed to update book", err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("updated", book).Send(ctx)
}

func (c *Controller) Delete(ctx *gin.Context) {
	if err := c.service.DeleteBook(ctx, ctx.Param("id")); err != nil {
		response.NewErrorResponse(http.StatusInternalServerError, "failed to delete book", err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("deleted", nil).Send(ctx)
}
