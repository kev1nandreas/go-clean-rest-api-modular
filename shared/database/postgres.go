package database

import (
	"fmt"
	"log"

	"github.com/kev1nandreas/go-rest-api-template/env"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres() *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		env.GetEnvString("POSTGRES_HOST", "localhost"),
		env.GetEnvString("POSTGRES_USER", "postgres"),
		env.GetEnvString("POSTGRES_PASSWORD", "postgres"),
		env.GetEnvString("POSTGRES_DB", "postgres"),
		env.GetEnvInt("POSTGRES_PORT", 5432),
	)

	fmt.Printf("Connecting to Postgres with DSN: %s\n", dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	return db
}
