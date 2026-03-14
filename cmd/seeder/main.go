package main

import (
	"log"

	"github.com/joho/godotenv"
	authmodule "github.com/kev1nandreas/go-rest-api-template/modules/auth"
	bookmodule "github.com/kev1nandreas/go-rest-api-template/modules/book-system"
	"github.com/kev1nandreas/go-rest-api-template/shared/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded")
	}

	db := database.NewPostgres()

	if err := authmodule.AutoMigrate(db); err != nil {
		log.Fatal(err)
	}
	if err := bookmodule.AutoMigrate(db); err != nil {
		log.Fatal(err)
	}

	if err := authmodule.SeedDefaultUser(db, "admin", "password"); err != nil {
		log.Fatal(err)
	}
	if err := bookmodule.SeedRandomBooks(db, 10); err != nil {
		log.Fatal(err)
	}

	log.Println("seeding done")
}
