package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	docs "github.com/kev1nandreas/go-rest-api-template/docs"
	"github.com/kev1nandreas/go-rest-api-template/env"
	authmodule "github.com/kev1nandreas/go-rest-api-template/modules/auth"
	bookmodule "github.com/kev1nandreas/go-rest-api-template/modules/book-system"
	"github.com/kev1nandreas/go-rest-api-template/shared/cache"
	"github.com/kev1nandreas/go-rest-api-template/shared/database"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded")
	}

	if env.GetEnvBool("APP_DEBUG", false) {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	db := database.NewPostgres()
	if err := authmodule.AutoMigrate(db); err != nil {
		log.Fatalf("auth migration failed: %v", err)
	}
	if err := bookmodule.AutoMigrate(db); err != nil {
		log.Fatalf("book migration failed: %v", err)
	}

	redisClient := cache.NewRedisClient()

	auth := authmodule.New(db)
	books := bookmodule.New(db, redisClient)

	r := gin.Default()
	
	port := env.GetEnvInt("APP_PORT", 8080)
	docs.SwaggerInfo.Host = fmt.Sprintf("localhost:%d", port)
	docs.SwaggerInfo.BasePath = "/api/v1"

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{"message": "ok"})
		})

		auth.Register(v1)
		books.Register(v1)
	}

	if err := r.Run(":" + strconv.Itoa(port)); err != nil {
		log.Fatal(err)
	}
}
