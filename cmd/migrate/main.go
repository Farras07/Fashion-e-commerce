package main

import (
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/infrastructure/persistence"
	"log"
	"github.com/joho/godotenv"
)

func main() {
	defer log.Println("Migration completed.")

	if err := godotenv.Load(".env.dev"); err != nil {
		log.Fatal("Error loading .env file: ", err)
	}

	if err := persistence.InitDB(); err != nil {
		log.Fatal("Failed to initialize database: ", err)
	}

	db := persistence.GetDB()
	err := db.AutoMigrate(
		&entities.User{},
		&entities.Store{},
		&entities.Product{},
	)
	if err != nil {
		log.Fatal("Migration failed: ", err)
		log.Panic("Migration failed: ", err)
	}
}
