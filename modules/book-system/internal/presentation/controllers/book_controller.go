package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/errors"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/app/services"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/entities"
	"github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/domain/valueobjects"
	bookmiddlewares "github.com/kev1nandreas/go-rest-api-template/modules/book-system/internal/presentation/middlewares"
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
	query := valueobjects.NewBookListParams(params.Page, params.PageSize, params.Sort, params.Order)

	books, total, err := c.service.FindBooks(ctx, query)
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
		status := http.StatusInternalServerError
		message := "failed to fetch book"
		if apperrors.IsBookNotFound(err) {
			status = http.StatusNotFound
			message = "book not found"
		}
		response.NewErrorResponse(status, message, err.Error()).Send(ctx)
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

	book, err := c.service.CreateBook(ctx, req, bookmiddlewares.RequestSource(ctx))
	if err != nil {
		response.NewErrorResponse(http.StatusInternalServerError, "failed to create book", err.Error()).Send(ctx)
		return
	}

	resp := response.NewSuccessResponse("created", book)
	resp.StatusCode = http.StatusCreated
	resp.Send(ctx)
}

func (c *Controller) Update(ctx *gin.Context) {
	var req entities.UpdateBookRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.NewErrorResponse(http.StatusBadRequest, "bad request", err.Error()).Send(ctx)
		return
	}

	book, err := c.service.UpdateBook(ctx, ctx.Param("id"), req, bookmiddlewares.RequestSource(ctx))
	if err != nil {
		status := http.StatusInternalServerError
		message := "failed to update book"
		if apperrors.IsBookNotFound(err) {
			status = http.StatusNotFound
			message = "book not found"
		}
		response.NewErrorResponse(status, message, err.Error()).Send(ctx)
		return
	}

	response.NewSuccessResponse("updated", book).Send(ctx)
}

func (c *Controller) Delete(ctx *gin.Context) {
	if err := c.service.DeleteBook(ctx, ctx.Param("id"), bookmiddlewares.RequestSource(ctx)); err != nil {
		status := http.StatusInternalServerError
		message := "failed to delete book"
		if apperrors.IsBookNotFound(err) {
			status = http.StatusNotFound
			message = "book not found"
		}
		response.NewErrorResponse(status, message, err.Error()).Send(ctx)
		return
	}

	ctx.Status(http.StatusNoContent)
}
