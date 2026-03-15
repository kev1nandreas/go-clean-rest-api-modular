package middlewares

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

const RequestSourceKey = "book_request_source"

func ModuleContext() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Set(RequestSourceKey, fmt.Sprintf("%s %s", ctx.Request.Method, ctx.FullPath()))
		ctx.Header("X-Book-Module", "book-system")
		ctx.Next()
	}
}

func RequestSource(ctx *gin.Context) string {
	if value, ok := ctx.Get(RequestSourceKey); ok {
		if source, ok := value.(string); ok && source != "" {
			return source
		}
	}

	return fmt.Sprintf("%s %s", ctx.Request.Method, ctx.FullPath())
}
